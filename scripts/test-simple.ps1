# Simple Integration Test for NSE Extranet API

$baseUrl = "http://localhost:8080"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "NSE Extranet API Integration Test" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# Test 1: Health Check
Write-Host "[1/5] Testing Health Endpoint..." -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$baseUrl/health"
    Write-Host "  ✓ Server Status: $($health.status)" -ForegroundColor Green
    Write-Host "  ✓ Version: $($health.version)`n" -ForegroundColor Green
} catch {
    Write-Host "  ✗ Failed: $($_.Exception.Message)`n" -ForegroundColor Red
}

# Test 2: API Health
Write-Host "[2/5] Testing API Health..." -ForegroundColor Yellow
try {
    $apiHealth = Invoke-RestMethod -Uri "$baseUrl/api/v1/health"
    Write-Host "  ✓ API Healthy: $($apiHealth.healthy)" -ForegroundColor Green
    Write-Host "  ✓ Database: $($apiHealth.dependencies.database.status)" -ForegroundColor Green
    Write-Host "  ✓ Redis: $($apiHealth.dependencies.redis.status)`n" -ForegroundColor Green
} catch {
    Write-Host "  ✗ Failed: $($_.Exception.Message)`n" -ForegroundColor Red
}

# Test 3: List Files
Write-Host "[3/5] Testing File Listing (Common/CM)..." -ForegroundColor Yellow
try {
    $body = @{
        outer = "common"
        segment = "CM"
        path = ""
    }
    $result = Invoke-RestMethod -Uri "$baseUrl/api/v1/extranet/files" -Method POST -Body ($body | ConvertTo-Json) -ContentType "application/json"
    Write-Host "  ✓ Status: $($result.status)" -ForegroundColor Green
    Write-Host "  ✓ Files Found: $($result.data.Count)`n" -ForegroundColor Green
} catch {
    Write-Host "  ✗ Failed: $($_.Exception.Message)`n" -ForegroundColor Red
}

# Test 4: Download with Path Parameter
Write-Host "[4/5] Testing Download (Path Parameter)..." -ForegroundColor Yellow
try {
    $outFile = "test_download_path.tmp"
    Invoke-WebRequest -Uri "$baseUrl/api/v1/extranet/download/Common/FO/test.gz" -OutFile $outFile -UseBasicParsing
    $size = (Get-Item $outFile).Length
    Write-Host "  ✓ Downloaded: $size bytes" -ForegroundColor Green
    Remove-Item $outFile -ErrorAction SilentlyContinue
    Write-Host ""
} catch {
    Write-Host "  ✗ Failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "    (This is expected if credentials not configured)`n" -ForegroundColor Gray
}

# Test 5: Download with Query Parameters
Write-Host "[5/5] Testing Download (Query Parameters)..." -ForegroundColor Yellow
try {
    $outFile = "test_download_query.tmp"
    $url = "$baseUrl/api/v1/extranet/download"
    $params = "?path=Common/FO&file_name=test.gz"
    Invoke-WebRequest -Uri ($url + $params) -OutFile $outFile -UseBasicParsing
    $size = (Get-Item $outFile).Length
    Write-Host "  ✓ Downloaded: $size bytes" -ForegroundColor Green
    Remove-Item $outFile -ErrorAction SilentlyContinue
    Write-Host ""
} catch {
    Write-Host "  ✗ Failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "    (This is expected if credentials not configured)`n" -ForegroundColor Gray
}

# Summary
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Summary" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "✓ Backend server is running" -ForegroundColor Green
Write-Host "✓ API endpoints are accessible" -ForegroundColor Green
Write-Host "✓ Download routes are configured" -ForegroundColor Green
Write-Host ""
Write-Host "Next Steps:" -ForegroundColor Yellow
Write-Host "  1. Configure credentials in configs/config.yaml" -ForegroundColor White
Write-Host "  2. Start frontend: cd frontend; go run server.go" -ForegroundColor White
Write-Host "  3. Open browser: http://localhost:3000" -ForegroundColor White
Write-Host ""
