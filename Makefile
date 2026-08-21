.PHONY: fmt lint test build

RB_GOCACHE ?= /tmp/rbcomment-quality-cache
RB_GOLANGCI_CACHE ?= /tmp/rbcomment-golangci-cache

fmt:
	env GOCACHE=$(RB_GOCACHE) GOLANGCI_LINT_CACHE=$(RB_GOLANGCI_CACHE) golangci-lint fmt
	env GOCACHE=$(RB_GOCACHE) GOLANGCI_LINT_CACHE=$(RB_GOLANGCI_CACHE) golangci-lint run --fix ./...
	dprint fmt

lint:
	env GOCACHE=$(RB_GOCACHE) GOLANGCI_LINT_CACHE=$(RB_GOLANGCI_CACHE) golangci-lint run ./...

test:
	env GOCACHE=$(RB_GOCACHE) go test ./...

build:
	env GOCACHE=$(RB_GOCACHE) go build -buildvcs=false ./cmd/rbcomment
