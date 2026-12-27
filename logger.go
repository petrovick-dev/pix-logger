package pixlogger

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrClosed    = errors.New("pix-logger: logger is closed")
	ErrQueueFull = errors.New("pix-logger: queue is full")
)

type Config struct {
	ProjectName   string
	Version       string
	Level         Level
	Environment   string
	DefaultFields Fields
	Serializers   Serializers
	Output        io.Writer
	Transport     Transport
	QueueCapacity int
	BatchSize     int
	FlushInterval time.Duration
	MaxRetries    int
}

type Stats struct {
	Accepted            uint64
	Dropped             uint64
	Delivered           uint64
	Failed              uint64
	LastDeliveryLatency time.Duration
}

type Logger struct {
	projectName string
	version     string
	level       Level
	queue       chan []byte
	transport   Transport
	batchSize   int
	interval    time.Duration
	maxRetries  int

	mu          sync.RWMutex
	context     Fields
	sensitive   []string
	serializers Serializers
	closed      bool
	closeOnce   sync.Once
	workerDone  chan struct{}
	lastErr     error
	shutdownCtx context.Context

	accepted    atomic.Uint64
	dropped     atomic.Uint64
	delivered   atomic.Uint64
	failed      atomic.Uint64
	lastLatency atomic.Int64
}

func New(config Config) (*Logger, error) {
	if config.ProjectName == "" {
		return nil, errors.New("pix-logger: project name is required")
	}
	if config.Version == "" {
		return nil, errors.New("pix-logger: version is required")
	}
	if config.Level == 0 {
		config.Level = InfoLevel
	}
	if config.QueueCapacity <= 0 {
		config.QueueCapacity = 1000
	}
	if config.BatchSize <= 0 {
		config.BatchSize = 1000
	}
	if config.FlushInterval <= 0 {
		config.FlushInterval = time.Second
	}
	if config.MaxRetries < 0 {
		config.MaxRetries = 0
	}
	if config.Transport == nil {
		if config.Output == nil {
			config.Output = os.Stdout
		}
		config.Transport = newWriterTransport(config.Output)
	}
	defaultFields := cloneFields(config.DefaultFields)
	if config.Environment != "" {
		defaultFields["env"] = config.Environment
	}
	logger := &Logger{
		projectName: config.ProjectName,
		version:     config.Version,
		level:       config.Level,
		queue:       make(chan []byte, config.QueueCapacity),
		transport:   config.Transport,
		batchSize:   config.BatchSize,
		interval:    config.FlushInterval,
		maxRetries:  config.MaxRetries,
		context:     defaultFields,
		serializers: cloneSerializers(config.Serializers),
		workerDone:  make(chan struct{}),
	}
	go logger.run()
	return logger, nil
}

func (l *Logger) Trace(message string, fields ...Fields) error {
	return l.log(TraceLevel, message, fields...)
}
func (l *Logger) Debug(message string, fields ...Fields) error {
	return l.log(DebugLevel, message, fields...)
}
func (l *Logger) Info(message string, fields ...Fields) error {
	return l.log(InfoLevel, message, fields...)
}
func (l *Logger) Warn(message string, fields ...Fields) error {
	return l.log(WarnLevel, message, fields...)
}
func (l *Logger) Error(message string, fields ...Fields) error {
	return l.log(ErrorLevel, message, fields...)
}
func (l *Logger) Critical(message string, fields ...Fields) error {
	return l.log(CriticalLevel, message, fields...)
}
func (l *Logger) Fatal(message string, fields ...Fields) error {
	return l.log(FatalLevel, message, fields...)
}

func (l *Logger) log(level Level, message string, fields ...Fields) error {
	if level < l.level {
		return nil
	}
	l.mu.RLock()
	if l.closed {
		l.mu.RUnlock()
		l.dropped.Add(1)
		return ErrClosed
	}
	merged := cloneFields(l.context)
	for _, extra := range fields {
		for key, value := range extra {
			merged[key] = value
		}
	}
	sensitive := append([]string(nil), l.sensitive...)
	serializers := cloneSerializers(l.serializers)
	l.mu.RUnlock()
	data, err := marshalEvent(l.projectName, l.version, level, message, merged, sensitive, serializers)
	if err != nil {
		return err
	}
	select {
	case l.queue <- data:
		l.accepted.Add(1)
		return nil
	default:
		l.dropped.Add(1)
		return ErrQueueFull
	}
}

func (l *Logger) AddContext(fields Fields) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.context == nil {
		l.context = make(Fields)
	}
	for key, value := range fields {
		l.context[key] = value
	}
}

func (l *Logger) ClearContext() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.context = make(Fields)
}

func (l *Logger) AddSensitiveData(values ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, value := range values {
		if text := fmt.Sprint(value); text != "" {
			l.sensitive = append(l.sensitive, text)
		}
	}
}

func (l *Logger) Stats() Stats {
	return Stats{Accepted: l.accepted.Load(), Dropped: l.dropped.Load(), Delivered: l.delivered.Load(), Failed: l.failed.Load(), LastDeliveryLatency: time.Duration(l.lastLatency.Load())}
}

func (l *Logger) Close(ctx context.Context) error {
	l.closeOnce.Do(func() {
		l.mu.Lock()
		l.closed = true
		l.shutdownCtx = ctx
		close(l.queue)
		l.mu.Unlock()
	})
	select {
	case <-l.workerDone:
		l.mu.RLock()
		err := l.lastErr
		l.mu.RUnlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *Logger) run() {
	defer close(l.workerDone)
	ticker := time.NewTicker(l.interval)
	defer ticker.Stop()
	var batch [][]byte
	flush := func() {
		if len(batch) == 0 {
			return
		}
		started := time.Now()
		result, err := l.sendWithRetry(l.deliveryContext(), batch)
		l.lastLatency.Store(time.Since(started).Nanoseconds())
		l.delivered.Add(uint64(result.Delivered))
		l.failed.Add(uint64(result.Failed))
		if err != nil {
			l.mu.Lock()
			l.lastErr = err
			l.mu.Unlock()
		}
		batch = nil
	}
	for {
		select {
		case record, ok := <-l.queue:
			if !ok {
				for record := range l.queue {
					batch = append(batch, record)
					if len(batch) >= l.batchSize {
						flush()
					}
				}
				flush()
				return
			}
			batch = append(batch, record)
			if len(batch) >= l.batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (l *Logger) sendWithRetry(ctx context.Context, records [][]byte) (DeliveryResult, error) {
	var last DeliveryResult
	var err error
	for attempt := 0; attempt <= l.maxRetries; attempt++ {
		last, err = l.transport.Send(ctx, records)
		if err == nil {
			if last.Failed == 0 {
				return last, nil
			}
			return last, fmt.Errorf("pix-logger: transport partially failed: %d records", last.Failed)
		}
	}
	if err == nil {
		err = errors.New("pix-logger: transport failed to deliver all records")
	}
	return last, err
}

func cloneFields(fields Fields) Fields {
	clone := make(Fields, len(fields))
	for key, value := range fields {
		clone[key] = value
	}
	return clone
}

func cloneSerializers(serializers Serializers) Serializers {
	clone := make(Serializers, len(serializers))
	for key, serializer := range serializers {
		clone[key] = serializer
	}
	return clone
}

func (l *Logger) deliveryContext() context.Context {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.shutdownCtx != nil {
		return l.shutdownCtx
	}
	return context.Background()
}
