.PHONY: run build test docker-up docker-down lint clean

# Run the application locally
run:
	go run cmd/server/main.go

# Build the application binary
build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/server cmd/server/main.go

# Run all unit tests
test:
	go test -v -race -cover ./tests/...

# Start all services via Docker Compose
docker-up:
	docker-compose up --build -d

# Stop all Docker Compose services
docker-down:
	docker-compose down -v

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Clean build artifacts
clean:
	rm -rf bin/
