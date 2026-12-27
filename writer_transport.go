package pixlogger

import (
	"context"
	"io"
)

type writerTransport struct{ output io.Writer }

func newWriterTransport(output io.Writer) Transport {
	return &writerTransport{output: output}
}

func (t *writerTransport) Send(_ context.Context, records [][]byte) (DeliveryResult, error) {
	for index, record := range records {
		if _, err := t.output.Write(record); err != nil {
			return DeliveryResult{Delivered: index, Failed: len(records) - index}, err
		}
	}
	return DeliveryResult{Delivered: len(records)}, nil
}
