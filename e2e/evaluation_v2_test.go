package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

const evaluationV2Domain = "evaluation-v2-test"

func TestEvaluationV2(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	suite := godog.TestSuite{
		Name:                "evaluation_v2.feature",
		ScenarioInitializer: initializeEvaluationV2Scenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"../spec/specification/assets/gherkin/evaluation_v2.feature"},
			Strict: true,
			// Testing instance that will run subtests.
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run evaluation v2 tests")
	}
}

func initializeEvaluationV2Scenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a stable provider$`, v2StableProvider)
	ctx.Step(`^a not ready provider$`, v2NotReadyProvider)
	ctx.Step(`^a error provider$`, v2ErrorProvider)
	ctx.Step(`^a fatal provider$`, v2FatalProvider)
	ctx.Step(`^a stale provider$`, v2StaleProvider)
	ctx.Step(`^a ([A-Za-z]+)-flag with key "([^"]*)" and a fallback value "(.*)"$`, v2TypedFlag)
	ctx.Step(`^a context containing a key "([^"]*)", with type "([^"]*)" and with value "([^"]*)"$`, v2ContextEntry)
	ctx.Step(`^a context containing a key "([^"]*)" with null value$`, v2NullContextEntry)
	ctx.Step(`^an evaluation context with modifiable data$`, v2ModifiableContext)
	ctx.Step(`^evaluation options containing specific hooks$`, v2EvaluationOptionsWithHooks)
	ctx.Step(`^the flag was evaluated with details$`, v2Evaluate)
	ctx.Step(`^the flag was evaluated with details asynchronously$`, v2EvaluateAsync)
	ctx.Step(`^the flag was evaluated with details using the evaluation options$`, v2EvaluateWithOptions)
	ctx.Step(`^the resolved details value should be "(.*)"$`, v2ResolvedDetailsValue)
	ctx.Step(`^the reason should be "([^"]*)"$`, v2Reason)
	ctx.Step(`^the error-code should be "([^"]*)"$`, v2ErrorCode)
	ctx.Step(`^the flag key should be "([^"]*)"$`, v2FlagKey)
	ctx.Step(`^the variant should be "([^"]*)"$`, v2Variant)
	ctx.Step(`^the resolved metadata should contain$`, v2MetadataContains)
	ctx.Step(`^the specified hooks should execute during evaluation$`, v2HooksExecuted)
	ctx.Step(`^the hook order should be maintained$`, v2HookOrder)
	ctx.Step(`^the provider status should be "([^"]*)"$`, v2ProviderStatus)
	ctx.Step(`^the evaluation should complete without blocking$`, v2AsyncCompleted)
	ctx.Step(`^the original evaluation context should remain unmodified$`, v2OriginalContextUnmodified)
	ctx.Step(`^the evaluation details should be immutable$`, v2DetailsImmutable)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if state, err := v2StateFromContext(ctx); err == nil && state.cleanup != nil {
			state.cleanup()
			state.cleanup = nil
		}
		return ctx, nil
	})
}

type evaluationV2Key struct{}

type evaluationV2State struct {
	client  *openfeature.Client
	cleanup func()

	flagKey      string
	flagType     string
	defaultValue any
	evalContext  openfeature.EvaluationContext
	options      []openfeature.Option

	details openfeature.InterfaceEvaluationDetails
	evalErr error

	asyncCompleted bool
	optionsHooks   *orderedHookRecorder

	modifiableAttrs map[string]any
	evalCtxSnapshot map[string]any
	detailsSnapshot openfeature.InterfaceEvaluationDetails
}

func v2StateFromContext(ctx context.Context) (*evaluationV2State, error) {
	state, ok := ctx.Value(evaluationV2Key{}).(*evaluationV2State)
	if !ok {
		return nil, errors.New("no evaluation v2 scenario state found")
	}
	return state, nil
}

func getOrCreateV2State(ctx context.Context) (*evaluationV2State, context.Context) {
	if state, err := v2StateFromContext(ctx); err == nil {
		return state, ctx
	}
	state := &evaluationV2State{}
	return state, context.WithValue(ctx, evaluationV2Key{}, state)
}

