package multi

import (
	"context"
	"errors"
	"io"
	"testing"

	of "github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/isolated"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func Test_HookIsolator_BeforeCapturesData(t *testing.T) {
	hookCtx := of.NewHookContext(
		"test-key",
		of.Boolean,
		false,
		of.ClientMetadata{},
		of.Metadata{},
		of.NewEvaluationContext("target", map[string]any{}),
	)
	hookHints := of.NewHookHints(map[string]any{"foo": "bar"})
	ctrl := gomock.NewController(t)
	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
	isolator := isolateProvider(&namedProvider{
		FeatureProvider: provider,
		name:            "test-provider",
	}, []of.Hook{})
	assert.Zero(t, isolator.capturedContext)
	assert.Zero(t, isolator.capturedHints)
	evalCtx, err := isolator.Before(t.Context(), hookCtx, hookHints)
	require.NoError(t, err)
	assert.NotNil(t, evalCtx)
	assert.Equal(t, hookCtx, isolator.capturedContext)
	assert.Equal(t, hookHints, isolator.capturedHints)
	assert.Equal(t, "test-provider", isolator.Name())
}

func Test_HookIsolator_Hooks_ReturnsSelf(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
	isolator := isolateProvider(&namedProvider{
		FeatureProvider: provider,
		name:            "test-provider",
	}, []of.Hook{})
	hooks := isolator.Hooks()
	assert.NotEmpty(t, hooks)
	assert.Same(t, isolator, hooks[0])
}

func Test_HookIsolator_ExecutesHooksDuringEvaluation_NoError(t *testing.T) {
	ctrl := gomock.NewController(t)
	testHook := of.NewMockHook(ctrl)
	testHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
	testHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
	testHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	testHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{testHook})
	provider.EXPECT().BooleanEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.BoolResolutionDetail{
		Value:                    true,
		ProviderResolutionDetail: of.ProviderResolutionDetail{},
	})

	isolator := isolateProvider(&namedProvider{
		FeatureProvider: provider,
		name:            "test-provider",
	}, nil)
	result := isolator.BooleanEvaluation(t.Context(), "test-flag", false, of.FlattenedContext{"targetingKey": "anon"})
	assert.True(t, result.Value)
}

func Test_HookIsolator_ExecutesHooksDuringEvaluation_BeforeErrorAbortsExecution(t *testing.T) {
	ctrl := gomock.NewController(t)
	testHook := of.NewMockHook(ctrl)
	testHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("test error"))
	testHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
	testHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	testHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{testHook})

	isolator := isolateProvider(&namedProvider{
		FeatureProvider: provider,
		name:            "test-provider",
	}, nil)
	result := isolator.BooleanEvaluation(t.Context(), "test-flag", false, of.FlattenedContext{"targetingKey": "anon"})
	assert.False(t, result.Value)
	// empty record rather than nil, see #542
	assert.Equal(t, of.FlagMetadata{}, result.FlagMetadata)
}

