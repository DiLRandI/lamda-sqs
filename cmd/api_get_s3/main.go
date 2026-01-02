package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"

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
		panic("BUCKET_NAME env var is required")
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Errorf("failed to load AWS config: %w", err))
	}

	s3Client = s3.NewFromConfig(cfg)
}

type responseBody struct {
	Key  string `json:"key"`
	Data string `json:"data"`
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	key := ""
	if req.PathParameters != nil {
		key = req.PathParameters["key"]
	}

	if key == "" {
		return jsonResponse(400, map[string]string{"error": "missing path parameter: key"})
	}

	key, err := url.QueryUnescape(key)
	if err != nil {
		err = errors.Join(err, fmt.Errorf("error unescaping key: %s", key))
		return jsonResponse(400, map[string]string{"error": err.Error()})
	}

	out, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucketName,
		Key:    &key,
	})
	if err != nil {
		err = errors.Join(err, fmt.Errorf("error requesting %s", key))
		return jsonResponse(404, map[string]string{"error": err.Error()})
	}
	defer out.Body.Close()

	b, err := io.ReadAll(out.Body)
	if err != nil {
		return jsonResponse(500, map[string]string{"error": "failed to read object"})
	}

	return jsonResponse(200, responseBody{Key: key, Data: string(b)})
}

func jsonResponse(status int, body any) (events.APIGatewayProxyResponse, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(b),
	}, nil
}

func main() {
	lambda.Start(handler)
}
