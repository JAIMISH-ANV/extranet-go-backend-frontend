# Test Dynamic Timeout Feature
# This script tests the file download with dynamic timeout implementation

Write-Host "=== Testing Dynamic Timeout Implementation ===" -ForegroundColor Cyan
Write-Host ""

$baseUrl = "http://localhost:8085"

# Test 1: Health Check
Write-Host "Test 1: Health Check" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/health" -Method GET -UseBasicParsing
    Write-Host "✅ Server is running! Status: $($response.StatusCode)" -ForegroundColor Green
    Write-Host ""
} catch {
    Write-Host "❌ Server is not responding!" -ForegroundColor Red
    Write-Host $_.Exception.Message
    exit 1
}

# Test 2: Download Small File (should use 5s timeout)
Write-Host "Test 2: Download Small File (qtyfreeze.xls - 39KB)" -ForegroundColor Yellow
Write-Host "Expected: 5 second timeout" -ForegroundColor Gray
try {
    $start = Get-Date
    $response = Invoke-WebRequest -Uri "$baseUrl/api/v1/extranet/download/common/FO//qtyfreeze.xls" -Method GET -UseBasicParsing -OutFile "test_small.xls"
    $duration = (Get-Date) - $start
    
    $fileSize = (Get-Item "test_small.xls").Length
    $fileSizeMB = [math]::Round($fileSize / 1MB, 2)
    
    Write-Host "✅ Download successful!" -ForegroundColor Green
    Write-Host "   Duration: $($duration.TotalSeconds) seconds" -ForegroundColor Cyan
    Write-Host "   File size: $fileSizeMB MB ($fileSize bytes)" -ForegroundColor Cyan
    Write-Host "   Check server logs for 'Using dynamic timeout: timeout=5s'" -ForegroundColor Gray
    Write-Host ""
    
    Remove-Item "test_small.xls" -Force
} catch {
    Write-Host "❌ Download failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message
}

# Test 3: Download Large File (should use 20s timeout)
Write-Host "Test 3: Download Large File (contract.txt - 22MB)" -ForegroundColor Yellow
Write-Host "Expected: 20 second timeout" -ForegroundColor Gray
try {
    $start = Get-Date
    $response = Invoke-WebRequest -Uri "$baseUrl/api/v1/extranet/download/common/FO//contract.txt" -Method GET -UseBasicParsing -OutFile "test_large.txt"
    $duration = (Get-Date) - $start
    
    $fileSize = (Get-Item "test_large.txt").Length
    $fileSizeMB = [math]::Round($fileSize / 1MB, 2)
    
    Write-Host "✅ Download successful!" -ForegroundColor Green
    Write-Host "   Duration: $($duration.TotalSeconds) seconds" -ForegroundColor Cyan
    Write-Host "   File size: $fileSizeMB MB ($fileSize bytes)" -ForegroundColor Cyan
    Write-Host "   Check server logs for 'Using dynamic timeout: timeout=20s'" -ForegroundColor Gray
    Write-Host ""
    
    Remove-Item "test_large.txt" -Force
} catch {
    Write-Host "❌ Download failed!" -ForegroundColor Red
    Write-Host $_.Exception.Message
}

Write-Host ""
Write-Host "=== Test Complete ===" -ForegroundColor Cyan
Write-Host "Check the server terminal logs to see the dynamic timeout messages!" -ForegroundColor Yellow
