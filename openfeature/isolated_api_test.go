package openfeature

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/open-feature/go-sdk/openfeature/internal/factory"
	"go.uber.org/goleak"
	"go.uber.org/mock/gomock"
)

// Requirement 1.8.1: The API MUST provide a factory function that creates new, independent API instances.
func TestRequirement_1_8_1(t *testing.T) {
	instance := newAPI()
	if instance == nil {
		t.Fatal("newAPI() returned nil")
	}
}

// Requirement 1.8.2: Isolated instances MUST conform to the same API contract as the singleton.
func TestRequirement_1_8_2(t *testing.T) {
	if _, ok := factory.NewAPI().(*EvaluationAPI); !ok {
		t.Error("factory.NewAPI() did not return *EvaluationAPI")
	}
}

// Requirement 1.8.1 (independence): State set on an isolated instance MUST NOT affect the singleton.
func TestIsolatedAPI_IndependentFromSingleton(t *testing.T) {
	t.Cleanup(resetSingleton)

	ctrl := gomock.NewController(t)
	instanceProvider := NewMockFeatureProvider(ctrl)
	instanceProvider.EXPECT().Metadata().Return(Metadata{Name: "instance-provider"}).AnyTimes()

	instance := newAPI()
	if err := instance.SetProviderAndWait(t.Context(), instanceProvider); err != nil {
		t.Fatalf("SetProviderAndWait on isolated instance: %v", err)
	}

	// Singleton should still have the default NoopProvider
	if api().getProviderMetadata().Name == "instance-provider" {
		t.Error("provider set on isolated instance leaked into the singleton")
	}
}

// Requirement 1.8.1 (independence): State set on the singleton MUST NOT affect isolated instances.
func TestIsolatedAPI_SingletonDoesNotAffectInstance(t *testing.T) {
	t.Cleanup(resetSingleton)

	ctrl := gomock.NewController(t)
	singletonProvider := NewMockFeatureProvider(ctrl)
	singletonProvider.EXPECT().Metadata().Return(Metadata{Name: "singleton-provider"}).AnyTimes()

	if err := SetProviderAndWait(singletonProvider); err != nil {
		t.Fatalf("SetProviderAndWait on singleton: %v", err)
	}

	instance := newAPI()
	if instance.getProviderMetadata().Name == "singleton-provider" {
		t.Error("singleton provider leaked into newly created isolated instance")
	}
}

// Requirement 1.8.4: A provider instance SHOULD NOT be bound to more than one API instance at a time.
func TestRequirement_1_8_4_CrossInstanceBinding(t *testing.T) {
	t.Cleanup(func() {
		providerBindingsMu.Lock()
		providerBindings = make(map[uintptr]*providerBindingEntry)
		providerBindingsMu.Unlock()
	})

	ctrl := gomock.NewController(t)
	sharedProvider := NewMockFeatureProvider(ctrl)
	sharedProvider.EXPECT().Metadata().Return(Metadata{Name: "shared-provider"}).AnyTimes()

	instance1 := newAPI()
	instance2 := newAPI()

	if err := instance1.SetProvider(t.Context(), sharedProvider); err != nil {
		t.Fatalf("SetProvider on instance1: %v", err)
	}

	// Registering the same provider on a different instance must return an error.
	if err := instance2.SetProvider(t.Context(), sharedProvider); err == nil {
		t.Error("expected error when binding a provider already bound to another instance, got nil")
	}
}