// cacheOnRepeatProvider wraps the in-memory provider and reports the CACHED
// reason on repeated evaluations of the same flag.
type cacheOnRepeatProvider struct {
	inner  *memprovider.InMemoryProvider
	mu     sync.Mutex
	counts map[string]int
}

func newCacheOnRepeatProvider(flags map[string]memprovider.InMemoryFlag) *cacheOnRepeatProvider {
	return &cacheOnRepeatProvider{
		inner:  memprovider.NewInMemoryProvider(flags),
		counts: map[string]int{},
	}
}

func (p *cacheOnRepeatProvider) isRepeat(flag string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.counts[flag]++
	return p.counts[flag] > 1
}

func (p *cacheOnRepeatProvider) Metadata() openfeature.Metadata {
	return p.inner.Metadata()
}

func (p *cacheOnRepeatProvider) BooleanEvaluation(ctx context.Context, flag string, defaultValue bool, flatCtx openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	d := p.inner.BooleanEvaluation(ctx, flag, defaultValue, flatCtx)
	if p.isRepeat(flag) {
		d.Reason = openfeature.CachedReason
	}
	return d
}

func (p *cacheOnRepeatProvider) StringEvaluation(ctx context.Context, flag string, defaultValue string, flatCtx openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	d := p.inner.StringEvaluation(ctx, flag, defaultValue, flatCtx)
	if p.isRepeat(flag) {
		d.Reason = openfeature.CachedReason
	}
	return d
}

func (p *cacheOnRepeatProvider) FloatEvaluation(ctx context.Context, flag string, defaultValue float64, flatCtx openfeature.FlattenedContext) openfeature.FloatResolutionDetail {
	d := p.inner.FloatEvaluation(ctx, flag, defaultValue, flatCtx)
	if p.isRepeat(flag) {
		d.Reason = openfeature.CachedReason
	}
	return d
}

func (p *cacheOnRepeatProvider) IntEvaluation(ctx context.Context, flag string, defaultValue int64, flatCtx openfeature.FlattenedContext) openfeature.IntResolutionDetail {
	d := p.inner.IntEvaluation(ctx, flag, defaultValue, flatCtx)
	if p.isRepeat(flag) {
		d.Reason = openfeature.CachedReason
	}
	return d
}

func (p *cacheOnRepeatProvider) ObjectEvaluation(ctx context.Context, flag string, defaultValue any, flatCtx openfeature.FlattenedContext) openfeature.InterfaceResolutionDetail {
	d := p.inner.ObjectEvaluation(ctx, flag, defaultValue, flatCtx)
	if d.Error() == nil && !isStructuredObject(d.Value) {
		return openfeature.InterfaceResolutionDetail{
			Value: defaultValue,
			ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
				Reason:          openfeature.ErrorReason,
				ResolutionError: openfeature.NewTypeMismatchResolutionError("incorrect type association"),
				FlagMetadata:    d.FlagMetadata,
			},
		}
	}
	if p.isRepeat(flag) {
		d.Reason = openfeature.CachedReason
	}
	return d
}

func isStructuredObject(value any) bool {
	if value == nil {
		return false
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		return true
	default:
		return false
	}
}

func (p *cacheOnRepeatProvider) Hooks() []openfeature.Hook {
	return p.inner.Hooks()
}

type blockingInitProvider struct {
	openfeature.NoopProvider
	release chan struct{}
	done    chan struct{}
	once    sync.Once
}

func (p *blockingInitProvider) Init(openfeature.EvaluationContext) error {
	defer close(p.done)
	<-p.release
	return nil
}

func (p *blockingInitProvider) Shutdown() {
	p.once.Do(func() { close(p.release) })
}

type initErrorProvider struct {
	openfeature.NoopProvider
	err error
}

func (p *initErrorProvider) Init(openfeature.EvaluationContext) error {
	return p.err
}

func (p *initErrorProvider) Shutdown() {}

type staleEventProvider struct {
	openfeature.NoopProvider
	ch   chan openfeature.Event
	once sync.Once
}

func (p *staleEventProvider) Init(openfeature.EvaluationContext) error {
	return nil
}

