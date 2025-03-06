VERSION ?= 0.1.0
COMMIT = $(shell git rev-parse --short HEAD)
BUILD_DATE = $(shell date -u +'%Y-%m-%d')
LDFLAGS = -X main.Version=$(VERSION) -X main.CommitSHA=$(COMMIT) -X main.BuildDate=$(BUILD_DATE)

.PHONY: build test clean run list-providers version

# Build the annotation parser
build:
	go build -ldflags "$(LDFLAGS)" -o bin/harbinger ./cmd/harbinger

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -rf bin output

# Run the parser on the example project
run:
	go run -ldflags "$(LDFLAGS)" ./cmd/harbinger/main.go generate --project ./examples/example-project --provider terraform --output ./output --languages go

# Run with dry-run mode
dry-run:
	go run -ldflags "$(LDFLAGS)" ./cmd/harbinger/main.go generate --project ./examples/example-project --provider terraform --output ./output --languages go --dry-run

# List available providers
list-providers:
	go run -ldflags "$(LDFLAGS)" ./cmd/harbinger/main.go list-providers

# Show version information
version:
	go run -ldflags "$(LDFLAGS)" ./cmd/harbinger/main.go version

run-with-modules:
	go run ./cmd/harbinger/main.go generate --project ./examples/example-project --provider terraform --output ./output --languages go --module-config ./examples/terraform-modules.yaml

# Generate module documentation
module-docs:
	go run ./cmd/harbinger/main.go docs modules --output ./output
