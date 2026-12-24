.PHONY: generate lint test test-unit test-integration up down

generate:
	go tool mockery

lint:
	golangci-lint run --config .golangci.yaml

test: test-unit test-integration

test-unit:
	go test ./...

test-integration:
	go test -p 1 -tags=integration ./internal/adapter/postgres/... ./internal/adapter/rediscache/... ./internal/adapter/httpapi/...

up:
	docker compose up --build -d

down:
	docker compose down