func Test_toProviderResolutionDetail(t *testing.T) {
	tests := []struct {
		name             string
		input            of.InterfaceEvaluationDetails
		wantErrorCode    of.ErrorCode
		wantReason       of.Reason
		wantErr          bool
		wantVariant      string
		wantFlagMetadata of.FlagMetadata
	}{
		{
			name: "ProviderNotReadyCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.ProviderNotReadyCode,
						ErrorMessage: "not ready",
					},
				},
			},
			wantErrorCode: of.ProviderNotReadyCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "ProviderFatalCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.ProviderFatalCode,
						ErrorMessage: "fatal error",
					},
				},
			},
			wantErrorCode: of.ProviderFatalCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "GeneralCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.GeneralCode,
						ErrorMessage: "general error",
					},
				},
			},
			wantErrorCode: of.GeneralCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "FlagNotFoundCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.FlagNotFoundCode,
						ErrorMessage: "flag not found",
					},
				},
			},
			wantErrorCode: of.FlagNotFoundCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "TargetingKeyMissingCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.TargetingKeyMissingCode,
						ErrorMessage: "targeting key missing",
					},
				},
			},
			wantErrorCode: of.TargetingKeyMissingCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "TypeMismatchCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.TypeMismatchCode,
						ErrorMessage: "type mismatch",
					},
				},
			},
			wantErrorCode: of.TypeMismatchCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "ParseErrorCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.ParseErrorCode,
						ErrorMessage: "parse error",
					},
				},
			},
			wantErrorCode: of.ParseErrorCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "InvalidContextCode",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.InvalidContextCode,
						ErrorMessage: "invalid context",
					},
				},
			},
			wantErrorCode: of.InvalidContextCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "unknown non-empty error code falls back to GENERAL",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.ErrorCode("UNKNOWN_CODE"),
						ErrorMessage: "some unknown error",
					},
				},
			},
			wantErrorCode: of.GeneralCode,
			wantReason:    of.ErrorReason,
			wantErr:       true,
		},
		{
			name: "empty error code produces no error",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode: "",
					},
				},
			},
			wantErrorCode: "",
			wantReason:    "",
			wantErr:       false,
		},
		{
			name: "variant and flag metadata are preserved",
			input: of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{
						ErrorCode:    of.ProviderFatalCode,
						ErrorMessage: "fatal",
						Variant:      "variant-a",
						FlagMetadata: of.FlagMetadata{"key": "value"},
					},
				},
			},
			wantErrorCode:    of.ProviderFatalCode,
			wantReason:       of.ErrorReason,
			wantErr:          true,
			wantVariant:      "variant-a",
			wantFlagMetadata: of.FlagMetadata{"key": "value"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toProviderResolutionDetail(tt.input, nil)
			assert.Equal(t, tt.wantReason, result.Reason)
			assert.Equal(t, tt.wantVariant, result.Variant)
			assert.Equal(t, tt.wantFlagMetadata, result.FlagMetadata)

			err := result.Error()
			if tt.wantErr {
				require.Error(t, err)
				detail := result.ResolutionDetail()
				assert.Equal(t, tt.wantErrorCode, detail.ErrorCode)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func newTestOnlyFirstProviderStrategy(providers []NamedProvider) StrategyFn[FlagTypes] {
	return newTestOnlyFirstProviderStrategyFn[FlagTypes](providers)
}

func newTestOnlyFirstProviderStrategyFn[T FlagTypes](providers []NamedProvider) StrategyFn[T] {
	return func(ctx context.Context, flag string, defaultValue T, flatCtx of.FlattenedContext) of.GenericResolutionDetail[T] {
		return Evaluate(ctx, providers[0], flag, defaultValue, flatCtx)
	}
}

func Test_HookIsolator_Evaluation_ProviderNotReadyCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
	provider.EXPECT().Metadata().Return(of.Metadata{Name: t.Name()}).MinTimes(1)
	provider.EXPECT().BooleanEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.BoolResolutionDetail{
		Value: false,
		ProviderResolutionDetail: of.ProviderResolutionDetail{
			ResolutionError: of.NewProviderNotReadyResolutionError("not ready"),
			Reason:          of.ErrorReason,
		},
	})

	api := isolated.NewAPI()
	t.Cleanup(func() {
		_ = api.Shutdown(context.Background()) //nolint:usetesting
	})

	mp, err := NewProvider(
		StrategyCustom,
		WithProvider("not-ready", provider),
		WithCustomStrategy(newTestOnlyFirstProviderStrategy),
	)
	require.NoError(t, err)
	err = api.SetProviderAndWait(t.Context(), mp)
	require.NoError(t, err)

	client := api.NewClient()
	result, err := client.BooleanValueDetails(t.Context(), "test-flag", false, of.NewEvaluationContext("test", nil))
	require.Error(t, err)
	assert.False(t, result.Value)
	assert.Equal(t, of.ProviderNotReadyCode, result.ErrorCode)
	assert.Equal(t, of.ErrorReason, result.Reason)
}

func Test_HookIsolator_Evaluation_ProviderFatalCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
	provider.EXPECT().Metadata().Return(of.Metadata{Name: t.Name()}).MinTimes(1)
	provider.EXPECT().BooleanEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.BoolResolutionDetail{
		Value: false,
		ProviderResolutionDetail: of.ProviderResolutionDetail{
			ResolutionError: of.NewProviderFatalResolutionError("fatal"),
			Reason:          of.ErrorReason,
		},
	})

	api := isolated.NewAPI()
	t.Cleanup(func() {
		_ = api.Shutdown(context.Background()) //nolint:usetesting
	})
	mp, err := NewProvider(
		StrategyCustom,
		WithProvider("fatal", provider),
		WithCustomStrategy(newTestOnlyFirstProviderStrategy),
	)
	require.NoError(t, err)
	err = api.SetProviderAndWait(t.Context(), mp)
	require.NoError(t, err)

	client := api.NewClient()
	result, err := client.BooleanValueDetails(t.Context(), "test-flag", false, of.NewEvaluationContext("test", nil))
	require.Error(t, err)
	assert.False(t, result.Value)
	assert.Equal(t, of.ProviderFatalCode, result.ErrorCode)
	assert.Equal(t, of.ErrorReason, result.Reason)
}

