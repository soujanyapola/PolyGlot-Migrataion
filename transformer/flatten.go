package transformer

import "polyglot-migration/core"

func Flatten(r core.Record, prefix string, out core.Record) {

	for k, v := range r {

		key := k
		if prefix != "" {
			key = prefix + "_" + k
		}

		switch val := v.(type) {

		case map[string]any:
			Flatten(val, key, out)

		default:
			out[key] = val
		}
	}
}