// Requirement 1.8.4 (release): After a provider is released from one instance it CAN be registered on another.
func TestRequirement_1_8_4_ProviderReleasedAfterReplacement(t *testing.T) {
	t.Cleanup(func() {
		providerBindingsMu.Lock()
		providerBindings = make(map[uintptr]*providerBindingEntry)
		providerBindingsMu.Unlock()
	})

	ctrl := gomock.NewController(t)
	sharedProvider := NewMockFeatureProvider(ctrl)
	sharedProvider.EXPECT().Metadata().Return(Metadata{Name: "shared-provider"}).AnyTimes()

	replacementProvider := NewMockFeatureProvider(ctrl)
	replacementProvider.EXPECT().Metadata().Return(Metadata{Name: "replacement-provider"}).AnyTimes()

	instance1 := newAPI()
	instance2 := newAPI()

	if err := instance1.SetProvider(t.Context(), sharedProvider); err != nil {
		t.Fatalf("SetProvider on instance1: %v", err)
	}

	// Replace the shared provider on instance1, which releases the binding.
	if err := instance1.SetProvider(t.Context(), replacementProvider); err != nil {
		t.Fatalf("SetProvider (replacement) on instance1: %v", err)
	}

	// Now the shared provider should be free to bind to instance2.
	if err := instance2.SetProvider(t.Context(), sharedProvider); err != nil {
		t.Errorf("expected no error binding released provider to instance2, got: %v", err)
	}
}

// Requirement 1.8.4: The same provider CAN be bound to default and named domains within the same instance.
func TestRequirement_1_8_4_SameInstanceMultipleDomains(t *testing.T) {
	t.Cleanup(func() {
		providerBindingsMu.Lock()
		providerBindings = make(map[uintptr]*providerBindingEntry)
		providerBindingsMu.Unlock()
	})

	ctrl := gomock.NewController(t)
	provider := NewMockFeatureProvider(ctrl)
	provider.EXPECT().Metadata().Return(Metadata{Name: "multi-domain-provider"}).AnyTimes()

	instance := newAPI()

	if err := instance.SetProvider(t.Context(), provider); err != nil {
		t.Fatalf("SetProvider: %v", err)
	}
	// Registering the same provider as a named provider on the same instance must succeed.
	if err := instance.SetProvider(t.Context(), provider, WithDomain("domain-a")); err != nil {
		t.Errorf("expected no error binding same provider to a second domain on same instance, got: %v", err)
	}
}

// Requirement 1.8.4: Provider bindings are released when an isolated instance is shut down.
func TestRequirement_1_8_4_ReleasedOnShutdown(t *testing.T) {
	t.Cleanup(func() {
		providerBindingsMu.Lock()
		providerBindings = make(map[uintptr]*providerBindingEntry)
		providerBindingsMu.Unlock()
	})

	ctrl := gomock.NewController(t)
	provider := NewMockFeatureProvider(ctrl)
	provider.EXPECT().Metadata().Return(Metadata{Name: "shutdown-provider"}).AnyTimes()

	instance1 := newAPI()
	instance2 := newAPI()

	if err := instance1.SetProvider(t.Context(), provider); err != nil {
		t.Fatalf("SetProvider on instance1: %v", err)
	}

	if err := instance1.Shutdown(t.Context()); err != nil {
		t.Errorf("Shutdown: %v", err)
	}

	// After shutdown, the provider should be free to bind to another instance.
	if err := instance2.SetProvider(t.Context(), provider); err != nil {
		t.Errorf("expected no error binding provider after instance1 shutdown, got: %v", err)
	}
}

// NewClient on an isolated instance must return clients bound to that instance.
func TestIsolatedAPI_NewClientBoundToInstance(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := NewMockFeatureProvider(ctrl)
	provider.EXPECT().Metadata().Return(Metadata{Name: "instance-provider"}).AnyTimes()

	instance := newAPI()
	if err := instance.SetProvider(t.Context(), provider); err != nil {
		t.Fatalf("SetProvider: %v", err)
	}

	client := instance.NewClient()
	if client == nil {
		t.Fatal("NewClient() returned nil")
	}

	namedClient := instance.NewClient(WithDomain("my-domain"))
	if namedClient == nil {
		t.Fatal("NewClient() returned nil")
	}
}

// Requirement 1.8.1 (independence): Hooks added to an isolated instance MUST NOT affect the singleton.
func TestIsolatedAPI_HooksIndependence(t *testing.T) {
	t.Cleanup(resetSingleton)

	instance := newAPI()

	hook := UnimplementedHook{}
	instance.AddHooks(hook)

	singletonAPI := api()
	singletonAPI.mu.RLock()
	singletonHookCount := len(singletonAPI.hks)
	singletonAPI.mu.RUnlock()

	if singletonHookCount != 0 {
		t.Errorf("hook added to isolated instance leaked into singleton: got %d hooks, want 0", singletonHookCount)
	}
}

