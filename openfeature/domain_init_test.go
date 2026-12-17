package openfeature

import (
	"context"
	"errors"
	"sync"
	"testing"
)

type domainTestProvider struct {
	FeatureProvider
	mu             sync.Mutex
	name           string
	domainScoped   bool
	initDomains    []string
	initCtxCalls   int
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

func (p *domainTestProvider) InitWithContext(_ context.Context, _ EvaluationContext) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.initCtxCalls++
	return p.initErr
}

func (p *domainTestProvider) ShutdownWithContext(_ context.Context) error {
	return nil
}

func (p *domainTestProvider) InitWithDomain(ctx context.Context, _ EvaluationContext, domain string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.initDomains = append(p.initDomains, domain)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return p.initErr
}

func (p *domainTestProvider) domains() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, len(p.initDomains))
	copy(out, p.initDomains)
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

func TestDomainAwareStateHandler_ReceivesBoundDomain(t *testing.T) {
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

	if got := defaultProv.domains(); len(got) != 1 || got[0] != "" {
		t.Errorf("default provider InitWithDomain domains = %v, want [\"\"]", got)
	}
	if got := namedProv.domains(); len(got) != 1 || got[0] != "billing" {
		t.Errorf("named provider InitWithDomain domains = %v, want [\"billing\"]", got)
	}
	if defaultProv.initCtxCalls != 0 || defaultProv.initLegacyCall != 0 {
		t.Errorf("expected InitWithDomain precedence, got initCtxCalls=%d initLegacyCall=%d", defaultProv.initCtxCalls, defaultProv.initLegacyCall)
	}
}

func TestDomainAwareStateHandler_ErrorHandling(t *testing.T) {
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
			t.Errorf("InitWithDomain should not be called when binding is rejected, got %v", *valueProv.initDomains)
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

	t.Run("terminates on self-referential untrackable scoped and unscoped containers", func(t *testing.T) {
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

func (p domainValueScopedProvider) InitWithDomain(_ context.Context, _ EvaluationContext, domain string) error {
	*p.initDomains = append(*p.initDomains, domain)
	return nil
}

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

type domainFirstFieldWrapper struct {
	inner domainTestProvider
	NoopProvider
}

func (w *domainFirstFieldWrapper) InnerProviders() []FeatureProvider {
	return []FeatureProvider{&w.inner}
}
