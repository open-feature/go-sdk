package memprovider

import (
	"context"
	"math"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/isolated"
)

func TestInMemoryProvider_boolean(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"boolFlag": {
			Key:            "boolFlag",
			State:          Enabled,
			DefaultVariant: "true",
			Variants: map[string]any{
				"true":  true,
				"false": false,
			},
			ContextEvaluator: nil,
		},
	})

	ctx := t.Context()

	t.Run("test boolean success", func(t *testing.T) {
		evaluation := memoryProvider.BooleanEvaluation(ctx, "boolFlag", false, nil)

		if evaluation.Value != true {
			t.Errorf("incorrect evaluation, expected %t, got %t", true, evaluation.Value)
		}
	})
}

func TestInMemoryProvider_String(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"stringFlag": {
			Key:            "stringFlag",
			State:          Enabled,
			DefaultVariant: "stringOne",
			Variants: map[string]any{
				"stringOne": "hello",
				"stringTwo": "GoodBye",
			},
			ContextEvaluator: nil,
		},
	})

	ctx := t.Context()

	t.Run("test string success", func(t *testing.T) {
		evaluation := memoryProvider.StringEvaluation(ctx, "stringFlag", "none", nil)

		if evaluation.Value != "hello" {
			t.Errorf("incorrect evaluation, expected %s, got %s", "hello", evaluation.Value)
		}
	})
}

func TestInMemoryProvider_Float(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"floatFlag": {
			Key:            "floatFlag",
			State:          Enabled,
			DefaultVariant: "fOne",
			Variants: map[string]any{
				"fOne": 1.1,
				"fTwo": 2.2,
			},
			ContextEvaluator: nil,
		},
		"float32Flag": {
			Key:            "float32Flag",
			State:          Enabled,
			DefaultVariant: "fOne",
			Variants: map[string]any{
				"fOne": float32(3.5),
				"fTwo": float32(4.5),
			},
			ContextEvaluator: nil,
		},
	})

	ctx := t.Context()

	t.Run("test float success", func(t *testing.T) {
		evaluation := memoryProvider.FloatEvaluation(ctx, "floatFlag", 1.0, nil)

		if evaluation.Value != 1.1 {
			t.Errorf("incorrect evaluation, expected %f, got %f", 1.1, evaluation.Value)
		}
	})

	t.Run("test float32 conversion success", func(t *testing.T) {
		evaluation := memoryProvider.FloatEvaluation(ctx, "float32Flag", 1.0, nil)
		expected := 3.5
		if evaluation.Value != expected {
			t.Errorf("incorrect evaluation, expected %f, got %f", expected, evaluation.Value)
		}
	})
}

func TestInMemoryProvider_FloatIntCoercion(t *testing.T) {
	// Signed integer variants on a float flag should be coerced to float64,
	// mirroring how the int64 branch of genericResolve accepts int types.
	tests := []struct {
		name     string
		variant  any
		expected float64
	}{
		{
			name:     "plain int coerced to float64",
			variant:  42,
			expected: 42,
		},
		{
			name:     "int8 coerced to float64",
			variant:  int8(8),
			expected: 8,
		},
		{
			name:     "int16 coerced to float64",
			variant:  int16(16),
			expected: 16,
		},
		{
			name:     "int32 coerced to float64",
			variant:  int32(32),
			expected: 32,
		},
		{
			name:     "int64 coerced to float64",
			variant:  int64(64),
			expected: 64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
				"floatFlag": {
					State:          Enabled,
					DefaultVariant: "value",
					Variants:       map[string]any{"value": tt.variant},
				},
			})

			evaluation := memoryProvider.FloatEvaluation(t.Context(), "floatFlag", 0, nil)

			if evaluation.Value != tt.expected {
				t.Errorf("expected %f, got %f", tt.expected, evaluation.Value)
			}
		})
	}
}

