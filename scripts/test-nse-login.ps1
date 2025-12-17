# Test NSE Extranet Token Login
Write-Host "Testing NSE Extranet API Login..." -ForegroundColor Cyan

$loginUrl = "https://www.connect2nse.com/extranet-api/login/2.0"
$body = @{
    memberCode = "14275"
    loginId = "CTCL"
    password = "oIy1DsaeiWwwh1HInkEjTw=="
} | ConvertTo-Json

Write-Host "`nAttempting login..." -ForegroundColor Yellow
Write-Host "URL: $loginUrl" -ForegroundColor Gray
Write-Host "Member Code: 14275" -ForegroundColor Gray
Write-Host "Login ID: CTCL" -ForegroundColor Gray

try {
    $response = Invoke-RestMethod -Uri $loginUrl -Method POST -Body $body -ContentType 'application/json' -ErrorAction Stop
    
    Write-Host "`n✅ Login Successful!" -ForegroundColor Green
    Write-Host "Token received: $($response.token.Substring(0, 50))..." -ForegroundColor Green
    Write-Host "`nFull Response:" -ForegroundColor Cyan
    $response | ConvertTo-Json -Depth 5
    
    # Test the token with a sample API call
    Write-Host "`n`nTesting token with files API..." -ForegroundColor Yellow
    $filesUrl = "https://www.connect2nse.com/extranet-api/common/content/2.0?segment=FO&folderPath="
    $headers = @{
        'Authorization' = "Bearer $($response.token)"
        'Content-Type' = 'application/json'
    }
    
    $filesResponse = Invoke-RestMethod -Uri $filesUrl -Method GET -Headers $headers -ErrorAction Stop
    Write-Host "✅ Files API works!" -ForegroundColor Green
    Write-Host "Files found: $($filesResponse.data.Count)" -ForegroundColor Green
    
    if ($filesResponse.data.Count -gt 0) {
        Write-Host "`nSample files:" -ForegroundColor Cyan
        $filesResponse.data | Select-Object -First 5 | ForEach-Object {
            Write-Host "  - $($_.name) (Download: $($_.is_download))" -ForegroundColor Gray
        }
    }
    
} catch {
    Write-Host "`n❌ Login Failed!" -ForegroundColor Red
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "`nResponse Body:" -ForegroundColor Yellow
        Write-Host $responseBody -ForegroundColor Gray
    }
}

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "Summary" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "If login failed, check:" -ForegroundColor Yellow
Write-Host "  1. NSE Extranet credentials are correct" -ForegroundColor White
Write-Host "  2. Network connectivity to NSE servers" -ForegroundColor White
Write-Host "  3. Firewall/proxy settings" -ForegroundColor White
Write-Host "  4. Password format (might need URL encoding)" -ForegroundColor White