func (p *staleEventProvider) Shutdown() {
	p.once.Do(func() { close(p.ch) })
}

func (p *staleEventProvider) EventChannel() <-chan openfeature.Event {
	return p.ch
}

func v2StableProvider(ctx context.Context) (context.Context, error) {
	state, ctx := getOrCreateV2State(ctx)
	provider := newCacheOnRepeatProvider(memoryFlags)
	if err := openfeature.SetNamedProviderAndWait(evaluationV2Domain, provider); err != nil {
		return ctx, fmt.Errorf("register stable provider: %w", err)
	}
	state.client = openfeature.NewClient(evaluationV2Domain)
	state.cleanup = nil
	return ctx, nil
}

func v2NotReadyProvider(ctx context.Context) (context.Context, error) {
	state, ctx := getOrCreateV2State(ctx)
	provider := &blockingInitProvider{
		release: make(chan struct{}),
		done:    make(chan struct{}),
	}
	if err := openfeature.SetNamedProvider(evaluationV2Domain, provider); err != nil {
		return ctx, fmt.Errorf("register not ready provider: %w", err)
	}
	state.client = openfeature.NewClient(evaluationV2Domain)
	state.cleanup = func() {
		provider.Shutdown()
		<-provider.done
	}
	return ctx, nil
}

func v2ErrorProvider(ctx context.Context) (context.Context, error) {
	state, ctx := getOrCreateV2State(ctx)
	provider := &initErrorProvider{err: errors.New("provider initialization failed")}
	_ = openfeature.SetNamedProviderAndWait(evaluationV2Domain, provider)
	state.client = openfeature.NewClient(evaluationV2Domain)
	state.cleanup = nil
	return ctx, nil
}

func v2FatalProvider(ctx context.Context) (context.Context, error) {
	state, ctx := getOrCreateV2State(ctx)
	provider := &initErrorProvider{
		err: &openfeature.ProviderInitError{
			ErrorCode: openfeature.ProviderFatalCode,
			Message:   "fatal provider initialization failure",
		},
	}
	_ = openfeature.SetNamedProviderAndWait(evaluationV2Domain, provider)
	state.client = openfeature.NewClient(evaluationV2Domain)
	state.cleanup = nil
	return ctx, nil
}

func v2StaleProvider(ctx context.Context) (context.Context, error) {
	state, ctx := getOrCreateV2State(ctx)
	provider := &staleEventProvider{ch: make(chan openfeature.Event, 1)}
	if err := openfeature.SetNamedProviderAndWait(evaluationV2Domain, provider); err != nil {
		return ctx, fmt.Errorf("register stale provider: %w", err)
	}
	state.client = openfeature.NewClient(evaluationV2Domain)
	provider.ch <- openfeature.Event{EventType: openfeature.ProviderStale}

	deadline := time.Now().Add(2 * time.Second)
	for state.client.State() != openfeature.StaleState {
		if time.Now().After(deadline) {
			return ctx, fmt.Errorf("expected provider to become STALE, got %s", state.client.State())
		}
		time.Sleep(5 * time.Millisecond)
	}
	state.cleanup = provider.Shutdown
	return ctx, nil
}

func v2TypedFlag(ctx context.Context, flagType, flagKey, fallback string) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	state.flagKey = flagKey
	state.flagType = flagType

	switch flagType {
	case "Boolean":
		v, err := strconv.ParseBool(fallback)
		if err != nil {
			return ctx, errors.New("fallback value must be of type bool")
		}
		state.defaultValue = v
	case "String":
		state.defaultValue = fallback
	case "Integer":
		v, err := strconv.ParseInt(fallback, 10, 64)
		if err != nil {
			return ctx, errors.New("fallback value must be of type int64")
		}
		state.defaultValue = v
	case "Float":
		v, err := strconv.ParseFloat(fallback, 64)
		if err != nil {
			return ctx, errors.New("fallback value must be of type float64")
		}
		state.defaultValue = v
	case "Object":
		v, err := parseJSONValue(fallback)
		if err != nil {
			return ctx, fmt.Errorf("fallback value must be valid JSON object: %w", err)
		}
		state.defaultValue = v
	default:
		return ctx, fmt.Errorf("unsupported flag type %q", flagType)
	}
	return ctx, nil
}

