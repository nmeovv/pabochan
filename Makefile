.PHONY: all build run test lint

DEV_DATABASE_URL = postgres://postgres:dev@127.0.0.1:5440/postgres?sslmode=disable

all: lint test build

build:
	blood build . -o chan

run: build
	set -a && . ./.env && set +a && ./chan

.PHONY: dev dev-db
dev: build dev-db
	set -a && if [ -f .env ]; then . ./.env; fi && set +a && \
	export SECRET="$${SECRET:-local-development-secret-not-for-production}" && \
	export DATABASE_URL="$(DEV_DATABASE_URL)" DATA_DIR="$$HOME/.cache/pabochan-dev" && \
	export ADDR=127.0.0.1:8080 BASE_URL=http://127.0.0.1:8080 && \
	mkdir -p "$$DATA_DIR" && ./chan $(ARGS)

dev-db:
	docker compose -f compose.dev.yaml up -d --wait

test:
	blood test .

lint:
	blood check .
	blood lint .
