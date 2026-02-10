#!/bin/bash

set -e

echo "🚀 Starting Workflow Service..."
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check if PostgreSQL is running
echo "📦 Checking PostgreSQL..."
if docker ps | grep -q workflow-postgres; then
    echo -e "${GREEN}✅ PostgreSQL already running${NC}"
else
    echo "Starting PostgreSQL..."
    docker-compose up -d postgres
    echo "Waiting for PostgreSQL to be ready..."
    sleep 10
fi

# Run migrations
echo ""
echo "🗄️  Running migrations..."
if go run cmd/migrate/main.go up; then
    echo -e "${GREEN}✅ Migrations completed${NC}"
else
    echo -e "${YELLOW}⚠️  Migrations may have already been applied${NC}"
fi

# Start backend in background
echo ""
echo "🔧 Starting backend server..."
go run cmd/server/main.go > backend.log 2>&1 &
BACKEND_PID=$!
echo "Backend PID: $BACKEND_PID"
echo -e "${GREEN}✅ Backend started on :50051${NC}"

# Wait a bit for backend to start
sleep 3

# Start frontend in background
echo ""
echo "🎨 Starting frontend..."
cd web
npm run dev > ../frontend.log 2>&1 &
FRONTEND_PID=$!
cd ..
echo "Frontend PID: $FRONTEND_PID"
echo -e "${GREEN}✅ Frontend started on :5173${NC}"

# Save PIDs
echo "$BACKEND_PID" > .backend.pid
echo "$FRONTEND_PID" > .frontend.pid

echo ""
echo "=============================================="
echo -e "${GREEN}🎉 All services started!${NC}"
echo ""
echo "Access:"
echo "  Frontend: http://localhost:5173"
echo "  Backend:  localhost:50051"
echo ""
echo "Logs:"
echo "  Backend:  tail -f backend.log"
echo "  Frontend: tail -f frontend.log"
echo ""
echo "To stop:"
echo "  ./stop-all.sh"
echo ""
echo "=============================================="