func Test_HookIsolator_ExecutesHooksDuringEvaluation_WithAfterError(t *testing.T) {
	ctrl := gomock.NewController(t)
	testHook := of.NewMockHook(ctrl)
	testHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
	testHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("test error"))
	testHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	testHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{testHook})
	provider.EXPECT().BooleanEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.BoolResolutionDetail{
		Value:                    false,
		ProviderResolutionDetail: of.ProviderResolutionDetail{},
	})

	isolator := isolateProvider(&namedProvider{
		FeatureProvider: provider,
		name:            "test-provider",
	}, nil)
	result := isolator.BooleanEvaluation(t.Context(), "test-flag", false, of.FlattenedContext{"targetingKey": "anon"})
	assert.False(t, result.Value)
}

func Test_toProviderResolutionDetail_ErrorCodesMapToErrorReason(t *testing.T) {
	cases := []struct {
		name string
		code of.ErrorCode
	}{
		{"general", of.GeneralCode},
		{"flag not found", of.FlagNotFoundCode},
		{"targeting key missing", of.TargetingKeyMissingCode},
		{"type mismatch", of.TypeMismatchCode},
		{"parse error", of.ParseErrorCode},
		{"invalid context", of.InvalidContextCode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prd := toProviderResolutionDetail(of.InterfaceEvaluationDetails{
				EvaluationDetails: of.EvaluationDetails{
					ResolutionDetail: of.ResolutionDetail{ErrorCode: tc.code},
				},
			}, nil)
			assert.Equal(t, of.ErrorReason, prd.Reason)
			assert.Error(t, prd.Error())
		})
	}
}

func Test_toProviderResolutionDetail_PreservesSuccessReason(t *testing.T) {
	input := of.InterfaceEvaluationDetails{
		EvaluationDetails: of.EvaluationDetails{
			ResolutionDetail: of.ResolutionDetail{
				Reason:       of.TargetingMatchReason,
				Variant:      "variant-a",
				FlagMetadata: of.FlagMetadata{"key": "value"},
			},
		},
	}
	prd := toProviderResolutionDetail(input, nil)
	assert.NoError(t, prd.Error())
	assert.Equal(t, of.TargetingMatchReason, prd.Reason)
	assert.Equal(t, "variant-a", prd.Variant)
	assert.Equal(t, of.FlagMetadata{"key": "value"}, prd.FlagMetadata)
}

func Test_HookIsolator_PreservesSuccessReason(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
	provider.EXPECT().BooleanEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.BoolResolutionDetail{
		Value: true,
		ProviderResolutionDetail: of.ProviderResolutionDetail{
			Reason:       of.TargetingMatchReason,
			Variant:      "variant-a",
			FlagMetadata: of.FlagMetadata{"key": "value"},
		},
	})

	isolator := isolateProvider(&namedProvider{
		FeatureProvider: provider,
		name:            "test-provider",
	}, nil)
	result := isolator.BooleanEvaluation(t.Context(), "test-flag", false, of.FlattenedContext{"targetingKey": "anon"})
	assert.NoError(t, result.Error())
	assert.True(t, result.Value)
	assert.Equal(t, of.TargetingMatchReason, result.Reason)
	assert.Equal(t, "variant-a", result.Variant)
	assert.Equal(t, of.FlagMetadata{"key": "value"}, result.FlagMetadata)
}

func Test_toProviderResolutionDetail_PreservesWrappedError(t *testing.T) {
	input := of.InterfaceEvaluationDetails{
		EvaluationDetails: of.EvaluationDetails{
			ResolutionDetail: of.ResolutionDetail{
				ErrorCode:    of.GeneralCode,
				ErrorMessage: "wrapped",
			},
		},
	}
	prd := toProviderResolutionDetail(input, io.EOF)
	require.ErrorIs(t, prd.Error(), io.EOF)
	assert.Equal(t, of.GeneralCode, prd.ResolutionDetail().ErrorCode)
}

