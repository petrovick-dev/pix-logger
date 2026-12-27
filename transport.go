package pixlogger

import "context"

// Level controls the minimum severity accepted by a Logger.
type Level int

const (
	TraceLevel    Level = 10
	DebugLevel    Level = 20
	InfoLevel     Level = 30
	WarnLevel     Level = 40
	ErrorLevel    Level = 50
	CriticalLevel Level = 55
	FatalLevel    Level = 60
)

func (l Level) String() string {
	switch l {
	case TraceLevel:
		return "trace"
	case DebugLevel:
		return "debug"
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel:
		return "error"
	case CriticalLevel:
		return "critical"
	case FatalLevel:
		return "fatal"
	default:
		return "unknown"
	}
}

// Fields are structured attributes attached to a log event.
type Fields map[string]any

// Serializer transforms a field before it is placed in an event.
type Serializer func(any) any

// Serializers customizes structured fields such as err, req, and res.
type Serializers map[string]Serializer

// DeliveryResult describes what happened to a submitted batch.
type DeliveryResult struct {
	Delivered int
	Failed    int
}

// Transport is the destination used by the asynchronous logger worker.
type Transport interface {
	Send(context.Context, [][]byte) (DeliveryResult, error)
}
