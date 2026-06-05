.PHONY: run build test lint tidy docker-up docker-down migrate-up migrate-down

run:
	air

build:
	go build -o bin/server ./cmd/server

test:
	go test -race ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

lint:
	golangci-lint run

tidy:
	go mod tidy

docker-up:
	cd .. && docker compose up -d postgres redis

docker-down:
	cd .. && docker compose down

migrate-up:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/mr_travel?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/mr_travel?sslmode=disable" down
