.PHONY: all build run test lint clean dev docker docker-dev help

# Variables
APP_NAME := gin-template
MAIN_PATH := ./cmd/server
BINARY := ./bin/$(APP_NAME)

all: lint test build

## build: Build the application
build:
	@echo "Building..."
	@go build -o $(BINARY) $(MAIN_PATH)

## run: Run the application
run: build
	@$(BINARY)

## dev: Run with hot reload
dev:
	@air -c .air.toml

## test: Run tests
test:
	@go test -v ./...

## test-coverage: Run tests with coverage
test-coverage:
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

## lint: Run linter
lint:
	@go vet ./...
	@golangci-lint run --timeout=5m || true

## fmt: Format code
fmt:
	@go fmt ./...

## clean: Clean build artifacts
clean:
	@rm -rf bin/ tmp/ coverage.out coverage.html

## docker: Build docker image
docker:
	@docker build -t $(APP_NAME) .

## docker-run: Run docker container
docker-run:
	@docker run -p 8080:8080 $(APP_NAME)

## docker-dev: Run with docker-compose (dev mode)
docker-dev:
	@docker-compose --profile dev up --build

## deps: Download dependencies
deps:
	@go mod download
	@go mod tidy

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':'
