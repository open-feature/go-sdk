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
}

func (p *domainInitMockProvider) IsDomainScoped() bool {
	return p.domainScoped
}

func (p *domainInitMockProvider) InitWithDomain(_ context.Context, _ of.EvaluationContext, domain string) error {
	p.gotDomain = domain
	return nil
}

func TestMultiProvider_InitWithDomainAndDomainScoped(t *testing.T) {
	innerScoped := &domainInitMockProvider{domainScoped: true}
	innerPlain := &of.NoopProvider{}

	mp, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("scoped", innerScoped),
		WithProvider("plain", innerPlain),
	)
	require.NoError(t, err)
	require.True(t, mp.IsDomainScoped())

	require.NoError(t, mp.InitWithDomain(t.Context(), of.EvaluationContext{}, "checkout"))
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

	require.NoError(t, mpHooked.InitWithDomain(t.Context(), of.EvaluationContext{}, "payments"))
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
	require.Equal(t, "domain-a", innerShared.gotDomain)

	err = of.SetNamedProviderWithContextAndWait(t.Context(), "domain-b", mp2)
	require.Error(t, err)

	// Releasing domain-a frees innerShared so mp2 can bind domain-b.
	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "domain-a", &of.NoopProvider{}))
	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "domain-b", mp2))
	require.Equal(t, "domain-b", innerShared.gotDomain)
}
