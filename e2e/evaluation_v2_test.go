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
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/isolated"
)

func TestEvaluationV2(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	suite := godog.TestSuite{
		Name:                "evaluation_v2.feature",
		ScenarioInitializer: initializeEvaluationV2Scenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../spec/specification/assets/gherkin/evaluation_v2.feature"},
			Tags:     "~@async",
			Strict:   true,
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run evaluation_v2 tests")
	}
}

type evalV2State struct {
	api              *openfeature.EvaluationAPI
	client           *openfeature.Client
	provider         openfeature.FeatureProvider
	flagType         string
	flagKey          string
	fallbackRaw      string
	evalAttrs        map[string]any
	originalAttrs    map[string]any
	hasModifiableCtx bool
	evalOptions      []openfeature.Option
	recordedHooks    *[]string
	lastDetails      openfeature.InterfaceEvaluationDetails
	lastEvalErr      error
}

type recordingHook struct {
	openfeature.UnimplementedHook
	name   string
	events *[]string
}

func (h recordingHook) Before(context.Context, openfeature.HookContext, openfeature.HookHints) (*openfeature.EvaluationContext, error) {
	*h.events = append(*h.events, "before:"+h.name)
	return nil, nil
}

func (h recordingHook) After(context.Context, openfeature.HookContext, openfeature.InterfaceEvaluationDetails, openfeature.HookHints) error {
	*h.events = append(*h.events, "after:"+h.name)
	return nil
}

func (h recordingHook) Error(context.Context, openfeature.HookContext, error, openfeature.HookHints) {
	*h.events = append(*h.events, "error:"+h.name)
}

func (h recordingHook) Finally(context.Context, openfeature.HookContext, openfeature.InterfaceEvaluationDetails, openfeature.HookHints) {
	*h.events = append(*h.events, "finally:"+h.name)
}

func initializeEvaluationV2Scenario(sc *godog.ScenarioContext) {
	state := &evalV2State{
		api:       isolated.NewAPI(),
		evalAttrs: make(map[string]any),
	}

	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if state.api != nil {
			_ = state.api.Shutdown(ctx)
		}
		return ctx, nil
	})

	// Provider setup steps
	sc.Step(`^a stable provider$`, state.aStableProvider)
	sc.Step(`^a not ready provider$`, state.aNotReadyProvider)
	sc.Step(`^a fatal provider$`, state.aFatalProvider)
	sc.Step(`^an? (error|stale) provider$`, state.aNamedStatusProvider)
	sc.Step(`^the provider status should be "([^"]*)"$`, state.theProviderStatusShouldBe)

	// Flag and context setup steps
	sc.Step(`^a (Boolean|String|Integer|Float|Object)-flag with key "([^"]*)" and a fallback value "(.*)"$`, state.aFlagWithKeyAndFallbackValue)
	sc.Step(`^a context containing a key "([^"]*)", with type "([^"]*)" and with value "([^"]*)"$`, state.aContextContainingKeyWithTypeAndValue)
	sc.Step(`^a context containing a key "([^"]*)" with null value$`, state.aContextContainingKeyWithNullValue)
	sc.Step(`^evaluation options containing specific hooks$`, state.evaluationOptionsContainingSpecificHooks)
	sc.Step(`^an evaluation context with modifiable data$`, state.anEvaluationContextWithModifiableData)

	// Evaluation execution steps
	sc.Step(`^the flag was evaluated with details$`, state.theFlagWasEvaluatedWithDetails)
	sc.Step(`^the flag was evaluated with details using the evaluation options$`, state.theFlagWasEvaluatedWithDetailsUsingOptions)

	// Assertion steps
	sc.Step(`^the resolved details value should be "(.*)"$`, state.theResolvedDetailsValueShouldBe)
	sc.Step(`^the reason should be "([^"]*)"$`, state.theReasonShouldBe)
	sc.Step(`^the error-code should be "([^"]*)"$`, state.theErrorCodeShouldBe)
	sc.Step(`^the flag key should be "([^"]*)"$`, state.theFlagKeyShouldBe)
	sc.Step(`^the variant should be "([^"]*)"$`, state.theVariantShouldBe)
	sc.Step(`^the resolved metadata should contain$`, state.theResolvedMetadataShouldContain)
	sc.Step(`^the specified hooks should execute during evaluation$`, state.theSpecifiedHooksShouldExecute)
	sc.Step(`^the hook order should be maintained$`, state.theHookOrderShouldBeMaintained)
	sc.Step(`^the original evaluation context should remain unmodified$`, state.theOriginalEvaluationContextShouldRemainUnmodified)
	sc.Step(`^the evaluation details should be immutable$`, state.theEvaluationDetailsShouldBeImmutable)
}

