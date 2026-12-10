SHELL := /bin/bash
GOBIN := $(shell go env GOPATH)/bin
WAILS := $(GOBIN)/wails

.PHONY: dev build test integration tidy

# Run the app from source with hot reload (Vite + Wails dev server).
dev:
	$(WAILS) dev

# Package the native app into build/bin.
build:
	$(WAILS) build

test:
	go test ./...

# Exercise the real pyenv and create a real virtualenv.
integration:
	PYENVDESK_INTEGRATION=1 go test ./internal/pyenv ./internal/venv -v

tidy:
	go mod tidy
