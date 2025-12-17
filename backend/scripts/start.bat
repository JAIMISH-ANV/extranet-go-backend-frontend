@echo off
REM Quick start script for extranet-go development on Windows

echo 🚀 Starting extranet-go development environment...

REM Check if config exists, if not copy from example
if not exist "configs\config.yaml" (
    echo 📝 Creating configuration file...
    copy "configs\config.example.yaml" "configs\config.yaml"
    echo ⚠️  Please update configs/config.yaml with your settings before running the server
    pause
    exit /b 1
)

REM Create logs directory
if not exist "logs" mkdir logs

REM Build the application
echo 🔨 Building extranet-go...
go build -o bin\extranet-server.exe cmd\server\main.go

REM Start the server
echo 🌟 Starting extranet-go server...
echo 📡 Server will be available at: http://localhost:8080
echo 🔍 Health check: http://localhost:8080/health
echo 📖 API docs: see docs/API.md
echo.
echo Press Ctrl+C to stop the server
echo.

bin\extranet-server.exe
pause
