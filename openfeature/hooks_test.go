package openfeature

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// Hook context MUST provide: the `flag key`, `flag value type`, `evaluation context`, and the `default value`.
func TestRequirement_4_1_1(t *testing.T) {
	hookCtx := new(HookContext)

	metaValue := reflect.ValueOf(hookCtx).Elem()

	for _, name := range []string{"flagKey", "flagType", "evaluationContext", "defaultValue"} {
		field := metaValue.FieldByName(name)
		if !field.IsValid() {
			t.Errorf("field %s doesn't exist in the HookContext struct", name)
		}
	}
}

// The `hook context` SHOULD provide: access to the `client metadata` and the `provider metadata` fields.
func TestRequirement_4_1_2(t *testing.T) {
	hookCtx := HookContext{}

	type requirements interface {
		ClientMetadata() ClientMetadata
		ProviderMetadata() Metadata
	}

	var hookI any = hookCtx
	if _, ok := hookI.(requirements); !ok {
		t.Error("HookContext doesn't implement the 4.1.2 requirements interface")
	}
}

// The `flag key`, `flag type`, and `default value` properties MUST be immutable.
// If the language does not support immutability, the hook MUST NOT modify these properties.
func TestRequirement_4_1_3(t *testing.T) {
	hookCtx := new(HookContext)

	metaValue := reflect.ValueOf(hookCtx).Elem()

	caser := cases.Title(language.English)

	for _, name := range []string{"flagKey", "flagType", "defaultValue"} {
		field := metaValue.FieldByName(name)
		if !field.IsValid() {
			t.Errorf("field %s doesn't exist in the HookContext struct", name)
		}

		if caser.String(name) == name {
			t.Errorf("field %s is uppercased and therefore mutable", name)
		}
	}
}

// Requirement_4_1_4
// The evaluation context MUST be mutable only within the `before` hook.
//
// Is satisfied by the evaluation context being immutable within the HookContext struct itself
// and by the Before signature returning an evaluation context that is used to mutate the HookContext directly.

// `hook hints` MUST be a structure supports definition of arbitrary properties,
// with keys of type `string`, and values of type `boolean | string | number | datetime | structure`..
func TestRequirement_4_2_1(t *testing.T) {
	tpe := reflect.TypeFor[map[string]any]()
	if tpe.Kind() != reflect.Map {
		t.Fatalf("expected HookHints kind to be map, got %s", tpe.Kind())
	}
	if tpe.Key().Kind() != reflect.String {
		t.Errorf("expected HookHints key to be string, got %s", tpe.Key().Kind())
	}
	if tpe.Elem().Kind() != reflect.Interface {
		t.Errorf("expected HookHints element to be any, got %s", tpe.Elem().Kind())
	}
}

// Condition: `Hook hints` MUST be immutable.
func TestRequirement_4_2_2_1(t *testing.T) {
	hookHints := new(HookHints)

	metaValue := reflect.ValueOf(hookHints).Elem()

	fieldName := "mapOfHints"
	field := metaValue.FieldByName(fieldName)
	if !field.IsValid() {
		t.Errorf("field %s doesn't exist in the HookHints struct", fieldName)
	}

	caser := cases.Title(language.English)
	if caser.String(fieldName) == fieldName {
		t.Errorf("field %s is uppercased and therefore mutable", fieldName)
	}

	// The unexported field only keeps the reference from being reachable outside
	// the package. The caller still holds the map it passed in, so the hints are
	// only immutable if NewHookHints copies it.
	source := map[string]any{"foo": "bar"}
	hints := NewHookHints(source)

	source["foo"] = "baz"
	source["added"] = "after construction"

	if value := hints.Value("foo"); value != "bar" {
		t.Errorf("expected hint to be unaffected by the caller, got %v", value)
	}

	if value := hints.Value("added"); value != nil {
		t.Errorf("expected key added after construction to be absent, got %v", value)
	}
}

