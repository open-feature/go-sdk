package e2e_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

func TestContextMerging(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	suite := godog.TestSuite{
		Name:                "contextMerging.feature",
		ScenarioInitializer: initializeContextMergingScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"../spec/specification/assets/gherkin/contextMerging.feature"},
			Strict: true,
			// Testing instance that will run subtests.
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run context merging tests")
	}
}

func initializeContextMergingScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a stable provider with retrievable context is registered$`, aStableProviderWithRetrievableContext)
	ctx.Step(`^A context entry with key "([^"]*)" and value "([^"]*)" is added to the "([^"]*)" level$`, aContextEntryIsAddedToLevel)
	ctx.Step(`^A table with levels of increasing precedence$`, aTableWithLevelsOfIncreasingPrecedence)
	ctx.Step(`^Context entries for each level from API level down to the "([^"]*)" level, with key "([^"]*)" and value "([^"]*)"$`, contextEntriesForEachLevelDownTo)
	ctx.Step(`^Some flag was evaluated$`, someFlagWasEvaluated)
	ctx.Step(`^The merged context contains an entry with key "([^"]*)" and value "([^"]*)"$`, theMergedContextContainsEntry)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		openfeature.SetEvaluationContext(openfeature.EvaluationContext{})
		return ctx, nil
	})
}

type contextMergingKey struct{}

type contextMergingState struct {
	provider *contextCapturingProvider
	client   *openfeature.Client
	levels   map[string]openfeature.EvaluationContext
	table    []string
	hook     *beforeHookAddingContext
}

type contextCapturingProvider struct {
	mu          sync.Mutex
	lastContext openfeature.FlattenedContext
}

func (p *contextCapturingProvider) record(flatCtx openfeature.FlattenedContext) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastContext = maps.Clone(flatCtx)
}

func (p *contextCapturingProvider) context() openfeature.FlattenedContext {
	p.mu.Lock()
	defer p.mu.Unlock()
	return maps.Clone(p.lastContext)
}

func (p *contextCapturingProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: "ContextCapturingProvider"}
}

