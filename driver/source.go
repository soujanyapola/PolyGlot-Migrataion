package driver

type Record = map[string]any

type Source interface {
	Fetch(batch int) ([]Record, error)
}
