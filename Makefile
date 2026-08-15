MODULE   := github.com/jmlero/ptncli
BIN      := bin/ptn
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  := -s -w -X $(MODULE)/internal/cmd.version=$(VERSION)

.PHONY: build test lint fmt ci tools install clean

build:
	go build -ldflags '$(LDFLAGS)' -o $(BIN) ./cmd/ptn

test:
	go test ./...

lint:
	golangci-lint run

fmt:
	goimports -w -local $(MODULE) .
	gofumpt -w .

ci: fmt lint test

tools:
	go install golang.org/x/tools/cmd/goimports@latest
	go install mvdan.cc/gofumpt@latest
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

install:
	go install -ldflags '$(LDFLAGS)' ./cmd/ptn

clean:
	rm -rf bin/
