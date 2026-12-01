package driver

type Sink interface {
	Write([]Record) error
}
