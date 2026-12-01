package transformer

import "polyglot-migration/driver"

func DefaultTransform(records []driver.Record) []driver.Record {

	out := make([]driver.Record, 0, len(records))

	for _, r := range records {
		f := make(driver.Record)
		Flatten(r, "", f)
		out = append(out, f)
	}

	return out
}