// Requirement 1.8.1 (independence): Hooks added to the singleton MUST NOT affect an isolated instance.
func TestIsolatedAPI_SingletonHooksDoNotAffectInstance(t *testing.T) {
	t.Cleanup(resetSingleton)

	AddHooks(UnimplementedHook{})

	instance := newAPI()
	instance.mu.RLock()
	instanceHookCount := len(instance.hks)
	instance.mu.RUnlock()

	if instanceHookCount != 0 {
		t.Errorf("singleton hooks leaked into isolated instance: got %d hooks, want 0", instanceHookCount)
	}
}

// Requirement 1.8.1 (independence): EvaluationContext set on an isolated instance MUST NOT affect the singleton.
func TestIsolatedAPI_EvalContextIndependence(t *testing.T) {
	t.Cleanup(resetSingleton)

	instance := newAPI()
	instance.SetEvaluationContext(EvaluationContext{
		attributes: map[string]any{"tenant": "isolated"},
	})

	singletonAPI := api()
	singletonAPI.mu.RLock()
	singletonCtx := singletonAPI.evalCtx
	singletonAPI.mu.RUnlock()

	if _, ok := singletonCtx.attributes["tenant"]; ok {
		t.Error("evaluation context set on isolated instance leaked into singleton")
	}
}

// Requirement 1.8.1 (independence): EvaluationContext set on the singleton MUST NOT affect an isolated instance.
func TestIsolatedAPI_SingletonEvalContextDoesNotAffectInstance(t *testing.T) {
	t.Cleanup(resetSingleton)

	SetEvaluationContext(EvaluationContext{
		attributes: map[string]any{"tenant": "singleton"},
	})

	instance := newAPI()
	instance.mu.RLock()
	instanceCtx := instance.evalCtx
	instance.mu.RUnlock()

	if _, ok := instanceCtx.attributes["tenant"]; ok {
		t.Error("singleton evaluation context leaked into isolated instance")
	}
}

// Requirement 1.8.1 (independence): Events on an isolated instance MUST NOT fire handlers on the singleton.
func TestIsolatedAPI_EventsIndependence(t *testing.T) {
	t.Cleanup(resetSingleton)

	ctrl := gomock.NewController(t)
	provider := NewMockFeatureProvider(ctrl)
	provider.EXPECT().Metadata().Return(Metadata{Name: "event-test-provider"}).AnyTimes()

	singletonFired := false
	singletonHandler := func(details EventDetails) {
		singletonFired = true
	}
	AddHandler(ProviderReady, &singletonHandler)

	instance := newAPI()
	if err := instance.SetProviderAndWait(t.Context(), provider); err != nil {
		t.Fatalf("SetProviderAndWait on isolated instance: %v", err)
	}

	// Give a short window for any erroneous event propagation.
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	<-ctx.Done()

	if singletonFired {
		t.Error("provider ready event on isolated instance fired singleton handler")
	}
}

// Requirement 1.8.1 (independence): Events between two isolated instances do not interfere.
func TestIsolatedAPI_EventsBetweenInstances(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider2 := NewMockFeatureProvider(ctrl)
	provider2.EXPECT().Metadata().Return(Metadata{Name: "instance2-provider"}).AnyTimes()

	instance1 := newAPI()
	instance2 := newAPI()

	var mu sync.Mutex
	var instance1Events []string

	cb := func(details EventDetails) {
		mu.Lock()
		instance1Events = append(instance1Events, details.ProviderName)
		mu.Unlock()
	}
	instance1.AddHandler(ProviderReady, &cb)

	// Setting a provider on instance2 should NOT trigger instance1's handler.
	if err := instance2.SetProviderAndWait(t.Context(), provider2); err != nil {
		t.Fatalf("SetProviderAndWait on instance2: %v", err)
	}

	// Give a short window for any erroneous event propagation.
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	for _, name := range instance1Events {
		if name == "instance2-provider" {
			t.Error("provider event from instance2 fired handler on instance1")
		}
	}
}

