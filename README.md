# lambda-sqs-s3

SQS ➜ Go Lambda ➜ S3, plus a read API (Go Lambda + API Gateway) that fetches objects from S3 by key. SQS and S3 are external to the stack and passed in as parameters.

## High-level architecture

```mermaid
flowchart LR
  subgraph External
    Q[SQS Queue]
    B[S3 Bucket]
  end

  Q -->|batch| L1[Lambda: sqs_to_s3]
  L1 -->|PutObject| B

  APIGW[API Gateway] --> L2[Lambda: api_get_s3]
  L2 -->|GetObject| B
```

## Key behaviors

- `sqs_to_s3` writes each SQS message body to S3 under `sqs/YYYY-MM-DD/{messageId}_{hash}.json`.
- `api_get_s3` reads `GET /object/{key+}` (greedy path) and returns `{ "key": "...", "data": "..." }`.
- Keys must match the exact S3 object key (including prefix and date).
- Lambda binaries are built in the Makefile and deployed from `./build/*` (SAM `BuildMethod` is not used).

## Prerequisites

- Go
- Docker
- AWS CLI (`aws`)
- AWS SAM CLI (`sam`)
- LocalStack wrapper (`samlocal`) for LocalStack deploys

## LocalStack quickstart

1) Start LocalStack
```
make localstack-up
```

2) Create external resources
```
make create-resources
```

3) Build and deploy the stack into LocalStack
```
make deploy-local
```

4) Send an SQS message (writes to S3)
```
make send-message
```

5) Read the object back via API Gateway (replace with a real key)
```
make api-get KEY=sqs/2026-01-02/your_key.json
```

## Repository layout

```
.
├─ cmd/
│  ├─ sqs_to_s3/        # SQS -> S3 Lambda
│  └─ api_get_s3/       # API -> S3 Lambda
├─ build/               # Built artifacts (created by Makefile)
├─ docker-compose.yml   # LocalStack
├─ template.yaml        # SAM template
├─ Makefile
└─ docs/
   └─ DETAILS.md
```

## Parameters

- `BucketName`: existing S3 bucket name
- `QueueArn`: existing SQS queue ARN

See `docs/DETAILS.md` for implementation notes and troubleshooting.
