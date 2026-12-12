# Single verify entry point: build, unit tests, lint. Exits non-zero on any failure.
#
# Hard constraint: verify must never touch real GCP. Surveyor and CLI tests use
# stubs/fakes; the Postgres store tests use a disposable local Docker container
# (or CADASTRE_TEST_DATABASE_URL) and skip when neither is available.

.PHONY: verify setup build test lint

verify: build test lint

setup:
	go mod download

build:
	go build ./...

test:
	go test ./...

lint:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	go vet ./...
