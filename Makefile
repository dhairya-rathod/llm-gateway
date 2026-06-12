.PHONY: run build test clean lint docker-up docker-down

# ─── Go ────────────────────────────────────────────────

run:
	go run ./cmd/gateway

build:
	CGO_ENABLED=0 go build -o bin/gateway ./cmd/gateway

test:
	go test ./... -v -count=1

test-race:
	go test ./... -race -count=1

lint:
	go vet ./...
	@which staticcheck 2>/dev/null || go install honnef.co/go/tools/cmd/staticcheck@latest
	staticcheck ./...

clean:
	rm -rf bin/

# ─── Docker ─────────────────────────────────────────────

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

# ─── Database ────────────────────────────────────────────

migrate:
	psql -h localhost -U postgres -d llmgateway -f db/migrations/001_initial.sql

# ─── Load Test ────────────────────────────────────────────

load-test:
	@which k6 2>/dev/null || (echo "Install k6: https://k6.io/docs/getting-started/installation/" && exit 1)
	k6 run tests/load/benchmark.js

# ─── Help ────────────────────────────────────────────────

help:
	@echo "Usage:"
	@echo "  make run        — Start the gateway (dev)"
	@echo "  make build      — Build binary to bin/"
	@echo "  make test       — Run all tests"
	@echo "  make lint       — Lint the code"
	@echo "  make docker-up  — Start full stack with Docker Compose"
	@echo "  make migrate    — Run DB migrations"
