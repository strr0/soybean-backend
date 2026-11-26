.PHONY: fmt tidy build run test test-integration vet

CONFIG ?= config/settings.yml

fmt:
	gofmt -w cmd app common config test

tidy:
	go mod tidy

build:
	mkdir -p bin
	go build -o bin/soybean-backend ./cmd/server

run:
	go run ./cmd/server -c $(CONFIG)

test:
	go test ./...

test-integration:
	CGO_ENABLED=1 go test ./test/api -run TestIntegration -v

vet:
	go vet ./...
