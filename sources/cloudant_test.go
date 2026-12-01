package sources

import (
	"reflect"
	"testing"

	"polyglot-migration/driver"
)

func TestCloudantSourceFetchBatchesData(t *testing.T) {
	source := &CloudantSource{
		Data: []driver.Record{
			{"id": 1},
			{"id": 2},
			{"id": 3},
		},
	}

	first, err := source.Fetch(2)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	wantFirst := []driver.Record{{"id": 1}, {"id": 2}}
	if !reflect.DeepEqual(first, wantFirst) {
		t.Fatalf("first batch = %#v, want %#v", first, wantFirst)
	}

	second, err := source.Fetch(2)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	wantSecond := []driver.Record{{"id": 3}}
	if !reflect.DeepEqual(second, wantSecond) {
		t.Fatalf("second batch = %#v, want %#v", second, wantSecond)
	}

	empty, err := source.Fetch(2)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if len(empty) != 0 {
		t.Fatalf("empty batch length = %d, want 0", len(empty))
	}
}

func TestCloudantSourceFetchRejectsInvalidBatch(t *testing.T) {
	source := &CloudantSource{}

	if _, err := source.Fetch(0); err == nil {
		t.Fatal("Fetch() error = nil, want error")
	}
}
