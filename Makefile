.PHONY: proto run test migrate-up migrate-down docker-up docker-down clean setup

# Setup: Install all required tools
setup:
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "✅ Setup complete. Make sure $$HOME/go/bin is in your PATH"
	@echo "   Run: export PATH=\$$PATH:\$$HOME/go/bin"

# Generate Protocol Buffers
proto:
	@echo "Generating Protocol Buffers..."
	@export PATH=$$PATH:$$HOME/go/bin && \
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/proto/workflow/v1/workflow.proto
	@echo "✅ Protocol Buffers generated"
	@go mod tidy

# Run server
run:
	go run cmd/server/main.go

# Run tests
test:
	go test -v -race -coverprofile=coverage.out ./...

# Show test coverage
coverage:
	go tool cover -html=coverage.out

# Run migrations up
migrate-up:
	go run cmd/migrate/main.go up

# Run migrations down
migrate-down:
	go run cmd/migrate/main.go down

# Start Docker Compose
docker-up:
	docker-compose up -d

# Stop Docker Compose
docker-down:
	docker-compose down

# Clean build artifacts
clean:
	rm -f coverage.out
	go clean

# Install dependencies
deps:
	go mod download
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Build binary
build:
	go build -o bin/server cmd/server/main.go
	go build -o bin/migrate cmd/migrate/main.go
