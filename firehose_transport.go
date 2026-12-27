package pixlogger

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
)

// FirehoseClient is the minimal AWS Firehose operation required by the logger.
// The concrete AWS SDK client can be adapted without coupling Logger to it.
type FirehoseClient interface {
	PutRecordBatch(context.Context, string, [][]byte) (DeliveryResult, error)
}

type firehoseTransport struct {
	client FirehoseClient
	stream string
}

// NewFirehoseTransport creates a Firehose destination using an injected client.
func NewFirehoseTransport(client FirehoseClient, stream string) Transport {
	return &firehoseTransport{client: client, stream: stream}
}

func (t *firehoseTransport) Send(ctx context.Context, records [][]byte) (DeliveryResult, error) {
	return t.client.PutRecordBatch(ctx, t.stream, records)
}

type awsFirehoseTransport struct {
	client AWSFirehoseAPI
	stream string
}

// AWSFirehoseAPI is the subset of the AWS SDK client required by this package.
type AWSFirehoseAPI interface {
	PutRecordBatch(context.Context, *firehose.PutRecordBatchInput, ...func(*firehose.Options)) (*firehose.PutRecordBatchOutput, error)
}

// NewAWSFirehoseTransport adapts the AWS SDK v2 Firehose client to Transport.
func NewAWSFirehoseTransport(client AWSFirehoseAPI, stream string) Transport {
	return &awsFirehoseTransport{client: client, stream: stream}
}

func (t *awsFirehoseTransport) Send(ctx context.Context, records [][]byte) (DeliveryResult, error) {
	var result DeliveryResult
	for start := 0; start < len(records); start += 1000 {
		end := start + 1000
		if end > len(records) {
			end = len(records)
		}
		batch := make([]types.Record, 0, end-start)
		for _, record := range records[start:end] {
			batch = append(batch, types.Record{Data: record})
		}
		output, err := t.client.PutRecordBatch(ctx, &firehose.PutRecordBatchInput{
			DeliveryStreamName: &t.stream,
			Records:            batch,
		})
		if err != nil {
			return result, err
		}
		failed := 0
		if output != nil && output.FailedPutCount != nil {
			failed = int(*output.FailedPutCount)
		}
		result.Failed += failed
		result.Delivered += len(batch) - failed
	}
	return result, nil
}
