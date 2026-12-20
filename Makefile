build:
	go build -mod=vendor -o miniflux-digest ./cmd/miniflux-digest

test:
	go test -mod=vendor ./...

test-coverage:
	./scripts/check-coverage.sh 60

test-coverage-full:
	./scripts/check-coverage.sh --mode=functions 60

lint:
	golangci-lint run

vendor:
	go mod vendor

check: vendor
	$(MAKE) lint test

all: check
	$(MAKE) build

preview-docker:
	@trap "exit 0" INT; docker compose up --build

.PHONY: build test test-coverage test-coverage-full lint vendor check all preview-docker
