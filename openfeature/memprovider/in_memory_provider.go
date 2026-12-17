// Package memprovider provides an in-memory feature flag provider for OpenFeature.
package memprovider

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"

	"github.com/open-feature/go-sdk/openfeature"
)

const (
	Enabled  State = "ENABLED"
	Disabled State = "DISABLED"
)

const providerName = "InMemoryProvider"

// eventChannelBuffer absorbs bursts of events, and holds events emitted before
// the provider is registered. A registered provider is drained continuously by
// the SDK's event executor. Events emitted once the buffer is full are dropped.
const eventChannelBuffer = 5

var (
	_ openfeature.FeatureProvider = (*InMemoryProvider)(nil)
	_ openfeature.EventHandler    = (*InMemoryProvider)(nil)
	_ openfeature.Tracker         = (*InMemoryProvider)(nil)
)

type InMemoryProvider struct {
	mu             sync.RWMutex
	flags          map[string]InMemoryFlag
	trackingEvents map[string][]InMemoryEvent
	events         chan openfeature.Event
}

// NewInMemoryProvider returns a provider serving a copy of the given flag set.
//
// The map itself is copied, so mutating it afterwards does not affect the
// provider. The copy is shallow: the provider takes ownership of each flag's
// Variants and ContextEvaluator, which must not be mutated once the flag has
// been handed over. Use [InMemoryProvider.UpdateFlags] to change the flag set.
func NewInMemoryProvider(from map[string]InMemoryFlag) *InMemoryProvider {
	return &InMemoryProvider{
		flags:          maps.Clone(from),
		trackingEvents: map[string][]InMemoryEvent{},
		events:         make(chan openfeature.Event, eventChannelBuffer),
	}
}

func (i *InMemoryProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{
		Name: providerName,
	}
}

func (i *InMemoryProvider) BooleanEvaluation(ctx context.Context, flag string, defaultValue bool, flatCtx openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	memoryFlag, details, ok := i.find(flag)
	if !ok {
		return openfeature.BoolResolutionDetail{
			Value:                    defaultValue,
			ProviderResolutionDetail: *details,
		}
	}

	resolveFlag, detail := memoryFlag.Resolve(defaultValue, flatCtx)
	result := genericResolve[bool](resolveFlag, defaultValue, &detail)

	return openfeature.BoolResolutionDetail{
		Value:                    result,
		ProviderResolutionDetail: detail,
	}
}

func (i *InMemoryProvider) StringEvaluation(ctx context.Context, flag string, defaultValue string, flatCtx openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	memoryFlag, details, ok := i.find(flag)
	if !ok {
		return openfeature.StringResolutionDetail{
			Value:                    defaultValue,
			ProviderResolutionDetail: *details,
		}
	}

	resolveFlag, detail := memoryFlag.Resolve(defaultValue, flatCtx)
	result := genericResolve[string](resolveFlag, defaultValue, &detail)

	return openfeature.StringResolutionDetail{
		Value:                    result,
		ProviderResolutionDetail: detail,
	}
}

func (i *InMemoryProvider) FloatEvaluation(ctx context.Context, flag string, defaultValue float64, flatCtx openfeature.FlattenedContext) openfeature.FloatResolutionDetail {
	memoryFlag, details, ok := i.find(flag)
	if !ok {
		return openfeature.FloatResolutionDetail{
			Value:                    defaultValue,
			ProviderResolutionDetail: *details,
		}
	}

	resolveFlag, detail := memoryFlag.Resolve(defaultValue, flatCtx)
	result := genericResolve[float64](resolveFlag, defaultValue, &detail)

	return openfeature.FloatResolutionDetail{
		Value:                    result,
		ProviderResolutionDetail: detail,
	}
}

func (i *InMemoryProvider) IntEvaluation(ctx context.Context, flag string, defaultValue int64, flatCtx openfeature.FlattenedContext) openfeature.IntResolutionDetail {
	memoryFlag, details, ok := i.find(flag)
	if !ok {
		return openfeature.IntResolutionDetail{
			Value:                    defaultValue,
			ProviderResolutionDetail: *details,
		}
	}

	resolveFlag, detail := memoryFlag.Resolve(defaultValue, flatCtx)
	result := genericResolve[int64](resolveFlag, defaultValue, &detail)

	return openfeature.IntResolutionDetail{
		Value:                    result,
		ProviderResolutionDetail: detail,
	}
}

