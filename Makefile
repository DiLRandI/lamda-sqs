.PHONY: build localstack-up localstack-down localstack-logs create-resources deploy-local send-message api-get

STACK_NAME ?= sqs-to-s3-local
REGION ?= eu-west-1
BUCKET ?= sqs-to-s3-local-bucket
QUEUE ?= sqs-to-s3-local-queue

LOCALSTACK_ENDPOINT := http://localhost:4566


localstack-up:
	docker compose up -d localstack

localstack-down:
	docker compose down

localstack-logs:
	docker compose logs -f localstack

create-resources:
	aws --endpoint-url=$(LOCALSTACK_ENDPOINT) s3 mb s3://$(BUCKET)
	aws --endpoint-url=$(LOCALSTACK_ENDPOINT) sqs create-queue --queue-name $(QUEUE)

build:
	mkdir -p build/sqs_to_s3 build/api_get_s3
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -v -ldflags="-s -w" -trimpath -tags lambda.norpc -o build/sqs_to_s3/bootstrap ./cmd/sqs_to_s3
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -v -ldflags="-s -w" -trimpath -tags lambda.norpc -o build/api_get_s3/bootstrap ./cmd/api_get_s3

# Deploy SAM stack into LocalStack using samlocal
# Requires: samlocal installed (LocalStack wrapper)
deploy-local: build
	QUEUE_ARN=$$(aws --endpoint-url=$(LOCALSTACK_ENDPOINT) sqs get-queue-attributes \
		--queue-url $(LOCALSTACK_ENDPOINT)/000000000000/$(QUEUE) \
		--attribute-names QueueArn \
		--query 'Attributes.QueueArn' --output text) ; \
	samlocal deploy --stack-name $(STACK_NAME) --resolve-s3 --capabilities CAPABILITY_IAM \
		--parameter-overrides BucketName=$(BUCKET) QueueArn=$${QUEUE_ARN}

send-message:
	aws --endpoint-url=$(LOCALSTACK_ENDPOINT) sqs send-message \
		--queue-url $(LOCALSTACK_ENDPOINT)/000000000000/$(QUEUE) \
		--message-body '{"orderId":123,"status":"NEW"}'

# Invoke the API Gateway endpoint via LocalStack (requires a deployed stack).
# Usage: make api-get KEY=path/to/object
api-get:
	@test -n "$(KEY)" || (echo "KEY is required. Example: make api-get KEY=sqs/2026-01-02/123.json" && exit 1)
	API_ID=$$(aws --endpoint-url=$(LOCALSTACK_ENDPOINT) cloudformation list-stack-resources \
		--stack-name $(STACK_NAME) \
		--query 'StackResourceSummaries[?ResourceType==`AWS::ApiGateway::RestApi`].PhysicalResourceId' \
		--output text) ; \
	test -n "$$API_ID" || (echo "API not found for stack $(STACK_NAME). Did you deploy?" && exit 1) ; \
	ENC_KEY=$$(python3 -c 'import sys,urllib.parse; print(urllib.parse.quote(sys.argv[1], safe=""))' "$(KEY)") ; \
	echo "Fetching object from API Gateway: $$API_ID, key=$(KEY)" ; \
	echo "==========================================" ; \
	curl -sS "$(LOCALSTACK_ENDPOINT)/restapis/$$API_ID/Prod/_user_request_/object/$$ENC_KEY" | cat \
