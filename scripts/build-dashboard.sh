#!/bin/bash

# Build Dashboard Script
# This script builds the Next.js dashboard and the Go coordinator

set -e

echo "🔄 Building Distributed Backup & Recovery Dashboard..."

# Build Next.js dashboard
echo "📦 Building Next.js dashboard..."
cd web
npm install
npm run build
cd ..

# Build Go coordinator
echo "🔧 Building Go coordinator..."
go build -o coordinator ./cmd/coordinator

echo "✅ Build completed successfully!"
echo ""
echo "📋 Next steps:"
echo "1. Start the coordinator: ./coordinator"
echo "2. Open dashboard: http://localhost:8080/dashboard/"
echo ""
echo "🔗 Available endpoints:"
echo "  - Dashboard: http://localhost:8080/dashboard/"
echo "  - API Health: http://localhost:8080/api/v1/health"
echo "  - API Metrics: http://localhost:8080/api/v1/metrics"
echo "  - File Upload: http://localhost:8080/api/v1/upload"