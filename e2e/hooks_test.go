package e2e_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

func TestHooks(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	suite := godog.TestSuite{
		Name:                "hooks.feature",
		ScenarioInitializer: initializeHooksScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"../spec/specification/assets/gherkin/hooks.feature"},
			Strict: true,
			// Testing instance that will run subtests.
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run hooks tests")
	}
}

func initializeHooksScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a stable provider$`, aStableProvider)
	ctx.Step(`^a client with added hook$`, aClientWithAddedHook)
	ctx.Step(`^a boolean-flag with key "([^"]*)" and a fallback value "([^"]*)"$`, aBooleanFlagWithKeyAndFallback)
	ctx.Step(`^a string-flag with key "([^"]*)" and a fallback value "([^"]*)"$`, aStringFlagWithKeyAndFallback)
	ctx.Step(`^the flag was evaluated with details$`, theFlagWasEvaluatedWithDetails)
	ctx.Step(`^the "([^"]*)" hook should have been executed$`, theHookShouldHaveBeenExecuted)
	ctx.Step(`^the "after, finally" hooks should be called with evaluation details$`, theAfterAndFinallyHooksShouldBeCalledWithDetails)
	ctx.Step(`^the "finally" hooks should be called with evaluation details$`, theFinallyHooksShouldBeCalledWithDetails)
}

type hooksTestKey struct{}

type hooksScenarioState struct {
	hook       *recordingHook
	client     *openfeature.Client
	flagKey    string
	flagType   string
	defaultVal any
}

type recordingHook struct {
	openfeature.UnimplementedHook

	mu            sync.Mutex
	beforeCount   int
	errorCount    int
	afterDetails  []openfeature.InterfaceEvaluationDetails
	finallyDetail []openfeature.InterfaceEvaluationDetails
}

func (h *recordingHook) Before(ctx context.Context, _ openfeature.HookContext, _ openfeature.HookHints) (*openfeature.EvaluationContext, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.beforeCount++
	return nil, nil
}

func (h *recordingHook) After(_ context.Context, _ openfeature.HookContext, details openfeature.InterfaceEvaluationDetails, _ openfeature.HookHints) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.afterDetails = append(h.afterDetails, details)
	return nil
}

func (h *recordingHook) Error(_ context.Context, _ openfeature.HookContext, _ error, _ openfeature.HookHints) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.errorCount++
}

func (h *recordingHook) Finally(_ context.Context, _ openfeature.HookContext, details openfeature.InterfaceEvaluationDetails, _ openfeature.HookHints) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.finallyDetail = append(h.finallyDetail, details)
}

func stateFromContext(ctx context.Context) (*hooksScenarioState, error) {
	state, ok := ctx.Value(hooksTestKey{}).(*hooksScenarioState)
	if !ok {
		return nil, errors.New("no hooks scenario state found")
	}
	return state, nil
}

func aClientWithAddedHook(ctx context.Context) (context.Context, error) {
	hook := &recordingHook{}
	// Match the domain registered by the shared "a stable provider" step.
	client := openfeature.NewClient("evaluation-test")
	client.AddHooks(hook)
	return context.WithValue(ctx, hooksTestKey{}, &hooksScenarioState{hook: hook, client: client}), nil
}

func aBooleanFlagWithKeyAndFallback(ctx context.Context, flagKey, fallback string) (context.Context, error) {
	state, err := stateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	defaultValue, err := strconv.ParseBool(fallback)
	if err != nil {
		return ctx, errors.New("fallback value must be of type bool")
	}
	state.flagKey = flagKey
	state.flagType = "boolean"
	state.defaultVal = defaultValue
	return ctx, nil
}

func aStringFlagWithKeyAndFallback(ctx context.Context, flagKey, fallback string) (context.Context, error) {
	state, err := stateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	state.flagKey = flagKey
	state.flagType = "string"
	state.defaultVal = fallback
	return ctx, nil
}

func theFlagWasEvaluatedWithDetails(ctx context.Context) (context.Context, error) {
	state, err := stateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	// Evaluation errors are reported through the evaluation details and are
	// asserted by the subsequent then steps.
	switch state.flagType {
	case "boolean":
		_, _ = state.client.BooleanValueDetails(ctx, state.flagKey, state.defaultVal.(bool), openfeature.EvaluationContext{})
	case "string":
		_, _ = state.client.StringValueDetails(ctx, state.flagKey, state.defaultVal.(string), openfeature.EvaluationContext{})
	default:
		return ctx, fmt.Errorf("unsupported flag type %q", state.flagType)
	}
	return ctx, nil
}

