#!/bin/bash

# Guardian Messenger Frontend Launcher

echo "🚀 Starting Guardian Messenger Frontend..."

# Check if backend and checker are running
echo "📡 Checking backend connection..."
if ! nc -z localhost 50051 2>/dev/null; then
    echo "⚠️  Backend is not running on localhost:50051"
    echo "   Start it with: docker-compose up -d backend"
    exit 1
fi

echo "📡 Checking checker connection..."
if ! nc -z localhost 50052 2>/dev/null; then
    echo "⚠️  Checker is not running on localhost:50052"
    echo "   Start it with: docker-compose up -d checker"
    exit 1
fi

echo "✅ All services are running"
echo "🎨 Launching GUI..."

# Set default addresses if not set
export BACKEND_ADDR=${BACKEND_ADDR:-localhost:50051}
export CHECKER_ADDR=${CHECKER_ADDR:-localhost:50052}

# Run the application
./guardian-messenger
