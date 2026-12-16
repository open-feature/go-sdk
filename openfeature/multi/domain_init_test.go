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
