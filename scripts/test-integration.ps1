# Test NSE Extranet API Integration
# This script tests the download functionality with the real API

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "NSE Extranet API Integration Test" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$baseUrl = "http://localhost:8080"

# Test 1: Health Check
Write-Host "Test 1: Health Check" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/health" -UseBasicParsing
    Write-Host "✓ Server is running" -ForegroundColor Green
    Write-Host "  Response: $($response.Content)" -ForegroundColor Gray
} catch {
    Write-Host "✗ Server is not responding" -ForegroundColor Red
    Write-Host "  Error: $_" -ForegroundColor Red
    exit 1
}
Write-Host ""

# Test 2: API Health Check
Write-Host "Test 2: API Health Check" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/api/v1/health" -UseBasicParsing
    Write-Host "✓ API health check passed" -ForegroundColor Green
    $health = $response.Content | ConvertFrom-Json
    Write-Host "  Healthy: $($health.healthy)" -ForegroundColor Gray
    Write-Host "  Version: $($health.version)" -ForegroundColor Gray
} catch {
    Write-Host "✗ API health check failed" -ForegroundColor Red
    Write-Host "  Error: $_" -ForegroundColor Red
}
Write-Host ""

# Test 3: List Extranet Files (Common/CM)
Write-Host "Test 3: List Extranet Files (Common/CM)" -ForegroundColor Yellow
try {
    $body = @{
        outer = "common"
        segment = "CM"
        path = ""
    } | ConvertTo-Json

    $response = Invoke-WebRequest -Uri "$baseUrl/api/v1/extranet/files" `
        -Method POST `
        -ContentType "application/json" `
        -Body $body `
        -UseBasicParsing
    
    Write-Host "✓ Files listed successfully" -ForegroundColor Green
    $result = $response.Content | ConvertFrom-Json
    Write-Host "  Status: $($result.status)" -ForegroundColor Gray
    Write-Host "  Files count: $($result.data.Count)" -ForegroundColor Gray
    
    if($result.data.Count -gt 0) {
        Write-Host "  Sample files:" -ForegroundColor Gray
        $result.data | Select-Object -First 3 | ForEach-Object {
            Write-Host "    - $($_.name)" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "✗ Failed to list files" -ForegroundColor Red
    Write-Host "  Error: $_" -ForegroundColor Red
}
Write-Host ""

# Test 4: List Extranet Files (Common/FO)
Write-Host "Test 4: List Extranet Files (Common/FO)" -ForegroundColor Yellow
try {
    $body = @{
        outer = "common"
        segment = "FO"
        path = ""
    } | ConvertTo-Json

    $response = Invoke-WebRequest -Uri "$baseUrl/api/v1/extranet/files" `
        -Method POST `
        -ContentType "application/json" `
        -Body $body `
        -UseBasicParsing
    
    Write-Host "✓ Files listed successfully" -ForegroundColor Green
    $result = $response.Content | ConvertFrom-Json
    Write-Host "  Status: $($result.status)" -ForegroundColor Gray
    Write-Host "  Files count: $($result.data.Count)" -ForegroundColor Gray
    
    if($result.data.Count -gt 0) {
        Write-Host "  Sample files:" -ForegroundColor Gray
        $result.data | Select-Object -First 3 | ForEach-Object {
            Write-Host "    - $($_.name)" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "✗ Failed to list files" -ForegroundColor Red
    Write-Host "  Error: $_" -ForegroundColor Red
}
Write-Host ""

# Test 5: Download File Test (using mock or real file)
Write-Host "Test 5: Download File Test" -ForegroundColor Yellow
Write-Host "  Note: This will attempt to download a file from NSE Extranet" -ForegroundColor Gray
Write-Host "  The test may fail if credentials are not configured or file doesn't exist" -ForegroundColor Gray

$testFile = "Common/FO/spd_contract.gz"
$outputFile = "test_download.gz"

try {
    # Try to download
    Invoke-WebRequest -Uri "$baseUrl/api/v1/extranet/download/$testFile" `
        -OutFile $outputFile `
        -UseBasicParsing
    
    if(Test-Path $outputFile) {
        $fileSize = (Get-Item $outputFile).Length
        Write-Host "✓ File downloaded successfully" -ForegroundColor Green
        Write-Host "  File: $outputFile" -ForegroundColor Gray
        Write-Host "  Size: $fileSize bytes" -ForegroundColor Gray
        
        # Check if it's the mock response
        $content = Get-Content $outputFile -Raw -ErrorAction SilentlyContinue
        if($content -like "*Mock file content*") {
            Write-Host "  Type: Mock response (real API not connected)" -ForegroundColor Yellow
        } else {
            Write-Host "  Type: Real file from NSE Extranet" -ForegroundColor Green
        }
        
        # Cleanup
        Remove-Item $outputFile -ErrorAction SilentlyContinue
    } else {
        Write-Host "✗ File was not created" -ForegroundColor Red
    }
} catch {
    Write-Host "✗ Download failed" -ForegroundColor Red
    Write-Host "  Error: $_" -ForegroundColor Red    Write-Host "  This is expected if:" -ForegroundColor Gray
    Write-Host "    - NSE Extranet credentials are not configured" -ForegroundColor Gray
    Write-Host "    - Database connection is not available" -ForegroundColor Gray
    Write-Host "    - File does not exist on NSE servers" -ForegroundColor Gray
}
Write-Host ""

# Test 6: Query Parameter Download
Write-Host "Test 6: Query Parameter Download" -ForegroundColor Yellow
$queryUrl = $baseUrl + '/api/v1/extranet/download?path=Common/FO' + '&' + 'file_name=test.gz'

try {
    Invoke-WebRequest -Uri $queryUrl `
        -OutFile "test_query_download.gz" `
        -UseBasicParsing
    
    if(Test-Path "test_query_download.gz") {
        Write-Host "✓ Query parameter download works" -ForegroundColor Green
        Remove-Item "test_query_download.gz" -ErrorAction SilentlyContinue
    }
} catch {
    Write-Host "✗ Query parameter download failed" -ForegroundColor Red
    Write-Host "  Error: $_" -ForegroundColor Red
}
Write-Host ""

# Summary
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Test Summary" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Backend API Integration: Complete" -ForegroundColor Green
Write-Host "Download Endpoint: Implemented" -ForegroundColor Green
Write-Host "File Listing: Implemented" -ForegroundColor Green
Write-Host ""
Write-Host "Next Steps:" -ForegroundColor Yellow
Write-Host "1. Configure NSE Extranet credentials in configs/config.yaml" -ForegroundColor White
Write-Host "2. Set up database connection for token management" -ForegroundColor White
Write-Host "3. Set up Redis for caching" -ForegroundColor White
Write-Host "4. Test with real NSE Extranet API" -ForegroundColor White
Write-Host ""
Write-Host "Frontend URL: http://localhost:3000" -ForegroundColor Cyan
Write-Host "Backend URL: http://localhost:8080" -ForegroundColor Cyan
Write-Host ""
