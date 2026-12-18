package openfeature

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
)

type domainTestProvider struct {
	FeatureProvider
	mu             sync.Mutex
	name           string
	domainScoped   bool
	initDomains    []string
	initDomainOK   []bool
	initLegacyCall int
	initErr        error
}

func (p *domainTestProvider) Metadata() Metadata {
	return Metadata{Name: p.name}
}

func (p *domainTestProvider) IsDomainScoped() bool {
	return p.domainScoped
}

func (p *domainTestProvider) Init(_ EvaluationContext) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.initLegacyCall++
	return p.initErr
}

func (p *domainTestProvider) Shutdown() {}

func (p *domainTestProvider) InitWithContext(ctx context.Context, _ EvaluationContext) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	domain, ok := DomainFromContext(ctx)
	p.initDomains = append(p.initDomains, domain)
	p.initDomainOK = append(p.initDomainOK, ok)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return p.initErr
}

func (p *domainTestProvider) ShutdownWithContext(_ context.Context) error {
	return nil
}

func (p *domainTestProvider) domains() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, len(p.initDomains))
	copy(out, p.initDomains)
	return out
}

func (p *domainTestProvider) domainOKs() []bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]bool, len(p.initDomainOK))
	copy(out, p.initDomainOK)
	return out
}

func resetProviderBindingsForTest(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		providerBindingsMu.Lock()
		providerBindings = make(map[providerBindingID]*providerBindingEntry)
		providerBindingsMu.Unlock()
	})
}

func TestDomainFromContext_Helpers(t *testing.T) {
	if domain, ok := DomainFromContext(context.Background()); ok || domain != "" {
		t.Fatalf("expected (\"\", false) on plain context, got (%q, %v)", domain, ok)
	}

	ctx := ContextWithDomain(context.Background(), "payments")
	if domain, ok := DomainFromContext(ctx); !ok || domain != "payments" {
		t.Fatalf("expected (\"payments\", true), got (%q, %v)", domain, ok)
	}

	// Must not collide with TransactionContext key.
	evalCtx := NewEvaluationContext("user-1", map[string]any{"role": "admin"})
	ctx = WithTransactionContext(ctx, evalCtx)
	if domain, ok := DomainFromContext(ctx); !ok || domain != "payments" {
		t.Fatalf("expected domain preserved alongside TransactionContext, got (%q, %v)", domain, ok)
	}
	if got := TransactionContext(ctx); got.TargetingKey() != "user-1" {
		t.Fatalf("expected TransactionContext preserved alongside domain, got %q", got.TargetingKey())
	}

	// Default domain ("") still reports ok=true when explicitly attached.
	ctx = ContextWithDomain(ctx, "")
	if domain, ok := DomainFromContext(ctx); !ok || domain != "" {
		t.Fatalf("expected (\"\", true) when overwritten with empty domain, got (%q, %v)", domain, ok)
	}
}

func TestInitWithContext_ReceivesBoundDomain(t *testing.T) {
	installIsolatedAPI(t)
	resetProviderBindingsForTest(t)

	defaultProv := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "default-domain-aware"}
	namedProv := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "named-domain-aware"}

	if err := SetProviderWithContextAndWait(t.Context(), defaultProv); err != nil {
		t.Fatalf("SetProviderWithContextAndWait: %v", err)
	}
	if err := SetNamedProviderWithContextAndWait(t.Context(), "billing", namedProv); err != nil {
		t.Fatalf("SetNamedProviderWithContextAndWait: %v", err)
	}

	if got, oks := defaultProv.domains(), defaultProv.domainOKs(); len(got) != 1 || got[0] != "" || !oks[0] {
		t.Errorf("default provider domains = %v (ok=%v), want [\"\"] (ok=[true])", got, oks)
	}
	if got, oks := namedProv.domains(), namedProv.domainOKs(); len(got) != 1 || got[0] != "billing" || !oks[0] {
		t.Errorf("named provider domains = %v (ok=%v), want [\"billing\"] (ok=[true])", got, oks)
	}
	if defaultProv.initLegacyCall != 0 {
		t.Errorf("expected InitWithContext precedence over Init, got initLegacyCall=%d", defaultProv.initLegacyCall)
	}
}

