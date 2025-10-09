@echo off
REM Build Dashboard Script for Windows
REM This script builds the Next.js dashboard and the Go coordinator

echo 🔄 Building Distributed Backup ^& Recovery Dashboard...

REM Build Next.js dashboard
echo 📦 Building Next.js dashboard...
cd web
call npm install
call npm run build
cd ..

REM Build Go coordinator
echo 🔧 Building Go coordinator...
go build -o coordinator.exe ./cmd/coordinator

echo ✅ Build completed successfully!
echo.
echo 📋 Next steps:
echo 1. Start the coordinator: coordinator.exe
echo 2. Open dashboard: http://localhost:8080/dashboard/
echo.
echo 🔗 Available endpoints:
echo   - Dashboard: http://localhost:8080/dashboard/
echo   - API Health: http://localhost:8080/api/v1/health
echo   - API Metrics: http://localhost:8080/api/v1/metrics
echo   - File Upload: http://localhost:8080/api/v1/upload

pause