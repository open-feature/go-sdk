package openfeature

import "fmt"

// EventMetadata is the metadata carried by a provider event. The specification allows string keys
// with boolean, string or number values, so the value type only admits those three.
type EventMetadata map[string]EventMetadataValue

// EventMetadataValue is a value that may appear in EventMetadata. Only the types in this package
// implement it, so a provider cannot put a map, slice or struct in metadata that handlers would
// then share.
type EventMetadataValue interface {
	// Value returns the Go value behind the metadata entry.
	Value() any
	isEventMetadataValue()
}

// EventMetadataString is a string metadata value.
type EventMetadataString string

// Value returns the string.
func (v EventMetadataString) Value() any { return string(v) }

func (EventMetadataString) isEventMetadataValue() {}

// EventMetadataBool is a boolean metadata value.
type EventMetadataBool bool

// Value returns the boolean.
func (v EventMetadataBool) Value() any { return bool(v) }

func (EventMetadataBool) isEventMetadataValue() {}

// EventMetadataNumber is a numeric metadata value. The specification does not separate integers
// from floats, so every Go numeric type is stored as a float64.
type EventMetadataNumber float64

// Value returns the number as a float64.
func (v EventMetadataNumber) Value() any { return float64(v) }

func (EventMetadataNumber) isEventMetadataValue() {}

// NewEventMetadataString builds a string metadata value.
func NewEventMetadataString(value string) EventMetadataString { return EventMetadataString(value) }

// NewEventMetadataBool builds a boolean metadata value.
func NewEventMetadataBool(value bool) EventMetadataBool { return EventMetadataBool(value) }

// NewEventMetadataNumber builds a numeric metadata value.
func NewEventMetadataNumber(value float64) EventMetadataNumber { return EventMetadataNumber(value) }

// EventMetadataFromMap converts a plain map into EventMetadata, which is the migration path for
// providers that build metadata as a map[string]any. It fails on the first value that is not a
// boolean, a string or a number.
func EventMetadataFromMap(metadata map[string]any) (EventMetadata, error) {
	if metadata == nil {
		return nil, nil
	}

	converted := make(EventMetadata, len(metadata))
	for key, value := range metadata {
		convertedValue, err := eventMetadataValueFromAny(value)
		if err != nil {
			return nil, fmt.Errorf("event metadata key %q: %w", key, err)
		}
		converted[key] = convertedValue
	}

	return converted, nil
}

func eventMetadataValueFromAny(value any) (EventMetadataValue, error) {
	switch v := value.(type) {
	case EventMetadataValue:
		return v, nil
	case string:
		return EventMetadataString(v), nil
	case bool:
		return EventMetadataBool(v), nil
	case int:
		return EventMetadataNumber(v), nil
	case int8:
		return EventMetadataNumber(v), nil
	case int16:
		return EventMetadataNumber(v), nil
	case int32:
		return EventMetadataNumber(v), nil
	case int64:
		return EventMetadataNumber(v), nil
	case uint:
		return EventMetadataNumber(v), nil
	case uint8:
		return EventMetadataNumber(v), nil
	case uint16:
		return EventMetadataNumber(v), nil
	case uint32:
		return EventMetadataNumber(v), nil
	case uint64:
		return EventMetadataNumber(v), nil
	case uintptr:
		return EventMetadataNumber(v), nil
	case float32:
		return EventMetadataNumber(v), nil
	case float64:
		return EventMetadataNumber(v), nil
	default:
		return nil, fmt.Errorf("unsupported type %T, event metadata values must be a boolean, a string or a number", value)
	}
}
