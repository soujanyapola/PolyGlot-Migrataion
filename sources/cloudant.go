package sources

import (
	"errors"
	"polyglot-migration/driver"
)

// NOTE: replace this later with kivik driver
type CloudantSource struct {
	Data []driver.Record
	Idx  int
}

func (c *CloudantSource) Fetch(batch int) ([]driver.Record, error) {
	if batch <= 0 {
		return nil, errors.New("batch size must be greater than zero")
	}

	if c.Idx >= len(c.Data) {
		return []driver.Record{}, nil
	}

	end := c.Idx + batch
	if end > len(c.Data) {
		end = len(c.Data)
	}

	out := c.Data[c.Idx:end]
	c.Idx = end

	return out, nil
}
