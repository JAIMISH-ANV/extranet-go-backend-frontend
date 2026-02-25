@echo off
REM Start script for Windows

echo Starting Extranet Go Backend (Node.js)...

REM Check if node_modules exists
if not exist "node_modules\" (
    echo Installing dependencies...
    call npm install
)

REM Check if config.yaml exists
if not exist "config\config.yaml" (
    echo WARNING: config\config.yaml not found!
    echo Please copy config\config.example.yaml to config\config.yaml and update with your credentials.
    pause
    exit /b 1
)

echo Starting server...
node src/server.js
