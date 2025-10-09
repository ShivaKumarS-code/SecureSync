#!/bin/bash

# Build script for Distributed Backup & Recovery System

set -e

echo "Building Distributed Backup & Recovery System..."

# Create build directory
mkdir -p build

# Build coordinator
echo "Building coordinator..."
go build -o build/coordinator ./cmd/coordinator

# Build storage node
echo "Building storage-node..."
go build -o build/storage-node ./cmd/storage-node

# Build client
echo "Building client..."
go build -o build/client ./cmd/client

echo "Build completed successfully!"
echo "Binaries are available in the 'build' directory:"
ls -la build/