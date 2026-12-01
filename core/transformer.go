package core

// Optional transformation layer
type Transformer interface {
	Transform([]Record) ([]Record, error)
}