func TestIsolatedAPI_ShutdownStopsEventExecutor(t *testing.T) {
	startLeakTest(t)

	defer goleak.VerifyNone(t)

	instance := newAPI()

	defaultProvider := struct {
		FeatureProvider
		EventHandler
	}{NoopProvider{}, &ProviderEventing{c: make(chan Event, 1)}}

	if err := instance.SetProvider(t.Context(), defaultProvider); err != nil {
		t.Fatalf("SetProvider on isolated instance: %v", err)
	}

	namedProvider := struct {
		FeatureProvider
		EventHandler
	}{NoopProvider{}, &ProviderEventing{c: make(chan Event, 1)}}

	if err := instance.SetProvider(t.Context(), namedProvider, WithDomain("test-domain")); err != nil {
		t.Fatalf("SetNamedProvider on isolated instance: %v", err)
	}

	// Allow the executor goroutines to start handling events.
	time.Sleep(50 * time.Millisecond)

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Errorf("Shutdown: %v", err)
	}

	// goleak will verify no goroutines leak from the isolated instance's
	// per-instance event executor.
}

// Requirement 1.8.1 (lifecycle): ShutdownWithContext on an isolated instance
// must also stop the per-instance event executor goroutine.
func TestIsolatedAPI_ShutdownWithContextStopsEventExecutor(t *testing.T) {
	startLeakTest(t)

	defer goleak.VerifyNone(t)

	instance := newAPI()

	eventingProvider := struct {
		FeatureProvider
		EventHandler
	}{NoopProvider{}, &ProviderEventing{c: make(chan Event, 1)}}

	if err := instance.SetProvider(t.Context(), eventingProvider); err != nil {
		t.Fatalf("SetProvider on isolated instance: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("ShutdownWithContext on isolated instance: %v", err)
	}
}

// A domain whose own provider is still initializing MUST report NOT_READY rather than inheriting
// the default provider's status, per 1.7.1 / 1.7.3 and the section 1.7 lifecycle diagram.
func TestDomainStateWhileProviderInitializing(t *testing.T) {
	api := newAPI()
	t.Cleanup(func() {
		_ = api.Shutdown(context.Background()) //nolint:usetesting
	})

	if err := api.SetProviderAndWait(t.Context(), NoopProvider{}); err != nil {
		t.Fatalf("failed to set up default provider: %v", err)
	}
	if got := api.eventExecutor.State(defaultDomain); got != ReadyState {
		t.Fatalf("expected the default provider to be READY, got %q", got)
	}

	initializing := struct {
		FeatureProvider
		StateHandler
		EventHandler
	}{
		NoopProvider{},
		&stateHandlerForTests{
			initF: func(EvaluationContext) error {
				// Block until test cleanup so the provider never leaves NOT_READY.
				<-t.Context().Done()
				return nil
			},
		},
		&ProviderEventing{},
	}

	if _, err := api.setDomainProvider(t.Context(), "foo", initializing); err != nil {
		t.Fatalf("failed to set up the domain provider: %v", err)
	}

	if got := api.eventExecutor.State("foo"); got != NotReadyState {
		t.Errorf("expected domain \"foo\" to report NOT_READY while its provider initializes, got %q", got)
	}
}

// eventingProviderForTests is an event-emitting provider compared by pointer identity.
type eventingProviderForTests struct {
	NoopProvider
	ProviderEventing
}

func newEventingProviderForTests() *eventingProviderForTests {
	return &eventingProviderForTests{ProviderEventing: ProviderEventing{c: make(chan Event, 1)}}
}

// Replacing a provider that is bound in two places must stop its event
// goroutine, so that its events stop reaching handlers and Shutdown does
// not wait for it forever.
func TestIsolatedAPI_ShutdownAfterSharedProviderReplaced(t *testing.T) {
	tests := map[string]struct {
		first, second []APIOption
	}{
		"default, then a domain": {second: []APIOption{WithDomain("b")}},
		"a domain, then default": {first: []APIOption{WithDomain("a")}},
		"two domains":            {first: []APIOption{WithDomain("a")}, second: []APIOption{WithDomain("b")}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			startLeakTest(t)
			defer goleak.VerifyNone(t)

			instance := newAPI()
			shared := newEventingProviderForTests()

			// Bind shared in two places, then replace it in the same order.
			steps := []struct {
				provider FeatureProvider
				opts     []APIOption
			}{
				{shared, tt.first},
				{shared, tt.second},
				{newEventingProviderForTests(), tt.first},
				{newEventingProviderForTests(), tt.second},
			}
			for i, step := range steps {
				if err := instance.SetProviderAndWait(t.Context(), step.provider, step.opts...); err != nil {
					t.Fatalf("SetProviderAndWait (step %d): %v", i, err)
				}
			}

			received := make(chan EventDetails, 1)
			callback := func(details EventDetails) { received <- details }
			instance.AddHandler(ProviderConfigChange, &callback)

			shared.Invoke(Event{ProviderName: "shared", EventType: ProviderConfigChange})

			select {
			case details := <-received:
				t.Errorf("the event of a replaced shared provider reached the handler: %q", details.ProviderName)
			case <-time.After(200 * time.Millisecond):
			}

			done := make(chan error, 1)
			go func() { done <- instance.Shutdown(t.Context()) }()

			select {
			case err := <-done:
				if err != nil {
					t.Errorf("Shutdown: %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("Shutdown did not return")
			}
		})
	}
}

// funcFieldEventingProvider is an event-emitting value type with a func field.
// reflect.DeepEqual, and so providerReference.equals, does not match it with itself.
type funcFieldEventingProvider struct {
	NoopProvider
	ProviderEventing
	hook func()
}

// A replaced provider must stop forwarding its events, also when
// providerReference.equals does not match it with itself.
func TestIsolatedAPI_ReplacedValueProviderStopsForwardingEvents(t *testing.T) {
	startLeakTest(t)
	defer goleak.VerifyNone(t)

	instance := newAPI()
	old := funcFieldEventingProvider{
		ProviderEventing: ProviderEventing{c: make(chan Event, 1)},
		hook:             func() {},
	}
	if err := instance.SetProviderAndWait(t.Context(), old); err != nil {
		t.Fatalf("SetProviderAndWait: %v", err)
	}
	stop := instance.eventExecutor.defaultProviderReference.shutdownSemaphore
	if err := instance.SetProviderAndWait(t.Context(), NoopProvider{}); err != nil {
		t.Fatalf("SetProviderAndWait (replacement): %v", err)
	}

	eventually(t, func() bool { _, ok := <-stop; return !ok },
		time.Second, time.Millisecond, "the stop channel of the old subscription was not closed")

	received := make(chan EventDetails, 1)
	callback := func(details EventDetails) { received <- details }
	instance.AddHandler(ProviderConfigChange, &callback)

	old.Invoke(Event{ProviderName: "old", EventType: ProviderConfigChange})

	select {
	case details := <-received:
		t.Errorf("the event of a replaced provider reached the handler: %q", details.ProviderName)
	case <-time.After(200 * time.Millisecond):
	}

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Errorf("Shutdown: %v", err)
	}
}

type namedShutdownProvider struct {
	*eventingProviderForTests
	*stateHandlerForTests
	name     string
	evalBool bool
}

func (p *namedShutdownProvider) Metadata() Metadata {
	return Metadata{Name: p.name}
}

func (p *namedShutdownProvider) BooleanEvaluation(context.Context, string, bool, FlattenedContext) BoolResolutionDetail {
	return BoolResolutionDetail{Value: p.evalBool}
}

// Requirements 1.6.2, 1.7.6, 1.8.2: Shutdown on an isolated API instance must reset
// providers, hooks, evaluation context, event handlers, and client states.
func TestIsolatedAPI_ShutdownResetsState(t *testing.T) {
	startLeakTest(t)
	defer goleak.VerifyNone(t)

	instance := newAPI()
	defaultProvider := &namedShutdownProvider{
		eventingProviderForTests: newEventingProviderForTests(),
		stateHandlerForTests:     &stateHandlerForTests{},
		name:                     "custom-default",
		evalBool:                 true,
	}
	domainProvider := &namedShutdownProvider{
		eventingProviderForTests: newEventingProviderForTests(),
		stateHandlerForTests:     &stateHandlerForTests{},
		name:                     "custom-domain",
		evalBool:                 true,
	}

	if err := instance.SetProviderAndWait(t.Context(), defaultProvider); err != nil {
		t.Fatalf("SetProviderAndWait default: %v", err)
	}
	if err := instance.SetProviderAndWait(t.Context(), domainProvider, WithDomain("scoped")); err != nil {
		t.Fatalf("SetProviderAndWait domain: %v", err)
	}

	instance.SetEvaluationContext(NewEvaluationContext("tk", map[string]any{"global": "yes"}))

	hookCalled := false
	ctrl := gomock.NewController(t)
	apiHook := NewMockHook(ctrl)
	apiHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, HookContext, HookHints) (*EvaluationContext, error) {
		hookCalled = true
		return nil, nil
	}).AnyTimes()
	apiHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	apiHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	instance.AddHooks(apiHook)

	received := make(chan EventDetails, 2)
	apiCallback := func(details EventDetails) { received <- details }
	clientCallback := func(details EventDetails) { received <- details }
	instance.AddHandler(ProviderConfigChange, &apiCallback)

	defaultClient := instance.NewClient()
	domainClient := instance.NewClient(WithDomain("scoped"))
	domainClient.AddHandler(ProviderConfigChange, &clientCallback)

	if got := defaultClient.State(); got != ReadyState {
		t.Fatalf("expected default client READY before shutdown, got %q", got)
	}
	if got := domainClient.State(); got != ReadyState {
		t.Fatalf("expected domain client READY before shutdown, got %q", got)
	}

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	if got := defaultClient.State(); got != NotReadyState {
		t.Errorf("expected default client NOT_READY after shutdown (1.7.6), got %q", got)
	}
	if got := domainClient.State(); got != NotReadyState {
		t.Errorf("expected domain client NOT_READY after shutdown (1.7.6), got %q", got)
	}
	if got := instance.getProviderMetadata().Name; got != (NoopProvider{}).Metadata().Name {
		t.Errorf("expected NoopProvider metadata after shutdown, got %q", got)
	}
	if got := instance.getDomainProviderMetadata("scoped").Name; got != (NoopProvider{}).Metadata().Name {
		t.Errorf("expected NoopProvider metadata for domain after shutdown, got %q", got)
	}
	if len(instance.getHooks()) != 0 {
		t.Errorf("expected API hooks to be cleared after shutdown, got %d", len(instance.getHooks()))
	}
	if instance.evalCtx.TargetingKey() != "" || len(instance.evalCtx.Attributes()) != 0 {
		t.Errorf("expected evaluation context to be reset after shutdown, got %+v", instance.evalCtx)
	}
	if len(instance.eventExecutor.GetAPIRegistry()) != 0 {
		t.Errorf("expected API event registry to be cleared after shutdown")
	}

	// Evaluating on existing clients must now use NoopProvider and not run old API hooks.
	gotVal, err := defaultClient.BooleanValue(t.Context(), "flag", false, EvaluationContext{})
	if err != nil || gotVal {
		t.Errorf("expected default evaluation (false, nil) after shutdown, got (%v, %v)", gotVal, err)
	}
	if hookCalled {
		t.Error("API hook ran after Shutdown")
	}

	// Old provider events must not reach cleared handlers.
	defaultProvider.Invoke(Event{ProviderName: "old", EventType: ProviderConfigChange})
	select {
	case details := <-received:
		t.Errorf("received stale event after Shutdown: %+v", details)
	case <-time.After(100 * time.Millisecond):
	}
}

