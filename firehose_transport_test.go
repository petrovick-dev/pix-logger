package pixlogger

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
)

type fakeFirehose struct {
	stream  string
	records [][]byte
}

func (f *fakeFirehose) PutRecordBatch(_ context.Context, stream string, records [][]byte) (DeliveryResult, error) {
	f.stream = stream
	f.records = records
	return DeliveryResult{Delivered: len(records)}, nil
}

func TestFirehoseTransportDelegatesBatch(t *testing.T) {
	client := &fakeFirehose{}
	transport := NewFirehoseTransport(client, "synthetic-stream")
	result, err := transport.Send(context.Background(), [][]byte{[]byte("one")})
	if err != nil || result.Delivered != 1 || client.stream != "synthetic-stream" {
		t.Fatalf("result=%+v stream=%q", result, client.stream)
	}
}

type fakeAWSFirehose struct {
	calls int
	sizes []int
}

func (f *fakeAWSFirehose) PutRecordBatch(_ context.Context, input *firehose.PutRecordBatchInput, _ ...func(*firehose.Options)) (*firehose.PutRecordBatchOutput, error) {
	f.calls++
	f.sizes = append(f.sizes, len(input.Records))
	return &firehose.PutRecordBatchOutput{FailedPutCount: new(int32), RequestResponses: make([]types.PutRecordBatchResponseEntry, len(input.Records))}, nil
}

func TestAWSFirehoseTransportSplitsBatches(t *testing.T) {
	client := &fakeAWSFirehose{}
	transport := NewAWSFirehoseTransport(client, "synthetic-stream")
	records := make([][]byte, 1001)
	result, err := transport.Send(context.Background(), records)
	if err != nil || result.Delivered != 1001 || client.calls != 2 || client.sizes[0] != 1000 || client.sizes[1] != 1 {
		t.Fatalf("result=%+v calls=%d sizes=%v", result, client.calls, client.sizes)
	}
}
