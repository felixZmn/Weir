IMG ?= ko.local/github.com/felix/weir/cmd

.PHONY: fmt vet lint test build ko-build

fmt:
	go fmt ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./... || true

test:
	go test ./...

build:
	go build -o bin/manager ./cmd/

ko-build:
	ko build ./cmd --bare -t $(IMG)
