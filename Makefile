IMG ?= ko.local/github.com/felix/weir/cmd
API_IMG ?= ko.local/github.com/felix/weir/cmd/api

.PHONY: fmt vet lint test build api-build api-test ko-build ko-build-api

fmt:
	go fmt ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./... || true

test:
	go test ./...

api-test:
	go test ./internal/api/... ./test/api/...

greader-test:
	go test ./internal/api/greader/... ./test/api/... -run 'Greader|SyncCred|ClientLogin'

build:
	go build -o bin/manager ./cmd/

api-build:
	go build -o bin/api ./cmd/api/

ko-build:
	ko build ./cmd --bare -t $(IMG)

ko-build-api:
	ko build ./cmd/api --bare -t $(API_IMG)
