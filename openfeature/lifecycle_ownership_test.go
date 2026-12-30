package openfeature

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type lifecycleTestProvider struct {
	NoopProvider
	name                 string
	emitsLifecycleEvents bool
	eventCh              chan Event
	initFn               func(ctx context.Context, evalCtx EvaluationContext) error
	shutdownFn           func(ctx context.Context) error
}

func newLifecycleTestProvider(name string, emitsLifecycle bool, bufSize int) *lifecycleTestProvider {
	return &lifecycleTestProvider{
		name:                 name,
		emitsLifecycleEvents: emitsLifecycle,
		eventCh:              make(chan Event, bufSize),
	}
}

func (p *lifecycleTestProvider) Metadata() Metadata {
	return Metadata{Name: p.name}
}

func (p *lifecycleTestProvider) Init(evalCtx EvaluationContext) error {
	return p.InitWithContext(context.Background(), evalCtx)
}

func (p *lifecycleTestProvider) InitWithContext(ctx context.Context, evalCtx EvaluationContext) error {
	if p.initFn != nil {
		return p.initFn(ctx, evalCtx)
	}
	return nil
}

func (p *lifecycleTestProvider) Shutdown() {
	_ = p.ShutdownWithContext(context.Background())
}

func (p *lifecycleTestProvider) ShutdownWithContext(ctx context.Context) error {
	if p.shutdownFn != nil {
		return p.shutdownFn(ctx)
	}
	return nil
}

func (p *lifecycleTestProvider) EventChannel() <-chan Event {
	return p.eventCh
}

func (p *lifecycleTestProvider) EmitsLifecycleEvents() bool {
	return p.emitsLifecycleEvents
}

type statelessEventingProvider struct {
	NoopProvider
	eventCh chan Event
}

func (p *statelessEventingProvider) EventChannel() <-chan Event {
	return p.eventCh
}

func newTestAPI(t *testing.T) *EvaluationAPI {
	t.Helper()
	api := newAPI()
	t.Cleanup(func() {
		_ = api.Shutdown(context.Background())
	})
	return api
}

func captureSlogWarnings(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(prev)
	})
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn})))
	return &buf
}

func waitForState(t *testing.T, client *Client, want State) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if client.State() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for client state %v, got %v", want, client.State())
}

func TestLifecycleOwnership_OptedInReadyThenErrorNotOverwritten(t *testing.T) {
	for _, tc := range []struct {
		name      string
		errorCode ErrorCode
		wantState State
	}{
		{
			name:      "error state",
			errorCode: GeneralCode,
			wantState: ErrorState,
		},
		{
			name:      "fatal state",
			errorCode: ProviderFatalCode,
			wantState: FatalState,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := newTestAPI(t)

			p := newLifecycleTestProvider("owned-order", true, 4)
			p.initFn = func(_ context.Context, _ EvaluationContext) error {
				p.eventCh <- Event{EventType: ProviderReady}
				p.eventCh <- Event{
					EventType: ProviderError,
					ProviderEventDetails: ProviderEventDetails{
						ErrorCode: tc.errorCode,
						Message:   "connection dropped after ready",
					},
				}
				return nil
			}

			if err := api.SetProviderAndWait(t.Context(), p); err != nil {
				t.Fatalf("SetProviderAndWait failed: %v", err)
			}

			if got := api.NewClient().State(); got != tc.wantState {
				t.Fatalf("client.State() = %v, want %v", got, tc.wantState)
			}
		})
	}
}

func TestLifecycleOwnership_OptedInInitWithoutEventsRemainsNotReady(t *testing.T) {
	api := newTestAPI(t)

	p := newLifecycleTestProvider("owned-deferred", true, 2)
	if err := api.SetProviderAndWait(t.Context(), p); err != nil {
		t.Fatalf("SetProviderAndWait failed: %v", err)
	}

	client := api.NewClient()
	if got := client.State(); got != NotReadyState {
		t.Fatalf("client.State() before emitting ready = %v, want %v", got, NotReadyState)
	}

	p.eventCh <- Event{EventType: ProviderReady}
	waitForState(t, client, ReadyState)
}

