BINARY_NAME := unifi-cli
MODULE := github.com/AvogadroSG1/unifi-cli
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -ldflags "-s -w -X $(MODULE)/cmd.version=$(VERSION) -X $(MODULE)/cmd.commit=$(COMMIT) -X $(MODULE)/cmd.buildDate=$(BUILD_DATE)"

.PHONY: build test lint clean install run tidy fmt vet cover ci install-skill

## build: Build the binary
build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

## install: Install to $GOPATH/bin
install:
	go install $(LDFLAGS) .

## test: Run all tests with race detector
test:
	go test -race -count=1 ./...

## test-v: Run all tests verbose
test-v:
	go test -race -v -count=1 ./...

## cover: Run tests with coverage
cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run golangci-lint
lint:
	golangci-lint run

## lint-fix: Run golangci-lint with auto-fix
lint-fix:
	golangci-lint run --fix

## fmt: Format code
fmt:
	gofmt -s -w .
	goimports -w .

## vet: Run go vet
vet:
	go vet ./...

## tidy: Tidy go.mod
tidy:
	go mod tidy

## clean: Remove build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

## run: Build and run with args (usage: make run ARGS="system info")
run: build
	./$(BINARY_NAME) $(ARGS)

## ci: Run the same checks as GitHub Actions (lint, test, build)
ci: lint test build

## install-skill: Symlink Claude Code skill to ~/.claude/skills/
install-skill:
	ln -sfn $(CURDIR)/skill/unifi-cli $(HOME)/.claude/skills/unifi-cli

## help: Show this help
help:
	@grep -E '^## ' Makefile | sed 's/## //' | column -t -s ':'
