package pixlogger

import (
	"context"
	"strings"
	"testing"
)

func TestWriterTransportWritesRecords(t *testing.T) {
	var output strings.Builder
	transport := newWriterTransport(&output)
	result, err := transport.Send(context.Background(), [][]byte{[]byte("a\n"), []byte("b\n")})
	if err != nil {
		t.Fatal(err)
	}
	if result.Delivered != 2 || output.String() != "a\nb\n" {
		t.Fatalf("result=%+v output=%q", result, output.String())
	}
}