func (p *contextCapturingProvider) BooleanEvaluation(_ context.Context, _ string, defaultValue bool, flatCtx openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	p.record(flatCtx)
	return openfeature.BoolResolutionDetail{
		Value:                    defaultValue,
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (p *contextCapturingProvider) StringEvaluation(_ context.Context, _ string, defaultValue string, flatCtx openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	p.record(flatCtx)
	return openfeature.StringResolutionDetail{
		Value:                    defaultValue,
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (p *contextCapturingProvider) FloatEvaluation(_ context.Context, _ string, defaultValue float64, flatCtx openfeature.FlattenedContext) openfeature.FloatResolutionDetail {
	p.record(flatCtx)
	return openfeature.FloatResolutionDetail{
		Value:                    defaultValue,
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (p *contextCapturingProvider) IntEvaluation(_ context.Context, _ string, defaultValue int64, flatCtx openfeature.FlattenedContext) openfeature.IntResolutionDetail {
	p.record(flatCtx)
	return openfeature.IntResolutionDetail{
		Value:                    defaultValue,
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (p *contextCapturingProvider) ObjectEvaluation(_ context.Context, _ string, defaultValue any, flatCtx openfeature.FlattenedContext) openfeature.InterfaceResolutionDetail {
	p.record(flatCtx)
	return openfeature.InterfaceResolutionDetail{
		Value:                    defaultValue,
		ProviderResolutionDetail: openfeature.ProviderResolutionDetail{Reason: openfeature.StaticReason},
	}
}

func (p *contextCapturingProvider) Hooks() []openfeature.Hook {
	return nil
}

// beforeHookAddingContext contributes its evaluator's context at the
// "Before Hooks" level, the highest precedence level.
type beforeHookAddingContext struct {
	openfeature.UnimplementedHook
	evalCtx openfeature.EvaluationContext
}

func (h *beforeHookAddingContext) Before(ctx context.Context, _ openfeature.HookContext, _ openfeature.HookHints) (*openfeature.EvaluationContext, error) {
	if len(h.evalCtx.Attributes()) == 0 {
		return nil, nil
	}
	return &h.evalCtx, nil
}

func contextMergingStateFromContext(ctx context.Context) (*contextMergingState, error) {
	state, ok := ctx.Value(contextMergingKey{}).(*contextMergingState)
	if !ok {
		return nil, errors.New("no context merging scenario state found")
	}
	return state, nil
}

func aStableProviderWithRetrievableContext(ctx context.Context) (context.Context, error) {
	provider := &contextCapturingProvider{}
	hook := &beforeHookAddingContext{}
	client := openfeature.NewClient("context-merging-test")
	client.AddHooks(hook)

	if err := openfeature.SetNamedProviderAndWait("context-merging-test", provider); err != nil {
		return ctx, fmt.Errorf("register provider: %w", err)
	}

	state := &contextMergingState{
		provider: provider,
		client:   client,
		levels:   map[string]openfeature.EvaluationContext{},
		hook:     hook,
	}
	return context.WithValue(ctx, contextMergingKey{}, state), nil
}

func addAttribute(evalCtx openfeature.EvaluationContext, key, value string) openfeature.EvaluationContext {
	attrs := evalCtx.Attributes()
	attrs[key] = value
	return openfeature.NewEvaluationContext(evalCtx.TargetingKey(), attrs)
}

func aContextEntryIsAddedToLevel(ctx context.Context, key, value, level string) (context.Context, error) {
	state, err := contextMergingStateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	switch level {
	case "API", "Transaction", "Client", "Invocation":
		state.levels[level] = addAttribute(state.levels[level], key, value)
	case "Before Hooks":
		state.hook.evalCtx = addAttribute(state.hook.evalCtx, key, value)
	default:
		return ctx, fmt.Errorf("unsupported context level %q", level)
	}
	return ctx, nil
}

func aTableWithLevelsOfIncreasingPrecedence(ctx context.Context, table *godog.Table) (context.Context, error) {
	state, err := contextMergingStateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	levels := make([]string, 0, len(table.Rows))
	for _, row := range table.Rows {
		if len(row.Cells) != 1 {
			return ctx, fmt.Errorf("expected 1 column, got %d", len(row.Cells))
		}
		levels = append(levels, row.Cells[0].Value)
	}
	state.table = levels
	return ctx, nil
}

func contextEntriesForEachLevelDownTo(ctx context.Context, targetLevel, key, value string) (context.Context, error) {
	state, err := contextMergingStateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	found := false
	for _, level := range state.table {
		// Lower levels get their own value, so a wrong merge order is caught.
		entry := level
		if level == targetLevel {
			entry = value
		}
		if _, err := aContextEntryIsAddedToLevel(ctx, key, entry, level); err != nil {
			return ctx, err
		}
		if level == targetLevel {
			found = true
			break
		}
	}
	if !found {
		return ctx, fmt.Errorf("level %q not found in precedence table %v", targetLevel, state.table)
	}
	return ctx, nil
}

func someFlagWasEvaluated(ctx context.Context) (context.Context, error) {
	state, err := contextMergingStateFromContext(ctx)
	if err != nil {
		return ctx, err
	}

	openfeature.SetEvaluationContext(state.levels["API"])
	state.client.SetEvaluationContext(state.levels["Client"])

	evalCtx := ctx
	if tc := state.levels["Transaction"]; len(tc.Attributes()) > 0 || tc.TargetingKey() != "" {
		evalCtx = openfeature.ContextWithEvaluationContext(evalCtx, tc)
	}

	if _, err := state.client.StringValue(evalCtx, "some-flag", "default", state.levels["Invocation"]); err != nil {
		return ctx, fmt.Errorf("evaluate flag: %w", err)
	}
	return ctx, nil
}

func theMergedContextContainsEntry(ctx context.Context, key, expected string) error {
	state, err := contextMergingStateFromContext(ctx)
	if err != nil {
		return err
	}
	merged := state.provider.context()
	got, ok := merged[key]
	if !ok {
		return fmt.Errorf("merged context does not contain key %q (got %v)", key, merged)
	}
	if got != expected {
		return fmt.Errorf("expected merged context entry %q to be %q, got %v", key, expected, got)
	}
	return nil
}