func parseJSONValue(raw string) (any, error) {
	normalized := strings.ReplaceAll(raw, `\"`, `"`)
	var value any
	if err := json.Unmarshal([]byte(normalized), &value); err != nil {
		return nil, err
	}
	return value, nil
}

func addEvalCtxAttribute(evalCtx openfeature.EvaluationContext, key string, value any) openfeature.EvaluationContext {
	attrs := evalCtx.Attributes()
	attrs[key] = value
	return openfeature.NewEvaluationContext(evalCtx.TargetingKey(), attrs)
}

func v2ContextEntry(ctx context.Context, key, valueType, rawValue string) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}

	var value any
	switch valueType {
	case "String":
		value = rawValue
	case "Integer":
		v, err := strconv.ParseInt(rawValue, 10, 64)
		if err != nil {
			return ctx, fmt.Errorf("invalid integer context value %q", rawValue)
		}
		value = v
	case "Float":
		v, err := strconv.ParseFloat(rawValue, 64)
		if err != nil {
			return ctx, fmt.Errorf("invalid float context value %q", rawValue)
		}
		value = v
	case "Boolean":
		v, err := strconv.ParseBool(rawValue)
		if err != nil {
			return ctx, fmt.Errorf("invalid boolean context value %q", rawValue)
		}
		value = v
	default:
		return ctx, fmt.Errorf("unsupported context value type %q", valueType)
	}

	state.evalContext = addEvalCtxAttribute(state.evalContext, key, value)
	return ctx, nil
}

func v2NullContextEntry(ctx context.Context, key string) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	state.evalContext = addEvalCtxAttribute(state.evalContext, key, nil)
	return ctx, nil
}

func v2ModifiableContext(ctx context.Context) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	attrs := map[string]any{"modifiable": "original"}
	state.modifiableAttrs = attrs
	state.evalContext = openfeature.NewEvaluationContext("", attrs)
	state.evalCtxSnapshot = maps.Clone(attrs)
	return ctx, nil
}

type orderedHookRecorder struct {
	mu     sync.Mutex
	events []string
}

func (r *orderedHookRecorder) add(event string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

func (r *orderedHookRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.events...)
}

type orderedHook struct {
	openfeature.UnimplementedHook
	name     string
	recorder *orderedHookRecorder
}

func (h *orderedHook) Before(ctx context.Context, _ openfeature.HookContext, _ openfeature.HookHints) (*openfeature.EvaluationContext, error) {
	h.recorder.add(h.name + ":before")
	return nil, nil
}

func (h *orderedHook) After(_ context.Context, _ openfeature.HookContext, _ openfeature.InterfaceEvaluationDetails, _ openfeature.HookHints) error {
	h.recorder.add(h.name + ":after")
	return nil
}

func (h *orderedHook) Error(_ context.Context, _ openfeature.HookContext, _ error, _ openfeature.HookHints) {
	h.recorder.add(h.name + ":error")
}

func (h *orderedHook) Finally(_ context.Context, _ openfeature.HookContext, _ openfeature.InterfaceEvaluationDetails, _ openfeature.HookHints) {
	h.recorder.add(h.name + ":finally")
}

func v2EvaluationOptionsWithHooks(ctx context.Context) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	recorder := &orderedHookRecorder{}
	state.optionsHooks = recorder
	state.options = []openfeature.Option{
		openfeature.WithHooks(
			&orderedHook{name: "first", recorder: recorder},
			&orderedHook{name: "second", recorder: recorder},
		),
	}
	return ctx, nil
}

