package openfeature

import (
	"log/slog"
	"maps"
	"slices"
	"sync"
)

const defaultDomain = ""

// event executor is a registry to connect API and Client event handlers to Providers

// eventExecutor handles events emitted from FeatureProvider. It follows a pub-sub model based on channels.
// Emitted events are written to eventChan. This model is chosen so that events can be triggered from subscribed
// feature provider as well as from API(ex:- for initialization events).
// Usage of channels help with concurrency and adhere to the principal of sharing memory by communication.
type eventExecutor struct {
	states                   sync.Map
	lastErrorDetails         map[string]ProviderEventDetails
	defaultProviderReference providerReference
	namedProviderReference   map[string]providerReference
	activeSubscriptions      []providerReference
	apiRegistry              map[EventType][]EventCallback
	scopedRegistry           map[string]scopedCallback
	eventChan                chan eventPayload
	once                     sync.Once
	shutdownOnce             sync.Once
	mu                       sync.Mutex
	done                     chan struct{}
	wg                       sync.WaitGroup
}

func newEventExecutor() *eventExecutor {
	executor := eventExecutor{
		states:                 sync.Map{},
		lastErrorDetails:       map[string]ProviderEventDetails{},
		namedProviderReference: map[string]providerReference{},
		activeSubscriptions:    []providerReference{},
		apiRegistry:            map[EventType][]EventCallback{},
		scopedRegistry:         map[string]scopedCallback{},
		eventChan:              make(chan eventPayload, 5),
		done:                   make(chan struct{}),
	}

	// The event listener goroutine is started lazily (see startEventListener)
	return &executor
}

// scopedCallback is a helper struct to hold client domain associated callbacks.
// Here, the scope correlates to the client and provider domain
type scopedCallback struct {
	scope     string
	callbacks map[EventType][]EventCallback
}

func (s *scopedCallback) eventCallbacks() map[EventType][]EventCallback {
	return s.callbacks
}

func newScopedCallback(client string) scopedCallback {
	return scopedCallback{
		scope:     client,
		callbacks: map[EventType][]EventCallback{},
	}
}

type eventPayload struct {
	event      Event
	handlerRef providerReference
	flushDone  chan struct{}
}

// AddHandler adds an API(global) level handler
func (e *eventExecutor) AddHandler(t EventType, c EventCallback) {
	details, emit := e.addHandler(t, c)
	if emit {
		runHandler(*c, details)
	}
}

func (e *eventExecutor) addHandler(t EventType, c EventCallback) (EventDetails, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.apiRegistry[t] == nil {
		e.apiRegistry[t] = []EventCallback{c}
	} else {
		e.apiRegistry[t] = append(e.apiRegistry[t], c)
	}

	return e.registrationEvent(defaultDomain, e.defaultProviderReference, t)
}

// RemoveHandler removes an API(global) level handler
func (e *eventExecutor) RemoveHandler(t EventType, c EventCallback) {
	e.mu.Lock()
	defer e.mu.Unlock()

	entrySlice, ok := e.apiRegistry[t]
	if !ok {
		// nothing to remove
		return
	}

	e.apiRegistry[t] = slices.DeleteFunc(entrySlice, func(f EventCallback) bool {
		return f == c
	})
}

// AddClientHandler registers a client level handler
func (e *eventExecutor) AddClientHandler(domain string, t EventType, c EventCallback) {
	details, emit := e.addClientHandler(domain, t, c)
	if emit {
		runHandler(*c, details)
	}
}

func (e *eventExecutor) addClientHandler(domain string, t EventType, c EventCallback) (EventDetails, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	_, ok := e.scopedRegistry[domain]
	if !ok {
		e.scopedRegistry[domain] = newScopedCallback(domain)
	}

	registry := e.scopedRegistry[domain]

	if registry.callbacks[t] == nil {
		registry.callbacks[t] = []EventCallback{c}
	} else {
		registry.callbacks[t] = append(registry.callbacks[t], c)
	}

	reference, ok := e.namedProviderReference[domain]
	if !ok {
		// fallback to default
		reference = e.defaultProviderReference
	}

	return e.registrationEvent(domain, reference, t)
}

