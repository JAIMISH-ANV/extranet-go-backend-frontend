# BSE SFTP Test Script
# This script builds and runs the SFTP connection test for BSE

Write-Host "╔════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║     BSE SFTP Connection Test - Build & Run            ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# Change to backend directory
Set-Location "$PSScriptRoot\..\backend"

Write-Host "📦 Building SFTP test program..." -ForegroundColor Yellow
go build -o bin/test-sftp.exe ./cmd/test-sftp

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Build successful!" -ForegroundColor Green
    Write-Host ""
    Write-Host "🚀 Running SFTP test..." -ForegroundColor Yellow
    Write-Host ""
    
    & .\bin\test-sftp.exe
} else {
    Write-Host "❌ Build failed!" -ForegroundColor Red
    exit 1
}
