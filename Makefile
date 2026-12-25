# Single verify entry point: build, unit tests, lint. Exits non-zero on any failure.
#
# Hard constraint: verify must never touch real GCP. Surveyor and CLI tests use
# stubs/fakes; the Postgres store tests use a disposable local Docker container
# (or CADASTRE_TEST_DATABASE_URL) and skip when neither is available.

.PHONY: verify setup build test lint release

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

# Release archives, one per platform, in dist/. The release workflow runs this
# on the release tag, sets VERSION to the tag, and attaches every file in dist/.
VERSION ?= dev
PLATFORMS ?= linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

release:
	rm -rf dist
	@set -e; for p in $(PLATFORMS); do \
	  os=$${p%/*}; arch=$${p#*/}; out="bin/release/$$os-$$arch"; \
	  rm -rf "$$out"; mkdir -p "$$out" dist; \
	  echo "build $$p"; \
	  CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -o "$$out/" ./cmd/cadastre; \
	  cp LICENSE "$$out/"; \
	  tar -C "$$out" -czf "dist/cadastre_$(VERSION)_$${os}_$$arch.tar.gz" cadastre LICENSE; \
	done
	cd dist && shasum -a 256 *.tar.gz > checksums.txt