func TestLifecycleOwnership_OptedInErrorEventAndInitErrSingleDelivery(t *testing.T) {
	api := newTestAPI(t)

	var errorEvents atomic.Int32
	cb := func(_ EventDetails) {
		errorEvents.Add(1)
	}
	api.AddHandler(ProviderError, &cb)

	initErr := errors.New("boom")
	p := newLifecycleTestProvider("owned-error", true, 2)
	p.initFn = func(_ context.Context, _ EvaluationContext) error {
		p.eventCh <- Event{
			EventType: ProviderError,
			ProviderEventDetails: ProviderEventDetails{
				ErrorCode: GeneralCode,
				Message:   "init failed",
			},
		}
		return initErr
	}

	err := api.SetProviderAndWait(t.Context(), p)
	if !errors.Is(err, initErr) {
		t.Fatalf("SetProviderAndWait err = %v, want wrapping %v", err, initErr)
	}

	if got := api.NewClient().State(); got != ErrorState {
		t.Fatalf("client.State() = %v, want %v", got, ErrorState)
	}

	// Give the asynchronously dispatched event handler a moment to run and verify only 1 event fired.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && errorEvents.Load() == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(25 * time.Millisecond)
	if got := errorEvents.Load(); got != 1 {
		t.Fatalf("ProviderError handler count = %d, want 1", got)
	}
}

func TestLifecycleOwnership_NamedDomainImmediateReadyState(t *testing.T) {
	api := newTestAPI(t)

	p := newLifecycleTestProvider("named-owned", true, 1)
	p.initFn = func(_ context.Context, _ EvaluationContext) error {
		p.eventCh <- Event{EventType: ProviderReady}
		return nil
	}

	if err := api.SetProviderAndWait(t.Context(), p, WithDomain("checkout")); err != nil {
		t.Fatalf("SetProviderAndWait with domain failed: %v", err)
	}

	if got := api.NewClient(WithDomain("checkout")).State(); got != ReadyState {
		t.Fatalf("named client.State() = %v, want %v", got, ReadyState)
	}
}

func TestLifecycleOwnership_StaleEventsFromReplacedProviderIgnored(t *testing.T) {
	api := newTestAPI(t)

	oldProvider := newLifecycleTestProvider("old-provider", true, 2)
	if err := api.SetProviderAndWait(t.Context(), oldProvider); err != nil {
		t.Fatalf("SetProviderAndWait old provider failed: %v", err)
	}

	newProvider := newLifecycleTestProvider("new-provider", true, 2)
	if err := api.SetProviderAndWait(t.Context(), newProvider); err != nil {
		t.Fatalf("SetProviderAndWait new provider failed: %v", err)
	}

	client := api.NewClient()
	if got := client.State(); got != NotReadyState {
		t.Fatalf("new provider initial state = %v, want %v", got, NotReadyState)
	}

	// Emitting on the replaced provider's channel must not affect the current binding.
	oldProvider.eventCh <- Event{EventType: ProviderReady}
	time.Sleep(30 * time.Millisecond)
	if got := client.State(); got != NotReadyState {
		t.Fatalf("stale event from replaced provider mutated state to %v", got)
	}

	newProvider.eventCh <- Event{EventType: ProviderReady}
	waitForState(t, client, ReadyState)
}

func TestLifecycleOwnership_LegacyStatefulDeprecatesAndSynthesizes(t *testing.T) {
	logBuf := captureSlogWarnings(t)

	api := newTestAPI(t)

	pReady := newLifecycleTestProvider("legacy-ready", false, 1)
	if err := api.SetProviderAndWait(t.Context(), pReady); err != nil {
		t.Fatalf("SetProviderAndWait legacy ready failed: %v", err)
	}
	if got := api.NewClient().State(); got != ReadyState {
		t.Fatalf("legacy client.State() = %v, want %v", got, ReadyState)
	}
	if !strings.Contains(logBuf.String(), "deprecated") {
		t.Fatalf("expected deprecation warning for legacy stateful provider, got %q", logBuf.String())
	}

	pErr := newLifecycleTestProvider("legacy-error", false, 1)
	pErr.initFn = func(_ context.Context, _ EvaluationContext) error {
		return &ProviderInitError{ErrorCode: ProviderFatalCode, Message: "fatal init failure"}
	}
	if err := api.SetProviderAndWait(t.Context(), pErr); err == nil {
		t.Fatal("expected error from failing legacy Init")
	}
	if got := api.NewClient().State(); got != FatalState {
		t.Fatalf("legacy failed client.State() = %v, want %v", got, FatalState)
	}
}

