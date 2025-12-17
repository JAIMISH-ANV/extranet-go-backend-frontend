@echo off
echo 🚀 Starting Extranet Go Full Stack Application...
echo.

REM Check if backend binary exists
if not exist "bin\test-server.exe" (
    echo ❌ Backend binary not found. Building test server...
    go build -o bin\test-server.exe cmd\test-server\main.go
    if errorlevel 1 (
        echo ❌ Failed to build test server
        pause
        exit /b 1
    )
    echo ✅ Test server built successfully
)

REM Check if frontend server binary exists
if not exist "frontend\frontend-server.exe" (
    echo 🌐 Building frontend server...
    cd frontend
    go build -o frontend-server.exe server.go
    if errorlevel 1 (
        echo ❌ Failed to build frontend server
        cd ..
        pause
        exit /b 1
    )
    cd ..
    echo ✅ Frontend server built successfully
)

echo.
echo 📡 Starting backend API server on port 8080...
start "Backend API Server" cmd /k "cd /d %~dp0 && bin\test-server.exe"

REM Wait a moment for backend to start
timeout /t 3 /nobreak >nul

echo 🌐 Starting frontend server on port 3000...
start "Frontend Server" cmd /k "cd /d %~dp0\frontend && frontend-server.exe"

REM Wait a moment for frontend to start
timeout /t 2 /nobreak >nul

echo.
echo ✅ Full stack application started successfully!
echo.
echo 📡 Backend API: http://localhost:8080
echo 🌐 Frontend App: http://localhost:3000
echo 🔍 Health Check: http://localhost:8080/health
echo.
echo 🎯 Opening frontend in your default browser...
start http://localhost:3000

echo.
echo ℹ️  Both servers are running in separate windows
echo ℹ️  Close those windows to stop the servers
echo.
pause