// Condition: The client `metadata` field in the `hook context` MUST be immutable.
func TestRequirement_4_2_2_2(t *testing.T) {
	hookCtx := new(HookContext)

	metaValue := reflect.ValueOf(hookCtx).Elem()

	fieldName := "clientMetadata"
	field := metaValue.FieldByName(fieldName)
	if !field.IsValid() {
		t.Errorf("field %s doesn't exist in the HookContext struct", fieldName)
	}

	caser := cases.Title(language.English)
	if caser.String(fieldName) == fieldName {
		t.Errorf("field %s is uppercased and therefore mutable", fieldName)
	}
}

// Condition: The provider `metadata` field in the `hook context` MUST be immutable.
func TestRequirement_4_2_2_3(t *testing.T) {
	hookCtx := new(HookContext)

	metaValue := reflect.ValueOf(hookCtx).Elem()

	fieldName := "providerMetadata"
	field := metaValue.FieldByName(fieldName)
	if !field.IsValid() {
		t.Errorf("field %s doesn't exist in the HookContext struct", fieldName)
	}

	caser := cases.Title(language.English)
	if caser.String(fieldName) == fieldName {
		t.Errorf("field %s is uppercased and therefore mutable", fieldName)
	}
}

// Requirement_4_3_1
// Hooks MUST specify at least one stage.
//
// Has no suitable test as a Hook satisfies the interface by implementing the required functions.
// We can't be sure whether the function of each hook (before, after, error, finally) is empty or not, nor do we care
// as an empty function won't affect anything.

// The `before` stage MUST run before flag resolution occurs. It accepts a `hook context` (required) and
// `hook hints` (optional) as parameters and returns either an `evaluation context` or nothing.
func TestRequirement_4_3_2(t *testing.T) {
	t.Cleanup(resetSingleton)
	ctrl := gomock.NewController(t)

	t.Run("before stage MUST run before flag resolution occurs", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		flagKey := "foo"
		defaultValue := "bar"
		evalCtx := EvaluationContext{}
		flatCtx := flattenContext(evalCtx)

		mockProvider.EXPECT().Hooks().AnyTimes()

		// assert that the Before hooks are executed prior to the flag evaluation
		mockProvider.EXPECT().StringEvaluation(gomock.Any(), flagKey, defaultValue, flatCtx).
			After(mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()))
		mockHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err != nil {
			t.Errorf("unexpected err: %v", err)
		}
	})

	t.Run("function signature", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)

		type requirement interface {
			Before(ctx context.Context, hookContext HookContext, hookHints HookHints) (*EvaluationContext, error)
		}

		var hookI any = mockHook
		if _, ok := hookI.(requirement); !ok {
			t.Error("hook doesn't implement the required Before func signature")
		}
	})
}

// Any `evaluation context` returned from a `before` hook MUST be passed to subsequent `before` hooks (via `HookContext`).
func TestRequirement_4_3_3(t *testing.T) {
	t.Cleanup(resetSingleton)
	ctrl := gomock.NewController(t)

	mockProvider := NewMockFeatureProvider(ctrl)
	mockProvider.EXPECT().Metadata().AnyTimes()

	err := SetNamedProviderAndWait(t.Name(), mockProvider)
	if err != nil {
		t.Errorf("error setting up provider %v", err)
	}

	mockHook1 := NewMockHook(ctrl)
	mockHook2 := NewMockHook(ctrl)
	client := NewClient(t.Name())

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{
		attributes: map[string]any{
			"is": "a test",
		},
	}

	mockProvider.EXPECT().Hooks().AnyTimes()

	hook1Ctx := HookContext{
		flagKey:           flagKey,
		flagType:          String,
		defaultValue:      defaultValue,
		clientMetadata:    client.Metadata(),
		providerMetadata:  mockProvider.Metadata(),
		evaluationContext: evalCtx,
	}
	hook1EvalCtxResult := &EvaluationContext{targetingKey: "mockHook1"}
	mockHook1.EXPECT().Before(gomock.Any(), hook1Ctx, gomock.Any()).Return(hook1EvalCtxResult, nil)
	mockProvider.EXPECT().StringEvaluation(gomock.Any(), flagKey, defaultValue, map[string]any{
		"is":         "a test",
		TargetingKey: "mockHook1",
	})

	// assert that the evaluation context returned by the first hook is merged into the context
	// passed to the second hook, rather than replacing it
	hook2Ctx := hook1Ctx
	hook2Ctx.evaluationContext = mergeContexts(*hook1EvalCtxResult, evalCtx)
	mockHook2.EXPECT().Before(gomock.Any(), hook2Ctx, gomock.Any())

	mockHook1.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	mockHook1.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	mockHook2.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	mockHook2.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

	_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook1, mockHook2))
	if err != nil {
		t.Errorf("unexpected err: %v", err)
	}
}

