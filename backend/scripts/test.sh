#!/bin/bash

# Test script for extranet-go

set -e

echo "Running tests for extranet-go..."

# Run unit tests
echo "Running unit tests..."
go test -v ./...

# Run integration tests (if any)
echo "Running integration tests..."
go test -v -tags=integration ./...

# Run benchmarks
echo "Running benchmarks..."
go test -bench=. -benchmem ./...

# Check for race conditions
echo "Running race condition tests..."
go test -race ./...

# Code coverage
echo "Generating code coverage report..."
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

echo "Tests completed successfully!"
echo "Coverage report generated: coverage.html"
