package openfeature

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"
)

// providerBindingEntry holds a strong reference to the provider and the API instance it is bound to.
// The strong reference prevents the provider from being garbage-collected while bound, ensuring
// that the uintptr key in providerBindings cannot be reused by a new allocation.
type providerBindingEntry struct {
	provider FeatureProvider
	api      *EvaluationAPI
	domain   string
}

// providerBindings is a global registry mapping provider pointer identity (uintptr) to the API
// instance it is currently bound to. This enforces spec requirement 1.8.4: a provider instance
// SHOULD NOT be bound to more than one API instance simultaneously.
//
// uintptr keys are used (instead of FeatureProvider interface keys) because FeatureProvider
// implementations may contain unhashable fields (e.g. maps or slices), which would panic if
// used as map keys.
//
// Lock ordering: always acquire evaluationAPI.mu before providerBindingsMu to avoid deadlocks.
var (
	providerBindings      = make(map[uintptr]*providerBindingEntry)
	providerBindingsMu    sync.Mutex
	errNilProvider        = errors.New("provider cannot be set to nil")
	errNilDefaultProvider = errors.New("default provider cannot be set to nil")
)

// providerBindingKey returns a stable, hashable identity for provider suitable for use as a map key,
// and reports whether the provider should be tracked at all.
//
// Only non-nil pointer-type providers whose pointed-to type has non-zero size are tracked:
//   - Value-type providers are skipped — they lack stable pointer identity.
//   - Pointers to zero-size types (e.g. *NoopProvider) are skipped — Go's allocator reuses the
//     same "zerobase" address for all zero-size allocations, making such pointers indistinguishable.
func providerBindingKey(provider FeatureProvider) (uintptr, bool) {
	rv := reflect.ValueOf(provider)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return 0, false
	}
	if rv.Type().Elem().Size() == 0 {
		return 0, false
	}
	return rv.Pointer(), true
}

// isDomainScoped reports whether provider declared itself domain-scoped via DomainScopedProvider.
func isDomainScoped(provider FeatureProvider) bool {
	scoped, ok := provider.(DomainScopedProvider)
	return ok && scoped.IsDomainScoped()
}

type bindingTarget struct {
	key      uintptr
	provider FeatureProvider
}

// collectProviders returns root along with any nested providers exposed via InnerProviders(),
// preventing infinite traversal cycles on pointer identities.
func collectProviders(root FeatureProvider) []FeatureProvider {
	if root == nil {
		return nil
	}
	queue := []FeatureProvider{root}
	seenKeys := make(map[uintptr]struct{})
	result := make([]FeatureProvider, 0, 1)

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == nil {
			continue
		}
		if key, ok := providerBindingKey(cur); ok {
			if _, seen := seenKeys[key]; seen {
				continue
			}
			seenKeys[key] = struct{}{}
		}
		result = append(result, cur)
		if container, ok := cur.(interface{ InnerProviders() []FeatureProvider }); ok {
			queue = append(queue, container.InnerProviders()...)
		}
	}
	return result
}

// bindProvider registers provider (and any wrapped inner providers) as bound to apiInst and domain.
// Returns an error if any tracked provider is already bound to a different API instance (spec 1.8.4),
// if a domain-scoped provider is already bound to a different domain (spec 1.1.8.1 / 2.4.3), or if a
// domain-scoped provider lacks trackable pointer identity. Must be called with apiInst.mu write-locked.
func bindProvider(provider FeatureProvider, apiInst *EvaluationAPI, domain string) error {
	providers := collectProviders(provider)
	targets := make([]bindingTarget, 0, len(providers))

	for _, p := range providers {
		key, ok := providerBindingKey(p)
		if !ok {
			if isDomainScoped(p) {
				return fmt.Errorf(
					"domain-scoped provider %q must be a pointer to a non-zero-sized type so its binding identity can be tracked",
					p.Metadata().Name,
				)
			}
			continue
		}
		targets = append(targets, bindingTarget{key: key, provider: p})
	}

	if len(targets) == 0 {
		return nil
	}

	providerBindingsMu.Lock()
	defer providerBindingsMu.Unlock()

	for _, target := range targets {
		if entry, exists := providerBindings[target.key]; exists {
			if entry.api != apiInst {
				return fmt.Errorf("provider %q is already bound to a different API instance", target.provider.Metadata().Name)
			}
			if isDomainScoped(target.provider) && entry.domain != domain {
				return fmt.Errorf(
					"domain-scoped provider %q is already bound to domain %q and cannot be bound to domain %q",
					target.provider.Metadata().Name,
					entry.domain,
					domain,
				)
			}
		}
	}

	for _, target := range targets {
		providerBindings[target.key] = &providerBindingEntry{provider: target.provider, api: apiInst, domain: domain}
	}
	return nil
}

