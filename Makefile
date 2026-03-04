.PHONY: up down build run migrate-up migrate-down test fmt vet lint format gen swag

include .env
export

up:
	docker-compose up --build -d

down:
	docker-compose down -v

build:
	go build -o bin/app ./cmd/app

run: build
	./bin/app

migrate-up:
	goose -dir migrations postgres "host=localhost port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=disable" up

migrate-down:
	goose -dir migrations postgres "host=localhost port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=disable" down

test:
	go test ./... -v -count=1

fmt:
	@echo "go fmt ./..."
	@go fmt ./...

vet:
	@echo "go vet ./..."
	@go vet ./...

lint:
	@echo "golangci-lint run -j8 --fix"
	@golangci-lint run -j8 --fix

format: fmt vet lint

gen:
	go generate ./...

swag:
	swag init -g cmd/app/main.go