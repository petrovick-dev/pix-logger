package pixlogger

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordingTransport struct {
	mu      sync.Mutex
	records [][]byte
	err     error
}

func (t *recordingTransport) Send(_ context.Context, records [][]byte) (DeliveryResult, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return DeliveryResult{Failed: len(records)}, t.err
	}
	for _, record := range records {
		t.records = append(t.records, append([]byte(nil), record...))
	}
	return DeliveryResult{Delivered: len(records)}, nil
}

func (t *recordingTransport) text() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var output strings.Builder
	for _, record := range t.records {
		output.Write(record)
	}
	return output.String()
}

func TestLoggerEmitsStructuredEventAndContext(t *testing.T) {
	transport := &recordingTransport{}
	logger, err := New(Config{ProjectName: "synthetic-service", Version: "1.0.0", Level: TraceLevel, Transport: transport, FlushInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	logger.AddContext(Fields{"requestId": "req-123"})
	if err := logger.Info("received", Fields{"amount": 10}); err != nil {
		t.Fatal(err)
	}
	if err := logger.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	text := transport.text()
	for _, expected := range []string{`"level":30`, `"name":"synthetic-service"`, `"requestId":"req-123"`, `"amount":10`, `"msg":"received"`} {
		if !strings.Contains(text, expected) {
			t.Fatalf("missing %s in %s", expected, text)
		}
	}
}

func TestLoggerCanClearContext(t *testing.T) {
	transport := &recordingTransport{}
	logger, err := New(Config{ProjectName: "service", Version: "1", Transport: transport})
	if err != nil {
		t.Fatal(err)
	}
	logger.AddContext(Fields{"requestId": "req-123"})
	logger.ClearContext()
	if err := logger.Info("after clear"); err != nil {
		t.Fatal(err)
	}
	if err := logger.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(transport.text(), "req-123") {
		t.Fatal("cleared context was emitted")
	}
}

func TestLoggerFiltersLevelsAndRejectsAfterClose(t *testing.T) {
	transport := &recordingTransport{}
	logger, err := New(Config{ProjectName: "service", Version: "1", Level: WarnLevel, Transport: transport})
	if err != nil {
		t.Fatal(err)
	}
	if err := logger.Info("ignored"); err != nil {
		t.Fatal(err)
	}
	if err := logger.Warn("accepted"); err != nil {
		t.Fatal(err)
	}
	if err := logger.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := logger.Error("late"); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed, got %v", err)
	}
	if strings.Contains(transport.text(), "ignored") {
		t.Fatal("filtered event was delivered")
	}
}

func TestLoggerSanitizesSensitiveValues(t *testing.T) {
	transport := &recordingTransport{}
	logger, err := New(Config{ProjectName: "service", Version: "1", Transport: transport, FlushInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	logger.AddSensitiveData("token+value")
	if err := logger.Error("token+value", Fields{"token": "token+value"}); err != nil {
		t.Fatal(err)
	}
	if err := logger.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(transport.text(), "token+value") {
		t.Fatal("sensitive value leaked")
	}
}

func TestLoggerCloseHonorsContext(t *testing.T) {
	transport := &recordingTransport{err: errors.New("unavailable")}
	logger, err := New(Config{ProjectName: "service", Version: "1", Transport: transport, MaxRetries: 1, FlushInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if err := logger.Info("event"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := logger.Close(ctx); err == nil {
		t.Fatal("expected transport failure")
	}
}

type blockingTransport struct {
	started   chan struct{}
	release   chan struct{}
	calls     int
	startOnce sync.Once
}

func (t *blockingTransport) Send(_ context.Context, records [][]byte) (DeliveryResult, error) {
	t.calls++
	t.startOnce.Do(func() { close(t.started) })
	<-t.release
	return DeliveryResult{Delivered: len(records)}, nil
}

func TestLoggerReportsQueueSaturation(t *testing.T) {
	transport := &blockingTransport{started: make(chan struct{}), release: make(chan struct{})}
	logger, err := New(Config{ProjectName: "service", Version: "1", Transport: transport, QueueCapacity: 1, BatchSize: 1, FlushInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if err := logger.Info("first"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-transport.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
	if err := logger.Info("second"); err != nil {
		t.Fatal(err)
	}
	if err := logger.Info("third"); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("expected queue full, got %v", err)
	}
	close(transport.release)
	if err := logger.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if logger.Stats().Dropped != 1 {
		t.Fatalf("stats=%+v", logger.Stats())
	}
}

func BenchmarkLoggerInfo(b *testing.B) {
	transport := &recordingTransport{}
	logger, err := New(Config{ProjectName: "service", Version: "1", Transport: transport, QueueCapacity: b.N + 1, FlushInterval: time.Hour})
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = logger.Info("benchmark", Fields{"index": i})
	}
	b.StopTimer()
	_ = logger.Close(context.Background())
}
