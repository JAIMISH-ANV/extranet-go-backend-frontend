# BSE SFTP Comprehensive Test Script
# This script explores the BSE SFTP directory structure

Write-Host "╔════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║   BSE SFTP Directory Structure Explorer               ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# Build the test program
Write-Host "📦 Building SFTP test program..." -ForegroundColor Yellow
cd "$PSScriptRoot\..\backend"
go build -o bin/test-sftp.exe ./cmd/test-sftp

if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Build failed!" -ForegroundColor Red
    exit 1
}

Write-Host "✅ Build successful!" -ForegroundColor Green
Write-Host ""

# Create a test commands file
$commands = @"
ls
cd EQ
ls
tree 2
cd ..
cd FNO
ls
tree 2
cd ..
cd CURRENCY
ls
tree 2
cd ..
pwd
help
quit
"@

Write-Host "📋 Test Commands:" -ForegroundColor Cyan
Write-Host $commands -ForegroundColor Gray
Write-Host ""

Write-Host "🚀 Running SFTP test with automated commands..." -ForegroundColor Yellow
Write-Host ""

# Run the test with commands
$commands | .\bin\test-sftp.exe

Write-Host ""
Write-Host "✅ Test completed! Check the output above for directory structure." -ForegroundColor Green
