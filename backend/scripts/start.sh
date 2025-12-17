#!/bin/bash

# Quick start script for extranet-go development

set -e

echo "🚀 Starting extranet-go development environment..."

# Check if config exists, if not copy from example
if [ ! -f "configs/config.yaml" ]; then
    echo "📝 Creating configuration file..."
    cp configs/config.example.yaml configs/config.yaml
    echo "⚠️  Please update configs/config.yaml with your settings before running the server"
    exit 1
fi

# Create logs directory
mkdir -p logs

# Build the application
echo "🔨 Building extranet-go..."
go build -o bin/extranet-server cmd/server/main.go

# Run migrations (if database is available)
echo "📊 Running database migrations..."
if ./bin/extranet-server migration status 2>/dev/null; then
    echo "✅ Database connection successful"
else
    echo "⚠️  Database not available - please configure database settings in config.yaml"
fi

# Start the server
echo "🌟 Starting extranet-go server..."
echo "📡 Server will be available at: http://localhost:8080"
echo "🔍 Health check: http://localhost:8080/health"
echo "📖 API docs: see docs/API.md"
echo ""
echo "Press Ctrl+C to stop the server"
echo ""

./bin/extranet-server
