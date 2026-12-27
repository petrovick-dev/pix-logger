package pixlogger

import (
	"context"
	"strings"
	"testing"
)

func TestMarshalEventSkipsReservedFields(t *testing.T) {
	data, err := marshalEvent("service", "1", InfoLevel, "hello", Fields{"level": "fatal", "nested": Fields{"ok": true}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, `"level":55`) {
		t.Fatal("reserved level was overwritten")
	}
	if !strings.Contains(text, `"nested":{"ok":true}`) {
		t.Fatal("nested fields were not preserved")
	}
}

func TestMarshalEventRejectsUnsupportedValues(t *testing.T) {
	_, err := marshalEvent("service", "1", InfoLevel, "hello", Fields{"bad": func() {}}, nil, nil)
	if err == nil {
		t.Fatal("expected serialization error")
	}
}

func TestLoggerUsesCustomSerializers(t *testing.T) {
	transport := &recordingTransport{}
	logger, err := New(Config{
		ProjectName: "service", Version: "1", Transport: transport,
		Serializers: Serializers{"req": func(any) any { return Fields{"method": "GET"} }},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := logger.Info("request", Fields{"req": "opaque"}); err != nil {
		t.Fatal(err)
	}
	if err := logger.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	text := transport.text()
	if !strings.Contains(text, `"req":{"method":"GET"}`) {
		t.Fatalf("serializer not applied: %s", text)
	}
}
