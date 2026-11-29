.PHONY: dev test lint build

dev:
	go run ./cmd/skopos --demo

test:
	go test -race ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)

build:
	go build -o bin/skopos ./cmd/skopos