func (s *evalV2State) aStableProvider(ctx context.Context) error {
	provider, err := newSpecStableProvider()
	if err != nil {
		return err
	}
	s.provider = provider
	if err := s.api.SetProviderAndWait(ctx, provider); err != nil {
		return err
	}
	s.client = s.api.NewClient()
	return nil
}

func (s *evalV2State) aNotReadyProvider(ctx context.Context) error {
	provider := newNotReadyProvider()
	s.provider = provider
	if err := s.api.SetProvider(ctx, provider); err != nil {
		return err
	}
	s.client = s.api.NewClient()
	if got := s.client.State(); got != openfeature.NotReadyState {
		return fmt.Errorf("expected NOT_READY state, got %s", got)
	}
	return nil
}

func (s *evalV2State) aFatalProvider(ctx context.Context) error {
	provider := newFatalProvider()
	s.provider = provider
	_ = s.api.SetProviderAndWait(ctx, provider)
	s.client = s.api.NewClient()
	return s.waitForState(ctx, openfeature.FatalState)
}

func (s *evalV2State) aNamedStatusProvider(ctx context.Context, kind string) error {
	var targetState openfeature.State
	switch kind {
	case "error":
		provider := newErrorProvider()
		s.provider = provider
		_ = s.api.SetProviderAndWait(ctx, provider)
		targetState = openfeature.ErrorState
	case "stale":
		provider := newStaleProvider()
		s.provider = provider
		if err := s.api.SetProviderAndWait(ctx, provider); err != nil {
			return err
		}
		targetState = openfeature.StaleState
	default:
		return fmt.Errorf("unsupported provider kind %q", kind)
	}
	s.client = s.api.NewClient()
	return s.waitForState(ctx, targetState)
}

