.PHONY: build test test-coverage lint clean run

build:
	go build -o bin/relayer ./cmd/relayer

test:
	go test -race ./...

test-coverage:
	go test -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/ coverage.out coverage.html

run:
	go run ./cmd/relayer start --config config/config.yaml

docker-build:
	docker build -t go-p2p-relayer .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down