func evaluateV2Details(ctx context.Context, state *evaluationV2State, options ...openfeature.Option) (openfeature.InterfaceEvaluationDetails, error) {
	switch state.flagType {
	case "Boolean":
		d, err := state.client.BooleanValueDetails(ctx, state.flagKey, state.defaultValue.(bool), state.evalContext, options...)
		return openfeature.InterfaceEvaluationDetails{Value: d.Value, EvaluationDetails: d.EvaluationDetails}, err
	case "String":
		d, err := state.client.StringValueDetails(ctx, state.flagKey, state.defaultValue.(string), state.evalContext, options...)
		return openfeature.InterfaceEvaluationDetails{Value: d.Value, EvaluationDetails: d.EvaluationDetails}, err
	case "Integer":
		d, err := state.client.IntValueDetails(ctx, state.flagKey, state.defaultValue.(int64), state.evalContext, options...)
		return openfeature.InterfaceEvaluationDetails{Value: d.Value, EvaluationDetails: d.EvaluationDetails}, err
	case "Float":
		d, err := state.client.FloatValueDetails(ctx, state.flagKey, state.defaultValue.(float64), state.evalContext, options...)
		return openfeature.InterfaceEvaluationDetails{Value: d.Value, EvaluationDetails: d.EvaluationDetails}, err
	case "Object":
		d, err := state.client.ObjectValueDetails(ctx, state.flagKey, state.defaultValue, state.evalContext, options...)
		return d, err
	default:
		return openfeature.InterfaceEvaluationDetails{}, fmt.Errorf("unsupported flag type %q", state.flagType)
	}
}

func v2Evaluate(ctx context.Context) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	state.details, state.evalErr = evaluateV2Details(ctx, state)
	state.detailsSnapshot = state.details
	return ctx, nil
}

func v2EvaluateWithOptions(ctx context.Context) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	state.details, state.evalErr = evaluateV2Details(ctx, state, state.options...)
	return ctx, nil
}

func v2EvaluateAsync(ctx context.Context) (context.Context, error) {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return ctx, err
	}
	type result struct {
		details openfeature.InterfaceEvaluationDetails
		err     error
	}
	ch := make(chan result, 1)
	go func() {
		details, evalErr := evaluateV2Details(ctx, state)
		ch <- result{details: details, err: evalErr}
	}()
	select {
	case res := <-ch:
		state.details = res.details
		state.evalErr = res.err
		state.asyncCompleted = true
	case <-time.After(2 * time.Second):
		state.asyncCompleted = false
	}
	return ctx, nil
}

func v2ResolvedDetailsValue(ctx context.Context, expected string) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	switch state.flagType {
	case "Boolean":
		want, err := strconv.ParseBool(expected)
		if err != nil {
			return fmt.Errorf("invalid boolean expectation %q", expected)
		}
		got, ok := state.details.Value.(bool)
		if !ok {
			return fmt.Errorf("expected boolean value, got %T", state.details.Value)
		}
		if got != want {
			return fmt.Errorf("expected value %t, got %t", want, got)
		}
	case "String":
		got, ok := state.details.Value.(string)
		if !ok {
			return fmt.Errorf("expected string value, got %T", state.details.Value)
		}
		if got != expected {
			return fmt.Errorf("expected value %q, got %q", expected, got)
		}
	case "Integer":
		want, err := strconv.ParseInt(expected, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid integer expectation %q", expected)
		}
		got, ok := state.details.Value.(int64)
		if !ok {
			return fmt.Errorf("expected int64 value, got %T", state.details.Value)
		}
		if got != want {
			return fmt.Errorf("expected value %d, got %d", want, got)
		}
	case "Float":
		want, err := strconv.ParseFloat(expected, 64)
		if err != nil {
			return fmt.Errorf("invalid float expectation %q", expected)
		}
		got, ok := state.details.Value.(float64)
		if !ok {
			return fmt.Errorf("expected float64 value, got %T", state.details.Value)
		}
		if got != want {
			return fmt.Errorf("expected value %v, got %v", want, got)
		}
	case "Object":
		want, err := parseJSONValue(expected)
		if err != nil {
			return fmt.Errorf("invalid object expectation: %w", err)
		}
		if err := compareJSONValues(state.details.Value, want); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported flag type %q", state.flagType)
	}
	return nil
}

