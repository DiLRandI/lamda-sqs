package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"lambda-sqs-s3/internal/model"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	s3Client   *s3.Client
	bucketName string
)

func init() {
	bucketName = os.Getenv("BUCKET_NAME")
	if bucketName == "" {
		// Fail fast; misconfig should be obvious in logs.
		panic("BUCKET_NAME env var is required")
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Errorf("failed to load AWS config: %w", err))
	}

	s3Client = s3.NewFromConfig(cfg)
}

func handler(ctx context.Context, event events.SQSEvent) error {
	for _, record := range event.Records {
		body := record.Body

		var order model.OrderMessage
		err := json.Unmarshal([]byte(body), &order)
		if err != nil {
			return fmt.Errorf("failed to unmarshal SQS message body: %w", err)
		}

		key := fmt.Sprintf(
			"sqs/%s/%d.json",
			time.Now().Format(time.DateOnly),
			order.OrderID,
		)

		_, err = s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket: &bucketName,
			Key:    &key,
			Body:   bytes.NewReader([]byte(body)),
		})
		if err != nil {
			// Returning error => entire batch will be retried (unless you implement partial batch response)
			return fmt.Errorf("putobject failed (key=%s): %w", key, err)
		}
	}

	return nil
}

func main() {
	lambda.Start(handler)
}