func (i *InMemoryProvider) ObjectEvaluation(ctx context.Context, flag string, defaultValue any, flatCtx openfeature.FlattenedContext) openfeature.InterfaceResolutionDetail {
	memoryFlag, details, ok := i.find(flag)
	if !ok {
		return openfeature.InterfaceResolutionDetail{
			Value:                    defaultValue,
			ProviderResolutionDetail: *details,
		}
	}

	resolveFlag, detail := memoryFlag.Resolve(defaultValue, flatCtx)

	var result any
	// A disabled flag resolves to the caller's default, whatever its type.
	if detail.Reason == openfeature.DisabledReason || isObject(resolveFlag) {
		result = resolveFlag
	} else {
		result = defaultValue
		// Keep an error reported by the ContextEvaluator.
		if detail.Error() == nil {
			detail.Reason = openfeature.ErrorReason
			detail.Variant = ""
			detail.ResolutionError = openfeature.NewTypeMismatchResolutionError("incorrect type association")
		}
	}

	return openfeature.InterfaceResolutionDetail{
		Value:                    result,
		ProviderResolutionDetail: detail,
	}
}

func (i *InMemoryProvider) Hooks() []openfeature.Hook {
	return []openfeature.Hook{}
}

func (i *InMemoryProvider) Track(ctx context.Context, trackingEventName string, evalCtx openfeature.EvaluationContext, details openfeature.TrackingEventDetails) {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.trackingEvents[trackingEventName] = append(i.trackingEvents[trackingEventName], InMemoryEvent{
		Value:             details.Value(),
		Data:              details.Attributes(),
		ContextAttributes: evalCtx.Attributes(),
	})
}

// TrackingEvents returns the events Track recorded for trackingEventName, in
// the order they were recorded, and an empty slice for a name never tracked.
//
// The returned slice and each event's Data and ContextAttributes maps are
// copied. Values within those maps and the event Value are not cloned.
func (i *InMemoryProvider) TrackingEvents(trackingEventName string) []InMemoryEvent {
	i.mu.RLock()
	defer i.mu.RUnlock()

	recorded := i.trackingEvents[trackingEventName]

	events := make([]InMemoryEvent, len(recorded))
	for n, event := range recorded {
		event.Data = maps.Clone(event.Data)
		event.ContextAttributes = maps.Clone(event.ContextAttributes)
		events[n] = event
	}

	return events
}

func (i *InMemoryProvider) find(flag string) (*InMemoryFlag, *openfeature.ProviderResolutionDetail, bool) {
	i.mu.RLock()
	memoryFlag, ok := i.flags[flag]
	i.mu.RUnlock()

	if !ok {
		return nil,
			&openfeature.ProviderResolutionDetail{
				ResolutionError: openfeature.NewFlagNotFoundResolutionError(fmt.Sprintf("flag for key %s not found", flag)),
				Reason:          openfeature.ErrorReason,
			}, false
	}

	return &memoryFlag, nil, true
}

// UpdateFlags replaces the flag set and emits a PROVIDER_CONFIGURATION_CHANGED
// event naming the union of the previous and the new flag keys, as required by
// Appendix A of the OpenFeature specification.
//
// As in [NewInMemoryProvider], the map is copied shallowly: the provider takes
// ownership of each flag's Variants and ContextEvaluator, which must not be
// mutated once the flag has been handed over.
//
// Events are buffered, so an update made before the provider is registered is
// still delivered once the SDK attaches a listener. Once the buffer is full the
// event is dropped rather than blocking the caller.
func (i *InMemoryProvider) UpdateFlags(flags map[string]InMemoryFlag) {
	// Readers keep an immutable snapshot; the caller's map is never retained.
	flags = maps.Clone(flags)

	i.mu.Lock()
	defer i.mu.Unlock()

	changed := slices.AppendSeq(slices.Collect(maps.Keys(i.flags)), maps.Keys(flags))
	i.flags = flags

	// Sorting makes the union deterministic and puts any key present in both
	// the old and the new set next to its duplicate for Compact to drop.
	slices.Sort(changed)
	changed = slices.Compact(changed)

	// Emitting under the lock keeps the event order agreeing with the order the
	// flag sets were applied; the send cannot block, so it cannot deadlock.
	select {
	case i.events <- openfeature.Event{
		ProviderName: providerName,
		EventType:    openfeature.ProviderConfigChange,
		ProviderEventDetails: openfeature.ProviderEventDetails{
			Message:     "flag configuration changed",
			FlagChanges: changed,
		},
	}:
	default:
	}
}

