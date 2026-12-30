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
		providerBindings = make(map[providerBindingKeyType]*providerBindingEntry)
		providerBindingsMu.Unlock()
	})
}

func TestDomainFromContext_Helpers(t *testing.T) {
	if domain, ok := DomainFromContext(t.Context()); ok || domain != "" {
		t.Fatalf("expected (\"\", false) on plain context, got (%q, %v)", domain, ok)
	}

	ctx := contextWithDomain(t.Context(), "payments")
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
	ctx = contextWithDomain(ctx, "")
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

	t.Run("distinguishes wrapper and first-field provider sharing same address", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		w := &domainFirstFieldWrapper{
			inner: domainTestProvider{FeatureProvider: NoopProvider{}, name: "inner-scoped", domainScoped: true},
		}

		if err := instance.SetProviderAndWait(t.Context(), &w.inner, WithDomain("domain-a")); err != nil {
			t.Fatalf("SetProviderAndWait inner domain-a: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), w, WithDomain("domain-b")); err != nil {
			t.Fatalf("SetProviderAndWait wrapper domain-b: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), &w.inner, WithDomain("domain-b")); err == nil {
			t.Fatal("expected error binding inner provider to domain-b while bound to domain-a")
		}
		// Replacing the wrapper on domain-b must not unbind &w.inner from domain-a.
		other := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "other"}
		if err := instance.SetProviderAndWait(t.Context(), other, WithDomain("domain-b")); err != nil {
			t.Fatalf("SetProviderAndWait other domain-b: %v", err)
		}
		if err := instance.SetProviderAndWait(t.Context(), &w.inner, WithDomain("domain-c")); err == nil {
			t.Fatal("expected error binding inner provider to domain-c while still bound to domain-a")
		}
	})

	t.Run("stale init completion on old domain does not mark rebound domain ready", func(t *testing.T) {
		instance := newAPI()
		t.Cleanup(func() { _ = instance.Shutdown(t.Context()) })

		domainAStarted := make(chan struct{})
		domainAProceed := make(chan struct{})
		domainBStarted := make(chan struct{})
		domainBProceed := make(chan struct{})

		p := &blockingDomainInitProvider{
			name:         "blocking-scoped",
			domainScoped: true,
			onInit: func(domain string) {
				switch domain {
				case "domain-a":
					close(domainAStarted)
					<-domainAProceed
				case "domain-b":
					close(domainBStarted)
					<-domainBProceed
				}
			},
		}

		errChA, err := instance.setDomainProvider(t.Context(), "domain-a", p)
		if err != nil {
			t.Fatalf("setDomainProvider domain-a: %v", err)
		}
		<-domainAStarted

		other := &domainTestProvider{FeatureProvider: NoopProvider{}, name: "other"}
		if err := instance.SetProviderAndWait(t.Context(), other, WithDomain("domain-a")); err != nil {
			t.Fatalf("SetProviderAndWait other domain-a: %v", err)
		}

		errChB, err := instance.setDomainProvider(t.Context(), "domain-b", p)
		if err != nil {
			t.Fatalf("setDomainProvider domain-b: %v", err)
		}
		<-domainBStarted

		// Complete domain-a's stale init while domain-b is still initializing.
		close(domainAProceed)
		if err := <-errChA; err != nil {
			t.Fatalf("domain-a init err: %v", err)
		}

		if got := instance.NewClient(WithDomain("domain-b")).State(); got != NotReadyState {
			t.Fatalf("expected domain-b to remain NOT_READY after stale domain-a init, got %v", got)
		}

		close(domainBProceed)
		if err := <-errChB; err != nil {
			t.Fatalf("domain-b init err: %v", err)
		}
		if got := instance.NewClient(WithDomain("domain-b")).State(); got != ReadyState {
			t.Fatalf("expected domain-b to become READY after its own init, got %v", got)
		}
	})
}

type blockingDomainInitProvider struct {
	NoopProvider
	name         string
	domainScoped bool
	onInit       func(domain string)
}

func (p *blockingDomainInitProvider) Metadata() Metadata {
	return Metadata{Name: p.name}
}

func (p *blockingDomainInitProvider) IsDomainScoped() bool {
	return p.domainScoped
}

func (p *blockingDomainInitProvider) InitWithContext(ctx context.Context, _ EvaluationContext) error {
	domain, _ := DomainFromContext(ctx)
	if p.onInit != nil {
		p.onInit(domain)
	}
	return nil
}

func (p *blockingDomainInitProvider) ShutdownWithContext(_ context.Context) error { return nil }

func (p *blockingDomainInitProvider) Init(_ EvaluationContext) error { return nil }

func (p *blockingDomainInitProvider) Shutdown() {}

type domainFirstFieldWrapper struct {
	inner domainTestProvider
	NoopProvider
}

func (*domainFirstFieldWrapper) Metadata() Metadata {
	return Metadata{Name: "first-field-wrapper"}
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
