IMG ?= ko.local/github.com/felix/weir/cmd
API_IMG ?= ko.local/github.com/felix/weir/cmd/api
OIDC_PORT ?= 18080
OIDC_ISSUER ?= http://127.0.0.1:$(OIDC_PORT)/default
OIDC_CLIENT_ID ?= weir-reader
OIDC_AUDIENCE ?= default
E2E_DATABASE_URL ?= postgres://weir:weir@127.0.0.1:54329/weir?sslmode=disable

.PHONY: fmt vet lint test build api-build api-test greader-test ko-build ko-build-api web-build web-test web-e2e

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

web-build:
	cd web && npm ci && npm run build
	test -s internal/api/webui/dist/index.html
	grep -q /assets/ internal/api/webui/dist/index.html
	test -n "$$(ls -A internal/api/webui/dist/assets)"

web-test:
	cd web && npm ci && npm test

web-e2e: web-build
	docker compose -f test/oidc/compose.yaml up -d --wait
	curl -fsS $(OIDC_ISSUER)/.well-known/openid-configuration -o /tmp/weir-oidc.json
	grep -q authorization_endpoint /tmp/weir-oidc.json
	grep -q token_endpoint /tmp/weir-oidc.json
	grep -q jwks_uri /tmp/weir-oidc.json
	grep -q end_session_endpoint /tmp/weir-oidc.json
	docker rm -f weir-e2e-pg >/dev/null 2>&1 || true
	docker run -d --name weir-e2e-pg -e POSTGRES_PASSWORD=weir -e POSTGRES_USER=weir -e POSTGRES_DB=weir -p 54329:5432 postgres:16-alpine
	for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do docker exec weir-e2e-pg pg_isready -U weir && break; sleep 1; done
	for f in db/migrations/*.up.sql; do docker exec -i weir-e2e-pg psql -U weir -d weir < "$$f"; done
	GOFLAGS=-tags=weirweb go build -o bin/api ./cmd/api/
	AUTH_ISSUER=$(OIDC_ISSUER) AUTH_AUDIENCE=$(OIDC_AUDIENCE) AUTH_CLIENT_ID=$(OIDC_CLIENT_ID) \
		DATABASE_URL=$(E2E_DATABASE_URL) WEIR_E2E_FAKE_KUBE=1 LISTEN_ADDR=:8080 ./bin/api > /tmp/weir-api.log 2>&1 & echo $$! > /tmp/weir-api.pid
	for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do curl -fsS http://127.0.0.1:8080/healthz && break; sleep 1; done
	cd web && npx playwright install chromium && WEIR_BASE_URL=http://127.0.0.1:8080 OIDC_ISSUER=$(OIDC_ISSUER) DATABASE_URL=$(E2E_DATABASE_URL) npx playwright test; \
		status=$$?; kill $$(cat /tmp/weir-api.pid) || true; docker rm -f weir-e2e-pg >/dev/null 2>&1 || true; exit $$status

api-build: web-build
	GOFLAGS=-tags=weirweb go build -o bin/api ./cmd/api/

ko-build:
	ko build ./cmd --bare -t $(IMG)

ko-build-api: web-build
	GOFLAGS=-tags=weirweb ko build ./cmd/api --bare -t $(API_IMG)