func TestInMemoryProvider_FloatUnsignedIntTypeMismatch(t *testing.T) {
	// genericResolve intentionally does not coerce unsigned integer types;
	// keep that limitation visible as a TYPE_MISMATCH.
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"floatFlag": {
			State:          Enabled,
			DefaultVariant: "value",
			Variants:       map[string]any{"value": uint64(7)},
		},
	})

	evaluation := memoryProvider.FloatEvaluation(t.Context(), "floatFlag", 0, nil)

	if evaluation.ResolutionDetail().ErrorCode != openfeature.TypeMismatchCode {
		t.Errorf("expected TYPE_MISMATCH, got %q", evaluation.ResolutionDetail().ErrorCode)
	}
}

func TestInMemoryProvider_Int(t *testing.T) {
	// Test that both int and int64 variants work correctly.
	// The provider coerces int to int64 internally to match the API contract.
	tests := []struct {
		name         string
		variant      any
		defaultValue int64
		expected     int64
	}{
		{
			name:         "int64 max value",
			variant:      int64(math.MaxInt64),
			defaultValue: 1,
			expected:     math.MaxInt64,
		},
		{
			name:         "int64 min value",
			variant:      int64(math.MinInt64),
			defaultValue: 1,
			expected:     math.MinInt64,
		},
		{
			name:         "plain int coerced to int64",
			variant:      42,
			defaultValue: 0,
			expected:     42,
		},
		{
			name:         "int8 coerced to int64",
			variant:      int8(8),
			defaultValue: 0,
			expected:     8,
		},
		{
			name:         "int16 coerced to int64",
			variant:      int16(16),
			defaultValue: 0,
			expected:     16,
		},
		{
			name:         "int32 coerced to int64",
			variant:      int32(32),
			defaultValue: 0,
			expected:     32,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
				"intFlag": {
					State:          Enabled,
					DefaultVariant: "value",
					Variants:       map[string]any{"value": tt.variant},
				},
			})

			evaluation := memoryProvider.IntEvaluation(t.Context(), "intFlag", tt.defaultValue, nil)

			if evaluation.Value != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, evaluation.Value)
			}
		})
	}
}

func TestInMemoryProvider_Object(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"objectFlag": {
			Key:            "objectFlag",
			State:          Enabled,
			DefaultVariant: "A",
			Variants: map[string]any{
				"A": map[string]any{"result": "SomeResult"},
				"B": map[string]any{"result": "OtherResult"},
			},
		},
	})

	ctx := t.Context()

	t.Run("test object success", func(t *testing.T) {
		evaluation := memoryProvider.ObjectEvaluation(ctx, "objectFlag", "unknown", nil)

		want := map[string]any{"result": "SomeResult"}
		if !reflect.DeepEqual(evaluation.Value, want) {
			t.Errorf("incorrect evaluation, expected %v, got %v", want, evaluation.Value)
		}
		if evaluation.Error() != nil {
			t.Errorf("expected no error, got %v", evaluation.Error())
		}
	})

	t.Run("disabled flag returns any default", func(t *testing.T) {
		disabled := NewInMemoryProvider(map[string]InMemoryFlag{
			"objectFlag": {
				Key:            "objectFlag",
				State:          Disabled,
				DefaultVariant: "A",
				Variants:       map[string]any{"A": map[string]any{"result": "SomeResult"}},
			},
		})

		evaluation := disabled.ObjectEvaluation(ctx, "objectFlag", "unknown", nil)

		if evaluation.Value != "unknown" {
			t.Errorf("expected default value %v, got %v", "unknown", evaluation.Value)
		}
		if evaluation.Reason != openfeature.DisabledReason {
			t.Errorf("expected reason %s, got %s", openfeature.DisabledReason, evaluation.Reason)
		}
		if evaluation.Error() != nil {
			t.Errorf("expected no error, got %v", evaluation.Error())
		}
	})
}

