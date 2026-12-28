.DEFAULT_GOAL := test

export SHELL := /bin/bash

# lint all packages, the module root contains no Go files
GOMODS := ./...

include mk/lint.mk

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
	@echo "  * test:  run unit tests"
	@echo "  * lint:  lint sources using .golangci.yml"
	@echo "  * help:  print this menu"