// Reusing an isolated API instance after Shutdown must not panic (issue #555)
// and must re-arm event listening and provider lifecycle cleanly.
func TestIsolatedAPI_ReuseAfterShutdown(t *testing.T) {
	startLeakTest(t)
	defer goleak.VerifyNone(t)

	instance := newAPI()
	client := instance.NewClient()

	first := newEventingProviderForTests()
	if err := instance.SetProviderAndWait(t.Context(), first); err != nil {
		t.Fatalf("first SetProviderAndWait: %v", err)
	}
	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("first Shutdown: %v", err)
	}
	// Idempotent second Shutdown must not panic with close of closed channel.
	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("idempotent Shutdown: %v", err)
	}

	second := newEventingProviderForTests()
	if err := instance.SetProviderAndWait(t.Context(), second); err != nil {
		t.Fatalf("SetProviderAndWait after Shutdown: %v", err)
	}
	if got := client.State(); got != ReadyState {
		t.Fatalf("expected client READY after re-registering provider, got %q", got)
	}

	received := make(chan EventDetails, 1)
	callback := func(details EventDetails) { received <- details }
	instance.AddHandler(ProviderConfigChange, &callback)

	second.Invoke(Event{ProviderName: "reused", EventType: ProviderConfigChange})
	select {
	case details := <-received:
		if details.ProviderName != "reused" {
			t.Errorf("expected ProviderName %q, got %q", "reused", details.ProviderName)
		}
	case <-time.After(time.Second):
		t.Fatal("handler on reused API instance did not receive event")
	}

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("final Shutdown: %v", err)
	}
}