// RemoveClientHandler removes a client level handler
func (e *eventExecutor) RemoveClientHandler(domain string, t EventType, c EventCallback) {
	e.mu.Lock()
	defer e.mu.Unlock()

	_, ok := e.scopedRegistry[domain]
	if !ok {
		// nothing to remove
		return
	}

	entrySlice := e.scopedRegistry[domain].callbacks[t]

	e.scopedRegistry[domain].callbacks[t] = slices.DeleteFunc(entrySlice, func(f EventCallback) bool {
		return f == c
	})
}

func (e *eventExecutor) GetAPIRegistry() map[EventType][]EventCallback {
	return e.apiRegistry
}

func (e *eventExecutor) GetClientRegistry(client string) scopedCallback {
	return e.scopedRegistry[client]
}

func stateEvent(state State) (Event, bool) {
	details := ProviderEventDetails{}
	var eventType EventType
	switch state {
	case ReadyState:
		eventType = ProviderReady
		details.Message = "provider is in ready state"
	case ErrorState:
		eventType = ProviderError
		details.Message = "provider is in error state"
	case FatalState:
		eventType = ProviderError
		details.Message = "provider is in fatal state"
		// Requirement 5.1.5: PROVIDER_ERROR events carry an error code. Handlers
		// registered before the failure received PROVIDER_FATAL, so these do too.
		details.ErrorCode = ProviderFatalCode
	case StaleState:
		eventType = ProviderStale
		details.Message = "provider is in stale state"
	default:
		return Event{}, false
	}
	return Event{
		EventType:            eventType,
		ProviderEventDetails: details,
	}, true
}

// registrationEvent reports the event a handler must receive immediately on
// registration, per spec 5.3.3. The caller invokes the handler after releasing
// e.mu, so a handler that registers another handler cannot deadlock on it.
func (e *eventExecutor) registrationEvent(domain string, providerReference providerReference, eventType EventType) (EventDetails, bool) {
	state, ok := e.loadState(domain)
	if !ok {
		return EventDetails{}, false
	}

	ev, ok := stateEvent(state)
	if !ok || ev.EventType != eventType {
		return EventDetails{}, false
	}

	return EventDetails{
		ProviderName:         providerReference.featureProvider.Metadata().Name,
		ProviderEventDetails: ev.ProviderEventDetails,
	}, true
}

func (e *eventExecutor) loadState(domain string) (State, bool) {
	state, ok := e.states.Load(domain)
	if !ok {
		if state, ok = e.states.Load(defaultDomain); !ok {
			return NotReadyState, false
		}
	}
	return state.(State), true
}

func (e *eventExecutor) State(domain string) State {
	state, _ := e.loadState(domain)
	return state
}

func (e *eventExecutor) existingProviderStateLocked(ref providerReference) (State, ProviderEventDetails, bool) {
	if e.defaultProviderReference.featureProvider != nil && e.defaultProviderReference.equals(ref) {
		if state, ok := e.states.Load(defaultDomain); ok {
			return state.(State), e.lastErrorDetails[defaultDomain], true
		}
	}
	for domain, bound := range e.namedProviderReference {
		if bound.featureProvider != nil && bound.equals(ref) {
			if state, ok := e.states.Load(domain); ok {
				return state.(State), e.lastErrorDetails[domain], true
			}
		}
	}
	return NotReadyState, ProviderEventDetails{}, false
}

// registerDefaultProvider registers the default FeatureProvider and remove the old default provider if available
func (e *eventExecutor) registerDefaultProvider(provider FeatureProvider) providerReference {
	e.mu.Lock()
	defer e.mu.Unlock()

	newProvider := newProviderRef(provider)
	oldProvider := e.defaultProviderReference

	prevRaw, prevOk := e.states.Load(defaultDomain)
	prevState := NotReadyState
	if prevOk {
		prevState = prevRaw.(State)
	}

	// Preserve existing event-derived state when re-binding an already-active provider,
	// and seed NOT_READY for new providers until initialization completes.
	state := NotReadyState
	existingState, existingErrDetails, existingOk := e.existingProviderStateLocked(newProvider)
	if existingOk {
		state = existingState
		if state == ErrorState {
			e.lastErrorDetails[defaultDomain] = existingErrDetails
		} else {
			delete(e.lastErrorDetails, defaultDomain)
		}
	} else {
		delete(e.lastErrorDetails, defaultDomain)
	}
	e.defaultProviderReference = newProvider
	e.states.Store(defaultDomain, state)

	sub := e.startListeningAndShutdownOld(newProvider, oldProvider)

	if ownsLifecycleEvents(provider) && existingOk && (!prevOk || prevState != state || oldProvider.featureProvider == nil || !oldProvider.equals(newProvider)) {
		if ev, ok := stateEvent(state); ok {
			ev.ProviderName = provider.Metadata().Name
			if state == ErrorState {
				if existingErrDetails.ErrorCode != "" {
					ev.ErrorCode = existingErrDetails.ErrorCode
				}
				if existingErrDetails.Message != "" {
					ev.Message = existingErrDetails.Message
				}
			}
			for domain, registry := range e.scopedRegistry {
				if _, hasNamed := e.namedProviderReference[domain]; hasNamed {
					continue
				}
				for _, c := range registry.callbacks[ev.EventType] {
					e.executeHandler(*c, ev)
				}
			}
		}
	}

	return sub
}

