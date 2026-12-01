package core

import (
	"errors"
	"reflect"
	"testing"

	"polyglot-migration/driver"
)

type testSource struct {
	records []driver.Record
	idx     int
}

func (s *testSource) Fetch(batch int) ([]driver.Record, error) {
	if s.idx >= len(s.records) {
		return []driver.Record{}, nil
	}

	end := s.idx + batch
	if end > len(s.records) {
		end = len(s.records)
	}

	out := s.records[s.idx:end]
	s.idx = end
	return out, nil
}

type testSink struct {
	writes [][]driver.Record
}

func (s *testSink) Write(records []driver.Record) error {
	s.writes = append(s.writes, records)
	return nil
}

func TestEngineRunProcessesBatches(t *testing.T) {
	source := &testSource{
		records: []driver.Record{
			{"id": 1},
			{"id": 2},
			{"id": 3},
		},
	}
	sink := &testSink{}

	engine := &Engine{
		Source: source,
		Sink:   sink,
		Batch:  2,
		Transformer: func(records []driver.Record) ([]driver.Record, error) {
			for _, record := range records {
				record["transformed"] = true
			}
			return records, nil
		},
	}

	if err := engine.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := [][]driver.Record{
		{
			{"id": 1, "transformed": true},
			{"id": 2, "transformed": true},
		},
		{
			{"id": 3, "transformed": true},
		},
	}

	if !reflect.DeepEqual(sink.writes, want) {
		t.Fatalf("writes = %#v, want %#v", sink.writes, want)
	}
}

func TestEngineRunValidatesConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		engine Engine
	}{
		{
			name: "missing source",
			engine: Engine{
				Sink:  &testSink{},
				Batch: 1,
			},
		},
		{
			name: "missing sink",
			engine: Engine{
				Source: &testSource{},
				Batch:  1,
			},
		},
		{
			name: "invalid batch",
			engine: Engine{
				Source: &testSource{},
				Sink:   &testSink{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.engine.Run(); err == nil {
				t.Fatal("Run() error = nil, want error")
			}
		})
	}
}

func TestEngineRunReturnsTransformerError(t *testing.T) {
	wantErr := errors.New("transform failed")
	engine := &Engine{
		Source: &testSource{records: []driver.Record{{"id": 1}}},
		Sink:   &testSink{},
		Batch:  1,
		Transformer: func([]driver.Record) ([]driver.Record, error) {
			return nil, wantErr
		},
	}

	if err := engine.Run(); !errors.Is(err, wantErr) {
		t.Fatalf("Run() error = %v, want %v", err, wantErr)
	}
}
