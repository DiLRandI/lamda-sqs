# Detailed documentation

## Overview

This project has two Go Lambda functions managed by AWS SAM:

- `sqs_to_s3`: SQS event source ➜ writes each message body to S3.
- `api_get_s3`: API Gateway GET ➜ reads an object from S3 by key and returns JSON.

SQS and S3 are **external** resources passed in as SAM parameters: `BucketName` and `QueueArn`.

## SAM template

- `template.yaml` defines both functions and the API route:
  - `sqs_to_s3` uses the SQS event source mapping (`Queue` expects ARN).
  - `api_get_s3` uses an `Api` event with `Path: /object/{key+}` (greedy) and `Method: get`.
- Both functions use `provided.al2023` runtime and deploy prebuilt binaries from `./build/*`.

## Build & deploy

The Makefile compiles the Go binaries (for Linux AMD64 / x86_64) into `./build`:

- `build/sqs_to_s3/bootstrap`
- `build/api_get_s3/bootstrap`

The SAM template points to those folders via `CodeUri`, so deployment is a straight package/deploy using `samlocal` (LocalStack) or `sam deploy` (AWS).

## Makefile targets

- `make localstack-up` — start LocalStack
- `make localstack-down` — stop LocalStack
- `make localstack-logs` — tail logs
- `make create-resources` — create S3 bucket + SQS queue in LocalStack
- `make build` — build both Lambda binaries
- `make deploy-local` — deploy SAM stack into LocalStack (depends on `build`)
- `make send-message` — send a test SQS message
- `make api-get KEY=...` — invoke API Gateway to fetch the object by key
  - The Makefile URL-encodes the key (so slashes and spaces are handled safely).

Defaults can be overridden:

```
STACK_NAME=sqs-to-s3-local
REGION=eu-west-1
BUCKET=sqs-to-s3-local-bucket
QUEUE=sqs-to-s3-local-queue
```

## API usage

Request:

```
GET /object/{key+}
```

Response (JSON):

```
{ "key": "...", "data": "..." }
```

## LocalStack notes

- LocalStack runs on `http://localhost:4566`.
- `samlocal` is used to deploy the SAM stack into LocalStack.
- The Makefile uses the LocalStack endpoint for all AWS CLI calls.

## Testing approach

A full-stack LocalStack integration test harness is present in `integ/`. It uses Testcontainers to:

1. Start LocalStack
2. Create S3 and SQS
3. Deploy SAM stack into LocalStack
4. Send SQS message
5. Assert object in S3

## Troubleshooting

- If the API route returns 404, verify the stack deployed and the API Gateway is created.
- If `api-get` fails, ensure the key matches the S3 object key exactly (including prefix and date).
- If builds fail, check that `GOOS=linux GOARCH=arm64 CGO_ENABLED=0` is supported in your environment.
