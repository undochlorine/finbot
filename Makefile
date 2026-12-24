.PHONY: generate lint test test-unit test-web test-integration web up down

generate:
	go tool mockery

lint:
	golangci-lint run --config .golangci.yaml

test: test-unit test-integration

web:
	cd web && npm ci && npm run build

test-web:
	cd web && npm ci && npm test

test-unit: test-web
	go test ./...

test-integration:
	go test -p 1 -tags=integration ./internal/adapter/postgres/... ./internal/adapter/rediscache/... ./internal/adapter/httpapi/...

up:
	docker compose up --build -d

down:
	docker compose down
