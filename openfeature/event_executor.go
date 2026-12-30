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
	// generation is incremented when a shutdown begins, so the result of a provider
	// initialization that started before it can be told apart from one that started after it.
	generation uint64
}

func newEventExecutor() *eventExecutor {
	executor := eventExecutor{
		states:                 sync.Map{},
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
	event   Event
	handler FeatureProvider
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

// registrationEvent reports the event a handler must receive immediately on
// registration, per spec 5.3.3. The caller invokes the handler after releasing
// e.mu, so a handler that registers another handler cannot deadlock on it.
func (e *eventExecutor) registrationEvent(domain string, providerReference providerReference, eventType EventType) (EventDetails, bool) {
	state, ok := e.loadState(domain)
	if !ok {
		return EventDetails{}, false
	}

	var message string
	var errorCode ErrorCode
	if state == ReadyState && eventType == ProviderReady {
		message = "provider is in ready state"
	} else if state == ErrorState && eventType == ProviderError {
		message = "provider is in error state"
	} else if state == FatalState && eventType == ProviderError {
		message = "provider is in fatal state"
		// Requirement 5.1.5: PROVIDER_ERROR events carry an error code. Handlers
		// registered before the failure received PROVIDER_FATAL, so these do too.
		errorCode = ProviderFatalCode
	} else if state == StaleState && eventType == ProviderStale {
		message = "provider is in stale state"
	}

	if message == "" {
		return EventDetails{}, false
	}

	return EventDetails{
		ProviderName: providerReference.featureProvider.Metadata().Name,
		ProviderEventDetails: ProviderEventDetails{
			Message:   message,
			ErrorCode: errorCode,
		},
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

// registerDefaultProvider registers the default FeatureProvider and remove the old default provider if available.
// It returns the generation of the executor, see triggerInitEvent.
func (e *eventExecutor) registerDefaultProvider(provider FeatureProvider) uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()

	newProvider := newProviderRef(provider)
	oldProvider := e.defaultProviderReference
	e.defaultProviderReference = newProvider

	// A registered provider is NOT_READY until its initialization emits an event. Seeding the
	// state here keeps the window between registration and that event from reporting the
	// previous provider's status.
	e.states.Store(defaultDomain, NotReadyState)

	e.startListeningAndShutdownOld(newProvider, oldProvider)
	return e.generation
}

// registerNamedEventingProvider registers a named FeatureProvider and remove event listener for old named provider.
// It returns the generation of the executor, see triggerInitEvent.
func (e *eventExecutor) registerNamedEventingProvider(associatedClient string, provider FeatureProvider) uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	newProvider := newProviderRef(provider)

	oldProvider := e.namedProviderReference[associatedClient]
	e.namedProviderReference[associatedClient] = newProvider

	// Seed NOT_READY so the domain does not fall back to the default provider's state while its
	// own provider is still initializing. triggerEvent overwrites this once init completes.
	e.states.Store(associatedClient, NotReadyState)

	e.startListeningAndShutdownOld(newProvider, oldProvider)
	return e.generation
}

// startListeningAndShutdownOld is a helper to start concurrent listening to new provider events and  invoke shutdown
// hook of the old provider if it's not bound by another subscription
func (e *eventExecutor) startListeningAndShutdownOld(newProvider providerReference, oldReference providerReference) {
	// check if this provider already actively handled - 1:N binding capability
	if !isRunning(newProvider, e.activeSubscriptions) {
		e.activeSubscriptions = append(e.activeSubscriptions, newProvider)

		if v, ok := newProvider.featureProvider.(EventHandler); ok {
			// Ensure the event listener is running now that an event-emitting
			// provider produces events on eventChan (started once, lazily).
			e.startEventListener()

			e.wg.Go(func() {
				// event handling of the new feature provider
				for {
					select {
					case event, ok := <-v.EventChannel():
						if !ok {
							return
						}
						// A select picks at random among ready cases, so check for the close
						// first: a replaced provider must not forward an event it sends later.
						select {
						case <-newProvider.shutdownSemaphore:
							return
						default:
						}
						select {
						case e.eventChan <- eventPayload{
							event:   event,
							handler: newProvider.featureProvider,
						}:
						case <-newProvider.shutdownSemaphore:
							return
						}
					case <-newProvider.shutdownSemaphore:
						return
					}
				}
			})
		}
	}

	// shutdown old provider handling

	// check if this provider is still bound - 1:N binding capability
	if isBound(oldReference, e.defaultProviderReference, slices.Collect(maps.Values(e.namedProviderReference))) {
		return
	}

	// Drop the old provider's subscription. With a 1:N binding, the subscription can belong
	// to another reference to the same provider, and its goroutine waits on that reference's
	// semaphore. Matching the semaphore as well covers providers that equals does not match
	// with themselves, such as a value type with a func field.
	i := slices.IndexFunc(e.activeSubscriptions, func(r providerReference) bool {
		return r.shutdownSemaphore == oldReference.shutdownSemaphore || oldReference.equals(r)
	})
	if i < 0 {
		return
	}
	subscription := e.activeSubscriptions[i]
	e.activeSubscriptions = slices.Delete(e.activeSubscriptions, i, i+1)

	_, ok := subscription.featureProvider.(EventHandler)
	if !ok {
		// no shutdown for non event handling provider
		return
	}

	// The subscription was removed above, so no later replacement closes its semaphore again.
	close(subscription.shutdownSemaphore)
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
					e.triggerEvent(payload.event, payload.handler)
				case <-e.done:
					return
				}
			}
		})
	})
}