func TestInMemoryProvider_ObjectTypeMismatch(t *testing.T) {
	type config struct{ Name string }

	tests := map[string]struct {
		variant  any
		mismatch bool
	}{
		"bool":           {variant: true, mismatch: true},
		"string":         {variant: "value", mismatch: true},
		"int":            {variant: 1, mismatch: true},
		"int64":          {variant: int64(1), mismatch: true},
		"uint":           {variant: uint(1), mismatch: true},
		"float64":        {variant: 1.5, mismatch: true},
		"nil":            {variant: nil, mismatch: true},
		"map":            {variant: map[string]any{"a": 1}},
		"slice":          {variant: []any{1, 2}},
		"struct":         {variant: config{Name: "x"}},
		"struct pointer": {variant: &config{Name: "x"}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
				"flag": {
					Key:            "flag",
					State:          Enabled,
					DefaultVariant: "on",
					Variants:       map[string]any{"on": tt.variant},
				},
			})
			defaultValue := map[string]any{"default": true}

			evaluation := memoryProvider.ObjectEvaluation(t.Context(), "flag", defaultValue, nil)

			if !tt.mismatch {
				if evaluation.Error() != nil {
					t.Fatalf("expected no error, got %v", evaluation.Error())
				}
				if !reflect.DeepEqual(evaluation.Value, tt.variant) {
					t.Errorf("expected %v, got %v", tt.variant, evaluation.Value)
				}
				return
			}

			if !reflect.DeepEqual(evaluation.Value, defaultValue) {
				t.Errorf("expected default value %v, got %v", defaultValue, evaluation.Value)
			}
			if evaluation.Reason != openfeature.ErrorReason {
				t.Errorf("expected reason %s, got %s", openfeature.ErrorReason, evaluation.Reason)
			}
			if code := evaluation.ResolutionDetail().ErrorCode; code != openfeature.TypeMismatchCode {
				t.Errorf("expected error code %s, got %s", openfeature.TypeMismatchCode, code)
			}
			if evaluation.Variant != "" {
				t.Errorf("expected empty variant on type mismatch, got %q", evaluation.Variant)
			}
		})
	}
}

func TestInMemoryProvider_WithContext(t *testing.T) {
	variantKey := "VariantSelector"

	// simple context handling - variant is selected from key and returned
	evaluator := func(callerFlag InMemoryFlag, flatCtx openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
		s := flatCtx[variantKey]
		return callerFlag.Variants[s.(string)], openfeature.ProviderResolutionDetail{}
	}

	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"contextFlag": {
			Key:            "contextFlag",
			State:          Enabled,
			DefaultVariant: "true",
			Variants: map[string]any{
				"true":  true,
				"false": false,
			},
			ContextEvaluator: &evaluator,
		},
	})

	ctx := t.Context()

	t.Run("test with context", func(t *testing.T) {
		evaluation := memoryProvider.BooleanEvaluation(ctx, "contextFlag", true, map[string]any{
			variantKey: "false",
		})

		if evaluation.Value != false {
			t.Errorf("incorrect evaluation, expected %v, got %v", false, evaluation.Value)
		}
	})
}

func TestInMemoryProvider_NilContextEvaluatorFunc(t *testing.T) {
	// ContextEvaluator is a non-nil pointer to a nil func. The pointer passes a
	// plain != nil guard, so a naive dereference would panic. The flag must fall
	// back to the default variant instead.
	var nilFn func(callerFlag InMemoryFlag, flatCtx openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail)

	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"nilFnFlag": {
			Key:            "nilFnFlag",
			State:          Enabled,
			DefaultVariant: "true",
			Variants: map[string]any{
				"true":  true,
				"false": false,
			},
			ContextEvaluator: &nilFn,
		},
	})

	ctx := t.Context()

	evaluation := memoryProvider.BooleanEvaluation(ctx, "nilFnFlag", false, nil)

	if evaluation.Value != true {
		t.Errorf("incorrect evaluation, expected %v, got %v", true, evaluation.Value)
	}
	if evaluation.Variant != "true" {
		t.Errorf("incorrect variant, expected %q, got %q", "true", evaluation.Variant)
	}
	if evaluation.Reason != openfeature.StaticReason {
		t.Errorf("incorrect reason, expected %q, got %q", openfeature.StaticReason, evaluation.Reason)
	}
}

