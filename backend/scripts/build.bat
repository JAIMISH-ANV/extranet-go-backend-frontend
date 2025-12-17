@echo off
REM Build script for extranet-go on Windows

echo Building extranet-go...

REM Clean previous builds
if exist bin rmdir /s /q bin
mkdir bin

REM Build for Windows
echo Building for Windows...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -o bin/extranet-server-windows-amd64.exe cmd/server/main.go

REM Build for Linux
echo Building for Linux...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o bin/extranet-server-linux-amd64 cmd/server/main.go

echo Build completed successfully!
echo Binaries are available in the bin/ directory
pause
