package codec

import (
	"encoding/json"
	"polyglot-migration/core"
)

func Encode(r []core.Record) ([]byte, error) {
	return json.Marshal(r)
}

func Decode(b []byte) ([]core.Record, error) {
	var r []core.Record
	err := json.Unmarshal(b, &r)
	return r, err
}
