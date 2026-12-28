.DEFAULT_GOAL := test

export SHELL := /bin/bash

# lint all packages, the module root contains no Go files
GOMODS := ./...

include mk/lint.mk

# rebuild coverage.out when any Go source changes
GO_SRCS := $(shell find . -name '*.go' -not -path './tools-bin/*')

include mk/cover.mk

TEST_ARGS ?= -race

.PHONY: all
all:
	go build ./...

.PHONY: test
test:
	go test $(TEST_ARGS) ./...

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  * test:        run unit tests"
	@echo "  * coverage:    run unit tests and check coverage against .testcoverage.yml"
	@echo "  * lint:        lint sources using .golangci.yml"
	@echo "  * help:        print this menu"
