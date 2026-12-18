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
	t.Cleanup(func() {
		of.Shutdown()
	})

	innerScoped := &domainInitMockProvider{domainScoped: true}
	innerPlain := &of.NoopProvider{}

	mp, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("scoped", innerScoped),
		WithProvider("plain", innerPlain),
	)
	require.NoError(t, err)
	require.True(t, mp.IsDomainScoped())

	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "checkout", mp))
	require.True(t, innerScoped.gotDomainOK)
	require.Equal(t, "checkout", innerScoped.gotDomain)

	// Re-binding the same domain-scoped MultiProvider to a different domain must fail.
	err = of.SetNamedProviderWithContextAndWait(t.Context(), "billing", mp)
	require.Error(t, err)

	mpUnscoped, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("plain", &of.NoopProvider{}),
	)
	require.NoError(t, err)
	require.False(t, mpUnscoped.IsDomainScoped())
}

func TestMultiProvider_HookedInnerDomainInit(t *testing.T) {
	t.Cleanup(func() {
		of.Shutdown()
	})

	innerScoped := &domainInitMockProvider{domainScoped: true}

	mpHooked, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("scoped-hooked", innerScoped, of.UnimplementedHook{}),
	)
	require.NoError(t, err)
	require.True(t, mpHooked.IsDomainScoped())

	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "payments", mpHooked))
	require.True(t, innerScoped.gotDomainOK)
	require.Equal(t, "payments", innerScoped.gotDomain)
}

func TestMultiProvider_WrappedNamedProviderIsDomainScoped(t *testing.T) {
	t.Cleanup(func() {
		of.Shutdown()
	})

	innerScoped := &domainInitMockProvider{domainScoped: true}

	source, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("scoped", innerScoped),
	)
	require.NoError(t, err)

	dest, err := NewProvider(
		StrategyFirstMatch,
		WithProvider("reused", source.Providers()[0]),
	)
	require.NoError(t, err)
	require.True(t, dest.IsDomainScoped())

	require.NoError(t, of.SetNamedProviderWithContextAndWait(t.Context(), "a", dest))
	require.Error(t, of.SetNamedProviderWithContextAndWait(t.Context(), "b", dest))
}