// triggerEvent performs the actual event handling
func (e *eventExecutor) triggerEvent(event Event, handler FeatureProvider) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.triggerEventLocked(event, handler)
}

// triggerInitEvent is triggerEvent for the result of a provider initialization. It drops
// the event if a shutdown began after the initialization started, so a provider that was
// still initializing when the API was shut down does not reach the handlers or states of
// the API while it shuts down, or the ones set up after the shutdown.
func (e *eventExecutor) triggerInitEvent(event Event, handler FeatureProvider, generation uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.generation != generation {
		return
	}
	e.triggerEventLocked(event, handler)
}

// triggerEventLocked is triggerEvent without locking. It must be called with e.mu held.
func (e *eventExecutor) triggerEventLocked(event Event, handler FeatureProvider) {
	// Per spec 5.3.5, write provider status BEFORE handlers run so every
	// handler — including API-level — sees the new state.
	handlerRef := newProviderRef(handler)
	newState := stateFromEvent(event)
	isDefault := e.defaultProviderReference.equals(handlerRef)
	var namedDomains []string
	for domain, reference := range e.namedProviderReference {
		if reference.equals(handlerRef) {
			namedDomains = append(namedDomains, domain)
			if event.EventType != ProviderConfigChange {
				e.states.Store(domain, newState)
			}
		}
	}
	if isDefault && event.EventType != ProviderConfigChange {
		e.states.Store(defaultDomain, newState)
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

// startNewGeneration starts a new generation, so the results of initializations still
// running are dropped, also those that finish while the providers are shut down.
// It must be called before the providers are shut down. The caller must hold the lock
// of the API until reset has returned, so no provider is registered in between.
func (e *eventExecutor) startNewGeneration() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.generation++
}

// reset returns a shut down executor to its initial state so it can be used again.
// It removes all handlers, provider references and states, and re-arms the event
// listener and shutdown. eventChan is kept, since shutdown has drained it.
// It must only be called after shutdown has returned, and not concurrently with shutdown.
func (e *eventExecutor) reset() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.states.Clear()
	e.defaultProviderReference = providerReference{}
	e.namedProviderReference = map[string]providerReference{}
	e.activeSubscriptions = []providerReference{}
	e.apiRegistry = map[EventType][]EventCallback{}
	e.scopedRegistry = map[string]scopedCallback{}
	e.done = make(chan struct{})
	e.once = sync.Once{}
	e.shutdownOnce = sync.Once{}
}