// When `before` hooks have finished executing, any resulting `evaluation context` MUST be merged with the existing

// A before hook's evaluation context is merged into the accumulated one rather than replacing it,
// so each hook observes every prior hook's contribution and the provider receives the union.
func TestBeforeHooksAccumulateEvaluationContext(t *testing.T) {
	api := newAPI()
	t.Cleanup(func() { _ = api.Shutdown(context.Background()) }) //nolint:usetesting

	ctrl := gomock.NewController(t)

	mockProvider := NewMockFeatureProvider(ctrl)
	mockProvider.EXPECT().Metadata().AnyTimes()
	mockProvider.EXPECT().Hooks().AnyTimes()

	if err := api.SetProviderAndWait(t.Context(), mockProvider, WithDomain(t.Name())); err != nil {
		t.Fatalf("error setting up provider %v", err)
	}

	flagKey := "foo"
	defaultValue := "bar"

	mockHookA := NewMockHook(ctrl)
	mockHookB := NewMockHook(ctrl)

	mockHookA.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(&EvaluationContext{attributes: map[string]any{"from-hook-a": "a"}}, nil)

	var seenByHookB map[string]any
	mockHookB.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, hookCtx HookContext, _ HookHints) (*EvaluationContext, error) {
			seenByHookB = hookCtx.EvaluationContext().Attributes()
			return &EvaluationContext{attributes: map[string]any{"from-hook-b": "b"}}, nil
		})

	mockProvider.EXPECT().StringEvaluation(gomock.Any(), flagKey, defaultValue, map[string]any{
		"from-hook-a": "a",
		"from-hook-b": "b",
	})

	for _, hook := range []*MockHook{mockHookA, mockHookB} {
		hook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
		hook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	}

	_, err := api.NewClient(WithDomain(t.Name())).StringValueDetails(
		t.Context(), flagKey, defaultValue, EvaluationContext{}, WithHooks(mockHookA, mockHookB),
	)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if _, ok := seenByHookB["from-hook-a"]; !ok {
		t.Errorf("hook B did not see hook A's contribution, got %v", seenByHookB)
	}
}

// `evaluation context` in the following order:
// before-hook (highest precedence), invocation, client, api (lowest precedence).
func TestRequirement_4_3_4(t *testing.T) {
	t.Cleanup(resetSingleton)
	ctrl := gomock.NewController(t)

	mockProvider := NewMockFeatureProvider(ctrl)
	mockProvider.EXPECT().Metadata().AnyTimes()

	err := SetNamedProviderAndWait(t.Name(), mockProvider)
	if err != nil {
		t.Errorf("error setting up provider %v", err)
	}

	mockHook := NewMockHook(ctrl)
	client := NewClient(t.Name())

	apiEvalCtx := EvaluationContext{
		attributes: map[string]any{
			"key":            "api context",
			"lowestPriority": true,
		},
	}
	SetEvaluationContext(apiEvalCtx)

	clientEvalCtx := EvaluationContext{
		attributes: map[string]any{
			"key":            "client context",
			"lowestPriority": false,
			"beatsClient":    false,
		},
	}
	client.SetEvaluationContext(clientEvalCtx)

	flagKey := "foo"
	defaultValue := "bar"
	invEvalCtx := EvaluationContext{
		attributes: map[string]any{
			"key":         "invocation context",
			"on":          true,
			"beatsClient": true,
		},
	}

	mockProvider.EXPECT().Hooks().AnyTimes()

	hookEvalCtxResult := &EvaluationContext{
		attributes: map[string]any{
			"key":        "hook value",
			"multiplier": 3,
		},
	}
	mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(hookEvalCtxResult, nil)

	// assert that the EvaluationContext returned by Before hooks is merged with the invocation EvaluationContext
	expectedMergedContext := EvaluationContext{
		attributes: map[string]any{
			"key":            "hook value", // hook takes precedence
			"multiplier":     3,
			"on":             true,
			"lowestPriority": false,
			"beatsClient":    true,
		},
	}
	mockProvider.EXPECT().StringEvaluation(gomock.Any(), flagKey, defaultValue, flattenContext(expectedMergedContext))
	mockHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

	_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, invEvalCtx, WithHooks(mockHook))
	if err != nil {
		t.Errorf("unexpected err: %v", err)
	}
}

