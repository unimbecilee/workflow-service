#!/bin/bash

set -e

echo "🚀 Workflow Microservice - Quick Start Script"
echo "=============================================="
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check if protoc is installed
echo "📦 Checking prerequisites..."
if ! command -v protoc &> /dev/null; then
    echo -e "${RED}❌ protoc not found${NC}"
    echo "Please install Protocol Buffers compiler:"
    echo "  Fedora/RHEL: sudo dnf install protobuf-compiler"
    echo "  Ubuntu/Debian: sudo apt-get install protobuf-compiler"
    exit 1
fi
echo -e "${GREEN}✅ protoc found: $(protoc --version)${NC}"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go not found${NC}"
    echo "Please install Go 1.21 or later from https://go.dev/dl/"
    exit 1
fi
echo -e "${GREEN}✅ Go found: $(go version)${NC}"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo -e "${YELLOW}⚠️  Docker not found (optional for local development)${NC}"
else
    echo -e "${GREEN}✅ Docker found: $(docker --version)${NC}"
fi

echo ""
echo "🔧 Installing Go tools..."
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
echo -e "${GREEN}✅ Go tools installed${NC}"

echo ""
echo "📝 Generating Protocol Buffers..."
export PATH=$PATH:$HOME/go/bin
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       pkg/proto/workflow/v1/workflow.proto
echo -e "${GREEN}✅ Protocol Buffers generated${NC}"

echo ""
echo "📦 Installing Go dependencies..."
go mod download
go mod tidy
echo -e "${GREEN}✅ Dependencies installed${NC}"

echo ""
echo "🔨 Compiling project..."
if go build ./...; then
    echo -e "${GREEN}✅ Compilation successful${NC}"
else
    echo -e "${RED}❌ Compilation failed${NC}"
    exit 1
fi

echo ""
echo "🐘 Starting PostgreSQL..."
if command -v docker &> /dev/null; then
    docker-compose up -d postgres
    echo "Waiting for PostgreSQL to be ready..."
    sleep 5
    echo -e "${GREEN}✅ PostgreSQL started${NC}"
    
    echo ""
    echo "🗄️  Running migrations..."
    if go run cmd/migrate/main.go up; then
        echo -e "${GREEN}✅ Migrations completed${NC}"
    else
        echo -e "${RED}❌ Migrations failed${NC}"
        exit 1
    fi
else
    echo -e "${YELLOW}⚠️  Docker not available, skipping PostgreSQL and migrations${NC}"
    echo "Please start PostgreSQL manually and run: go run cmd/migrate/main.go up"
fi

echo ""
echo "=============================================="
echo -e "${GREEN}🎉 Setup complete!${NC}"
echo ""
echo "To start the service:"
echo "  go run cmd/server/main.go"
echo ""
echo "To test the service:"
echo "  grpcurl -plaintext localhost:50051 list"
echo ""
echo "For more information, see:"
echo "  - README.md"
echo "  - SETUP_GUIDE.md"
echo ""
echo "⚠️  Important: Add this to your ~/.bashrc or ~/.zshrc:"
echo "  export PATH=\$PATH:\$HOME/go/bin"
echo ""
