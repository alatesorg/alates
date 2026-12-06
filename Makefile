BINARY=alates

.PHONY: run build test tidy

run:
	CGO_ENABLED=0 go run ./cmd/alates

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/$(BINARY) ./cmd/alates

test:
	CGO_ENABLED=0 go test ./...

tidy:
	go mod tidy
