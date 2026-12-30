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

// providerBindingKeyType uniquely identifies a pointer-type provider by combining its concrete
// reflect.Type with its pointer address. Including the concrete type prevents a wrapper struct
// and its first field (which share the same memory address) from colliding in providerBindings.
type providerBindingKeyType struct {
	typ reflect.Type
	ptr uintptr
}

// providerBindings is a global registry mapping provider identity (concrete type + uintptr) to the API
// instance it is currently bound to. This enforces spec requirement 1.8.4: a provider instance
// SHOULD NOT be bound to more than one API instance simultaneously.
//
// providerBindingKeyType keys are used (instead of FeatureProvider interface keys) because FeatureProvider
// implementations may contain unhashable fields (e.g. maps or slices), which would panic if
// used as map keys.
//
// Lock ordering: always acquire evaluationAPI.mu before providerBindingsMu to avoid deadlocks.
var (
	providerBindings      = make(map[providerBindingKeyType]*providerBindingEntry)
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
func providerBindingKey(provider FeatureProvider) (providerBindingKeyType, bool) {
	rv := reflect.ValueOf(provider)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return providerBindingKeyType{}, false
	}
	if rv.Type().Elem().Size() == 0 {
		return providerBindingKeyType{}, false
	}
	return providerBindingKeyType{typ: rv.Type(), ptr: rv.Pointer()}, true
}

func isDomainScoped(provider FeatureProvider) bool {
	scoped, ok := provider.(DomainScopedProvider)
	return ok && scoped.IsDomainScoped()
}

// bindProvider registers provider as bound to apiInst and domain. Returns an error if the provider
// is already bound to a different API instance (spec 1.8.4) or if a domain-scoped provider is
// already bound to a different domain (spec 1.1.8.1 / 2.4.3). Must be called with apiInst.mu write-locked.
func bindProvider(provider FeatureProvider, apiInst *EvaluationAPI, domain string) error {
	key, ok := providerBindingKey(provider)
	if !ok {
		if isDomainScoped(provider) {
			return fmt.Errorf(
				"domain-scoped provider %q must be a pointer to a non-zero-sized type so its binding identity can be tracked",
				provider.Metadata().Name,
			)
		}
		return nil
	}

	providerBindingsMu.Lock()
	defer providerBindingsMu.Unlock()

	if entry, exists := providerBindings[key]; exists {
		if entry.api != apiInst {
			return fmt.Errorf("provider %q is already bound to a different API instance", provider.Metadata().Name)
		}
		if isDomainScoped(provider) && entry.domain != domain {
			return fmt.Errorf("domain-scoped provider %q is already bound to domain %q", provider.Metadata().Name, entry.domain)
		}
	}
	providerBindings[key] = &providerBindingEntry{provider: provider, api: apiInst, domain: domain}
	return nil
}

