# Workflow Microservice

A generic, reusable workflow engine inspired by Symfony Workflow. Configurable via API, usable for any business domain.

## Features

- **Generic**: No business logic embedded, works for any domain
- **Configurable**: Define workflows via API/UI, no code changes needed
- **State Machine & Workflow**: Support for both single-place and multi-place workflows
- **Guards**: Expression-based and role-based conditions
- **Audit Trail**: Complete history of all transitions
- **gRPC API**: High-performance, strongly-typed API

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Protocol Buffers compiler (protoc)

### Installation

```bash
# 1. Install protoc
sudo dnf install protobuf-compiler  # Fedora/RHEL
# OR
sudo apt-get install protobuf-compiler  # Ubuntu/Debian

# 2. Clone and setup
cd /home/unimbecile/Dev/workflow-service

# 3. Install Go tools and generate code
make setup
export PATH=$PATH:$HOME/go/bin  # Add to PATH
make proto

# 4. Install dependencies
go mod download
go mod tidy

# 5. Verify compilation
go build ./...
```

### Run with Docker Compose

```bash
# Start PostgreSQL
docker-compose up -d postgres

# Run migrations
go run cmd/migrate/main.go up

# Start the service
go run cmd/server/main.go
```

The gRPC server will be available on `localhost:50051`.

### Development

```bash
# Generate Protocol Buffers (after changes to .proto)
make proto

# Run migrations up
go run cmd/migrate/main.go up

# Run migrations down
go run cmd/migrate/main.go down

# Run server
make run

# Run tests
make test

# Build binaries
make build
```

## Architecture

```
workflow-service/
├── cmd/
│   ├── server/          # gRPC server entry point
│   └── migrate/         # Migration tool
├── internal/
│   ├── config/          # Configuration
│   ├── domain/          # Domain entities
│   ├── engine/          # Workflow execution engine
│   ├── repository/      # Database layer
│   ├── grpc/            # gRPC handlers
│   └── database/        # DB connection & migrations
└── pkg/
    └── proto/           # Protocol Buffers definitions
```

## Usage Example

### 1. Create a Workflow

```go
resp, err := client.CreateWorkflow(ctx, &workflowv1.CreateWorkflowRequest{
    Code:         "order_fulfillment",
    Name:         "Order Fulfillment Workflow",
    Type:         "state_machine",
    InitialPlace: "pending_payment",
})
```

### 2. Add Places

```go
client.AddPlace(ctx, &workflowv1.AddPlaceRequest{
    WorkflowCode: "order_fulfillment",
    Code:         "pending_payment",
    Name:         "Pending Payment",
    Type:         "initial",
})
```

### 3. Add Transitions

```go
client.AddTransition(ctx, &workflowv1.AddTransitionRequest{
    WorkflowCode: "order_fulfillment",
    Code:         "pay",
    Name:         "Pay Order",
    FromPlaces:   []string{"pending_payment"},
    ToPlace:      "paid",
})
```

### 4. Execute Transitions

```go
resp, err := client.ApplyTransition(ctx, &workflowv1.ApplyTransitionRequest{
    WorkflowCode:   "order_fulfillment",
    SubjectType:    "order",
    SubjectId:      "12345",
    TransitionCode: "pay",
    ExecutedBy:     "user@example.com",
})
```

## API Reference

See [API.md](./docs/API.md) for complete API documentation.

## License

MIT
