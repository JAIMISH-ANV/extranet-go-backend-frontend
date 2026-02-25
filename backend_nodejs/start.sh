#!/bin/bash
# Start script for Linux/Mac

echo "Starting Extranet Go Backend (Node.js)..."

# Check if node_modules exists
if [ ! -d "node_modules" ]; then
    echo "Installing dependencies..."
    npm install
fi

# Check if config.yaml exists
if [ ! -f "config/config.yaml" ]; then
    echo "WARNING: config/config.yaml not found!"
    echo "Please copy config/config.example.yaml to config/config.yaml and update with your credentials."
    exit 1
fi

echo "Starting server..."
node src/server.js
