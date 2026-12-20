.PHONY: run build test vet fmt tidy

run:
	go run ./cmd/server

build:
	go build -o bin/ ./cmd/server

test:
	go test -v ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy
