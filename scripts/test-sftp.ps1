# BSE SFTP Connection Test Script
# This script tests the SFTP connection using Python

Write-Host "=====================================================================" -ForegroundColor Cyan
Write-Host "BSE SFTP CONNECTION TEST" -ForegroundColor Cyan
Write-Host "=====================================================================" -ForegroundColor Cyan
Write-Host ""

# Check if Python is installed
Write-Host "Checking Python installation..." -ForegroundColor Yellow
try {
    $pythonVersion = python --version 2>&1
    Write-Host "✓ Python found: $pythonVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Python not found. Please install Python 3.x" -ForegroundColor Red
    exit 1
}

# Check if paramiko is installed
Write-Host ""
Write-Host "Checking paramiko package..." -ForegroundColor Yellow
$paramikoCheck = python -c "import paramiko; print('OK')" 2>&1

if ($paramikoCheck -ne "OK") {
    Write-Host "✗ paramiko not found. Installing..." -ForegroundColor Yellow
    pip install paramiko
    if ($LASTEXITCODE -ne 0) {
        Write-Host "✗ Failed to install paramiko" -ForegroundColor Red
        exit 1
    }
    Write-Host "✓ paramiko installed successfully" -ForegroundColor Green
} else {
    Write-Host "✓ paramiko is already installed" -ForegroundColor Green
}

# Run the SFTP test script
Write-Host ""
Write-Host "Running SFTP connection test..." -ForegroundColor Yellow
Write-Host ""

$scriptPath = Join-Path $PSScriptRoot "test_sftp_connection.py"

if (Test-Path $scriptPath) {
    python $scriptPath
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host ""
        Write-Host "=====================================================================" -ForegroundColor Green
        Write-Host "SFTP TEST COMPLETED SUCCESSFULLY" -ForegroundColor Green
        Write-Host "=====================================================================" -ForegroundColor Green
        
        # Check if results file was created
        $resultsFile = "sftp_test_results.json"
        if (Test-Path $resultsFile) {
            Write-Host ""
            Write-Host "Results saved to: $resultsFile" -ForegroundColor Cyan
            Write-Host "You can view the results with: cat $resultsFile | python -m json.tool" -ForegroundColor Cyan
        }
    } else {
        Write-Host ""
        Write-Host "=====================================================================" -ForegroundColor Red
        Write-Host "SFTP TEST FAILED" -ForegroundColor Red
        Write-Host "=====================================================================" -ForegroundColor Red
    }
} else {
    Write-Host "✗ Test script not found: $scriptPath" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "Press any key to continue..."
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
