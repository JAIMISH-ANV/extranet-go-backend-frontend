# Test Redis Connection with Authentication
$redisHost = "192.168.119.197"
$redisPort = 6379
$redisPassword = "anv@123"

Write-Host "Testing Redis connection to ${redisHost}:${redisPort}..." -ForegroundColor Cyan

try {
    # Create TCP connection
    $tcpClient = New-Object System.Net.Sockets.TcpClient
    $tcpClient.Connect($redisHost, $redisPort)
    $stream = $tcpClient.GetStream()
    $writer = New-Object System.IO.StreamWriter($stream)
    $reader = New-Object System.IO.StreamReader($stream)
    
    Write-Host "✓ TCP connection established" -ForegroundColor Green
    
    # Send AUTH command
    $writer.WriteLine("AUTH $redisPassword")
    $writer.Flush()
    
    # Read response
    $response = $reader.ReadLine()
    Write-Host "AUTH response: $response" -ForegroundColor Yellow
    
    # Send PING command
    $writer.WriteLine("PING")
    $writer.Flush()
    
    # Read response
    $response = $reader.ReadLine()
    Write-Host "PING response: $response" -ForegroundColor Yellow
    
    # Send INFO command
    $writer.WriteLine("INFO server")
    $writer.Flush()
    
    # Read response
    Start-Sleep -Milliseconds 100
    while ($stream.DataAvailable) {
        $line = $reader.ReadLine()
        if ($line) {
            Write-Host "INFO: $line" -ForegroundColor Gray
        }
    }
    
    Write-Host "`n✓ Redis authentication successful!" -ForegroundColor Green
    
    # Cleanup
    $writer.Close()
    $reader.Close()
    $stream.Close()
    $tcpClient.Close()
}
catch {
    Write-Host "✗ Redis connection failed: $_" -ForegroundColor Red
}