func TestInMemoryProvider_ContextEvaluatorError(t *testing.T) {
	// The evaluator does not receive the caller's default value, so on failure
	// it returns no value along with the error. The error must be kept rather
	// than replaced by TYPE_MISMATCH.
	evaluator := func(callerFlag InMemoryFlag, flatCtx openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
		return nil, openfeature.ProviderResolutionDetail{
			ResolutionError: openfeature.NewTargetingKeyMissingResolutionError("targeting key is required"),
			Reason:          openfeature.ErrorReason,
		}
	}

	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"contextFlag": {
			Key:              "contextFlag",
			State:            Enabled,
			DefaultVariant:   "on",
			Variants:         map[string]any{"on": true},
			ContextEvaluator: &evaluator,
		},
	})

	ctx := t.Context()

	boolRes := memoryProvider.BooleanEvaluation(ctx, "contextFlag", true, nil)
	stringRes := memoryProvider.StringEvaluation(ctx, "contextFlag", "default", nil)
	floatRes := memoryProvider.FloatEvaluation(ctx, "contextFlag", 1.5, nil)
	intRes := memoryProvider.IntEvaluation(ctx, "contextFlag", 3, nil)
	objectDefault := map[string]any{"default": true}
	objectRes := memoryProvider.ObjectEvaluation(ctx, "contextFlag", objectDefault, nil)

	tests := map[string]struct {
		value, want any
		detail      openfeature.ProviderResolutionDetail
	}{
		"boolean": {boolRes.Value, true, boolRes.ProviderResolutionDetail},
		"string":  {stringRes.Value, "default", stringRes.ProviderResolutionDetail},
		"float":   {floatRes.Value, 1.5, floatRes.ProviderResolutionDetail},
		"int":     {intRes.Value, int64(3), intRes.ProviderResolutionDetail},
		"object":  {objectRes.Value, objectDefault, objectRes.ProviderResolutionDetail},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.value, tt.want) {
				t.Errorf("expected default value %v, got %v", tt.want, tt.value)
			}
			detail := tt.detail
			if got := detail.ResolutionDetail().ErrorCode; got != openfeature.TargetingKeyMissingCode {
				t.Errorf("incorrect error code, expected %v, got %v", openfeature.TargetingKeyMissingCode, got)
			}
			if detail.Reason != openfeature.ErrorReason {
				t.Errorf("incorrect reason, expected %v, got %v", openfeature.ErrorReason, detail.Reason)
			}
		})
	}
}

func TestInMemoryProvider_ObjectEvaluationNilValueTypeMismatch(t *testing.T) {
	// Without an evaluator error, a nil resolved value is still a TYPE_MISMATCH.
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"nilFlag": {
			Key:            "nilFlag",
			State:          Enabled,
			DefaultVariant: "on",
			Variants:       map[string]any{"on": nil},
		},
	})

	evaluation := memoryProvider.ObjectEvaluation(t.Context(), "nilFlag", "default", nil)

	if evaluation.Value != "default" {
		t.Errorf("expected default value, got %v", evaluation.Value)
	}
	if evaluation.ResolutionDetail().ErrorCode != openfeature.TypeMismatchCode {
		t.Errorf("expected TYPE_MISMATCH, got %q", evaluation.ResolutionDetail().ErrorCode)
	}
}

func TestInMemoryProvider_MissingFlag(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{})

	ctx := t.Context()

	t.Run("test missing flag", func(t *testing.T) {
		evaluation := memoryProvider.StringEvaluation(ctx, "missing-flag", "GoodBye", nil)

		if evaluation.Value != "GoodBye" {
			t.Errorf("incorrect evaluation, expected %v, got %v", "SomeResult", evaluation.Value)
		}

		if evaluation.Reason != openfeature.ErrorReason {
			t.Errorf("incorrect reason, expected %v, got %v", openfeature.ErrorReason, evaluation.Reason)
		}

		if evaluation.ResolutionDetail().ErrorCode != openfeature.FlagNotFoundCode {
			t.Errorf("incorrect reason, expected %v, got %v", openfeature.ErrorReason, evaluation.ResolutionDetail().ErrorCode)
		}
	})
}