// APIOption configures API-level operations such as domain selection.
type APIOption interface {
	apply(*apiOptions)
}

type (
	apiOptionFunc func(*apiOptions)
	apiOptions    struct {
		domain string
	}
)

func (f apiOptionFunc) apply(o *apiOptions) { f(o) }

// WithDomain returns an APIOption that scopes API-level operations (e.g. SetProvider, NewClient)
// to the given domain. When used with NewClient, the returned Client is bound to the
// provider registered for that domain. An empty domain is treated as the default (unscoped).
func WithDomain(domain string) APIOption {
	return apiOptionFunc(func(o *apiOptions) { o.domain = domain })
}

// EvaluationAPI wraps OpenFeature evaluation API functionalities
type EvaluationAPI struct {
	defaultProvider FeatureProvider
	domainProviders map[string]FeatureProvider
	hks             []Hook
	evalCtx         EvaluationContext
	eventExecutor   *eventExecutor
	mu              sync.RWMutex
}

// newEvaluationAPI is a helper to generate an API. Used internally
func newEvaluationAPI(eventExecutor *eventExecutor) *EvaluationAPI {
	return &EvaluationAPI{
		defaultProvider: NoopProvider{},
		domainProviders: map[string]FeatureProvider{},
		hks:             []Hook{},
		evalCtx:         EvaluationContext{},
		mu:              sync.RWMutex{},
		eventExecutor:   eventExecutor,
	}
}

// SetProvider sets a FeatureProvider with context-aware initialization.
// If WithDomain is provided, the provider is bound to the given domain.
func (a *EvaluationAPI) SetProvider(ctx context.Context, provider FeatureProvider, opts ...APIOption) error {
	o := apiOptions{}
	for _, opt := range opts {
		opt.apply(&o)
	}
	if o.domain != "" {
		_, err := a.setDomainProvider(ctx, o.domain, provider)
		return err
	}
	_, err := a.setProvider(ctx, provider)
	return err
}