func TestLifecycleOwnership_StatelessProvidersReadyWithoutWarning(t *testing.T) {
	logBuf := captureSlogWarnings(t)

	api := newTestAPI(t)

	if err := api.SetProviderAndWait(t.Context(), NoopProvider{}); err != nil {
		t.Fatalf("SetProviderAndWait(NoopProvider) failed: %v", err)
	}
	if got := api.NewClient().State(); got != ReadyState {
		t.Fatalf("NoopProvider state = %v, want %v", got, ReadyState)
	}

	stateless := &statelessEventingProvider{eventCh: make(chan Event, 1)}
	if err := api.SetProviderAndWait(t.Context(), stateless, WithDomain("stateless")); err != nil {
		t.Fatalf("SetProviderAndWait(statelessEventingProvider) failed: %v", err)
	}
	if got := api.NewClient(WithDomain("stateless")).State(); got != ReadyState {
		t.Fatalf("stateless eventing provider state = %v, want %v", got, ReadyState)
	}

	if logBuf.Len() != 0 {
		t.Fatalf("expected zero deprecation warnings for stateless providers, got %q", logBuf.String())
	}
}

func TestLifecycleOwnership_FlushUnblocksOnShutdown(t *testing.T) {
	api := newTestAPI(t)

	initStarted := make(chan struct{})
	releaseInit := make(chan struct{})
	p := newLifecycleTestProvider("shutdown-race", true, 1)
	p.initFn = func(_ context.Context, _ EvaluationContext) error {
		close(initStarted)
		<-releaseInit
		p.eventCh <- Event{EventType: ProviderReady}
		return nil
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- api.SetProviderAndWait(context.Background(), p)
	}()

	<-initStarted
	if err := api.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
	close(releaseInit)

	select {
	case <-waitDone:
	case <-time.After(2 * time.Second):
		t.Fatal("SetProviderAndWait hung waiting on flushProviderEvents after Shutdown")
	}
}

func TestLifecycleOwnership_ChannelClosedAfterEmitStillAppliesBeforeWaitReturns(t *testing.T) {
	for i := range 20 {
		api := newTestAPI(t)

		p := newLifecycleTestProvider("close-after-emit", true, 1)
		p.initFn = func(_ context.Context, _ EvaluationContext) error {
			p.eventCh <- Event{EventType: ProviderReady}
			close(p.eventCh)
			return nil
		}

		if err := api.SetProviderAndWait(t.Context(), p); err != nil {
			t.Fatalf("iteration %d: SetProviderAndWait failed: %v", i, err)
		}
		if got := api.NewClient().State(); got != ReadyState {
			t.Fatalf("iteration %d: client.State() = %v, want %v", i, got, ReadyState)
		}
	}
}

func TestLifecycleOwnership_MultiBindingInheritsExistingState(t *testing.T) {
	t.Run("ready once inherited by named domain", func(t *testing.T) {
		api := newTestAPI(t)
		var initCount atomic.Int32
		p := newLifecycleTestProvider("shared-ready", true, 2)
		p.initFn = func(_ context.Context, _ EvaluationContext) error {
			if initCount.Add(1) == 1 {
				p.eventCh <- Event{EventType: ProviderReady}
			}
			return nil
		}

		if err := api.SetProviderAndWait(t.Context(), p); err != nil {
			t.Fatalf("first SetProviderAndWait failed: %v", err)
		}
		if err := api.SetProviderAndWait(t.Context(), p, WithDomain("checkout")); err != nil {
			t.Fatalf("second SetProviderAndWait failed: %v", err)
		}

		if got := api.NewClient().State(); got != ReadyState {
			t.Fatalf("default state = %v, want %v", got, ReadyState)
		}
		if got := api.NewClient(WithDomain("checkout")).State(); got != ReadyState {
			t.Fatalf("named domain state = %v, want %v", got, ReadyState)
		}
	})

	t.Run("fatal state preserved across additional domain binding", func(t *testing.T) {
		api := newTestAPI(t)
		var initCount atomic.Int32
		p := newLifecycleTestProvider("shared-fatal", true, 2)
		p.initFn = func(_ context.Context, _ EvaluationContext) error {
			if initCount.Add(1) == 1 {
				p.eventCh <- Event{
					EventType: ProviderError,
					ProviderEventDetails: ProviderEventDetails{
						ErrorCode: ProviderFatalCode,
						Message:   "fatal auth failure",
					},
				}
			}
			return nil
		}

		if err := api.SetProviderAndWait(t.Context(), p); err != nil {
			t.Fatalf("first SetProviderAndWait failed: %v", err)
		}
		if err := api.SetProviderAndWait(t.Context(), p, WithDomain("checkout")); err != nil {
			t.Fatalf("second SetProviderAndWait failed: %v", err)
		}

		if got := api.NewClient(WithDomain("checkout")).State(); got != FatalState {
			t.Fatalf("named domain state = %v, want %v", got, FatalState)
		}
	})

	t.Run("not-ready new provider remains not-ready across bindings until ready emitted", func(t *testing.T) {
		api := newTestAPI(t)
		p := newLifecycleTestProvider("shared-deferred", true, 2)

		if err := api.SetProviderAndWait(t.Context(), p, WithDomain("billing")); err != nil {
			t.Fatalf("SetProviderAndWait billing failed: %v", err)
		}
		if err := api.SetProviderAndWait(t.Context(), p); err != nil {
			t.Fatalf("SetProviderAndWait default failed: %v", err)
		}

		billing := api.NewClient(WithDomain("billing"))
		def := api.NewClient()
		if billing.State() != NotReadyState || def.State() != NotReadyState {
			t.Fatalf("expected NOT_READY before emit, got billing=%v default=%v", billing.State(), def.State())
		}

		p.eventCh <- Event{EventType: ProviderReady}
		waitForState(t, billing, ReadyState)
		waitForState(t, def, ReadyState)
	})
}

