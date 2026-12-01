package transformer

import "polyglot-migration/core"

// Simple transformer (flatten nested JSON)

type BasicTransformer struct{}

func (t *BasicTransformer) Transform(records []core.Record) ([]core.Record, error) {

	var out []core.Record

	for _, r := range records {
		flat := make(core.Record)
		Flatten(r, "", flat)
		out = append(out, flat)
	}

	return out, nil
}
