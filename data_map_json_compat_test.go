package record

import (
	"errors"
	"reflect"
	"testing"
)

type pointerJSONValue struct {
	Name string
}

func (*pointerJSONValue) MarshalJSON() ([]byte, error) {
	return nil, errors.New("pointer marshaler must not run for a nonaddressable map value")
}

func TestMapToDataPreservesJSONCompatibility(t *testing.T) {
	t.Run("typed nil containers clear populated fields", func(t *testing.T) {
		var nilMap map[string]string
		var nilSlice []string
		target := struct {
			Map   map[string]string
			Slice []string
		}{Map: map[string]string{"old": "value"}, Slice: []string{"old"}}
		if err := MapToData(&target, map[string]any{"Map": nilMap, "Slice": nilSlice}); err != nil {
			t.Fatal(err)
		}
		if target.Map != nil || target.Slice != nil {
			t.Fatalf("typed nil containers must remain nil, got %#v", target)
		}
	})
	t.Run("nonaddressable values use their fields", func(t *testing.T) {
		var target struct{ Value pointerJSONValue }
		if err := MapToData(&target, map[string]any{"Value": pointerJSONValue{Name: "retained"}}); err != nil {
			t.Fatal(err)
		}
		if target.Value.Name != "retained" {
			t.Fatalf("map value fields were lost: %#v", target)
		}
	})
}

func TestDataToMapPreservesJSONCompatibility(t *testing.T) {
	data := struct {
		Empty any               `json:"empty,omitempty"`
		Map   map[string]string `json:"map"`
		Slice []string          `json:"slice"`
	}{Empty: ""}
	got, err := DataToMap(data)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"empty": "", "map": nil, "slice": nil}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DataToMap() = %#v, want %#v", got, want)
	}
}