// SetProviderAndWait sets a FeatureProvider with context-aware initialization and waits for completion.
// If WithDomain is provided, the provider is bound to the given domain.
func (a *EvaluationAPI) SetProviderAndWait(ctx context.Context, provider FeatureProvider, opts ...APIOption) error {
	o := apiOptions{}
	for _, opt := range opts {
		opt.apply(&o)
	}

	var (
		initCh <-chan error
		err    error
	)

	if o.domain != "" {
		initCh, err = a.setDomainProvider(ctx, o.domain, provider)
	} else {
		initCh, err = a.setProvider(ctx, provider)
	}

	if err != nil {
		return err
	}
	select {
	case err := <-initCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// unbindIfUnreferenced removes oldProvider (and any unreferenced wrapped inner providers) from the
// global binding registry if no longer referenced (as default or named provider) by this API instance.
// Must be called with a.mu held.
func (a *EvaluationAPI) unbindIfUnreferenced(oldProvider FeatureProvider) {
	referenced := make(map[uintptr]struct{})
	addReferenced := func(root FeatureProvider) {
		for _, p := range collectProviders(root) {
			if k, ok := providerBindingKey(p); ok {
				referenced[k] = struct{}{}
			}
		}
	}

	addReferenced(a.defaultProvider)
	for _, p := range a.domainProviders {
		addReferenced(p)
	}

	providerBindingsMu.Lock()
	defer providerBindingsMu.Unlock()

	for _, p := range collectProviders(oldProvider) {
		k, tracked := providerBindingKey(p)
		if !tracked {
			continue
		}
		if _, stillUsed := referenced[k]; stillUsed {
			continue
		}
		if entry, exists := providerBindings[k]; exists && entry.api == a {
			delete(providerBindings, k)
		}
	}
}

// setProvider sets the default FeatureProvider of the EvaluationAPI with context-aware initialization.
// Returns an error immediately if the provider is already bound to a different API instance (spec 1.8.4).
func (a *EvaluationAPI) setProvider(ctx context.Context, provider FeatureProvider) (<-chan error, error) {
	if provider == nil {
		return nil, errNilDefaultProvider
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := bindProvider(provider, a, ""); err != nil {
		return nil, err
	}

	oldProvider := a.defaultProvider
	a.defaultProvider = provider

	a.eventExecutor.registerDefaultProvider(provider)

	a.shutdownOld(ctx, oldProvider)

	// Unbind the old provider if it is no longer referenced by this API instance.
	if oldProvider != nil {
		a.unbindIfUnreferenced(oldProvider)
	}

	return a.initNew(ctx, "", provider), nil
}

func (a *EvaluationAPI) setDomainProvider(ctx context.Context, domain string, provider FeatureProvider) (<-chan error, error) {
	if provider == nil {
		return nil, errNilProvider
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if err := bindProvider(provider, a, domain); err != nil {
		return nil, err
	}

	// Initialize new named provider and Shutdown the old one
	oldProvider := a.domainProviders[domain]
	a.domainProviders[domain] = provider

	a.eventExecutor.registerNamedEventingProvider(domain, provider)

	a.shutdownOld(ctx, oldProvider)

	// Unbind the old provider if it is no longer referenced by this API instance.
	if oldProvider != nil {
		a.unbindIfUnreferenced(oldProvider)
	}

	return a.initNew(ctx, domain, provider), nil
}

func (a *EvaluationAPI) initNew(ctx context.Context, domain string, newProvider FeatureProvider) <-chan error {
	errCh := make(chan error, 1)

	// Initialize new provider async. The caller may wait on the channel.
	go func(executor *eventExecutor, evalCtx EvaluationContext, ctx context.Context, provider FeatureProvider, domain string) {
		event, err := initializerWithContextAndDomain(ctx, provider, evalCtx, domain)
		executor.triggerEvent(event, provider)

		if err != nil {
			if domain == "" {
				err = fmt.Errorf("failed to initialize default provider %q: %w", provider.Metadata().Name, err)
			} else {
				err = fmt.Errorf("failed to initialize named provider %q for domain %q: %w", provider.Metadata().Name, domain, err)
			}
		}
		errCh <- err
	}(a.eventExecutor, a.evalCtx, ctx, newProvider, domain)

	return errCh
}

func (a *EvaluationAPI) shutdownOld(ctx context.Context, oldProvider FeatureProvider) {
	v, ok := oldProvider.(StateHandler)

	// oldProvider can be nil or without state handling capability
	if oldProvider == nil || !ok {
		return
	}

	namedProviders := slices.Collect(maps.Values(a.domainProviders))

	// check for multiple bindings
	if oldProvider == a.defaultProvider || slices.Contains(namedProviders, oldProvider) {
		return
	}

	go func(forShutdown StateHandler, parentCtx context.Context) {
		// Check if the provider supports context-aware shutdown
		if contextHandler, ok := forShutdown.(ContextAwareStateHandler); ok {
			// Use the provided context directly - user controls timeout
			_ = contextHandler.ShutdownWithContext(parentCtx)
		} else {
			// Fall back to regular shutdown for backward compatibility
			forShutdown.Shutdown()
		}
	}(v, ctx)
}

// GetProviderMetadata returns the default FeatureProvider's metadata
func (a *EvaluationAPI) getProviderMetadata() Metadata {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.defaultProvider.Metadata()
}

// getDomainProviderMetadata returns the default FeatureProvider's metadata
func (a *EvaluationAPI) getDomainProviderMetadata(domain string) Metadata {
	a.mu.RLock()
	defer a.mu.RUnlock()

	provider, ok := a.domainProviders[domain]
	if !ok {
		return a.defaultProvider.Metadata()
	}

	return provider.Metadata()
}

// getDomainProviders returns a map of domain-scoped providers keyed by domain name.
func (a *EvaluationAPI) getDomainProviders() map[string]FeatureProvider {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.domainProviders
}

// NewClient returns a [Client] bound to the default provider,
// or to a domain-scoped provider when [WithDomain] is supplied.
func (a *EvaluationAPI) NewClient(opts ...APIOption) *Client {
	o := apiOptions{}
	for _, opt := range opts {
		opt.apply(&o)
	}
	return &Client{
		domain:          o.domain,
		providerBinding: a.resolveBinding,
		clientEventing:  a.eventExecutor,
		metadata:        NewClientMetadata(o.domain),
	}
}

// SetEvaluationContext sets the global [EvaluationContext].
func (a *EvaluationAPI) SetEvaluationContext(evalCtx EvaluationContext) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.evalCtx = evalCtx
}

// AddHooks appends to the API-level hook collection.
func (a *EvaluationAPI) AddHooks(hooks ...Hook) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.hks = append(a.hks, hooks...)
}

func (a *EvaluationAPI) getHooks() []Hook {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.hks
}

// AddHandler allows to add API level event handler
func (a *EvaluationAPI) AddHandler(eventType EventType, callback EventCallback) {
	a.eventExecutor.AddHandler(eventType, callback)
}

// RemoveHandler allows to remove API level event handler
func (a *EvaluationAPI) RemoveHandler(eventType EventType, callback EventCallback) {
	a.eventExecutor.RemoveHandler(eventType, callback)
}

// Shutdown calls context-aware shutdown on all registered providers.
// If providers implement ContextAwareStateHandler, ShutdownWithContext will be called with the provided context.
// Returns an error if any provider shutdown fails or if context is cancelled during shutdown.
func (a *EvaluationAPI) Shutdown(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	var errs []error

	// Shutdown default provider
	if a.defaultProvider != nil {
		if contextHandler, ok := a.defaultProvider.(ContextAwareStateHandler); ok {
			if err := contextHandler.ShutdownWithContext(ctx); err != nil {
				errs = append(errs, fmt.Errorf("default provider shutdown failed: %w", err))
			}
		} else if stateHandler, ok := a.defaultProvider.(StateHandler); ok {
			stateHandler.Shutdown()
		}
	}

	// Shutdown all named providers
	for name, provider := range a.domainProviders {
		if contextHandler, ok := provider.(ContextAwareStateHandler); ok {
			if err := contextHandler.ShutdownWithContext(ctx); err != nil {
				errs = append(errs, fmt.Errorf("named provider %q shutdown failed: %w", name, err))
			}
		} else if stateHandler, ok := provider.(StateHandler); ok {
			stateHandler.Shutdown()
		}
	}

	a.eventExecutor.shutdown()
	// Release all provider bindings so providers can be re-registered elsewhere.
	a.unbindAllProvidersLocked()

	return errors.Join(errs...)
}

// unbindAllProvidersLocked releases all provider bindings. Must be called with a.mu held (any level).
// Acquires providerBindingsMu once for the entire operation to avoid repeated lock acquisitions
// and to prevent panics from using unhashable FeatureProvider values as map keys.
func (a *EvaluationAPI) unbindAllProvidersLocked() {
	providerBindingsMu.Lock()
	defer providerBindingsMu.Unlock()

	deleteIfOwned := func(root FeatureProvider) {
		for _, p := range collectProviders(root) {
			if k, ok := providerBindingKey(p); ok {
				if entry, exists := providerBindings[k]; exists && entry.api == a {
					delete(providerBindings, k)
				}
			}
		}
	}

	deleteIfOwned(a.defaultProvider)
	for _, p := range a.domainProviders {
		deleteIfOwned(p)
	}
}

// resolveBinding looks up the provider, hooks, and evaluation context for the given domain.
// Returns the default FeatureProvider if no provider mapping exists for the given domain.
func (a *EvaluationAPI) resolveBinding(domain string) (FeatureProvider, []Hook, EvaluationContext) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var provider FeatureProvider

	provider = a.domainProviders[domain]
	if provider == nil {
		provider = a.defaultProvider
	}

	return provider, a.hks, a.evalCtx
}

// getProvider returns the default FeatureProvider
func (a *EvaluationAPI) getProvider() FeatureProvider {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.defaultProvider
}

// initializerWithContext is a context-aware helper to execute provider initialization without a domain.
func initializerWithContext(ctx context.Context, provider FeatureProvider, evalCtx EvaluationContext) (Event, error) {
	return initializerWithContextAndDomain(ctx, provider, evalCtx, "")
}

// initializerWithContextAndDomain executes provider initialization with precedence:
// DomainAwareStateHandler.InitWithDomain > ContextAwareStateHandler.InitWithContext > StateHandler.Init.
func initializerWithContextAndDomain(ctx context.Context, provider FeatureProvider, evalCtx EvaluationContext, domain string) (Event, error) {
	event := Event{
		ProviderName: provider.Metadata().Name,
		EventType:    ProviderReady,
		ProviderEventDetails: ProviderEventDetails{
			Message: "Provider initialization successful",
		},
	}

	if domainHandler, ok := provider.(DomainAwareStateHandler); ok {
		err := domainHandler.InitWithDomain(ctx, evalCtx, domain)
		if err != nil {
			applyContextInitError(&event, err)
		}
		return event, err
	}

	// Check for context-aware handler next
	if contextHandler, ok := provider.(ContextAwareStateHandler); ok {
		err := contextHandler.InitWithContext(ctx, evalCtx)
		if err != nil {
			applyContextInitError(&event, err)
		}
		return event, err
	}

	// Fall back to regular StateHandler for backward compatibility
	handler, ok := provider.(StateHandler)
	if !ok {
		// Note - a provider without state handling capability can be assumed to be ready immediately.
		return event, nil
	}

	err := handler.Init(evalCtx)
	if err != nil {
		event.EventType = ProviderError
		event.Message = fmt.Sprintf("Provider initialization failed: %v", err)
		if initErr, ok := errors.AsType[*ProviderInitError](err); ok {
			event.EventType = ProviderError
			event.ErrorCode = initErr.ErrorCode
			event.Message = initErr.Message
		}
	}

	return event, err
}

func applyContextInitError(event *Event, err error) {
	event.EventType = ProviderError
	if initErr, ok := errors.AsType[*ProviderInitError](err); ok {
		event.ErrorCode = initErr.ErrorCode
		event.Message = initErr.Message
	} else if errors.Is(err, context.Canceled) {
		event.Message = "Provider initialization cancelled"
	} else if errors.Is(err, context.DeadlineExceeded) {
		event.Message = "Provider initialization timed out"
	} else {
		event.Message = fmt.Sprintf("Provider initialization failed: %v", err)
	}
}

var statesMap = map[EventType]func(ProviderEventDetails) State{
	ProviderReady:        func(_ ProviderEventDetails) State { return ReadyState },
	ProviderConfigChange: func(_ ProviderEventDetails) State { return ReadyState },
	ProviderStale:        func(_ ProviderEventDetails) State { return StaleState },
	ProviderError: func(e ProviderEventDetails) State {
		if e.ErrorCode == ProviderFatalCode {
			return FatalState
		}
		return ErrorState
	},
}

func stateFromEvent(event Event) State {
	if stateFn, ok := statesMap[event.EventType]; ok {
		return stateFn(event.ProviderEventDetails)
	}
	return NotReadyState // default
}
