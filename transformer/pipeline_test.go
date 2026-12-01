package transformer

import (
	"reflect"
	"testing"

	"polyglot-migration/driver"
)

func TestDefaultTransformFlattensNestedRecords(t *testing.T) {
	records := []driver.Record{
		{
			"id": "user-1",
			"profile": map[string]any{
				"name": "Manoj",
				"address": map[string]any{
					"city": "Bengaluru",
				},
			},
		},
	}

	got := DefaultTransform(records)
	want := []driver.Record{
		{
			"id":                   "user-1",
			"profile_name":         "Manoj",
			"profile_address_city": "Bengaluru",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DefaultTransform() = %#v, want %#v", got, want)
	}
}
