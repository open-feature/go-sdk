package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

const specTestFlagsPath = "../spec/specification/assets/gherkin/test-flags.json"

type specFlagDefinition struct {
	Disabled         bool           `json:"disabled"`
	DefaultVariant   *string        `json:"defaultVariant"`
	Variants         map[string]any `json:"variants"`
	FlagMetadata     map[string]any `json:"flagMetadata"`
	ContextEvaluator string         `json:"contextEvaluator"`
}

// specStableProvider wraps InMemoryProvider with spec test-flags.json metadata
// and repeat-evaluation CACHED reason tracking.
type specStableProvider struct {
	*memprovider.InMemoryProvider
	metadata  map[string]openfeature.FlagMetadata
	mu        sync.Mutex
	evaluated map[string]struct{}
}

func newSpecStableProvider() (*specStableProvider, error) {
	raw, err := os.ReadFile(specTestFlagsPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", specTestFlagsPath, err)
	}

	var defs map[string]specFlagDefinition
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&defs); err != nil {
		return nil, fmt.Errorf("decode %s: %w", specTestFlagsPath, err)
	}

	flags := make(map[string]memprovider.InMemoryFlag, len(defs))
	metadata := make(map[string]openfeature.FlagMetadata, len(defs))

	for key, def := range defs {
		state := memprovider.Enabled
		if def.Disabled {
			state = memprovider.Disabled
		}
		defaultVariant := ""
		if def.DefaultVariant != nil {
			defaultVariant = *def.DefaultVariant
		}

		variants := make(map[string]any, len(def.Variants))
		for variantName, val := range def.Variants {
			normalized, err := normalizeJSONValue(val)
			if err != nil {
				return nil, fmt.Errorf("normalize variant %s.%s: %w", key, variantName, err)
			}
			variants[variantName] = normalized
		}

		var evaluator memprovider.ContextEvaluator
		if def.ContextEvaluator != "" {
			evaluator = buildSpecContextEvaluator(def.ContextEvaluator)
		}

		flags[key] = memprovider.InMemoryFlag{
			Key:              key,
			State:            state,
			DefaultVariant:   defaultVariant,
			Variants:         variants,
			ContextEvaluator: evaluator,
		}

		if len(def.FlagMetadata) > 0 {
			flagMeta := make(openfeature.FlagMetadata, len(def.FlagMetadata))
			for mk, mv := range def.FlagMetadata {
				normalized, err := normalizeJSONValue(mv)
				if err != nil {
					return nil, fmt.Errorf("normalize metadata %s.%s: %w", key, mk, err)
				}
				flagMeta[mk] = normalized
			}
			metadata[key] = flagMeta
		}
	}

	return &specStableProvider{
		InMemoryProvider: memprovider.NewInMemoryProvider(flags),
		metadata:         metadata,
		evaluated:        make(map[string]struct{}),
	}, nil
}

func (p *specStableProvider) BooleanEvaluation(ctx context.Context, flag string, defaultValue bool, flatCtx openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	res := p.InMemoryProvider.BooleanEvaluation(ctx, flag, defaultValue, flatCtx)
	p.decorateResolution(flag, &res.ProviderResolutionDetail)
	return res
}

func (p *specStableProvider) StringEvaluation(ctx context.Context, flag string, defaultValue string, flatCtx openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	res := p.InMemoryProvider.StringEvaluation(ctx, flag, defaultValue, flatCtx)
	p.decorateResolution(flag, &res.ProviderResolutionDetail)
	return res
}

func (p *specStableProvider) FloatEvaluation(ctx context.Context, flag string, defaultValue float64, flatCtx openfeature.FlattenedContext) openfeature.FloatResolutionDetail {
	res := p.InMemoryProvider.FloatEvaluation(ctx, flag, defaultValue, flatCtx)
	p.decorateResolution(flag, &res.ProviderResolutionDetail)
	return res
}

func (p *specStableProvider) IntEvaluation(ctx context.Context, flag string, defaultValue int64, flatCtx openfeature.FlattenedContext) openfeature.IntResolutionDetail {
	res := p.InMemoryProvider.IntEvaluation(ctx, flag, defaultValue, flatCtx)
	p.decorateResolution(flag, &res.ProviderResolutionDetail)
	return res
}

func (p *specStableProvider) ObjectEvaluation(ctx context.Context, flag string, defaultValue any, flatCtx openfeature.FlattenedContext) openfeature.InterfaceResolutionDetail {
	res := p.InMemoryProvider.ObjectEvaluation(ctx, flag, defaultValue, flatCtx)
	p.decorateResolution(flag, &res.ProviderResolutionDetail)
	return res
}