func TestInMemoryProvider_TypeMismatch(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"boolFlag": {
			Key:            "boolFlag",
			State:          Enabled,
			DefaultVariant: "true",
			Variants: map[string]any{
				"true":  true,
				"false": false,
			},
			ContextEvaluator: nil,
		},
	})

	ctx := t.Context()

	t.Run("test type mismatch flag", func(t *testing.T) {
		evaluation := memoryProvider.StringEvaluation(ctx, "boolFlag", "GoodBye", nil)

		if evaluation.Value != "GoodBye" {
			t.Errorf("incorrect evaluation, expected %v, got %v", "SomeResult", evaluation.Value)
		}

		if evaluation.ResolutionDetail().ErrorCode != openfeature.TypeMismatchCode {
			t.Errorf("incorrect reason, expected %v, got %v", openfeature.ErrorReason, evaluation.Reason)
		}

		if evaluation.Variant != "" {
			t.Errorf("expected empty variant on type mismatch, got %q", evaluation.Variant)
		}
	})
}

func TestInMemoryProvider_Disabled(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"boolFlag": {
			Key:            "boolFlag",
			State:          Disabled,
			DefaultVariant: "true",
			Variants: map[string]any{
				"true":  true,
				"false": false,
			},
			ContextEvaluator: nil,
		},
	})

	ctx := t.Context()

	t.Run("test disabled flag", func(t *testing.T) {
		evaluation := memoryProvider.BooleanEvaluation(ctx, "boolFlag", false, nil)

		if evaluation.Value != false {
			t.Errorf("incorrect evaluation, expected %v, got %v", false, evaluation.Value)
		}

		if evaluation.Reason != openfeature.DisabledReason {
			t.Errorf("incorrect reason, expected %v, got %v", openfeature.DisabledReason, evaluation.Reason)
		}

		if err := evaluation.Error(); err != nil {
			t.Errorf("expected no error for a disabled flag, got %v", err)
		}
	})

	// The provider-level assertions above cannot observe the reason being
	// overwritten, because that happens in the client. Drive it through an
	// isolated API so the global singleton is untouched.
	t.Run("test disabled flag through the client", func(t *testing.T) {
		api := isolated.NewAPI()
		t.Cleanup(func() { _ = api.Shutdown(ctx) })

		if err := api.SetProviderAndWait(ctx, memoryProvider); err != nil {
			t.Fatalf("failed to set provider: %v", err)
		}

		details, err := api.NewClient().BooleanValueDetails(ctx, "boolFlag", false, openfeature.EvaluationContext{})
		if err != nil {
			t.Errorf("expected no error for a disabled flag, got %v", err)
		}

		if details.Reason != openfeature.DisabledReason {
			t.Errorf("incorrect reason, expected %v, got %v", openfeature.DisabledReason, details.Reason)
		}

		if details.Value != false {
			t.Errorf("incorrect evaluation, expected %v, got %v", false, details.Value)
		}
	})
}

func TestInMemoryProvider_Metadata(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{})

	metadata := memoryProvider.Metadata()

	if metadata.Name == "" {
		t.Errorf("expected non-empty name for in-memory provider")
	}

	if metadata.Name != "InMemoryProvider" {
		t.Errorf("incorrect name for in-memory provider")
	}
}