// registerNamedEventingProvider registers a named FeatureProvider and remove event listener for old named provider
func (e *eventExecutor) registerNamedEventingProvider(associatedClient string, provider FeatureProvider) providerReference {
	e.mu.Lock()
	defer e.mu.Unlock()
	newProvider := newProviderRef(provider)

	oldProvider := e.namedProviderReference[associatedClient]
	prevEffective := oldProvider
	if prevEffective.featureProvider == nil {
		prevEffective = e.defaultProviderReference
	}
	prevState, prevOk := e.loadState(associatedClient)

	// Preserve existing event-derived state when adding a binding for an already-active provider;
	// otherwise seed NOT_READY so the domain does not inherit default provider status.
	state := NotReadyState
	existingState, existingErrDetails, existingOk := e.existingProviderStateLocked(newProvider)
	if existingOk {
		state = existingState
		if state == ErrorState {
			e.lastErrorDetails[associatedClient] = existingErrDetails
		} else {
			delete(e.lastErrorDetails, associatedClient)
		}
	} else {
		delete(e.lastErrorDetails, associatedClient)
	}
	e.namedProviderReference[associatedClient] = newProvider
	e.states.Store(associatedClient, state)

	sub := e.startListeningAndShutdownOld(newProvider, oldProvider)

	if ownsLifecycleEvents(provider) && existingOk && (!prevOk || prevState != state || prevEffective.featureProvider == nil || !prevEffective.equals(newProvider)) {
		if ev, ok := stateEvent(state); ok {
			ev.ProviderName = provider.Metadata().Name
			if state == ErrorState {
				if existingErrDetails.ErrorCode != "" {
					ev.ErrorCode = existingErrDetails.ErrorCode
				}
				if existingErrDetails.Message != "" {
					ev.Message = existingErrDetails.Message
				}
			}
			for _, c := range e.scopedRegistry[associatedClient].callbacks[ev.EventType] {
				e.executeHandler(*c, ev)
			}
		}
	}

	return sub
}

