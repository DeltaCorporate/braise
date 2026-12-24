.PHONY: check fmt vet test race web build e2e tools web-check node-check

GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/DeltaCorporate/braise/internal/brand.Version=$(VERSION)

check: fmt vet race web-check node-check ## Everything CI runs, except the browser tests

fmt:
	@out=$$(gofmt -l cmd internal e2e 2>/dev/null); test -z "$$out" || { echo "gofmt needed:"; echo "$$out"; exit 1; }

vet:
	$(GO) vet ./...
	$(GO) vet -tags testclock ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

web/node_modules: web/package.json
	cd web && pnpm install --frozen-lockfile
	@touch web/node_modules

web: web/node_modules
	cd web && pnpm build

web-check: web/node_modules
	cd web && pnpm check && pnpm build

node-check:
	cd node && node --test

build: web
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/ ./cmd/...

e2e: web
	mkdir -p bin/e2e
	CGO_ENABLED=0 $(GO) build -tags testclock -o bin/e2e/ ./cmd/...
	cd e2e && pnpm install --frozen-lockfile && pnpm exec tsc && pnpm exec playwright test
