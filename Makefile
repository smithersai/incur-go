GO ?= go
INCUR_TS_REFERENCE ?= /Users/williamcory/wevm-incur

.PHONY: build test test-compile generate lint verify-static verify-parity

# Build all packages and the incur CLI binary
build:
	$(GO) build ./...

# Run all tests
test:
	$(GO) test ./...

# Compile test binaries without launching them. Useful on hosts where executable launch is blocked.
test-compile:
	@set -e; tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	packages=$$($(GO) list ./...); \
	for pkg in $$packages; do \
		name=$$(printf '%s' "$$pkg" | tr '/.' '__'); \
		$(GO) test -c -o "$$tmp/$$name.test" "$$pkg"; \
	done

# Run code generation
generate:
	$(GO) generate ./...

# Run linting via go vet
lint:
	$(GO) vet ./...

verify-static: build lint test-compile

verify-parity:
	node scripts/verify-test-parity.mjs "$(INCUR_TS_REFERENCE)"