func TestInMemoryProvider_FlagMetadataPropagation(t *testing.T) {
	flagMetadata := openfeature.FlagMetadata{"origin": "flag"}
	injectingEvaluator := func(InMemoryFlag, openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
		return false, openfeature.ProviderResolutionDetail{Reason: openfeature.TargetingMatchReason}
	}
	overrideEvaluator := func(InMemoryFlag, openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
		return false, openfeature.ProviderResolutionDetail{
			Reason:       openfeature.TargetingMatchReason,
			FlagMetadata: openfeature.FlagMetadata{"origin": "evaluator"},
		}
	}

	tests := map[string]struct {
		flag       InMemoryFlag
		wantOrigin string
	}{
		"static": {
			flag: InMemoryFlag{
				Key:            "flag",
				State:          Enabled,
				DefaultVariant: "on",
				Variants:       map[string]any{"on": true},
			}.WithFlagMetadata(flagMetadata),
			wantOrigin: "flag",
		},
		"disabled": {
			flag: InMemoryFlag{
				Key:            "flag",
				State:          Disabled,
				DefaultVariant: "on",
				Variants:       map[string]any{"on": true},
			}.WithFlagMetadata(flagMetadata),
			wantOrigin: "flag",
		},
		"context evaluator inherits flag metadata": {
			flag: InMemoryFlag{
				Key:              "flag",
				State:            Enabled,
				DefaultVariant:   "on",
				Variants:         map[string]any{"on": true},
				ContextEvaluator: &injectingEvaluator,
			}.WithFlagMetadata(flagMetadata),
			wantOrigin: "flag",
		},
		"context evaluator metadata takes precedence": {
			flag: InMemoryFlag{
				Key:              "flag",
				State:            Enabled,
				DefaultVariant:   "on",
				Variants:         map[string]any{"on": true},
				ContextEvaluator: &overrideEvaluator,
			}.WithFlagMetadata(flagMetadata),
			wantOrigin: "evaluator",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			provider := NewInMemoryProvider(map[string]InMemoryFlag{"flag": tt.flag})

			evaluation := provider.BooleanEvaluation(t.Context(), "flag", true, nil)
			if got := evaluation.FlagMetadata["origin"]; got != tt.wantOrigin {
				t.Fatalf("expected metadata origin %q, got %v", tt.wantOrigin, got)
			}

			// Mutating returned metadata must not affect later resolutions.
			evaluation.FlagMetadata["origin"] = "mutated"

			next := provider.BooleanEvaluation(t.Context(), "flag", true, nil)
			if got := next.FlagMetadata["origin"]; got != tt.wantOrigin {
				t.Errorf("expected metadata origin %q after mutation, got %v", tt.wantOrigin, got)
			}
		})
	}
}

func TestInMemoryProvider_WithFlagMetadataCopiesSource(t *testing.T) {
	metadata := openfeature.FlagMetadata{"origin": "original"}
	flag := InMemoryFlag{
		Key:            "flag",
		State:          Enabled,
		DefaultVariant: "on",
		Variants:       map[string]any{"on": true},
	}.WithFlagMetadata(metadata)
	metadata["origin"] = "mutated source"

	provider := NewInMemoryProvider(map[string]InMemoryFlag{"flag": flag})
	evaluation := provider.BooleanEvaluation(t.Context(), "flag", false, nil)

	if got := evaluation.FlagMetadata["origin"]; got != "original" {
		t.Errorf("expected metadata origin %q, got %v", "original", got)
	}
}

func TestInMemoryProvider_Track(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{})
	evalCtx := openfeature.NewTargetlessEvaluationContext(map[string]any{"region": "eu"})

	memoryProvider.Track(t.Context(), "example-event-name", evalCtx,
		openfeature.NewTrackingEventDetails(1).Add("plan", "pro"))
	memoryProvider.Track(t.Context(), "example-event-name", openfeature.EvaluationContext{},
		openfeature.NewTrackingEventDetails(2))

	events := memoryProvider.TrackingEvents("example-event-name")
	if len(events) != 2 {
		t.Fatalf("expected both tracked events to be recorded, got %d", len(events))
	}

	if events[0].Value != 1 || events[1].Value != 2 {
		t.Errorf("expected values 1 and 2 in the order tracked, got %v and %v", events[0].Value, events[1].Value)
	}

	if events[0].Data["plan"] != "pro" {
		t.Errorf("expected the event details to be recorded, got %v", events[0].Data)
	}

	if events[0].ContextAttributes["region"] != "eu" {
		t.Errorf("expected the evaluation context to be recorded, got %v", events[0].ContextAttributes)
	}

	if recorded := memoryProvider.TrackingEvents("never-tracked-event-name"); len(recorded) != 0 {
		t.Errorf("expected no events for a name never tracked, got %v", recorded)
	}
}