func TestInitWithContext_DomainErrorHandling(t *testing.T) {
	t.Run("ProviderInitError propagates code and message", func(t *testing.T) {
		p := &domainTestProvider{
			FeatureProvider: NoopProvider{},
			name:            "init-err-provider",
			initErr: &ProviderInitError{
				ErrorCode: ProviderFatalCode,
				Message:   "bad config",
			},
		}
		ev, err := initializerWithContextAndDomain(t.Context(), p, EvaluationContext{}, "auth")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if ev.EventType != ProviderError || ev.ErrorCode != ProviderFatalCode || ev.Message != "bad config" {
			t.Errorf("unexpected event: %+v", ev)
		}
	})

	t.Run("cancelled context maps to cancelled message", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		p := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "cancel-provider"}
		ev, err := initializerWithContextAndDomain(ctx, p, EvaluationContext{}, "auth")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if ev.EventType != ProviderError || ev.Message != "Provider initialization cancelled" {
			t.Errorf("unexpected event: %+v", ev)
		}
	})
}

func TestDomainScopedProvider_EnforcesSingleDomainBinding(t *testing.T) {
	resetProviderBindingsForTest(t)

	t.Run("rejects binding same instance to second named domain", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		p := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "scoped", domainScoped: true}

		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-a")); err != nil {
			t.Fatalf("SetProviderAndWait domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-b")); err == nil {
			t.Fatal("expected error binding domain-scoped provider to second domain, got nil")
		}
		// Must also reject binding to the default domain while bound to domain-a.
		if err := instance.SetProviderAndWait(t.Context(), p); err == nil {
			t.Fatal("expected error binding domain-scoped provider to default domain, got nil")
		}
		// Existing domain-a binding must remain intact, and domain-b must remain unbound.
		if meta := instance.getDomainProviderMetadata("domain-a"); meta.Name != "scoped" {
			t.Errorf("domain-a metadata = %q, want %q", meta.Name, "scoped")
		}
		if meta := instance.getDomainProviderMetadata("domain-b"); meta.Name != (NoopProvider{}).Metadata().Name {
			t.Errorf("domain-b metadata = %q, want %q", meta.Name, (NoopProvider{}).Metadata().Name)
		}
	})

	t.Run("rejects binding default-bound instance to named domain", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		p := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "scoped-default", domainScoped: true}

		if err := instance.SetProviderAndWait(t.Context(), p); err != nil {
			t.Fatalf("SetProviderAndWait default: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-a")); err == nil {
			t.Fatal("expected error binding default-bound domain-scoped provider to domain-a, got nil")
		}
	})

	t.Run("allows re-registering to same domain and re-binding after replacement or shutdown", func(t *testing.T) {
		instance := newAPI()

		p := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "rebindable", domainScoped: true}

		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-a")); err != nil {
			t.Fatalf("initial bind: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-a")); err != nil {
			t.Fatalf("same-domain re-register: %v", err)
		}

		replacement := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "other"}
		if err := instance.SetProviderAndWait(t.Context(), replacement, WithDomain("domain-a")); err != nil {
			t.Fatalf("replace domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-b")); err != nil {
			t.Fatalf("bind released provider to domain-b: %v", err)
		}

		if err := instance.Shutdown(t.Context()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}

		instance2 := newAPI()
		t.Cleanup(func() { _ = instance2.Shutdown(t.Context()) })
		if err := instance2.SetProviderAndWait(t.Context(), p, WithDomain("domain-c")); err != nil {
			t.Fatalf("bind after shutdown: %v", err)
		}
	})

	t.Run("non-domain-scoped provider allows multiple domains on same API", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		p := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "shared", domainScoped: false}

		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-a")); err != nil {
			t.Fatalf("domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), p, WithDomain("domain-b")); err != nil {
			t.Fatalf("domain-b: %v", err)
		}
	})

	t.Run("rejects domain-scoped provider without trackable pointer identity", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		valueProv := domainValueScopedProvider{initDomains: &[]string{}}
		err := instance.SetProviderAndWait(t.Context(), valueProv, WithDomain("domain-a"))
		if err == nil {
			t.Fatal("expected error registering value-type DomainScopedProvider")
		}
		if len(*valueProv.initDomains) != 0 {
			t.Errorf("InitWithContext should not be called when binding is rejected, got %v", *valueProv.initDomains)
		}

		zeroSizeProv := &domainZeroSizeScopedProvider{}
		if err := instance.SetProviderAndWait(t.Context(), zeroSizeProv, WithDomain("domain-a")); err == nil {
			t.Fatal("expected error registering zero-size pointer DomainScopedProvider")
		}

		// Unscoped value providers remain supported.
		if err := instance.SetProviderAndWait(t.Context(), NoopProvider{}, WithDomain("domain-a")); err != nil {
			t.Fatalf("expected unscoped value provider to succeed, got: %v", err)
		}
	})

	t.Run("tracks wrapped inner domain-scoped providers across wrappers and releases them", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		inner := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "shared-inner", domainScoped: true}
		w1 := &domainWrapperProvider{FeatureProvider: NoopProvider{}, inners: []FeatureProvider{inner}}
		w2 := &domainWrapperProvider{FeatureProvider: NoopProvider{}, inners: []FeatureProvider{inner}}

		if err := instance.SetProviderAndWait(t.Context(), w1, WithDomain("domain-a")); err != nil {
			t.Fatalf("bind w1 to domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), w2, WithDomain("domain-b")); err == nil {
			t.Fatal("expected error binding distinct wrapper with same inner scoped provider to domain-b")
		}
		// Replacing w1 on domain-a releases inner, allowing w2 to bind domain-b.
		if err := instance.SetProviderAndWait(t.Context(), &domainTestProvider{FeatureProvider: NoopProvider{}, name: "other"}, WithDomain("domain-a")); err != nil {
			t.Fatalf("replace domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), w2, WithDomain("domain-b")); err != nil {
			t.Fatalf("bind w2 to domain-b after release: %v", err)
		}
		if err := instance.Shutdown(t.Context()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), w1, WithDomain("domain-c")); err != nil {
			t.Fatalf("bind w1 after Shutdown: %v", err)
		}
	})

	t.Run("releases owned inner bindings even when wrapper clears inner slice on shutdown or replacement", func(t *testing.T) {
		instance1 := newAPI()
		inner := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "clear-on-shutdown-inner", domainScoped: true}
		wrapper := &clearingOnShutdownWrapper{FeatureProvider: NoopProvider{}, inners: []FeatureProvider{inner}}

		if err := instance1.SetProviderAndWait(t.Context(), wrapper, WithDomain("domain-a")); err != nil {
			t.Fatalf("bind clearing wrapper: %v", err)
		}
		if err := instance1.Shutdown(t.Context()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}

		// inner must be unbound even though wrapper.Shutdown() cleared wrapper.inners before unbind.
		instance2 := newAPI()
		t.Cleanup(func() { _ = instance2.Shutdown(t.Context()) })
		if err := instance2.SetProviderAndWait(t.Context(), inner, WithDomain("domain-b")); err != nil {
			t.Fatalf("bind inner after wrapper cleared slice on shutdown: %v", err)
		}

		// Also verify replacement releases owned inner bindings when old wrapper clears its slice.
		inner2 := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "clear-on-replace-inner", domainScoped: true}
		wrapper2 := &clearingOnShutdownWrapper{FeatureProvider: NoopProvider{}, inners: []FeatureProvider{inner2}}
		if err := instance2.SetProviderAndWait(t.Context(), wrapper2, WithDomain("domain-c")); err != nil {
			t.Fatalf("bind wrapper2: %v", err)
		}
		wrapper2.inners = nil
		if err := instance2.SetProviderAndWait(t.Context(), NoopProvider{}, WithDomain("domain-c")); err != nil {
			t.Fatalf("replace wrapper2: %v", err)
		}
		instance3 := newAPI()
		t.Cleanup(func() { _ = instance3.Shutdown(t.Context()) })
		if err := instance3.SetProviderAndWait(t.Context(), inner2, WithDomain("domain-d")); err != nil {
			t.Fatalf("bind inner2 after wrapper cleared slice before replacement: %v", err)
		}
	})

	t.Run("terminates on self-referential untrackable containers including NaN fields", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		innerCalls := 0
		selfScopedVal := domainSelfLoopScopedValueProvider{innerCalls: &innerCalls}
		if err := instance.SetProviderAndWait(t.Context(), selfScopedVal, WithDomain("domain-a")); err == nil {
			t.Fatal("expected error registering self-referential value DomainScopedProvider")
		}
		if innerCalls != 0 {
			t.Errorf("expected untrackable scoped node to be rejected before InnerProviders() expansion, got %d calls", innerCalls)
		}

		selfScopedZero := &domainSelfLoopScopedZeroSizeProvider{}
		if err := instance.SetProviderAndWait(t.Context(), selfScopedZero, WithDomain("domain-a")); err == nil {
			t.Fatal("expected error registering self-referential zero-size DomainScopedProvider")
		}

		scopedInner := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "loop-inner", domainScoped: true}
		sliceWrapper := domainSelfLoopUnscopedSliceWrapper{
			NoopProvider: NoopProvider{},
			inners:       []FeatureProvider{scopedInner},
		}
		if err := instance.SetProviderAndWait(t.Context(), sliceWrapper, WithDomain("domain-a")); err != nil {
			t.Fatalf("bind self-looping unscoped slice wrapper to domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), scopedInner, WithDomain("domain-b")); err == nil {
			t.Fatal("expected inner scoped provider discovered inside untrackable container to reject domain-b")
		}

		nanInner := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "nan-inner", domainScoped: true}
		nanWrapper := domainSelfLoopNaNValueProvider{
			NoopProvider: NoopProvider{},
			score:        math.NaN(),
			inner:        nanInner,
		}
		if err := instance.SetProviderAndWait(t.Context(), nanWrapper, WithDomain("domain-nan")); err != nil {
			t.Fatalf("bind self-looping NaN value wrapper: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), nanInner, WithDomain("domain-other")); err == nil {
			t.Fatal("expected inner scoped provider discovered via NaN value wrapper to reject domain-other")
		}
	})

	t.Run("distinguishes wrapper and first concrete provider field sharing pointer address", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		w := &domainFirstFieldWrapper{
			inner: domainTestProvider{FeatureProvider: NoopProvider{}, name: "first-field-inner", domainScoped: true},
		}
		if err := instance.SetProviderAndWait(t.Context(), w, WithDomain("domain-a")); err != nil {
			t.Fatalf("bind first-field wrapper to domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), w, WithDomain("domain-b")); err == nil {
			t.Fatal("expected error binding wrapper with domain-scoped first field to second domain")
		}
	})
}

