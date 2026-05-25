.PHONY: deps build run dev docker-build docker-up lint test

deps:
	go mod tidy && go mod download

build:
	go build -o bin/api-gateway ./cmd/main.go

run: build
	./bin/api-gateway

dev:
	go run ./cmd/main.go

docker-build:
	docker build -t lawbox/api-gateway:latest .

docker-up:
	docker compose up --build

lint:
	go vet ./...

test:
	go test ./... -race -count=1