// EventChannel implements openfeature.EventHandler. The channel is never closed:
// the SDK stops listening via its own shutdown signal, and closing would panic a
// subsequent UpdateFlags.
func (i *InMemoryProvider) EventChannel() <-chan openfeature.Event {
	return i.events
}

// helpers

// genericResolve is a helper to extract type verified evaluation and fill openfeature.ProviderResolutionDetail.
// It coerces smaller numeric types to their canonical forms (int* -> int64, int* | float32 -> float64)
// to provide a more forgiving API for test flag configuration.
//
// Note: Only signed integer types are supported for conversion. Unsigned integer types
// (uint, uint8, uint16, uint32, uint64) will result in type mismatch errors.
func genericResolve[T comparable](value any, defaultValue T, detail *openfeature.ProviderResolutionDetail) T {
	// Try direct type assertion first
	if v, ok := value.(T); ok {
		return v
	}

	// Handle type conversions based on target type
	switch any(defaultValue).(type) {
	case int64:
		// Convert various int types to int64
		switch v := value.(type) {
		case int8:
			return any(int64(v)).(T)
		case int16:
			return any(int64(v)).(T)
		case int32:
			return any(int64(v)).(T)
		case int:
			return any(int64(v)).(T)
		}
	case float64:
		// Convert float32 to float64 and int types to float64
		switch v := value.(type) {
		case float32:
			return any(float64(v)).(T)
		case int8:
			return any(float64(v)).(T)
		case int16:
			return any(float64(v)).(T)
		case int32:
			return any(float64(v)).(T)
		case int:
			return any(float64(v)).(T)
		case int64:
			return any(float64(v)).(T)
		}
	}

	// No conversion succeeded. A failed ContextEvaluator may return no value,
	// so keep its error rather than masking it with a type mismatch.
	if detail.Error() == nil {
		detail.Reason = openfeature.ErrorReason
		detail.Variant = ""
		detail.ResolutionError = openfeature.NewTypeMismatchResolutionError("incorrect type association")
	}

	return defaultValue
}

// isObject reports whether value can be returned from an object evaluation.
// Scalars (booleans, strings and numbers) have their own typed evaluations, so
// resolving one as an object is a type mismatch.
func isObject(value any) bool {
	if value == nil {
		return false
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return false
	default:
		return true
	}
}

// Type Definitions for InMemoryProvider flag

// State of the feature flag
type State string

// ContextEvaluator is a callback to perform openfeature.EvaluationContext backed evaluations.
// This is a callback implemented by the flag definer.
type ContextEvaluator *func(this InMemoryFlag, flatCtx openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail)

// InMemoryFlag is the feature flag representation accepted by InMemoryProvider
type InMemoryFlag struct {
	Key              string
	State            State
	DefaultVariant   string
	Variants         map[string]any
	ContextEvaluator ContextEvaluator

	metadata openfeature.FlagMetadata
}

// WithFlagMetadata returns a copy of the flag with the given flag metadata
// included in its resolutions.
func (flag InMemoryFlag) WithFlagMetadata(metadata openfeature.FlagMetadata) InMemoryFlag {
	flag.metadata = maps.Clone(metadata)
	return flag
}

func (flag *InMemoryFlag) Resolve(defaultValue any, flatCtx openfeature.FlattenedContext) (
	any, openfeature.ProviderResolutionDetail,
) {
	// check the state
	if flag.State == Disabled {
		return defaultValue, openfeature.ProviderResolutionDetail{
			Reason:       openfeature.DisabledReason,
			FlagMetadata: maps.Clone(flag.metadata),
		}
	}

	// first resolve from context callback
	// ContextEvaluator is a pointer to a func, so guard against both a nil
	// pointer and a non-nil pointer to a nil func before dereferencing.
	if flag.ContextEvaluator != nil && *flag.ContextEvaluator != nil {
		value, detail := (*flag.ContextEvaluator)(*flag, flatCtx)
		if detail.FlagMetadata == nil {
			detail.FlagMetadata = flag.metadata
		}
		detail.FlagMetadata = maps.Clone(detail.FlagMetadata)
		return value, detail
	}

	// fallback to evaluation

	return flag.Variants[flag.DefaultVariant], openfeature.ProviderResolutionDetail{
		Reason:       openfeature.StaticReason,
		Variant:      flag.DefaultVariant,
		FlagMetadata: maps.Clone(flag.metadata),
	}
}

type InMemoryEvent struct {
	Value             float64
	Data              map[string]any
	ContextAttributes map[string]any
}
