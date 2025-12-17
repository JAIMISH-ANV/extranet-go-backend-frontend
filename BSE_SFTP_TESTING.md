# BSE SFTP Testing Guide

## Overview

This document provides information about testing the BSE SFTP connection before implementing it in the Go backend and React frontend.

## SFTP Configuration

Based on the working Python implementation:

```ini
HOSTNAME = 43.228.178.14
PORT = 3313
USERNAME = aspl6405
PASSWORD = Arham@#2025
```

## Python Reference Implementation

The existing Python implementation uses `paramiko` library for SFTP operations.

### Key Components

1. **Connection Setup** (`sftp_user_connection.py`):
   - Uses `paramiko.SSHClient` with `AutoAddPolicy` for host keys
   - Establishes SSH connection then opens SFTP session
   - Implements reconnection logic on failures

2. **List Files** (`sftp.py` controller):
   - Lists files and folders in a directory
   - Uses `sftp.listdir()` to get directory contents
   - Uses `sftp.stat()` to determine if item is file or folder
   - Returns JSON with: `name`, `type` (file/folder), `is_download`

3. **Download Files** (`sftp_files.py` controller):
   - Downloads file from SFTP to local directory
   - Encodes file content in base64
   - Returns file content with mime type
   - Validates file size (rejects if < 20 bytes)

## Test Scripts

### 1. Automated Connection Test

**File**: `scripts/test_sftp_connection.py`

This script automatically tests the SFTP connection and explores the directory structure.

**Features**:
- Connects to SFTP server
- Lists root directory contents
- Explores directory structure (2 levels deep)
- Tests common BSE directories
- Saves results to JSON file

**Run**:
```powershell
cd c:\Users\Administrator\Desktop\extranet_go
python scripts/test_sftp_connection.py
```

Or use the PowerShell wrapper:
```powershell
.\scripts\test-sftp.ps1
```

### 2. Interactive SFTP Browser

**File**: `scripts/sftp_browser.py`

An interactive command-line browser for exploring the SFTP server.

**Features**:
- Interactive shell-like interface
- Navigate directories with `cd`
- List contents with `ls`
- Download files with `get`
- View directory tree with `tree`

**Run**:
```powershell
python scripts/sftp_browser.py
```

**Commands**:
- `ls` - List current directory
- `cd <path>` - Change directory
- `cd ..` - Go to parent directory
- `pwd` - Print current directory
- `get <file>` - Download a file
- `tree` - Show directory tree
- `help` - Show help
- `exit` - Exit the browser

## API Endpoints (Reference)

### List SFTP Files

**Python Implementation**:
```python
POST /api/v1/sftp
{
    "path": "/directory/path"
}
```

**Response**:
```json
{
    "status": "success",
    "message": "Data fetched successfully",
    "data": [
        {
            "name": "file1.csv",
            "type": "file",
            "is_download": false
        },
        {
            "name": "folder1",
            "type": "folder",
            "is_download": false
        }
    ]
}
```

### Download SFTP File

**Python Implementation**:
```python
POST /api/v1/sftp/files
{
    "path": "/directory/path/file.csv",
    "file_name": "file.csv"
}
```

**Response**:
```json
{
    "status": "success",
    "message": "Download successfully",
    "data": {
        "file_content": "base64_encoded_content",
        "file_name": "file.csv",
        "mimetype": "text/csv"
    }
}
```

## Testing Checklist

Before implementing in Go, verify:

- [ ] SFTP connection works
- [ ] Can list root directory
- [ ] Can navigate to subdirectories
- [ ] Can identify files vs folders correctly
- [ ] File stat information is available (size, mod time)
- [ ] Can download files successfully
- [ ] Connection recovery works after disconnection
- [ ] Performance is acceptable for large directories
- [ ] Common BSE directories are accessible
- [ ] File paths are handled correctly (/, relative, absolute)

## Expected Directory Structure

Document the BSE SFTP directory structure here after testing:

```
/ (root)
├── DATA/
│   ├── ...
├── DOWNLOAD/
│   ├── ...
├── REPORTS/
│   ├── ...
└── ...
```

*(Update this after running the test scripts)*

## Known Issues & Considerations

1. **Connection Timeout**: Set appropriate timeout (30s recommended)
2. **Auto-reconnection**: Implement retry logic for connection failures
3. **Large Files**: May need streaming for large file downloads
4. **File Size Validation**: Check file size > 20 bytes before returning
5. **Path Handling**: Ensure proper handling of paths with/without trailing slashes

## Go Implementation Notes

When implementing in Go, use:
- `github.com/pkg/sftp` - SFTP client library
- `golang.org/x/crypto/ssh` - SSH client library

Key differences from Python:
- Go requires explicit error handling
- Connection pooling should be implemented
- Context for cancellation and timeouts
- Streaming for file downloads (io.Copy)

## Next Steps

1. ✅ Run test scripts to verify SFTP access
2. ✅ Document directory structure and available paths
3. ⏳ Implement SFTP repository in Go
4. ⏳ Add SFTP handlers and routes
5. ⏳ Create React components for SFTP browser
6. ⏳ Add error handling and pagination
7. ⏳ Test end-to-end functionality

## Resources

- [Paramiko Documentation](https://docs.paramiko.org/)
- [Go SFTP Library](https://github.com/pkg/sftp)
- [BSE API Documentation](https://www.bseindia.com/)

## Test Results

After running the test scripts, document your findings here:

### Connection Test Results
```
Date: _______________
Status: _______________
Root Directory Items: _______________
Accessible Paths: _______________
```

### Sample File List
```
(Paste sample output here)
```

### Issues Encountered
```
(Document any issues here)
```
