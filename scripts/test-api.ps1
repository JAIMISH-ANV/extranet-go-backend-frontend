# PowerShell API Test Script for Extranet Go

param(
    [string]$BaseUrl = "http://localhost:8080",
    [switch]$Verbose
)

Write-Host "🧪 Testing Extranet Go APIs..." -ForegroundColor Cyan
Write-Host "📡 Base URL: $BaseUrl" -ForegroundColor Gray

$ErrorCount = 0
$TestCount = 0

function Test-Endpoint {
    param(
        [string]$Name,
        [string]$Method = "GET",
        [string]$Path,
        [string]$Body = $null,
        [hashtable]$Headers = @{}
    )
    
    $global:TestCount++
    $Url = "$BaseUrl$Path"
    
    try {
        $params = @{
            Uri = $Url
            Method = $Method
            UseBasicParsing = $true
        }
        
        if ($Body) {
            $params.Body = $Body
            $params.ContentType = "application/json"
        }
        
        if ($Headers.Count -gt 0) {
            $params.Headers = $Headers
        }
        
        Write-Host "Testing: $Name..." -NoNewline
        
        $response = Invoke-WebRequest @params
        $content = $response.Content | ConvertFrom-Json
        
        if ($response.StatusCode -eq 200) {
            Write-Host " ✅ PASS" -ForegroundColor Green
            if ($Verbose) {
                Write-Host "  Response: $($content | ConvertTo-Json -Compress)" -ForegroundColor Gray
            }
        } else {
            Write-Host " ❌ FAIL (Status: $($response.StatusCode))" -ForegroundColor Red
            $global:ErrorCount++
        }
    }
    catch {
        Write-Host " ❌ FAIL (Error: $($_.Exception.Message))" -ForegroundColor Red
        $global:ErrorCount++
    }
}

# Test all endpoints
Write-Host "`n🔍 Health Check Tests" -ForegroundColor Yellow
Test-Endpoint "Basic Health Check" -Path "/health"
Test-Endpoint "Detailed Health Check" -Path "/api/v1/health"

Write-Host "`n📊 Extranet API Tests" -ForegroundColor Yellow
Test-Endpoint "List Extranet Files" -Method "POST" -Path "/api/v1/extranet/files" -Body '{"outer":"common","segment":"CM","path":"bhavcopy/"}'
Test-Endpoint "Download Extranet File" -Path "/api/v1/extranet/download/test-file"

Write-Host "`n📁 SFTP API Tests" -ForegroundColor Yellow
Test-Endpoint "Browse SFTP Directory" -Method "POST" -Path "/api/v1/sftp/browse" -Body '{"path":"/remote/path"}'
Test-Endpoint "Download SFTP File" -Path "/api/v1/sftp/download?path=/remote/path&file_name=test.txt"

Write-Host "`n📈 BhavCopy API Tests" -ForegroundColor Yellow
Test-Endpoint "Process BhavCopy Data" -Path "/api/v1/bhavcopy/process?flag=CM"
Test-Endpoint "Fetch BhavCopy Data" -Path "/api/v1/bhavcopy/fetch?flag=FO"

# Test error handling
Write-Host "`n🚨 Error Handling Tests" -ForegroundColor Yellow
try {
    Invoke-WebRequest -Uri "$BaseUrl/api/v1/extranet/files" -Method "POST" -Body "invalid json" -ContentType "application/json" -UseBasicParsing | Out-Null
    Write-Host "Invalid JSON handling... ❌ FAIL (Should have returned 400)" -ForegroundColor Red
    $ErrorCount++
} catch {
    Write-Host "Invalid JSON handling... ✅ PASS (Correctly rejected)" -ForegroundColor Green
}
$TestCount++

# Summary
Write-Host "`n📊 Test Summary" -ForegroundColor Cyan
Write-Host "Total Tests: $TestCount" -ForegroundColor Gray
Write-Host "Passed: $($TestCount - $ErrorCount)" -ForegroundColor Green
Write-Host "Failed: $ErrorCount" -ForegroundColor Red

if ($ErrorCount -eq 0) {
    Write-Host "`n🎉 All tests passed! API is working correctly." -ForegroundColor Green
    exit 0
} else {
    Write-Host "`n⚠️  Some tests failed. Please check the server logs." -ForegroundColor Yellow
    exit 1
}
