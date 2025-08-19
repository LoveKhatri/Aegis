.PHONY: build test run dev staging start clean install-air dev-air docker exp

# Build the application
build:
	@echo "Building backend..."
	GO_BUILD_ENV := CGO_ENABLED=0 GOOS=linux GOARCH=amd64
	$(GO_BUILD_ENV) infisical run --env=prod --path=/backend -- go build -o server cmd/main.go

build-windows:
	@echo "Building backend for Windows x64..."
	$(eval INFISICAL_TOKEN := $(shell type .env | findstr INFISICAL_TOKEN | cut -d "=" -f2))
	go env -w GOOS=windows
	go env -w GOARCH=amd64
	go env -w CGO_ENABLED=0
	infisical run --env=prod --path=/backend -- go build -o server.exe cmd/main.go
	set INFISICAL_TOKEN=$(INFISICAL_TOKEN) && infisical run --env=prod --path=/backend -- go build -o server.exe cmd/main.go


# 	@echo "Building backend..."
# ifeq ($(OS),Windows_NT)
# 	infisical run --env=prod --path=/backend -- go build -o server.exe cmd/main.go
# else
# 	infisical run --env=prod --path=/backend -- go build -o server cmd/main.go
# endif

# Run tests
test:
	@echo "Testing backend..."
	infisical run --env=dev --path=/backend -- go test ./... -v

# Run for development
dev:
	@echo "Starting backend in development mode..."
	infisical run --env=dev --path=/backend -- go run cmd/main.go

# Run test file
exp:
	@echo "Starting backend in development mode..."
	infisical run --env=dev --path=/backend -- go run test.go

# Run for staging
staging:
	@echo "Starting backend in staging mode..."
	infisical run --env=staging --path=/backend -- go run cmd/main.go

# Start the built application
start:
	@echo "Starting backend in production mode..."
	infisical run --env=prod --path=/backend -- ./server

# Clean build artifacts
clean:
	@echo "Cleaning backend..."
	go clean
	rm -f server
	rm -rf bin

# Install air for hot reloading
install-air:
	@echo "Installing air..."
	go install github.com/cosmtrek/air@latest

# Run development with hot reloading
dev-air:
	@echo "Starting backend in development mode with hot reloading..."
	infisical run --env=dev --path=/backend -- air

docker:
	@echo "Starting docker compose..."
	infisical run --env=dev --path=/backend -- docker compose up -d --build

# Simple Heroku commands
h-deploy:
	git push heroku main

h-logs:
	heroku logs --tail