func TestInMemoryProvider_TrackingEventsReturnsACopy(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{})
	memoryProvider.Track(t.Context(), "example-event-name",
		openfeature.NewTargetlessEvaluationContext(map[string]any{"region": "eu"}),
		openfeature.NewTrackingEventDetails(1).Add("plan", "pro"))

	events := memoryProvider.TrackingEvents("example-event-name")
	if len(events) != 1 {
		t.Fatalf("expected the tracked event to be recorded, got %d", len(events))
	}

	events[0].Value = 99
	events[0].Data["plan"] = "free"
	events[0].ContextAttributes["region"] = "us"

	recorded := memoryProvider.TrackingEvents("example-event-name")
	if len(recorded) != 1 {
		t.Fatalf("expected the recorded event to survive the caller's mutation, got %d", len(recorded))
	}

	if recorded[0].Value != 1 || recorded[0].Data["plan"] != "pro" || recorded[0].ContextAttributes["region"] != "eu" {
		t.Errorf("expected the recorded event to survive a caller mutating the one it was handed, got %+v", recorded[0])
	}
}

func boolFlag(key, variant string) InMemoryFlag {
	return InMemoryFlag{
		Key:            key,
		State:          Enabled,
		DefaultVariant: variant,
		Variants:       map[string]any{"true": true, "false": false},
	}
}

// waitForEvent reads the next event off the provider's channel.
func waitForEvent(t *testing.T, provider *InMemoryProvider) openfeature.Event {
	t.Helper()

	select {
	case event := <-provider.EventChannel():
		return event
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timeout - no event emitted")
		return openfeature.Event{}
	}
}

func TestInMemoryProvider_UpdateFlags(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"flagA": boolFlag("flagA", "true"),
	})

	if got := memoryProvider.BooleanEvaluation(t.Context(), "flagA", false, nil); got.Value != true {
		t.Errorf("expected flagA to resolve true before the update, got %v", got.Value)
	}

	memoryProvider.UpdateFlags(map[string]InMemoryFlag{
		"flagA": boolFlag("flagA", "false"),
		"flagB": boolFlag("flagB", "true"),
	})

	if got := memoryProvider.BooleanEvaluation(t.Context(), "flagA", true, nil); got.Value != false {
		t.Errorf("expected flagA to resolve false after the update, got %v", got.Value)
	}

	if got := memoryProvider.BooleanEvaluation(t.Context(), "flagB", false, nil); got.Value != true {
		t.Errorf("expected flagB to resolve true after the update, got %v", got.Value)
	}
}

func TestInMemoryProvider_UpdateFlagsRemovesFlags(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"flagA": boolFlag("flagA", "true"),
	})

	memoryProvider.UpdateFlags(map[string]InMemoryFlag{})

	detail := memoryProvider.BooleanEvaluation(t.Context(), "flagA", false, nil)
	if detail.Value != false {
		t.Errorf("expected the default value for a removed flag, got %v", detail.Value)
	}

	if detail.ResolutionError.Error() == "" {
		t.Error("expected a resolution error for a removed flag")
	}

	if detail.Reason != openfeature.ErrorReason {
		t.Errorf("expected %s, got %s", openfeature.ErrorReason, detail.Reason)
	}
}

func TestInMemoryProvider_UpdateFlagsEmitsConfigurationChanged(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"removed": boolFlag("removed", "true"),
		"kept":    boolFlag("kept", "true"),
	})

	memoryProvider.UpdateFlags(map[string]InMemoryFlag{
		"kept":  boolFlag("kept", "false"),
		"added": boolFlag("added", "true"),
	})

	event := waitForEvent(t, memoryProvider)

	if event.EventType != openfeature.ProviderConfigChange {
		t.Errorf("expected %s, got %s", openfeature.ProviderConfigChange, event.EventType)
	}

	if event.ProviderName != "InMemoryProvider" {
		t.Errorf("expected provider name InMemoryProvider, got %s", event.ProviderName)
	}

	// The union of all previous and all new flag keys, per Appendix A.
	want := []string{"added", "kept", "removed"}
	if !slices.Equal(event.FlagChanges, want) {
		t.Errorf("expected flag changes %v, got %v", want, event.FlagChanges)
	}
}

func TestInMemoryProvider_ConstructorCopiesFlags(t *testing.T) {
	flags := map[string]InMemoryFlag{
		"flagA": boolFlag("flagA", "true"),
	}

	memoryProvider := NewInMemoryProvider(flags)
	delete(flags, "flagA")
	flags["flagB"] = boolFlag("flagB", "true")

	if got := memoryProvider.BooleanEvaluation(t.Context(), "flagA", false, nil); got.Value != true {
		t.Error("mutating the caller's map must not affect the provider")
	}

	if got := memoryProvider.BooleanEvaluation(t.Context(), "flagB", false, nil); got.Value != false {
		t.Error("mutating the caller's map must not affect the provider")
	}
}