// startListeningAndShutdownOld is a helper to start concurrent listening to new provider events and  invoke shutdown
// hook of the old provider if it's not bound by another subscription
func (e *eventExecutor) startListeningAndShutdownOld(newProvider providerReference, oldReference providerReference) providerReference {
	// check if this provider already actively handled - 1:N binding capability
	var sub providerReference
	if i := slices.IndexFunc(e.activeSubscriptions, newProvider.equals); i >= 0 {
		sub = e.activeSubscriptions[i]
	} else {
		if v, ok := newProvider.featureProvider.(EventHandler); ok {
			newProvider.flushCh = make(chan chan struct{})
			newProvider.listenerDone = make(chan struct{})
			e.activeSubscriptions = append(e.activeSubscriptions, newProvider)

			// Ensure the event listener is running now that an event-emitting
			// provider produces events on eventChan (started once, lazily).
			e.startEventListener()

			e.wg.Go(func() {
				defer close(newProvider.listenerDone)
				forward := func(event Event) bool {
					// A select picks at random among ready cases, so check for the close
					// first: a replaced provider must not forward an event it sends later.
					select {
					case <-newProvider.shutdownSemaphore:
						return false
					default:
					}
					select {
					case e.eventChan <- eventPayload{
						event:      event,
						handlerRef: newProvider,
					}:
						return true
					case <-newProvider.shutdownSemaphore:
						return false
					case <-e.done:
						return false
					}
				}

				// event handling of the new feature provider
				eventCh := v.EventChannel()
				for {
					select {
					case event, ok := <-eventCh:
						if !ok {
							// Keep the subscription alive for pending flush barriers so queued events
							// are still applied by startEventListener before flushProviderEvents returns.
							eventCh = nil
							continue
						}
						if !forward(event) {
							return
						}
					case ack := <-newProvider.flushCh:
						select {
						case <-newProvider.shutdownSemaphore:
							close(ack)
							return
						default:
						}
						// Bound the drain to the finite count of events already buffered on eventCh
						// so a continuous background producer cannot block flush completion.
						if eventCh != nil {
							pending := len(eventCh)
						drain:
							for range pending {
								select {
								case event, ok := <-eventCh:
									if !ok {
										eventCh = nil
										break drain
									}
									if !forward(event) {
										close(ack)
										return
									}
								default:
									break drain
								}
							}
						}
						select {
						case e.eventChan <- eventPayload{flushDone: ack}:
						case <-newProvider.shutdownSemaphore:
							close(ack)
							return
						case <-e.done:
							close(ack)
							return
						}
					case <-newProvider.shutdownSemaphore:
						return
					case <-e.done:
						return
					}
				}
			})
		} else {
			e.activeSubscriptions = append(e.activeSubscriptions, newProvider)
		}
		sub = newProvider
	}

	// shutdown old provider handling

	// check if this provider is still bound - 1:N binding capability
	if isBound(oldReference, e.defaultProviderReference, slices.Collect(maps.Values(e.namedProviderReference))) {
		return sub
	}

	// Drop the old provider's subscription. With a 1:N binding, the subscription can belong
	// to another reference to the same provider, and its goroutine waits on that reference's
	// semaphore. Matching the semaphore as well covers providers that equals does not match
	// with themselves, such as a value type with a func field.
	i := slices.IndexFunc(e.activeSubscriptions, func(r providerReference) bool {
		return r.shutdownSemaphore == oldReference.shutdownSemaphore || oldReference.equals(r)
	})
	if i < 0 {
		return sub
	}
	subscription := e.activeSubscriptions[i]
	e.activeSubscriptions = slices.Delete(e.activeSubscriptions, i, i+1)

	_, ok := subscription.featureProvider.(EventHandler)
	if !ok {
		// no shutdown for non event handling provider
		return sub
	}

	// The subscription was removed above, so no later replacement closes its semaphore again.
	close(subscription.shutdownSemaphore)
	return sub
}

// flushProviderEvents waits until every event already queued on the subscription's EventChannel
// has been processed by startEventListener (so State and handlers reflect Init-time emissions).
func (e *eventExecutor) flushProviderEvents(sub providerReference) {
	if sub.flushCh == nil {
		return
	}

	e.mu.Lock()
	done := e.done
	e.mu.Unlock()

	ack := make(chan struct{})
	select {
	case sub.flushCh <- ack:
		select {
		case <-ack:
		case <-sub.listenerDone:
		case <-sub.shutdownSemaphore:
		case <-done:
		}
	case <-sub.listenerDone:
	case <-sub.shutdownSemaphore:
	case <-done:
	}
}

// startEventListener triggers the event listening of this executor.
func (e *eventExecutor) startEventListener() {
	e.once.Do(func() {
		e.wg.Go(func() {
			for {
				select {
				case payload, ok := <-e.eventChan:
					if !ok {
						return
					}
					if payload.flushDone != nil {
						close(payload.flushDone)
						continue
					}
					e.triggerEventWithRef(payload.event, payload.handlerRef)
				case <-e.done:
					return
				}
			}
		})
	})
}

// triggerEvent performs the actual event handling
func (e *eventExecutor) triggerEvent(event Event, handler FeatureProvider) {
	e.triggerEventWithRef(event, newProviderRef(handler))
}

