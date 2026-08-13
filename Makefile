.PHONY: build test test-race test-integration conformance sim lint audit clean install

BINARY ?= acn
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/jrcalgo/AgentContract/internal/version.Version=$(VERSION)

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

install: build
	install -m 755 bin/$(BINARY) $(GOPATH)/bin/$(BINARY)

test:
	go test ./...

test-race:
	go test -race ./...

test-integration:
	go test -tags=integration ./...

conformance:
	go test -tags=conformance ./internal/testkit/...

sim:
	go test -tags=sim ./internal/testkit/... -run Sim

lint:
	go vet ./...
	@command -v staticcheck >/dev/null 2>&1 && staticcheck ./... || true
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || true

audit:
	go mod verify
	@command -v govulncheck >/dev/null 2>&1 && govulncheck ./... || true

clean:
	rm -rf bin/