// The `after` stage MUST run after flag resolution occurs. It accepts a `hook context` (required),
// `flag evaluation details` (required) and `hook hints` (optional). It has no return value.
func TestRequirement_4_3_5(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("after hook MUST run after flag resolution occurs", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		flagKey := "foo"
		defaultValue := "bar"
		evalCtx := EvaluationContext{}
		flatCtx := flattenContext(evalCtx)

		mockProvider.EXPECT().Hooks().AnyTimes()

		mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())
		// assert that the After hooks are executed after the flag evaluation
		mockHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockProvider.EXPECT().StringEvaluation(gomock.Any(), flagKey, defaultValue, flatCtx))
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err != nil {
			t.Errorf("unexpected err: %v", err)
		}
	})

	t.Run("function signature", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)

		type requirement interface {
			After(ctx context.Context, hookContext HookContext, flagEvaluationDetails InterfaceEvaluationDetails, hookHints HookHints) error
		}

		var hookI any = mockHook
		if _, ok := hookI.(requirement); !ok {
			t.Error("hook doesn't implement the required After func signature")
		}
	})
}

// The `error` hook MUST run when errors are encountered in the `before` stage, the `after` stage or during flag
// resolution. It accepts `hook context` (required), `exception` representing what went wrong (required),
// and `hook hints` (optional). It has no return value.
func TestRequirement_4_3_6(t *testing.T) {
	ctrl := gomock.NewController(t)

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{}
	flatCtx := flattenContext(evalCtx)

	t.Run("error hook MUST run when errors are encountered in the before stage", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		mockProvider.EXPECT().Hooks().AnyTimes()

		// assert that the Error hooks are executed after the failed Before hooks
		mockHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("forced")))
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("error hook MUST run when errors are encountered during flag evaluation", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		mockProvider.EXPECT().Hooks().AnyTimes()

		mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())
		// assert that the Error hooks are executed after the failed flag evaluation
		mockHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(
				mockProvider.EXPECT().StringEvaluation(t.Context(), flagKey, defaultValue, flatCtx).
					Return(StringResolutionDetail{
						ProviderResolutionDetail: ProviderResolutionDetail{
							ResolutionError: NewGeneralResolutionError("test"),
						},
					}),
			)
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("error hook MUST run when errors are encountered during flag evaluation", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		mockProvider.EXPECT().Hooks().AnyTimes()

		mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())
		mockProvider.EXPECT().StringEvaluation(t.Context(), flagKey, defaultValue, flatCtx)
		// assert that the Error hooks are executed after the failed After hooks
		mockHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("forced")))
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("function signature", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)

		type requirement interface {
			Error(ctx context.Context, hookContext HookContext, err error, hookHints HookHints)
		}

		var hookI any = mockHook
		if _, ok := hookI.(requirement); !ok {
			t.Error("hook doesn't implement the required Error func signature")
		}
	})
}

