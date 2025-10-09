@echo off
REM Build script for Distributed Backup & Recovery System (Windows)

echo Building Distributed Backup ^& Recovery System...

REM Create build directory
if not exist build mkdir build

REM Build coordinator
echo Building coordinator...
go build -o build\coordinator.exe .\cmd\coordinator

REM Build storage node
echo Building storage-node...
go build -o build\storage-node.exe .\cmd\storage-node

REM Build client
echo Building client...
go build -o build\client.exe .\cmd\client

echo Build completed successfully!
echo Binaries are available in the 'build' directory:
dir build\