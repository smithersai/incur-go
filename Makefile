.PHONY: build test generate lint

# Build all packages and the incur CLI binary
build:
	go build ./...

# Run all tests
test:
	go test ./...

# Run code generation
generate:
	go generate ./...

# Run linting via go vet
lint:
	go vet ./...