// unbindProvider removes provider from the global binding registry for apiInst.
// Safe to call with apiInst.mu held (lock order: evaluationAPI.mu → providerBindingsMu).
func unbindProvider(provider FeatureProvider, apiInst *EvaluationAPI) {
	key, ok := providerBindingKey(provider)
	if !ok {
		return
	}

	providerBindingsMu.Lock()
	defer providerBindingsMu.Unlock()

	if entry, exists := providerBindings[key]; exists && entry.api == apiInst {
		delete(providerBindings, key)
	}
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

// unbindIfUnreferenced removes oldProvider from the global binding registry if it is no longer
// referenced (as default or named provider) by this API instance. Must be called with a.mu held.
// All comparisons use pointer identity (via providerBindingKey) to avoid panics from unhashable
// FeatureProvider implementations that contain maps or slices.
func (a *EvaluationAPI) unbindIfUnreferenced(oldProvider FeatureProvider) {
	oldKey, tracked := providerBindingKey(oldProvider)
	if !tracked {
		return
	}
	// Is oldProvider still the default?
	if k, ok := providerBindingKey(a.defaultProvider); ok && k == oldKey {
		return
	}
	// Is oldProvider still registered as a named provider?
	for _, p := range a.domainProviders {
		if k, ok := providerBindingKey(p); ok && k == oldKey {
			return
		}
	}
	unbindProvider(oldProvider, a)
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

	attempt := a.eventExecutor.registerDefaultProvider(provider)

	a.shutdownOld(ctx, oldProvider)

	// Unbind the old provider if it is no longer referenced by this API instance.
	if oldProvider != nil {
		a.unbindIfUnreferenced(oldProvider)
	}

	return a.initNew(ctx, "", provider, attempt), nil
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

	attempt := a.eventExecutor.registerNamedEventingProvider(domain, provider)

	a.shutdownOld(ctx, oldProvider)

	// Unbind the old provider if it is no longer referenced by this API instance.
	if oldProvider != nil {
		a.unbindIfUnreferenced(oldProvider)
	}

	return a.initNew(ctx, domain, provider, attempt), nil
}

func (a *EvaluationAPI) initNew(ctx context.Context, domain string, newProvider FeatureProvider, attempt uint64) <-chan error {
	errCh := make(chan error, 1)

	// Initialize new provider async. The caller may wait on the channel.
	go func(executor *eventExecutor, evalCtx EvaluationContext, ctx context.Context, provider FeatureProvider, domain string, attempt uint64) {
		event, err := initializerWithContextAndDomain(ctx, provider, evalCtx, domain)
		executor.triggerInitEvent(event, provider, domain, attempt)

		if err != nil {
			if domain == "" {
				err = fmt.Errorf("failed to initialize default provider %q: %w", provider.Metadata().Name, err)
			} else {
				err = fmt.Errorf("failed to initialize named provider %q for domain %q: %w", provider.Metadata().Name, domain, err)
			}
		}
		errCh <- err
	}(a.eventExecutor, a.evalCtx, ctx, newProvider, domain, attempt)

	return errCh
}

func (a *EvaluationAPI) shutdownOld(ctx context.Context, oldProvider FeatureProvider) {
	v, ok := oldProvider.(StateHandler)

	// oldProvider can be nil or without state handling capability
	if oldProvider == nil || !ok {
		return
	}

	// check for multiple bindings. == panics on value-type providers holding a
	// map, slice or func, which are valid FeatureProvider implementations, so
	// only those are compared through providerReference.
	oldRef := newProviderRef(oldProvider)
	oldComparable := reflect.ValueOf(oldProvider).Comparable()
	isOld := func(p FeatureProvider) bool {
		if oldComparable && reflect.ValueOf(p).Comparable() {
			return p == oldProvider
		}
		return oldRef.equals(newProviderRef(p))
	}
	if isOld(a.defaultProvider) || slices.ContainsFunc(slices.Collect(maps.Values(a.domainProviders)), isOld) {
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

	deleteIfOwned := func(p FeatureProvider) {
		if k, ok := providerBindingKey(p); ok {
			if entry, exists := providerBindings[k]; exists && entry.api == a {
				delete(providerBindings, k)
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

// initializerWithContextAndDomain executes provider initialization, attaching domain to ctx
// via contextWithDomain when invoking ContextAwareStateHandler.InitWithContext.
func initializerWithContextAndDomain(ctx context.Context, provider FeatureProvider, evalCtx EvaluationContext, domain string) (Event, error) {
	event := Event{
		ProviderName: provider.Metadata().Name,
		EventType:    ProviderReady,
		ProviderEventDetails: ProviderEventDetails{
			Message: "Provider initialization successful",
		},
	}

	// Check for context-aware handler first
	if contextHandler, ok := provider.(ContextAwareStateHandler); ok {
		err := contextHandler.InitWithContext(contextWithDomain(ctx, domain), evalCtx)
		if err != nil {
			event.EventType = ProviderError

			// Check for specific provider initialization errors first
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