// The `finally` hook MUST run after the `before`, `after`, and `error` stages. It accepts a `hook context` (required)
// and `hook hints` (optional). There is no return value.
func TestRequirement_4_3_7(t *testing.T) {
	ctrl := gomock.NewController(t)

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{}
	flatCtx := flattenContext(evalCtx)

	t.Run("finally hook MUST run after the before & after stages", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		mockProvider.EXPECT().Hooks().AnyTimes()

		// assert that the Finally hook runs after the Before & After stages
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()))
		mockProvider.EXPECT().StringEvaluation(t.Context(), flagKey, defaultValue, flatCtx)

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err != nil {
			t.Errorf("unexpected err: %v", err)
		}
	})

	t.Run("finally hook MUST run after the error stage", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		mockProvider.EXPECT().Hooks().AnyTimes()

		mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("forced"))
		// assert that the Finally hook runs after the Error stage
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()))

		_, err = NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("function signature", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)

		type requirement interface {
			Finally(ctx context.Context, hookContext HookContext, flagEvaluationDetails InterfaceEvaluationDetails, hookHints HookHints)
		}

		var hookI any = mockHook
		if _, ok := hookI.(requirement); !ok {
			t.Error("hook doesn't implement the required Finally func signature")
		}
	})
}

// The API, Client, Provider and invocation MUST have a method for registering hooks
func TestRequirement_4_4_1(t *testing.T) {
	t.Cleanup(resetSingleton)
	ctrl := gomock.NewController(t)

	t.Run("API MUST have a method for registering hooks", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)

		AddHooks(mockHook)
	})

	t.Run("client MUST have a method for registering hooks", func(t *testing.T) {
		mockHook := NewMockHook(ctrl)
		client := NewClient("test")
		client.AddHooks(mockHook)

		type requirement interface {
			AddHooks(hooks ...Hook)
		}

		var clientI any = client
		if _, ok := clientI.(requirement); !ok {
			t.Error("client doesn't implement the required AddHooks func signature")
		}
	})

	t.Run("provider MUST have a method for registering hooks", func(t *testing.T) {
		mockProvider := NewMockFeatureProvider(ctrl)

		type requirement interface {
			Hooks() []Hook
		}

		var providerI any = mockProvider
		if _, ok := providerI.(requirement); !ok {
			t.Error("provider doesn't implement the required Hooks retrieval func signature")
		}
	})

	t.Run("invocation MUST have a method for registering hooks", func(t *testing.T) {
		client := NewClient("test")

		// EvaluationOptions contains the hooks registered at invocation
		type requirement interface {
			BooleanValue(ctx context.Context, flag string, defaultValue bool, evalCtx EvaluationContext, options ...Option) (bool, error)
			StringValue(ctx context.Context, flag string, defaultValue string, evalCtx EvaluationContext, options ...Option) (string, error)
			FloatValue(ctx context.Context, flag string, defaultValue float64, evalCtx EvaluationContext, options ...Option) (float64, error)
			IntValue(ctx context.Context, flag string, defaultValue int64, evalCtx EvaluationContext, options ...Option) (int64, error)
			ObjectValue(ctx context.Context, flag string, defaultValue any, evalCtx EvaluationContext, options ...Option) (any, error)
			BooleanValueDetails(ctx context.Context, flag string, defaultValue bool, evalCtx EvaluationContext, options ...Option) (BooleanEvaluationDetails, error)
			StringValueDetails(ctx context.Context, flag string, defaultValue string, evalCtx EvaluationContext, options ...Option) (StringEvaluationDetails, error)
			FloatValueDetails(ctx context.Context, flag string, defaultValue float64, evalCtx EvaluationContext, options ...Option) (FloatEvaluationDetails, error)
			IntValueDetails(ctx context.Context, flag string, defaultValue int64, evalCtx EvaluationContext, options ...Option) (IntEvaluationDetails, error)
			ObjectValueDetails(ctx context.Context, flag string, defaultValue any, evalCtx EvaluationContext, options ...Option) (InterfaceEvaluationDetails, error)
		}

		var clientI any = client
		if _, ok := clientI.(requirement); !ok {
			t.Error("client doesn't implement the required func signatures containing EvaluationOptions")
		}
	})
}