func (s *evalV2State) waitForState(ctx context.Context, expected openfeature.State) error {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if s.client.State() == expected {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
	return fmt.Errorf("timed out waiting for provider state %s (got %s)", expected, s.client.State())
}

func (s *evalV2State) theProviderStatusShouldBe(expected string) error {
	got := s.client.State()
	if got != openfeature.State(expected) {
		return fmt.Errorf("expected provider status %q, got %q", expected, got)
	}
	return nil
}

func (s *evalV2State) aFlagWithKeyAndFallbackValue(flagType, key, fallback string) error {
	s.flagType = flagType
	s.flagKey = key
	s.fallbackRaw = unescapeGherkinJSON(fallback)
	return nil
}

func (s *evalV2State) aContextContainingKeyWithTypeAndValue(key, typ, rawVal string) error {
	switch typ {
	case "String":
		s.evalAttrs[key] = rawVal
	case "Integer":
		val, err := strconv.ParseInt(rawVal, 10, 64)
		if err != nil {
			return fmt.Errorf("parse integer context %q: %w", rawVal, err)
		}
		s.evalAttrs[key] = val
	case "Float":
		val, err := strconv.ParseFloat(rawVal, 64)
		if err != nil {
			return fmt.Errorf("parse float context %q: %w", rawVal, err)
		}
		s.evalAttrs[key] = val
	case "Boolean":
		val, err := strconv.ParseBool(rawVal)
		if err != nil {
			return fmt.Errorf("parse boolean context %q: %w", rawVal, err)
		}
		s.evalAttrs[key] = val
	default:
		return fmt.Errorf("unsupported context attribute type %q", typ)
	}
	return nil
}

func (s *evalV2State) aContextContainingKeyWithNullValue(key string) error {
	s.evalAttrs[key] = nil
	return nil
}

func (s *evalV2State) evaluationOptionsContainingSpecificHooks() error {
	events := make([]string, 0, 8)
	s.recordedHooks = &events
	s.evalOptions = []openfeature.Option{
		openfeature.WithHooks(
			recordingHook{name: "first", events: &events},
			recordingHook{name: "second", events: &events},
		),
	}
	return nil
}

func (s *evalV2State) anEvaluationContextWithModifiableData() error {
	s.hasModifiableCtx = true
	s.evalAttrs["modifiableKey"] = "initial"
	s.evalAttrs["nested"] = map[string]any{"count": int64(1)}
	s.originalAttrs = map[string]any{
		"modifiableKey": "initial",
		"nested":        map[string]any{"count": int64(1)},
	}
	return nil
}

func (s *evalV2State) theFlagWasEvaluatedWithDetails(ctx context.Context) error {
	return s.evaluate(ctx, nil)
}

func (s *evalV2State) theFlagWasEvaluatedWithDetailsUsingOptions(ctx context.Context) error {
	return s.evaluate(ctx, s.evalOptions)
}

func (s *evalV2State) evaluate(ctx context.Context, opts []openfeature.Option) error {
	if s.client == nil {
		return errors.New("no client initialized")
	}

	evalCtx := openfeature.NewEvaluationContext("", s.evalAttrs)

	switch s.flagType {
	case "Boolean":
		def, err := strconv.ParseBool(s.fallbackRaw)
		if err != nil {
			return fmt.Errorf("parse boolean fallback %q: %w", s.fallbackRaw, err)
		}
		details, evalErr := s.client.BooleanValueDetails(ctx, s.flagKey, def, evalCtx, opts...)
		s.lastDetails = openfeature.InterfaceEvaluationDetails{
			Value:             details.Value,
			EvaluationDetails: details.EvaluationDetails,
		}
		s.lastEvalErr = evalErr
	case "String":
		details, evalErr := s.client.StringValueDetails(ctx, s.flagKey, s.fallbackRaw, evalCtx, opts...)
		s.lastDetails = openfeature.InterfaceEvaluationDetails{
			Value:             details.Value,
			EvaluationDetails: details.EvaluationDetails,
		}
		s.lastEvalErr = evalErr
	case "Integer":
		def, err := strconv.ParseInt(s.fallbackRaw, 10, 64)
		if err != nil {
			return fmt.Errorf("parse integer fallback %q: %w", s.fallbackRaw, err)
		}
		details, evalErr := s.client.IntValueDetails(ctx, s.flagKey, def, evalCtx, opts...)
		s.lastDetails = openfeature.InterfaceEvaluationDetails{
			Value:             details.Value,
			EvaluationDetails: details.EvaluationDetails,
		}
		s.lastEvalErr = evalErr
	case "Float":
		def, err := strconv.ParseFloat(s.fallbackRaw, 64)
		if err != nil {
			return fmt.Errorf("parse float fallback %q: %w", s.fallbackRaw, err)
		}
		details, evalErr := s.client.FloatValueDetails(ctx, s.flagKey, def, evalCtx, opts...)
		s.lastDetails = openfeature.InterfaceEvaluationDetails{
			Value:             details.Value,
			EvaluationDetails: details.EvaluationDetails,
		}
		s.lastEvalErr = evalErr
	case "Object":
		def, err := decodeNormalizedJSON(s.fallbackRaw)
		if err != nil {
			return fmt.Errorf("parse object fallback %q: %w", s.fallbackRaw, err)
		}
		details, evalErr := s.client.ObjectValueDetails(ctx, s.flagKey, def, evalCtx, opts...)
		s.lastDetails = details
		s.lastEvalErr = evalErr
	default:
		return fmt.Errorf("unsupported flag type %q", s.flagType)
	}
	return nil
}

func (s *evalV2State) theResolvedDetailsValueShouldBe(rawExpected string) error {
	expectedStr := unescapeGherkinJSON(rawExpected)
	switch s.flagType {
	case "Boolean":
		expected, err := strconv.ParseBool(expectedStr)
		if err != nil {
			return err
		}
		if s.lastDetails.Value != expected {
			return fmt.Errorf("expected boolean value %v, got %v", expected, s.lastDetails.Value)
		}
	case "String":
		if s.lastDetails.Value != expectedStr {
			return fmt.Errorf("expected string value %q, got %q", expectedStr, s.lastDetails.Value)
		}
	case "Integer":
		expected, err := strconv.ParseInt(expectedStr, 10, 64)
		if err != nil {
			return err
		}
		if s.lastDetails.Value != expected {
			return fmt.Errorf("expected integer value %d, got %v", expected, s.lastDetails.Value)
		}
	case "Float":
		expected, err := strconv.ParseFloat(expectedStr, 64)
		if err != nil {
			return err
		}
		if s.lastDetails.Value != expected {
			return fmt.Errorf("expected float value %v, got %v", expected, s.lastDetails.Value)
		}
	case "Object":
		expected, err := decodeNormalizedJSON(expectedStr)
		if err != nil {
			return fmt.Errorf("parse expected object %q: %w", expectedStr, err)
		}
		if !reflect.DeepEqual(s.lastDetails.Value, expected) {
			return fmt.Errorf("expected object value %#v, got %#v", expected, s.lastDetails.Value)
		}
	default:
		return fmt.Errorf("unsupported flag type %q", s.flagType)
	}
	return nil
}

func (s *evalV2State) theReasonShouldBe(expected string) error {
	if s.lastDetails.Reason != openfeature.Reason(expected) {
		return fmt.Errorf("expected reason %q, got %q", expected, s.lastDetails.Reason)
	}
	return nil
}

func (s *evalV2State) theErrorCodeShouldBe(expected string) error {
	if s.lastEvalErr == nil {
		return fmt.Errorf("expected evaluation error with code %q, got nil", expected)
	}
	if s.lastDetails.ErrorCode != openfeature.ErrorCode(expected) {
		return fmt.Errorf("expected error code %q, got %q", expected, s.lastDetails.ErrorCode)
	}
	return nil
}

func (s *evalV2State) theFlagKeyShouldBe(expected string) error {
	if s.lastDetails.FlagKey != expected {
		return fmt.Errorf("expected flag key %q, got %q", expected, s.lastDetails.FlagKey)
	}
	return nil
}

func (s *evalV2State) theVariantShouldBe(expected string) error {
	if s.lastDetails.Variant != expected {
		return fmt.Errorf("expected variant %q, got %q", expected, s.lastDetails.Variant)
	}
	return nil
}

func (s *evalV2State) theResolvedMetadataShouldContain(table *godog.Table) error {
	if len(table.Rows) < 2 {
		return errors.New("expected metadata table with header and rows")
	}
	for _, row := range table.Rows[1:] {
		if len(row.Cells) != 3 {
			return fmt.Errorf("expected 3 columns in metadata table, got %d", len(row.Cells))
		}
		key := row.Cells[0].Value
		metaType := row.Cells[1].Value
		rawVal := row.Cells[2].Value

		switch metaType {
		case "String":
			got, err := s.lastDetails.FlagMetadata.GetString(key)
			if err != nil {
				return err
			}
			if got != rawVal {
				return fmt.Errorf("metadata %q: expected %q, got %q", key, rawVal, got)
			}
		case "Integer":
			expected, err := strconv.ParseInt(rawVal, 10, 64)
			if err != nil {
				return err
			}
			got, err := s.lastDetails.FlagMetadata.GetInt(key)
			if err != nil {
				return err
			}
			if got != expected {
				return fmt.Errorf("metadata %q: expected %d, got %d", key, expected, got)
			}
		case "Float":
			expected, err := strconv.ParseFloat(rawVal, 64)
			if err != nil {
				return err
			}
			got, err := s.lastDetails.FlagMetadata.GetFloat(key)
			if err != nil {
				return err
			}
			if got != expected {
				return fmt.Errorf("metadata %q: expected %v, got %v", key, expected, got)
			}
		case "Boolean":
			expected, err := strconv.ParseBool(rawVal)
			if err != nil {
				return err
			}
			got, err := s.lastDetails.FlagMetadata.GetBool(key)
			if err != nil {
				return err
			}
			if got != expected {
				return fmt.Errorf("metadata %q: expected %v, got %v", key, expected, got)
			}
		default:
			return fmt.Errorf("unsupported metadata type %q", metaType)
		}
	}
	return nil
}

func (s *evalV2State) theSpecifiedHooksShouldExecute() error {
	if s.recordedHooks == nil || len(*s.recordedHooks) == 0 {
		return errors.New("expected hooks to execute, but none were recorded")
	}
	return nil
}

func (s *evalV2State) theHookOrderShouldBeMaintained() error {
	want := []string{
		"before:first",
		"before:second",
		"after:second",
		"after:first",
		"finally:second",
		"finally:first",
	}
	if s.recordedHooks == nil || !reflect.DeepEqual(*s.recordedHooks, want) {
		var got []string
		if s.recordedHooks != nil {
			got = *s.recordedHooks
		}
		return fmt.Errorf("expected hook execution order %v, got %v", want, got)
	}
	return nil
}

func (s *evalV2State) theOriginalEvaluationContextShouldRemainUnmodified() error {
	if !s.hasModifiableCtx {
		return errors.New("modifiable evaluation context was not initialized")
	}
	if !reflect.DeepEqual(s.evalAttrs, s.originalAttrs) {
		return fmt.Errorf("evaluation context modified: got %#v, want %#v", s.evalAttrs, s.originalAttrs)
	}
	return nil
}

func (s *evalV2State) theEvaluationDetailsShouldBeImmutable(ctx context.Context) error {
	// Mutating a local copy of returned evaluation details must not affect subsequent evaluations.
	copyDetails := s.lastDetails
	copyDetails.FlagKey = "mutated-flag"
	copyDetails.Variant = "mutated-variant"
	if copyDetails.FlagMetadata != nil {
		mutated := maps.Clone(copyDetails.FlagMetadata)
		mutated["injected"] = "mutated"
		copyDetails.FlagMetadata = mutated
	}

	next, err := s.client.BooleanValueDetails(ctx, s.flagKey, false, openfeature.NewEvaluationContext("", s.evalAttrs))
	if err != nil {
		return err
	}
	if next.FlagKey != s.lastDetails.FlagKey || next.Variant != s.lastDetails.Variant {
		return fmt.Errorf("subsequent evaluation affected by mutated copy: %#v vs %#v", next, s.lastDetails)
	}
	return nil
}

func unescapeGherkinJSON(s string) string {
	return strings.ReplaceAll(s, `\"`, `"`)
}

func decodeNormalizedJSON(raw string) (any, error) {
	dec := json.NewDecoder(bytes.NewBufferString(raw))
	dec.UseNumber()
	var parsed any
	if err := dec.Decode(&parsed); err != nil {
		return nil, err
	}
	return normalizeJSONValue(parsed)
}
