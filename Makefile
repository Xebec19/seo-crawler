BINARY     := seo-crawler
CMD        := ./cmd/crawler
BUILD_DIR  := bin
MODULE     := $(shell go list -m)

GOFLAGS    := -trimpath
LDFLAGS    := -s -w

.PHONY: all build run install clean tidy vet test lint help

all: build

## build: compile the binary to bin/seo-crawler
build:
	@mkdir -p $(BUILD_DIR)
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) $(CMD)

## run: build and run with URL= (e.g. make run URL=https://example.com)
run: build
	./$(BUILD_DIR)/$(BINARY) $(URL)

## install: install binary to $GOPATH/bin
install:
	go install $(GOFLAGS) -ldflags "$(LDFLAGS)" $(CMD)

## tidy: tidy and verify go modules
tidy:
	go mod tidy
	go mod verify

## vet: run go vet
vet:
	go vet ./...

## test: run all tests
test:
	go test -race -count=1 ./...

## lint: run golangci-lint (must be installed)
lint:
	golangci-lint run ./...

## clean: remove build artifacts and generated reports
clean:
	rm -rf $(BUILD_DIR)
	rm -f seo-report-*.html

## help: list available targets
help:
	@grep -E '^## ' Makefile | sed 's/^## /  /'