func (p *specStableProvider) decorateResolution(flag string, detail *openfeature.ProviderResolutionDetail) {
	if meta := p.metadata[flag]; len(meta) > 0 {
		detail.FlagMetadata = maps.Clone(meta)
	}
	if detail.Error() != nil || detail.Reason == openfeature.ErrorReason || detail.Reason == openfeature.DisabledReason {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, seen := p.evaluated[flag]; seen {
		detail.Reason = openfeature.CachedReason
		return
	}
	p.evaluated[flag] = struct{}{}
}

func buildSpecContextEvaluator(expr string) memprovider.ContextEvaluator {
	fn := func(this memprovider.InMemoryFlag, flatCtx openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
		defaultVal := this.Variants[this.DefaultVariant]
		defaultRes := openfeature.ProviderResolutionDetail{
			Reason:  openfeature.DefaultReason,
			Variant: this.DefaultVariant,
		}

		email, _ := flatCtx["email"].(string)
		switch expr {
		case "email == 'ballmer@macrosoft.com' ? 'zero' : ''":
			if email == "ballmer@macrosoft.com" {
				return this.Variants["zero"], openfeature.ProviderResolutionDetail{
					Reason:  openfeature.TargetingMatchReason,
					Variant: "zero",
				}
			}
			return defaultVal, defaultRes
		case "!customer && email == 'ballmer@macrosoft.com' && age > 10 ? 'internal' : ''":
			customer, hasCustomer := flatCtx["customer"].(bool)
			age, hasAge := toFloat64(flatCtx["age"])
			if hasCustomer && !customer && email == "ballmer@macrosoft.com" && hasAge && age > 10 {
				return this.Variants["internal"], openfeature.ProviderResolutionDetail{
					Reason:  openfeature.TargetingMatchReason,
					Variant: "internal",
				}
			}
			return defaultVal, defaultRes
		default:
			return defaultVal, defaultRes
		}
	}
	return &fn
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	default:
		return 0, false
	}
}

func normalizeJSONValue(v any) (any, error) {
	switch typed := v.(type) {
	case json.Number:
		raw := typed.String()
		if !strings.ContainsAny(raw, ".eE") {
			if i, err := strconv.ParseInt(raw, 10, 64); err == nil {
				return i, nil
			}
		}
		f, err := typed.Float64()
		if err != nil {
			return nil, err
		}
		return f, nil
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, mv := range typed {
			normalized, err := normalizeJSONValue(mv)
			if err != nil {
				return nil, err
			}
			out[k] = normalized
		}
		return out, nil
	case []any:
		out := make([]any, len(typed))
		for i, elem := range typed {
			normalized, err := normalizeJSONValue(elem)
			if err != nil {
				return nil, err
			}
			out[i] = normalized
		}
		return out, nil
	default:
		return v, nil
	}
}

// notReadyProvider blocks in Init until Shutdown releases it, keeping provider state NOT_READY.
type notReadyProvider struct {
	openfeature.NoopProvider
	releaseOnce sync.Once
	released    chan struct{}
}

func newNotReadyProvider() *notReadyProvider {
	return &notReadyProvider{
		released: make(chan struct{}),
	}
}

func (p *notReadyProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: "NotReadyProvider"}
}

func (p *notReadyProvider) Init(openfeature.EvaluationContext) error {
	<-p.released
	return nil
}

func (p *notReadyProvider) Shutdown() {
	p.releaseOnce.Do(func() {
		close(p.released)
	})
}

// failingInitProvider fails Init with the configured error, transitioning to ERROR or FATAL.
type failingInitProvider struct {
	openfeature.NoopProvider
	name string
	err  error
}

func (p *failingInitProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: p.name}
}

func (p *failingInitProvider) Init(openfeature.EvaluationContext) error {
	return p.err
}

func (p *failingInitProvider) Shutdown() {}

// staleProvider emits ProviderStale so the SDK transitions it to STALE state.
type staleProvider struct {
	openfeature.NoopProvider
	events chan openfeature.Event
}

func newStaleProvider() *staleProvider {
	return &staleProvider{
		events: make(chan openfeature.Event, 1),
	}
}

func (p *staleProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: "StaleProvider"}
}

func (p *staleProvider) Init(openfeature.EvaluationContext) error {
	p.events <- openfeature.Event{
		ProviderName: "StaleProvider",
		EventType:    openfeature.ProviderStale,
	}
	return nil
}

func (p *staleProvider) Shutdown() {}

func (p *staleProvider) EventChannel() <-chan openfeature.Event {
	return p.events
}

func newErrorProvider() *failingInitProvider {
	return &failingInitProvider{
		name: "ErrorProvider",
		err:  errors.New("provider initialization error"),
	}
}

func newFatalProvider() *failingInitProvider {
	return &failingInitProvider{
		name: "FatalProvider",
		err: &openfeature.ProviderInitError{
			ErrorCode: openfeature.ProviderFatalCode,
			Message:   "provider initialization fatal error",
		},
	}
}
