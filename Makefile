.PHONY: all generate build run test lint

DEV_DATABASE_URL = postgres://postgres:dev@127.0.0.1:5440/postgres?sslmode=disable

all: lint test build

generate:
	go tool templ generate

build: generate
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o chan ./cmd/chan

run: generate
	set -a && . ./.env && set +a && go run ./cmd/chan

.PHONY: dev dev-db
dev: generate dev-db
	set -a && if [ -f .env ]; then . ./.env; fi && set +a && \
	export SECRET="$${SECRET:-local-development-secret-not-for-production}" && \
	export DATABASE_URL="$(DEV_DATABASE_URL)" DATA_DIR="$$HOME/.cache/pabochan-dev" && \
	export ADDR=127.0.0.1:8080 BASE_URL=http://127.0.0.1:8080 && \
	mkdir -p "$$DATA_DIR" && go run ./cmd/chan $(ARGS)

dev-db:
	docker compose -f compose.dev.yaml up -d --wait

# Set TEST_DATABASE_URL to a server where tests may create databases. CI=1 turns skipped tests into failures.
test: generate
	CI=1 go test -race ./...

lint: generate
	golangci-lint run
	go tool templ fmt -fail internal/web/view

.PHONY: browser
browser: generate
	CI=1 go test -tags browser -count=1 -run Browser ./internal/web
