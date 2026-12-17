package e2e_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

func TestMetadata(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	suite := godog.TestSuite{
		Name:                "metadata.feature",
		ScenarioInitializer: initializeMetadataScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"../spec/specification/assets/gherkin/metadata.feature"},
			Strict: true,
			// Testing instance that will run subtests.
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run metadata tests")
	}
}

func initializeMetadataScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a stable provider$`, aStableProvider)
	ctx.Step(`^a ([A-Za-z]+)-flag with key "([^"]*)" and a fallback value "([^"]*)"$`, aTypedFlagWithKeyAndFallback)
	ctx.Step(`^the flag was evaluated with details$`, theFlagWasEvaluatedWithMetadataDetails)
	ctx.Step(`^the resolved metadata should contain$`, theResolvedMetadataShouldContain)
	ctx.Step(`^the resolved metadata is empty$`, theResolvedMetadataIsEmpty)
}

type metadataTestKey struct{}

type metadataScenarioState struct {
	flagKey    string
	flagType   string
	defaultVal any
	metadata   openfeature.FlagMetadata
}

func metadataStateFromContext(ctx context.Context) (*metadataScenarioState, error) {
	state, ok := ctx.Value(metadataTestKey{}).(*metadataScenarioState)
	if !ok {
		return nil, errors.New("no metadata scenario state found")
	}
	return state, nil
}

func aTypedFlagWithKeyAndFallback(ctx context.Context, flagType, flagKey, fallback string) (context.Context, error) {
	state := &metadataScenarioState{flagKey: flagKey, flagType: flagType}

	switch flagType {
	case "Boolean":
		v, err := strconv.ParseBool(fallback)
		if err != nil {
			return ctx, errors.New("fallback value must be of type bool")
		}
		state.defaultVal = v
	case "Integer":
		v, err := strconv.ParseInt(fallback, 10, 64)
		if err != nil {
			return ctx, errors.New("fallback value must be of type int64")
		}
		state.defaultVal = v
	case "Float":
		v, err := strconv.ParseFloat(fallback, 64)
		if err != nil {
			return ctx, errors.New("fallback value must be of type float64")
		}
		state.defaultVal = v
	case "String":
		state.defaultVal = fallback
	default:
		return ctx, fmt.Errorf("unsupported flag type %q", flagType)
	}

	return context.WithValue(ctx, metadataTestKey{}, state), nil
}

func theFlagWasEvaluatedWithMetadataDetails(ctx context.Context) (context.Context, error) {
	state, err := metadataStateFromContext(ctx)
	if err != nil {
		return ctx, err
	}

	client := openfeature.NewClient("evaluation-test")
	var details openfeature.InterfaceEvaluationDetails

	switch state.flagType {
	case "Boolean":
		d, _ := client.BooleanValueDetails(ctx, state.flagKey, state.defaultVal.(bool), openfeature.EvaluationContext{})
		details = openfeature.InterfaceEvaluationDetails{
			Value:             d.Value,
			EvaluationDetails: d.EvaluationDetails,
		}
	case "Integer":
		d, _ := client.IntValueDetails(ctx, state.flagKey, state.defaultVal.(int64), openfeature.EvaluationContext{})
		details = openfeature.InterfaceEvaluationDetails{
			Value:             d.Value,
			EvaluationDetails: d.EvaluationDetails,
		}
	case "Float":
		d, _ := client.FloatValueDetails(ctx, state.flagKey, state.defaultVal.(float64), openfeature.EvaluationContext{})
		details = openfeature.InterfaceEvaluationDetails{
			Value:             d.Value,
			EvaluationDetails: d.EvaluationDetails,
		}
	case "String":
		d, _ := client.StringValueDetails(ctx, state.flagKey, state.defaultVal.(string), openfeature.EvaluationContext{})
		details = openfeature.InterfaceEvaluationDetails{
			Value:             d.Value,
			EvaluationDetails: d.EvaluationDetails,
		}
	default:
		return ctx, fmt.Errorf("unsupported flag type %q", state.flagType)
	}

	state.metadata = details.FlagMetadata
	return ctx, nil
}

func theResolvedMetadataShouldContain(ctx context.Context, table *godog.Table) error {
	state, err := metadataStateFromContext(ctx)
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

		if err := checkMetadataValue(state.metadata, metadataType, key, expected); err != nil {
			return err
		}
	}
	return nil
}

func checkMetadataValue(metadata openfeature.FlagMetadata, metadataType, key, expected string) error {
	if _, ok := metadata[key]; !ok {
		return fmt.Errorf("metadata key %q not found", key)
	}

	switch metadataType {
	case "String":
		got, err := metadata.GetString(key)
		if err != nil {
			return err
		}
		if got != expected {
			return fmt.Errorf("expected metadata %q to be %q, got %q", key, expected, got)
		}
	case "Integer":
		want, err := strconv.ParseInt(expected, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid integer expectation %q", expected)
		}
		got, err := metadata.GetInt(key)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("expected metadata %q to be %d, got %d", key, want, got)
		}
	case "Float":
		want, err := strconv.ParseFloat(expected, 64)
		if err != nil {
			return fmt.Errorf("invalid float expectation %q", expected)
		}
		got, err := metadata.GetFloat(key)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("expected metadata %q to be %v, got %v", key, want, got)
		}
	case "Boolean":
		want, err := strconv.ParseBool(expected)
		if err != nil {
			return fmt.Errorf("invalid boolean expectation %q", expected)
		}
		got, err := metadata.GetBool(key)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("expected metadata %q to be %t, got %t", key, want, got)
		}
	default:
		return fmt.Errorf("unsupported metadata type %q", metadataType)
	}
	return nil
}

func theResolvedMetadataIsEmpty(ctx context.Context) error {
	state, err := metadataStateFromContext(ctx)
	if err != nil {
		return err
	}
	if len(state.metadata) != 0 {
		return fmt.Errorf("expected metadata to be empty, got %v", state.metadata)
	}
	return nil
}