// Hooks MUST be evaluated in the following order:  - before: API, Client, Invocation, Provider - after: Provider, Invocation, Client, API
// - error (if applicable): Provider, Invocation, Client, API - finally: Provider, Invocation, Client, API
func TestRequirement_4_4_2(t *testing.T) {
	ctrl := gomock.NewController(t)

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{}
	flatCtx := flattenContext(evalCtx)

	t.Run("before, after & finally hooks MUST be evaluated in the following order", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockAPIHook := NewMockHook(ctrl)
		AddHooks(mockAPIHook)
		mockClientHook := NewMockHook(ctrl)

		mockInvocationHook := NewMockHook(ctrl)
		mockProviderHook := NewMockHook(ctrl)

		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		mockProvider.EXPECT().Hooks().Return([]Hook{mockProviderHook}).Times(1)

		client := NewClient(t.Name())
		client.AddHooks(mockClientHook)

		// before: API, Client, Invocation, Provider
		mockProviderHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockInvocationHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockClientHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockAPIHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()))

		// after: Invocation, Client, API
		mockAPIHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockClientHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockInvocationHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockProviderHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()))

		// finally: Invocation, Client, API
		mockAPIHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockClientHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockInvocationHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockProviderHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()))

		mockProvider.EXPECT().StringEvaluation(t.Context(), flagKey, defaultValue, flatCtx)

		_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockInvocationHook))
		if err != nil {
			t.Errorf("unexpected err: %v", err)
		}
	})

	t.Run("error hooks MUST be evaluated in the following order", func(t *testing.T) {
		t.Cleanup(resetSingleton)

		mockAPIHook := NewMockHook(ctrl)
		AddHooks(mockAPIHook)
		mockClientHook := NewMockHook(ctrl)

		mockInvocationHook := NewMockHook(ctrl)
		mockProviderHook := NewMockHook(ctrl)

		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		client := NewClient(t.Name())
		client.AddHooks(mockClientHook)

		mockProvider.EXPECT().Hooks().Return([]Hook{mockProviderHook}).Times(1)

		mockAPIHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("forced"))

		// error: Provider, Invocation, Client, API
		mockAPIHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			After(mockClientHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockInvocationHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())).
			After(mockProviderHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()))

		mockProviderHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
		mockInvocationHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
		mockClientHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
		mockAPIHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockInvocationHook))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}

type panickingHook struct {
	UnimplementedHook
	before  error
	inError bool
	inFinal bool
	ran     *[]string
	name    string
}

func (h panickingHook) Before(context.Context, HookContext, HookHints) (*EvaluationContext, error) {
	return nil, h.before
}

func (h panickingHook) Error(context.Context, HookContext, error, HookHints) {
	*h.ran = append(*h.ran, h.name+".error")
	if h.inError {
		panic(h.name + " error hook panic")
	}
}

func (h panickingHook) Finally(context.Context, HookContext, InterfaceEvaluationDetails, HookHints) {
	*h.ran = append(*h.ran, h.name+".finally")
	if h.inFinal {
		panic(h.name + " finally hook panic")
	}
}

// Requirement_4_4_3
// If a `finally` hook abnormally terminates, evaluation MUST proceed, including the execution of any
// remaining `finally` hooks.
func TestRequirement_4_4_3(t *testing.T) {
	t.Cleanup(resetSingleton)
	if err := SetNamedProviderAndWait(t.Name(), NoopProvider{}); err != nil {
		t.Fatal(err)
	}
	var ran []string
	first := panickingHook{ran: &ran, name: "first"}
	second := panickingHook{ran: &ran, name: "second", inFinal: true}

	client := NewClient(t.Name())
	var value bool
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic escaped the evaluation: %v", r)
			}
		}()
		value, err = client.BooleanValue(t.Context(), "a-flag", true, EvaluationContext{}, WithHooks(first, second))
	}()

	if err != nil || !value {
		t.Errorf("expected the evaluation to proceed, got value %t and error %v", value, err)
	}
	if !slices.Equal(ran, []string{"second.finally", "first.finally"}) {
		t.Errorf("expected the remaining finally hook to run, hooks ran: %v", ran)
	}
}