type domainValueScopedProvider struct {
	NoopProvider
	initDomains *[]string
}

func (domainValueScopedProvider) IsDomainScoped() bool {
	return true
}

func (p domainValueScopedProvider) InitWithContext(ctx context.Context, _ EvaluationContext) error {
	domain, _ := DomainFromContext(ctx)
	*p.initDomains = append(*p.initDomains, domain)
	return nil
}

func (domainValueScopedProvider) Shutdown() {}

func (domainValueScopedProvider) Init(_ EvaluationContext) error { return nil }

func (domainValueScopedProvider) ShutdownWithContext(_ context.Context) error { return nil }

type domainZeroSizeScopedProvider struct {
	NoopProvider
}

func (*domainZeroSizeScopedProvider) IsDomainScoped() bool {
	return true
}

type domainWrapperProvider struct {
	FeatureProvider
	inners []FeatureProvider
}

func (w *domainWrapperProvider) InnerProviders() []FeatureProvider {
	return w.inners
}

type clearingOnShutdownWrapper struct {
	FeatureProvider
	inners []FeatureProvider
}

func (w *clearingOnShutdownWrapper) InnerProviders() []FeatureProvider {
	return w.inners
}

func (w *clearingOnShutdownWrapper) Init(_ EvaluationContext) error { return nil }

