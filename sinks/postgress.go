package sinks

import (
	"fmt"
	"polyglot-migration/driver"
)

type PostgresSink struct{}

func (p *PostgresSink) Write(records []driver.Record) error {

	for _, r := range records {
		fmt.Println("INSERT INTO postgres:", r)
	}

	return nil
}
