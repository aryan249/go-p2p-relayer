.PHONY: build test lint clean

build:
	go build -o bin/relayer ./cmd/relayer

test:
	go test -race ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