func (e *eventExecutor) triggerEventWithRef(event Event, handlerRef providerReference) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if handlerRef.shutdownSemaphore != nil {
		select {
		case <-handlerRef.shutdownSemaphore:
			return
		default:
		}
	}

	// Per spec 5.3.5, write provider status BEFORE handlers run so every
	// handler — including API-level — sees the new state.
	matchesRef := func(bound providerReference) bool {
		// Match by subscription semaphore as well as equals so value-type providers with
		// func fields still match the binding that registered them.
		return (handlerRef.shutdownSemaphore != nil && bound.shutdownSemaphore == handlerRef.shutdownSemaphore) ||
			bound.equals(handlerRef)
	}
	newState := stateFromEvent(event)
	isDefault := matchesRef(e.defaultProviderReference)
	var namedDomains []string
	for domain, reference := range e.namedProviderReference {
		if matchesRef(reference) {
			namedDomains = append(namedDomains, domain)
			if event.EventType != ProviderConfigChange {
				e.states.Store(domain, newState)
				if newState == ErrorState {
					e.lastErrorDetails[domain] = ProviderEventDetails{
						ErrorCode: event.ErrorCode,
						Message:   event.Message,
					}
				} else {
					delete(e.lastErrorDetails, domain)
				}
			}
		}
	}
	if isDefault && event.EventType != ProviderConfigChange {
		e.states.Store(defaultDomain, newState)
		if newState == ErrorState {
			e.lastErrorDetails[defaultDomain] = ProviderEventDetails{
				ErrorCode: event.ErrorCode,
				Message:   event.Message,
			}
		} else {
			delete(e.lastErrorDetails, defaultDomain)
		}
	}

	// first run API handlers (after state has been written above)
	for _, c := range e.apiRegistry[event.EventType] {
		e.executeHandler(*c, event)
	}

	// then run client handlers bound to a named domain matching this provider
	for _, domain := range namedDomains {
		for _, c := range e.scopedRegistry[domain].callbacks[event.EventType] {
			e.executeHandler(*c, event)
		}
	}

	if !isDefault {
		return
	}

	// invoke default provider bound (no provider associated) handlers by filtering
	for domain, registry := range e.scopedRegistry {
		if _, ok := e.namedProviderReference[domain]; ok {
			// association exist, skip and check next
			continue
		}

		for _, c := range registry.callbacks[event.EventType] {
			e.executeHandler(*c, event)
		}
	}
}

// executeHandler is a helper which performs the actual invocation of the callback
func (e *eventExecutor) executeHandler(f func(details EventDetails), event Event) {
	// Each handler runs in its own goroutine, so it gets its own copy of the
	// event's FlagChanges and EventMetadata: a handler that modifies them must
	// not race with, or be seen by, the other handlers or the provider.
	details := EventDetails{
		ProviderName: event.ProviderName,
		ProviderEventDetails: ProviderEventDetails{
			Message:       event.Message,
			FlagChanges:   slices.Clone(event.FlagChanges),
			EventMetadata: maps.Clone(event.EventMetadata),
		},
	}
	// Requirement 5.1.5: only PROVIDER_ERROR events carry an error code.
	if event.EventType == ProviderError {
		details.ErrorCode = event.ErrorCode
	}

	go runHandler(f, details)
}

// runHandler invokes a handler, absorbing a panic so it cannot reach whoever
// triggered the event.
func runHandler(f func(details EventDetails), details EventDetails) {
	defer func() {
		if r := recover(); r != nil {
			slog.Info("recovered from a panic")
		}
	}()

	f(details)
}

// isRunning is a helper to check if the given provider is in the given list of providers
func isRunning(provider providerReference, activeProviders []providerReference) bool {
	return slices.ContainsFunc(activeProviders, provider.equals)
}

// isBound is a helper to check if given provider is in the given provider or list of providers
func isBound(provider providerReference, defaultProvider providerReference, namedProviders []providerReference) bool {
	return provider.equals(defaultProvider) ||
		slices.ContainsFunc(namedProviders, provider.equals)
}

// shutdown stops the event executor's goroutine and waits for it to complete.
// This should be called when the event executor is no longer needed to prevent goroutine leaks.
func (e *eventExecutor) shutdown() {
	e.shutdownOnce.Do(func() {
		e.mu.Lock()
		// Close shutdown semaphores to signal all active provider goroutines to stop
		// Closing (rather than sending) ensures all waiting goroutines receive the signal
		for _, sub := range e.activeSubscriptions {
			close(sub.shutdownSemaphore)
		}
		e.mu.Unlock()

		// Close the done channel to stop the main event listener
		close(e.done)

		// Wait for all goroutines to finish
		e.wg.Wait()

		// Drain any remaining events in the channel
		for len(e.eventChan) > 0 {
			<-e.eventChan
		}
	})
}
