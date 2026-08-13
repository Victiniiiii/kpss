.PHONY: run build vet tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

vet:
	go vet ./...

tidy:
	go mod tidy
