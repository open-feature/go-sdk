package multi

import (
	"context"
	"sync"
	"testing"

	of "github.com/open-feature/go-sdk/openfeature"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func createMockProviders(ctrl *gomock.Controller, count int) []*of.MockFeatureProvider {
	providerMocks := make([]*of.MockFeatureProvider, 0, count)
	for range count {
		provider := of.NewMockFeatureProvider(ctrl)
		providerMocks = append(providerMocks, provider)
	}

	return providerMocks
}

const testFlag = "test-flag"

const (
	TestErrorNone     = 0
	TestErrorNotFound = 1
	TestErrorError    = 2
)

// sharedMetadataProvider returns the same FlagMetadata map from every evaluation,
// as a provider serving metadata from its cached flag configuration would.
type sharedMetadataProvider struct {
	of.NoopProvider
	metadata of.FlagMetadata
}

func (p sharedMetadataProvider) BooleanEvaluation(_ context.Context, _ string, _ bool, _ of.FlattenedContext) of.BoolResolutionDetail {
	return of.BoolResolutionDetail{
		Value:                    true,
		ProviderResolutionDetail: of.ProviderResolutionDetail{Reason: of.StaticReason, FlagMetadata: p.metadata},
	}
}

func TestEvaluate_DoesNotMutateProviderFlagMetadata(t *testing.T) {
	shared := of.FlagMetadata{"version": "v1"}
	provider := &namedProvider{name: "shared", FeatureProvider: sharedMetadataProvider{metadata: shared}}

	result := Evaluate(t.Context(), provider, testFlag, false, of.FlattenedContext{})
	assert.Equal(t, "shared", result.FlagMetadata[MetadataProviderName])
	assert.Equal(t, "v1", result.FlagMetadata["version"])
	assert.Equal(t, of.FlagMetadata{"version": "v1"}, shared, "the provider's metadata must not be modified")

	// Concurrent evaluations against a provider returning a shared map must not
	// write to it; run with -race to detect the write.
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			strategy := newFirstMatchStrategy([]NamedProvider{provider})
			strategy(t.Context(), testFlag, false, of.FlattenedContext{})
		})
	}
	wg.Wait()
}