func compareJSONValues(got, want any) error {
	gotJSON, err := json.Marshal(got)
	if err != nil {
		return fmt.Errorf("marshal resolved value: %w", err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		return fmt.Errorf("marshal expected value: %w", err)
	}
	if !bytes.Equal(gotJSON, wantJSON) {
		return fmt.Errorf("expected value %s, got %s", wantJSON, gotJSON)
	}
	return nil
}

func v2Reason(ctx context.Context, expected string) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if string(state.details.Reason) != expected {
		return fmt.Errorf("expected reason %q, got %q", expected, state.details.Reason)
	}
	return nil
}

func v2ErrorCode(ctx context.Context, expected string) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if string(state.details.ErrorCode) != expected {
		return fmt.Errorf("expected error code %q, got %q", expected, state.details.ErrorCode)
	}
	return nil
}

func v2FlagKey(ctx context.Context, expected string) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if state.details.FlagKey != expected {
		return fmt.Errorf("expected flag key %q, got %q", expected, state.details.FlagKey)
	}
	return nil
}

func v2Variant(ctx context.Context, expected string) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if state.details.Variant != expected {
		return fmt.Errorf("expected variant %q, got %q", expected, state.details.Variant)
	}
	return nil
}

func v2MetadataContains(ctx context.Context, table *godog.Table) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if len(table.Rows) < 1 {
		return errors.New("empty metadata table")
	}
	for _, row := range table.Rows[1:] {
		if len(row.Cells) != 3 {
			return fmt.Errorf("expected 3 columns, got %d", len(row.Cells))
		}
		key := row.Cells[0].Value
		metadataType := row.Cells[1].Value
		expected := row.Cells[2].Value
		if err := checkMetadataValue(state.details.FlagMetadata, metadataType, key, expected); err != nil {
			return err
		}
	}
	return nil
}

func v2HooksExecuted(ctx context.Context) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if state.optionsHooks == nil {
		return errors.New("no evaluation option hooks configured")
	}
	events := state.optionsHooks.snapshot()
	present := map[string]bool{}
	for _, e := range events {
		present[e] = true
	}
	for _, hook := range []string{"first", "second"} {
		for _, phase := range []string{"before", "after", "finally"} {
			if !present[hook+":"+phase] {
				return fmt.Errorf("expected hook %q to execute phase %q, events: %v", hook, phase, events)
			}
		}
	}
	return nil
}

func v2HookOrder(ctx context.Context) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if state.optionsHooks == nil {
		return errors.New("no evaluation option hooks configured")
	}
	want := []string{
		"first:before", "second:before",
		"second:after", "first:after",
		"second:finally", "first:finally",
	}
	got := state.optionsHooks.snapshot()
	if !reflect.DeepEqual(got, want) {
		return fmt.Errorf("expected hook order %v, got %v", want, got)
	}
	return nil
}

func v2ProviderStatus(ctx context.Context, expected string) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if got := string(state.client.State()); got != expected {
		return fmt.Errorf("expected provider status %q, got %q", expected, got)
	}
	return nil
}

func v2AsyncCompleted(ctx context.Context) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if !state.asyncCompleted {
		return errors.New("asynchronous evaluation did not complete without blocking")
	}
	return nil
}

func v2OriginalContextUnmodified(ctx context.Context) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	if !maps.Equal(state.evalContext.Attributes(), state.evalCtxSnapshot) {
		return fmt.Errorf("evaluation context was modified: expected %v, got %v", state.evalCtxSnapshot, state.evalContext.Attributes())
	}
	if !maps.Equal(state.modifiableAttrs, state.evalCtxSnapshot) {
		return fmt.Errorf("original attributes were modified: expected %v, got %v", state.evalCtxSnapshot, state.modifiableAttrs)
	}
	return nil
}

func v2DetailsImmutable(ctx context.Context) error {
	state, err := v2StateFromContext(ctx)
	if err != nil {
		return err
	}
	// Mutating the caller's data after evaluation must not affect the details
	// returned from the evaluation.
	state.modifiableAttrs["modifiable"] = "mutated"
	if !reflect.DeepEqual(state.details, state.detailsSnapshot) {
		return fmt.Errorf("evaluation details changed from %v to %v", state.detailsSnapshot, state.details)
	}
	return nil
}
