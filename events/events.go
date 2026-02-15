package events

type Emitter interface {
	Emit(event string, args ...interface{})
}

var Global Emitter