package core

import (
	"errors"
	"polyglot-migration/driver"
)

type Engine struct {
	Source      driver.Source
	Sink        driver.Sink
	Transformer func([]driver.Record) ([]driver.Record, error)
	Batch       int
}

func (e *Engine) Run() error {
	if e.Source == nil {
		return errors.New("engine source is required")
	}
	if e.Sink == nil {
		return errors.New("engine sink is required")
	}
	if e.Batch <= 0 {
		return errors.New("engine batch size must be greater than zero")
	}

	for {
		data, err := e.Source.Fetch(e.Batch)
		if err != nil {
			return err
		}

		if len(data) == 0 {
			break
		}

		// transform
		if e.Transformer != nil {
			transformed, err := e.Transformer(data)
			if err != nil {
				return err
			}
			data = transformed
		}

		if err := e.Sink.Write(data); err != nil {
			return err
		}
	}

	return nil
}
