#!/bin/bash

# Build script for extranet-go

set -e

echo "Building extranet-go..."

# Clean previous builds
rm -rf bin/
mkdir -p bin/

# Build for different platforms
echo "Building for Linux..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/extranet-server-linux-amd64 cmd/server/main.go

echo "Building for Windows..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/extranet-server-windows-amd64.exe cmd/server/main.go

echo "Building for macOS..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/extranet-server-darwin-amd64 cmd/server/main.go

echo "Build completed successfully!"
echo "Binaries are available in the bin/ directory"
