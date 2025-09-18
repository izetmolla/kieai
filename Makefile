.PHONY: test build clean example lint fmt

# Build the library
build:
	go build ./...

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -cover ./...

# Build example
example:
	cd examples && go build -o example main.go

# Run example (requires KIEAI_API_KEY environment variable)
run-example: example
	cd examples && ./example

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Clean build artifacts
clean:
	go clean
	rm -f examples/example

# Install dependencies
deps:
	go mod tidy
	go mod download

# Run all checks
check: fmt lint test

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the library"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage"
	@echo "  example      - Build example"
	@echo "  run-example  - Build and run example"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code"
	@echo "  clean        - Clean build artifacts"
	@echo "  deps         - Install dependencies"
	@echo "  check        - Run all checks (fmt, lint, test)"
	@echo "  help         - Show this help"
