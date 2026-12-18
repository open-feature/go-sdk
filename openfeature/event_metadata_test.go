package openfeature

import (
	"reflect"
	"strings"
	"testing"
)

func TestEventMetadataFromMapAcceptsSpecTypes(t *testing.T) {
	metadata, err := EventMetadataFromMap(map[string]any{
		"string":  "value",
		"bool":    true,
		"int":     1,
		"int8":    int8(2),
		"int16":   int16(3),
		"int32":   int32(4),
		"int64":   int64(5),
		"uint":    uint(6),
		"uint8":   uint8(7),
		"uint16":  uint16(8),
		"uint32":  uint32(9),
		"uint64":  uint64(10),
		"uintptr": uintptr(11),
		"float32": float32(1.5),
		"float64": 2.5,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := EventMetadata{
		"string":  NewEventMetadataString("value"),
		"bool":    NewEventMetadataBool(true),
		"int":     NewEventMetadataNumber(1),
		"int8":    NewEventMetadataNumber(2),
		"int16":   NewEventMetadataNumber(3),
		"int32":   NewEventMetadataNumber(4),
		"int64":   NewEventMetadataNumber(5),
		"uint":    NewEventMetadataNumber(6),
		"uint8":   NewEventMetadataNumber(7),
		"uint16":  NewEventMetadataNumber(8),
		"uint32":  NewEventMetadataNumber(9),
		"uint64":  NewEventMetadataNumber(10),
		"uintptr": NewEventMetadataNumber(11),
		"float32": NewEventMetadataNumber(1.5),
		"float64": NewEventMetadataNumber(2.5),
	}
	if !reflect.DeepEqual(metadata, want) {
		t.Errorf("got %v, want %v", metadata, want)
	}
}

func TestEventMetadataFromMapRejectsOtherTypes(t *testing.T) {
	for name, value := range map[string]any{
		"map":      map[string]string{"a": "b"},
		"slice":    []string{"a"},
		"struct":   struct{}{},
		"pointer":  new(string),
		"nil":      nil,
		"function": func() {},
	} {
		t.Run(name, func(t *testing.T) {
			metadata, err := EventMetadataFromMap(map[string]any{"key": value})
			if err == nil {
				t.Fatalf("expected an error for %T, got metadata %v", value, metadata)
			}
			if metadata != nil {
				t.Errorf("expected no metadata on error, got %v", metadata)
			}
			if want := `event metadata key "key"`; !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not name the key", err.Error())
			}
		})
	}
}

func TestEventMetadataFromMapNil(t *testing.T) {
	metadata, err := EventMetadataFromMap(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metadata != nil {
		t.Errorf("expected nil metadata, got %v", metadata)
	}
}

func TestEventMetadataFromMapCopies(t *testing.T) {
	source := map[string]any{"key": "value"}
	metadata, err := EventMetadataFromMap(source)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	source["key"] = "changed"
	source["extra"] = "added"

	if len(metadata) != 1 {
		t.Errorf("converted metadata changed with the source map: %v", metadata)
	}
	if got, want := metadata["key"], NewEventMetadataString("value"); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEventMetadataValueReturnsGoValue(t *testing.T) {
	for name, tc := range map[string]struct {
		value EventMetadataValue
		want  any
	}{
		"string": {NewEventMetadataString("value"), "value"},
		"bool":   {NewEventMetadataBool(true), true},
		"number": {NewEventMetadataNumber(1.5), 1.5},
	} {
		t.Run(name, func(t *testing.T) {
			if got := tc.value.Value(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v (%T), want %v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}
