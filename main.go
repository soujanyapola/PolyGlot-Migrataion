package main

import (
	"log"

	"polyglot-migration/core"
	"polyglot-migration/driver"
	"polyglot-migration/sinks"
	"polyglot-migration/sources"
	"polyglot-migration/transformer"
)

func main() {

	source := &sources.CloudantSource{
		Data: []driver.Record{
			{
				"id":   "user-1",
				"name": "Manoj",
				"address": map[string]any{
					"city":  "Bengaluru",
					"state": "Karnataka",
				},
			},
			{
				"id":   "user-2",
				"name": "Asha",
				"address": map[string]any{
					"city":  "Hyderabad",
					"state": "Telangana",
				},
			},
		},
	}

	sink := &sinks.PostgresSink{}

	engine := core.Engine{
		Source: source,
		Sink:   sink,
		Batch:  2,
		Transformer: func(rs []driver.Record) ([]driver.Record, error) {
			out := transformer.DefaultTransform(rs)
			return out, nil
		},
	}

	if err := engine.Run(); err != nil {
		log.Fatal(err)
	}
}
