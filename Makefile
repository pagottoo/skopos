.PHONY: dev dev-api dev-web test lint build web integration

# Backend on :8080 with demo data, frontend on :5173 with hot reload.
dev: web/node_modules
	$(MAKE) -j2 dev-api dev-web

dev-api:
	go run ./cmd/skopos --demo --allowed-hosts localhost:5173,127.0.0.1:5173

dev-web:
	npm --prefix web run dev

web/node_modules: web/package.json web/package-lock.json
	npm --prefix web ci
	@touch web/node_modules

web: web/node_modules
	npm --prefix web run build

test: web/node_modules
	go test -race ./...
	npm --prefix web test

lint: web/node_modules
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)
	npm --prefix web run typecheck

build: web
	go build -o bin/skopos ./cmd/skopos

# Needs Docker and talosctl. Creates and destroys a two-node Talos cluster.
integration:
	hack/integration.sh