func Test_HookIsolator_EvaluationPreservesWrappedCause(t *testing.T) {
	t.Run("string", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		provider := of.NewMockFeatureProvider(ctrl)
		provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
		provider.EXPECT().StringEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.StringResolutionDetail{
			Value: "default",
			ProviderResolutionDetail: of.ProviderResolutionDetail{
				ResolutionError: of.NewResolutionError(of.GeneralCode, "failed", io.EOF),
				Reason:          of.ErrorReason,
			},
		})

		isolator := isolateProvider(&namedProvider{
			FeatureProvider: provider,
			name:            "test-provider",
		}, nil)
		result := isolator.StringEvaluation(t.Context(), "test-flag", "default", of.FlattenedContext{"targetingKey": "anon"})
		require.Error(t, result.Error())
		assert.ErrorIs(t, result.Error(), io.EOF)
		assert.Equal(t, of.GeneralCode, result.ResolutionDetail().ErrorCode)
	})

	t.Run("float", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		provider := of.NewMockFeatureProvider(ctrl)
		provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
		provider.EXPECT().FloatEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.FloatResolutionDetail{
			Value: 1.5,
			ProviderResolutionDetail: of.ProviderResolutionDetail{
				ResolutionError: of.NewResolutionError(of.GeneralCode, "failed", io.EOF),
				Reason:          of.ErrorReason,
			},
		})

		isolator := isolateProvider(&namedProvider{
			FeatureProvider: provider,
			name:            "test-provider",
		}, nil)
		result := isolator.FloatEvaluation(t.Context(), "test-flag", 1.5, of.FlattenedContext{"targetingKey": "anon"})
		require.Error(t, result.Error())
		assert.ErrorIs(t, result.Error(), io.EOF)
		assert.Equal(t, of.GeneralCode, result.ResolutionDetail().ErrorCode)
	})

	t.Run("int", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		provider := of.NewMockFeatureProvider(ctrl)
		provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
		provider.EXPECT().IntEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.IntResolutionDetail{
			Value: 7,
			ProviderResolutionDetail: of.ProviderResolutionDetail{
				ResolutionError: of.NewResolutionError(of.GeneralCode, "failed", io.EOF),
				Reason:          of.ErrorReason,
			},
		})

		isolator := isolateProvider(&namedProvider{
			FeatureProvider: provider,
			name:            "test-provider",
		}, nil)
		result := isolator.IntEvaluation(t.Context(), "test-flag", 7, of.FlattenedContext{"targetingKey": "anon"})
		require.Error(t, result.Error())
		assert.ErrorIs(t, result.Error(), io.EOF)
		assert.Equal(t, of.GeneralCode, result.ResolutionDetail().ErrorCode)
	})

	t.Run("object", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		provider := of.NewMockFeatureProvider(ctrl)
		provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
		provider.EXPECT().ObjectEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.InterfaceResolutionDetail{
			Value: map[string]any{"key": "default"},
			ProviderResolutionDetail: of.ProviderResolutionDetail{
				ResolutionError: of.NewResolutionError(of.GeneralCode, "failed", io.EOF),
				Reason:          of.ErrorReason,
			},
		})

		isolator := isolateProvider(&namedProvider{
			FeatureProvider: provider,
			name:            "test-provider",
		}, nil)
		result := isolator.ObjectEvaluation(t.Context(), "test-flag", map[string]any{"key": "default"}, of.FlattenedContext{"targetingKey": "anon"})
		require.Error(t, result.Error())
		assert.ErrorIs(t, result.Error(), io.EOF)
		assert.Equal(t, of.GeneralCode, result.ResolutionDetail().ErrorCode)
	})
}

func Test_MultiProvider_FirstMatch_PreservesWrappedError(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := of.NewMockFeatureProvider(ctrl)
	provider.EXPECT().Hooks().Return([]of.Hook{}).MinTimes(1)
	provider.EXPECT().Metadata().Return(of.Metadata{Name: t.Name()}).MinTimes(1)
	provider.EXPECT().BooleanEvaluation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(of.BoolResolutionDetail{
		Value: false,
		ProviderResolutionDetail: of.ProviderResolutionDetail{
			ResolutionError: of.NewResolutionError(of.GeneralCode, "x", io.EOF),
			Reason:          of.ErrorReason,
		},
	})

	api := isolated.NewAPI()
	t.Cleanup(func() {
		_ = api.Shutdown(context.Background()) //nolint:usetesting
	})

	mp, err := NewProvider(StrategyFirstMatch, WithProvider("wrapped", provider))
	require.NoError(t, err)
	require.NoError(t, api.SetProviderAndWait(t.Context(), mp))

	result, err := api.NewClient().BooleanValueDetails(t.Context(), "test-flag", false, of.NewEvaluationContext("test", nil))
	require.Error(t, err)
	assert.ErrorIs(t, err, io.EOF)
	assert.Equal(t, of.GeneralCode, result.ErrorCode)
}