// Requirement_4_4_4
// If an `error` hook abnormally terminates, evaluation MUST proceed, including the execution of any remaining
// `error` hooks.
func TestRequirement_4_4_4(t *testing.T) {
	t.Cleanup(resetSingleton)
	if err := SetNamedProviderAndWait(t.Name(), NoopProvider{}); err != nil {
		t.Fatal(err)
	}
	var ran []string
	first := panickingHook{ran: &ran, name: "first", before: errors.New("before hook failure")}
	second := panickingHook{ran: &ran, name: "second", inError: true}

	client := NewClient(t.Name())
	var value bool
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panic escaped the evaluation: %v", r)
			}
		}()
		value, err = client.BooleanValue(t.Context(), "a-flag", true, EvaluationContext{}, WithHooks(first, second))
	}()

	if err == nil || !value {
		t.Errorf("expected the default value and the before hook error, got value %t and error %v", value, err)
	}
	want := []string{"second.error", "first.error", "second.finally", "first.finally"}
	if !slices.Equal(ran, want) {
		t.Errorf("expected the remaining error and finally hooks to run, hooks ran: %v", ran)
	}
}

// Requirement_4_4_5
// If an error occurs in the `before` or `after` hooks, the `error` hooks MUST be invoked.
//
// Is satisfied by TestRequirement_4_3_6.

// If an error occurs during the evaluation of `before` or `after` hooks, any remaining hooks in the `before` or `after`
// stages MUST NOT be invoked.
func TestRequirement_4_4_6(t *testing.T) {
	ctrl := gomock.NewController(t)

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{}
	flatCtx := flattenContext(evalCtx)

	t.Run(
		"if an error occurs during the evaluation of before hooks, any remaining before hooks MUST NOT be invoked",
		func(t *testing.T) {
			t.Cleanup(resetSingleton)

			mockHook1 := NewMockHook(ctrl)
			mockHook2 := NewMockHook(ctrl)

			mockProvider := NewMockFeatureProvider(ctrl)
			mockProvider.EXPECT().Metadata().AnyTimes()

			err := SetNamedProviderAndWait(t.Name(), mockProvider)
			if err != nil {
				t.Errorf("error setting up provider %v", err)
			}

			client := NewClient(t.Name())

			mockProvider.EXPECT().Hooks().AnyTimes()

			mockHook1.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("forced"))
			// the lack of mockHook2.EXPECT().Before() asserts that remaining hooks aren't invoked after an error
			mockHook1.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			mockHook1.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			mockHook2.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			mockHook2.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

			_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook1, mockHook2))
			if err == nil {
				t.Error("expected error, got nil")
			}
		},
	)

	t.Run(
		"if an error occurs during the evaluation of after hooks, any remaining after hooks MUST NOT be invoked",
		func(t *testing.T) {
			t.Cleanup(resetSingleton)

			mockHook1 := NewMockHook(ctrl)
			mockHook2 := NewMockHook(ctrl)
			mockProvider := NewMockFeatureProvider(ctrl)
			mockProvider.EXPECT().Metadata().AnyTimes()

			err := SetNamedProviderAndWait(t.Name(), mockProvider)
			if err != nil {
				t.Errorf("error setting up provider %v", err)
			}

			client := NewClient(t.Name())

			mockProvider.EXPECT().Hooks().AnyTimes()

			mockHook1.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())
			mockHook2.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any())
			mockHook2.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("forced"))
			// the lack of mockHook1.EXPECT().After() asserts that remaining hooks aren't invoked after an error
			mockHook1.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			mockHook1.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			mockHook2.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			mockHook2.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

			mockProvider.EXPECT().StringEvaluation(t.Context(), flagKey, defaultValue, flatCtx)

			_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook1, mockHook2))
			if err == nil {
				t.Error("expected error, got nil")
			}
		},
	)
}

