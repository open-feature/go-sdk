package multi

import (
	"context"
	"testing"

	of "github.com/open-feature/go-sdk/openfeature"
	"github.com/stretchr/testify/require"
)

type domainInitMockProvider struct {
	of.NoopProvider
	domainScoped bool
	gotDomain    string
	gotDomainOK  bool
}

func (p *domainInitMockProvider) IsDomainScoped() bool {
	return p.domainScoped
}

func (p *domainInitMockProvider) Init(_ of.EvaluationContext) error {
	return nil
}

func (p *domainInitMockProvider) Shutdown() {}

func (p *domainInitMockProvider) InitWithContext(ctx context.Context, _ of.EvaluationContext) error {
	p.gotDomain, p.gotDomainOK = of.DomainFromContext(ctx)
	return nil
}

func (p *domainInitMockProvider) ShutdownWithContext(_ context.Context) error {
	return nil
}

func TestMultiProvider_InitWithContextDomainAndDomainScoped(t *testing.T) {
	innerScoped := &domainInitMockProvider{domainScoped: true}
	innerPlain := &of.NoopProvider{}

	mp, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("scoped", innerScoped),
		WithProvider("plain", innerPlain),
	)
	require.NoError(t, err)
	require.True(t, mp.IsDomainScoped())

	require.NoError(t, mp.InitWithContext(of.ContextWithDomain(t.Context(), "checkout"), of.EvaluationContext{}))
	require.True(t, innerScoped.gotDomainOK)
	require.Equal(t, "checkout", innerScoped.gotDomain)
	require.NoError(t, mp.ShutdownWithContext(t.Context()))

	mpUnscoped, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("plain", &of.NoopProvider{}),
	)
	require.NoError(t, err)
	require.False(t, mpUnscoped.IsDomainScoped())
}

func TestMultiProvider_HookedInnerDomainInitAndSharedInnerEnforcement(t *testing.T) {
	innerScoped := &domainInitMockProvider{domainScoped: true}

	mpHooked, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("scoped-hooked", innerScoped, of.UnimplementedHook{}),
	)
	require.NoError(t, err)
	require.True(t, mpHooked.IsDomainScoped())
	require.Equal(t, []of.FeatureProvider{innerScoped}, mpHooked.InnerProviders())

	require.NoError(t, mpHooked.InitWithContext(of.ContextWithDomain(t.Context(), "payments"), of.EvaluationContext{}))
	require.True(t, innerScoped.gotDomainOK)
	require.Equal(t, "payments", innerScoped.gotDomain)
	require.NoError(t, mpHooked.ShutdownWithContext(t.Context()))

	// Sharing the same domain-scoped inner instance across two multi-providers must
	// still enforce single-domain binding via the API.
	innerShared := &domainInitMockProvider{domainScoped: true}
	mp1, err := NewProvider(StrategyFirstMatch, WithProvider("shared", innerShared))
	require.NoError(t, err)
	mp2, err := NewProvider(StrategyFirstMatch, WithProvider("shared", innerShared))
	require.NoError(t, err)

	t.Cleanup(func() {
		of.Shutdown()
	})

	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "domain-a", mp1))
	require.True(t, innerShared.gotDomainOK)
	require.Equal(t, "domain-a", innerShared.gotDomain)

	err = of.SetNamedProviderWithContextAndWait(t.Context(), "domain-b", mp2)
	require.Error(t, err)

	// Releasing domain-a frees innerShared so mp2 can bind domain-b.
	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "domain-a", &of.NoopProvider{}))
	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "domain-b", mp2))
	require.True(t, innerShared.gotDomainOK)
	require.Equal(t, "domain-b", innerShared.gotDomain)
}