func (w *clearingOnShutdownWrapper) Shutdown() {
	w.inners = nil
}

type domainSelfLoopScopedValueProvider struct {
	NoopProvider
	innerCalls *int
}

func (domainSelfLoopScopedValueProvider) IsDomainScoped() bool {
	return true
}

func (p domainSelfLoopScopedValueProvider) InnerProviders() []FeatureProvider {
	*p.innerCalls++
	return []FeatureProvider{p}
}

type domainSelfLoopScopedZeroSizeProvider struct {
	NoopProvider
}

func (*domainSelfLoopScopedZeroSizeProvider) IsDomainScoped() bool {
	return true
}

func (p *domainSelfLoopScopedZeroSizeProvider) InnerProviders() []FeatureProvider {
	return []FeatureProvider{p}
}

type domainSelfLoopUnscopedSliceWrapper struct {
	NoopProvider
	inners []FeatureProvider
}

func (w domainSelfLoopUnscopedSliceWrapper) InnerProviders() []FeatureProvider {
	out := make([]FeatureProvider, 0, 1+len(w.inners))
	out = append(out, w)
	out = append(out, w.inners...)
	return out
}

type domainSelfLoopNaNValueProvider struct {
	NoopProvider
	score float64
	inner FeatureProvider
}

func (w domainSelfLoopNaNValueProvider) InnerProviders() []FeatureProvider {
	return []FeatureProvider{w, w.inner}
}

type domainFirstFieldWrapper struct {
	inner domainTestProvider
	NoopProvider
}

func (w *domainFirstFieldWrapper) InnerProviders() []FeatureProvider {
	return []FeatureProvider{&w.inner}
}