func theHookShouldHaveBeenExecuted(ctx context.Context, hookName string) error {
	state, err := stateFromContext(ctx)
	if err != nil {
		return err
	}
	state.hook.mu.Lock()
	defer state.hook.mu.Unlock()
	var count int
	switch hookName {
	case "before":
		count = state.hook.beforeCount
	case "after":
		count = len(state.hook.afterDetails)
	case "error":
		count = state.hook.errorCount
	case "finally":
		count = len(state.hook.finallyDetail)
	default:
		return fmt.Errorf("unsupported hook name %q", hookName)
	}
	if count != 1 {
		return fmt.Errorf("expected %q hook to be executed once, got %d", hookName, count)
	}
	return nil
}

func theAfterAndFinallyHooksShouldBeCalledWithDetails(ctx context.Context, table *godog.Table) error {
	state, err := stateFromContext(ctx)
	if err != nil {
		return err
	}
	state.hook.mu.Lock()
	after := append([]openfeature.InterfaceEvaluationDetails(nil), state.hook.afterDetails...)
	finally := append([]openfeature.InterfaceEvaluationDetails(nil), state.hook.finallyDetail...)
	state.hook.mu.Unlock()
	if len(after) != 1 {
		return fmt.Errorf("expected after hook to be called once, got %d", len(after))
	}
	if len(finally) != 1 {
		return fmt.Errorf("expected finally hook to be called once, got %d", len(finally))
	}
	for _, details := range after {
		if err := checkDetailsTable(details, table); err != nil {
			return fmt.Errorf("after hook details: %w", err)
		}
	}
	for _, details := range finally {
		if err := checkDetailsTable(details, table); err != nil {
			return fmt.Errorf("finally hook details: %w", err)
		}
	}
	return nil
}

func theFinallyHooksShouldBeCalledWithDetails(ctx context.Context, table *godog.Table) error {
	state, err := stateFromContext(ctx)
	if err != nil {
		return err
	}
	state.hook.mu.Lock()
	finally := append([]openfeature.InterfaceEvaluationDetails(nil), state.hook.finallyDetail...)
	state.hook.mu.Unlock()
	if len(finally) != 1 {
		return fmt.Errorf("expected finally hook to be called once, got %d", len(finally))
	}
	for _, details := range finally {
		if err := checkDetailsTable(details, table); err != nil {
			return err
		}
	}
	return nil
}

func checkDetailsTable(details openfeature.InterfaceEvaluationDetails, table *godog.Table) error {
	if len(table.Rows) < 1 {
		return errors.New("empty details table")
	}
	for _, row := range table.Rows[1:] {
		if len(row.Cells) != 3 {
			return fmt.Errorf("expected 3 columns, got %d", len(row.Cells))
		}
		dataType := row.Cells[0].Value
		key := row.Cells[1].Value
		expected := row.Cells[2].Value

		var actual any
		switch key {
		case "flag_key":
			actual = details.FlagKey
		case "value":
			actual = details.Value
		case "variant":
			actual = details.Variant
		case "reason":
			actual = string(details.Reason)
		case "error_code":
			actual = string(details.ErrorCode)
		default:
			return fmt.Errorf("unsupported detail key %q", key)
		}

		if err := compareDetailValue(key, dataType, expected, actual); err != nil {
			return err
		}
	}
	return nil
}

func compareDetailValue(key, dataType, expected string, actual any) error {
	if expected == "null" {
		if actual == nil {
			return nil
		}
		if v, ok := actual.(string); ok && v == "" {
			switch key {
			case "variant", "reason", "error_code":
				return nil
			}
		}
		return fmt.Errorf("expected %s to be null, got %v", key, actual)
	}

	switch dataType {
	case "boolean":
		want, err := strconv.ParseBool(expected)
		if err != nil {
			return fmt.Errorf("invalid boolean expectation %q", expected)
		}
		got, ok := actual.(bool)
		if !ok {
			return fmt.Errorf("expected %s to be a boolean, got %T", key, actual)
		}
		if got != want {
			return fmt.Errorf("expected %s to be %t, got %t", key, want, got)
		}
	case "string":
		got, ok := actual.(string)
		if !ok {
			return fmt.Errorf("expected %s to be a string, got %T", key, actual)
		}
		if got != expected {
			return fmt.Errorf("expected %s to be %q, got %q", key, expected, got)
		}
	default:
		return fmt.Errorf("unsupported data type %q", dataType)
	}
	return nil
}