type valueFuncLifecycleProvider struct {
	NoopProvider
	eventCh chan Event
	hookFn  func()
}

func (p valueFuncLifecycleProvider) Metadata() Metadata {
	return Metadata{Name: "value-func-provider"}
}

func (p valueFuncLifecycleProvider) Init(_ EvaluationContext) error {
	if p.hookFn != nil {
		p.hookFn()
	}
	p.eventCh <- Event{EventType: ProviderReady}
	return nil
}

func (p valueFuncLifecycleProvider) Shutdown() {}

func (p valueFuncLifecycleProvider) EventChannel() <-chan Event {
	return p.eventCh
}

func (p valueFuncLifecycleProvider) EmitsLifecycleEvents() bool {
	return true
}

func TestLifecycleOwnership_RebindDomainNotifiesScopedHandlersOnce(t *testing.T) {
	api := newTestAPI(t)

	// Shared opted-in provider emits ProviderReady on its first Init only.
	var initCount atomic.Int32
	readyProvider := newLifecycleTestProvider("ready-once", true, 2)
	readyProvider.initFn = func(_ context.Context, _ EvaluationContext) error {
		if initCount.Add(1) == 1 {
			readyProvider.eventCh <- Event{EventType: ProviderReady}
		}
		return nil
	}
	if err := api.SetProviderAndWait(t.Context(), readyProvider); err != nil {
		t.Fatalf("SetProviderAndWait default failed: %v", err)
	}

	// Domain "checkout" starts bound to a NotReady provider with a scoped handler.
	pendingProvider := newLifecycleTestProvider("pending", true, 1)
	if err := api.SetProviderAndWait(t.Context(), pendingProvider, WithDomain("checkout")); err != nil {
		t.Fatalf("SetProviderAndWait pending failed: %v", err)
	}

	checkoutClient := api.NewClient(WithDomain("checkout"))
	var readyCalls atomic.Int32
	cb := func(_ EventDetails) {
		readyCalls.Add(1)
	}
	checkoutClient.AddHandler(ProviderReady, &cb)

	if err := api.SetProviderAndWait(t.Context(), readyProvider, WithDomain("checkout")); err != nil {
		t.Fatalf("rebinding checkout to readyProvider failed: %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && readyCalls.Load() == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if got := readyCalls.Load(); got != 1 {
		t.Fatalf("scoped ProviderReady handler count after inheriting READY = %d, want 1", got)
	}

	// Re-binding the exact same already-READY provider on the same domain must not duplicate.
	if err := api.SetProviderAndWait(t.Context(), readyProvider, WithDomain("checkout")); err != nil {
		t.Fatalf("re-binding identical readyProvider failed: %v", err)
	}
	time.Sleep(25 * time.Millisecond)
	if got := readyCalls.Load(); got != 1 {
		t.Fatalf("scoped ProviderReady handler count after duplicate rebind = %d, want 1", got)
	}
}

func TestLifecycleOwnership_FlushBoundedUnderContinuousEvents(t *testing.T) {
	api := newTestAPI(t)

	stopProducer := make(chan struct{})
	producerDone := make(chan struct{})
	t.Cleanup(func() {
		close(stopProducer)
		<-producerDone
	})

	p := newLifecycleTestProvider("continuous-stream", true, 8)
	p.initFn = func(_ context.Context, _ EvaluationContext) error {
		p.eventCh <- Event{EventType: ProviderReady}
		go func() {
			defer close(producerDone)
			for {
				select {
				case p.eventCh <- Event{EventType: ProviderConfigChange}:
				case <-stopProducer:
					return
				}
			}
		}()
		return nil
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- api.SetProviderAndWait(t.Context(), p)
	}()

	select {
	case err := <-waitDone:
		if err != nil {
			t.Fatalf("SetProviderAndWait failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("SetProviderAndWait blocked in drain loop under continuous events")
	}

	if got := api.NewClient().State(); got != ReadyState {
		t.Fatalf("client.State() = %v, want %v", got, ReadyState)
	}
}

func TestLifecycleOwnership_ValueProviderWithFuncFieldFlushes(t *testing.T) {
	api := newTestAPI(t)
	called := false
	p := valueFuncLifecycleProvider{
		eventCh: make(chan Event, 1),
		hookFn:  func() { called = true },
	}

	if err := api.SetProviderAndWait(t.Context(), p); err != nil {
		t.Fatalf("SetProviderAndWait value provider failed: %v", err)
	}
	if !called {
		t.Fatal("expected valueFuncLifecycleProvider.hookFn to run")
	}
	if got := api.NewClient().State(); got != ReadyState {
		t.Fatalf("client.State() = %v, want %v", got, ReadyState)
	}
}

func TestLifecycleOwnership_BindingSameEffectiveDefaultDoesNotDuplicateNotification(t *testing.T) {
	api := newTestAPI(t)

	var initCount atomic.Int32
	p := newLifecycleTestProvider("effective-default", true, 1)
	p.initFn = func(_ context.Context, _ EvaluationContext) error {
		if initCount.Add(1) == 1 {
			p.eventCh <- Event{EventType: ProviderReady}
		}
		return nil
	}
	if err := api.SetProviderAndWait(t.Context(), p); err != nil {
		t.Fatalf("SetProviderAndWait default failed: %v", err)
	}

	// Client "checkout" falls back to the already-READY default provider, so AddHandler fires once.
	checkoutClient := api.NewClient(WithDomain("checkout"))
	var readyCalls atomic.Int32
	cb := func(_ EventDetails) {
		readyCalls.Add(1)
	}
	checkoutClient.AddHandler(ProviderReady, &cb)
	if got := readyCalls.Load(); got != 1 {
		t.Fatalf("initial immediate AddHandler count = %d, want 1", got)
	}

	// Explicitly binding "checkout" to the same provider p must not emit a duplicate Ready notification.
	if err := api.SetProviderAndWait(t.Context(), p, WithDomain("checkout")); err != nil {
		t.Fatalf("SetProviderAndWait checkout failed: %v", err)
	}
	time.Sleep(25 * time.Millisecond)
	if got := readyCalls.Load(); got != 1 {
		t.Fatalf("scoped ProviderReady count after binding same effective provider = %d, want 1", got)
	}
}

func TestLifecycleOwnership_ReplacedSubscriptionDroppedBeforeAPIDispatch(t *testing.T) {
	api := newTestAPI(t)

	var apiConfigCalls atomic.Int32
	cb := func(_ EventDetails) {
		apiConfigCalls.Add(1)
	}
	api.AddHandler(ProviderConfigChange, &cb)

	oldProvider := newLifecycleTestProvider("old-stale", true, 2)
	if err := api.SetProviderAndWait(t.Context(), oldProvider); err != nil {
		t.Fatalf("SetProviderAndWait oldProvider failed: %v", err)
	}

	newProvider := newLifecycleTestProvider("new-active", true, 2)
	if err := api.SetProviderAndWait(t.Context(), newProvider); err != nil {
		t.Fatalf("SetProviderAndWait newProvider failed: %v", err)
	}

	// Capture old ref after replacement: triggerEventWithRef must drop its closed-semaphore event
	// even if it had already entered eventChan right before replacement closed its semaphore.
	oldRef := newProviderRef(oldProvider)
	close(oldRef.shutdownSemaphore)
	api.eventExecutor.triggerEventWithRef(Event{EventType: ProviderConfigChange, ProviderName: "old-stale"}, oldRef)

	time.Sleep(25 * time.Millisecond)
	if got := apiConfigCalls.Load(); got != 0 {
		t.Fatalf("API handler called %d times for replaced subscription event, want 0", got)
	}
}