// If an error occurs in the `before` hooks, the default value MUST be returned.
func TestRequirement_4_4_7(t *testing.T) {
	t.Cleanup(resetSingleton)
	ctrl := gomock.NewController(t)

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{}

	mockHook := NewMockHook(ctrl)
	mockProvider := NewMockFeatureProvider(ctrl)
	mockProvider.EXPECT().Metadata().AnyTimes()

	err := SetNamedProviderAndWait(t.Name(), mockProvider)
	if err != nil {
		t.Errorf("error setting up provider %v", err)
	}

	mockProvider.EXPECT().Hooks().AnyTimes()

	mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("forced"))
	mockHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

	res, err := NewClient(t.Name()).StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook))
	if err == nil {
		t.Error("expected error, got nil")
	}

	if res.Value != defaultValue {
		t.Errorf("expected default value, got %s", res.Value)
	}
}

// `Flag evaluation options` MAY contain `hook hints`, a map of data to be provided to hook invocations.
func TestRequirement_4_5_1(t *testing.T) {
	evalOptions := &EvaluationOptions{}
	option := WithHookHints(NewHookHints(map[string]any{"foo": "bar"}))
	option(evalOptions)
	if evalOptions.hookHints.Value("foo") != "bar" {
		t.Error("hook hints not set to EvaluationOptions")
	}
}

// `hook hints` MUST be passed to each hook.
func TestRequirement_4_5_2(t *testing.T) {
	ctrl := gomock.NewController(t)

	flagKey := "foo"
	defaultValue := "bar"
	evalCtx := EvaluationContext{}
	flatCtx := flattenContext(evalCtx)

	t.Run("hook hints must be passed to before, after & finally hooks", func(t *testing.T) {
		t.Cleanup(resetSingleton)
		mockHook := NewMockHook(ctrl)
		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		client := NewClient(t.Name())

		mockProvider.EXPECT().Hooks().AnyTimes()

		hookHints := NewHookHints(map[string]any{"foo": "bar"})

		mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), hookHints)
		mockHook.EXPECT().After(gomock.Any(), gomock.Any(), gomock.Any(), hookHints)
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), hookHints)

		mockProvider.EXPECT().StringEvaluation(t.Context(), flagKey, defaultValue, flatCtx)

		_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook), WithHookHints(hookHints))
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("hook hints must be passed to error hooks", func(t *testing.T) {
		t.Cleanup(resetSingleton)
		mockHook := NewMockHook(ctrl)

		mockProvider := NewMockFeatureProvider(ctrl)
		mockProvider.EXPECT().Metadata().AnyTimes()

		err := SetNamedProviderAndWait(t.Name(), mockProvider)
		if err != nil {
			t.Errorf("error setting up provider %v", err)
		}

		client := NewClient(t.Name())

		// wait for initialization
		time.Sleep(200 * time.Millisecond)

		mockProvider.EXPECT().Hooks().AnyTimes()

		hookHints := NewHookHints(map[string]any{"foo": "bar"})

		mockHook.EXPECT().Before(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("forced"))
		mockHook.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), hookHints)
		mockHook.EXPECT().Finally(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

		_, err = client.StringValueDetails(t.Context(), flagKey, defaultValue, evalCtx, WithHooks(mockHook), WithHookHints(hookHints))
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}

// The hook MUST NOT alter the `hook hints` structure.
func TestRequirement_4_5_3(t *testing.T) {
	hookHints := NewHookHints(map[string]any{"foo": "bar"})

	metaValue := reflect.ValueOf(&hookHints).Elem()

	// checking that the HookHints struct has an unexported field containing the map of hints is enough
	// to assert that the map cannot be altered
	fieldName := "mapOfHints"
	field := metaValue.FieldByName(fieldName)

	if !field.IsValid() {
		t.Errorf("field %s doesn't exist in the HookHints struct", fieldName)
	}

	if hookHints.Value("foo") != hookHints.mapOfHints["foo"] {
		t.Errorf("expected to retrieve the hint from the underlying map")
	}
}