// A late initialization completion from before Shutdown must be discarded after
// Shutdown and reuse, even when the same provider pointer is re-registered.
func TestIsolatedAPI_LateInitIgnoredAfterShutdownAndReuse(t *testing.T) {
	startLeakTest(t)
	defer goleak.VerifyNone(t)

	instance := newAPI()
	client := instance.NewClient()

	firstInitStarted := make(chan struct{})
	releaseFirstInit := make(chan struct{})
	var initCount sync.Mutex
	calls := 0

	provider := &struct {
		NoopProvider
		*stateHandlerForTests
	}{
		stateHandlerForTests: &stateHandlerForTests{
			initF: func(EvaluationContext) error {
				initCount.Lock()
				calls++
				call := calls
				initCount.Unlock()
				if call == 1 {
					close(firstInitStarted)
					<-releaseFirstInit
					return context.DeadlineExceeded
				}
				return nil
			},
		},
	}

	if err := instance.SetProvider(t.Context(), provider); err != nil {
		t.Fatalf("initial SetProvider: %v", err)
	}
	<-firstInitStarted

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("Shutdown while init pending: %v", err)
	}

	// Re-register the same provider pointer; the second init succeeds immediately.
	if err := instance.SetProviderAndWait(t.Context(), provider); err != nil {
		t.Fatalf("SetProviderAndWait after Shutdown: %v", err)
	}
	if got := client.State(); got != ReadyState {
		t.Fatalf("expected READY after re-registration, got %q", got)
	}

	errorEvents := make(chan EventDetails, 1)
	cb := func(details EventDetails) { errorEvents <- details }
	instance.AddHandler(ProviderError, &cb)

	// Allow the pre-shutdown failing Init goroutine to finish and ensure it does
	// not emit ProviderError or overwrite ReadyState.
	close(releaseFirstInit)
	select {
	case details := <-errorEvents:
		t.Fatalf("stale pre-shutdown init emitted ProviderError: %+v", details)
	case <-time.After(150 * time.Millisecond):
	}
	if got := client.State(); got != ReadyState {
		t.Errorf("expected READY to remain intact after stale init completion, got %q", got)
	}

	if err := instance.Shutdown(t.Context()); err != nil {
		t.Fatalf("final Shutdown: %v", err)
	}
}
