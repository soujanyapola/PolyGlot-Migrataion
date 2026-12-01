package core

// Any data source (Cloudant, Mongo, API, File, etc.)
type Source interface {
	Fetch(batchSize int) ([]Record, error)
}