func TestInMemoryProvider_BuffersEventsUntilSubscriberAttaches(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{})

	// Nothing is draining the channel yet, as is the case before the provider
	// is registered with an API.
	memoryProvider.UpdateFlags(map[string]InMemoryFlag{"flagA": boolFlag("flagA", "true")})
	memoryProvider.UpdateFlags(map[string]InMemoryFlag{"flagB": boolFlag("flagB", "true")})

	// A listener attaching later still sees both, in the order they were made.
	first := waitForEvent(t, memoryProvider)
	if want := []string{"flagA"}; !slices.Equal(first.FlagChanges, want) {
		t.Errorf("expected flag changes %v, got %v", want, first.FlagChanges)
	}

	second := waitForEvent(t, memoryProvider)
	if want := []string{"flagA", "flagB"}; !slices.Equal(second.FlagChanges, want) {
		t.Errorf("expected flag changes %v, got %v", want, second.FlagChanges)
	}
}

func TestInMemoryProvider_UpdateFlagsDoesNotBlockWithoutSubscriber(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{})

	done := make(chan struct{})
	go func() {
		defer close(done)
		// Nothing drains the channel here, so this only returns if the send is
		// non-blocking once the buffer fills.
		for range eventChannelBuffer * 3 {
			memoryProvider.UpdateFlags(map[string]InMemoryFlag{"flagA": boolFlag("flagA", "true")})
		}
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("UpdateFlags blocked with no subscriber draining the event channel")
	}
}

func TestInMemoryProvider_ConcurrentUpdateAndEvaluation(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"flagA": boolFlag("flagA", "true"),
	})

	// Drain events so the writer is never throttled by a full buffer.
	go func() {
		for {
			select {
			case <-memoryProvider.EventChannel():
			case <-t.Context().Done():
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100 {
				memoryProvider.UpdateFlags(map[string]InMemoryFlag{"flagA": boolFlag("flagA", "false")})
			}
		})
		wg.Go(func() {
			for range 100 {
				memoryProvider.BooleanEvaluation(t.Context(), "flagA", false, nil)
			}
		})
		wg.Go(func() {
			for range 100 {
				memoryProvider.Track(t.Context(), "event", openfeature.EvaluationContext{}, openfeature.TrackingEventDetails{})
			}
		})
		wg.Go(func() {
			for range 100 {
				memoryProvider.TrackingEvents("event")
			}
		})
	}
	wg.Wait()
}

// TestInMemoryProvider_ConfigurationChangedReachesHandler covers the path the
// issue is about: an update on a registered provider reaching an API handler.
func TestInMemoryProvider_ConfigurationChangedReachesHandler(t *testing.T) {
	memoryProvider := NewInMemoryProvider(map[string]InMemoryFlag{
		"flagA": boolFlag("flagA", "true"),
	})

	api := isolated.NewAPI()
	t.Cleanup(func() {
		_ = api.Shutdown(context.Background()) //nolint:usetesting
	})

	if err := api.SetProviderAndWait(t.Context(), memoryProvider); err != nil {
		t.Fatal(err)
	}

	received := make(chan openfeature.EventDetails, 1)
	callback := func(details openfeature.EventDetails) {
		received <- details
	}
	api.AddHandler(openfeature.ProviderConfigChange, &callback)
	t.Cleanup(func() {
		api.RemoveHandler(openfeature.ProviderConfigChange, &callback)
	})

	memoryProvider.UpdateFlags(map[string]InMemoryFlag{"flagB": boolFlag("flagB", "true")})

	select {
	case details := <-received:
		want := []string{"flagA", "flagB"}
		if !slices.Equal(details.FlagChanges, want) {
			t.Errorf("expected flag changes %v, got %v", want, details.FlagChanges)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout - PROVIDER_CONFIGURATION_CHANGED did not reach the handler")
	}
}
