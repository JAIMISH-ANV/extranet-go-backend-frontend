# BSE SFTP Testing Guide

## Overview
This document provides information about testing the BSE SFTP connection using our Go implementation before integrating it into the full backend/frontend stack.

## BSE SFTP Configuration

### Connection Details
```yaml
Host: 43.228.178.14
Port: 3313
Username: aspl6405
Password: Arham@#2025
```

### Security Notes
- The SFTP server uses password authentication
- Currently using `InsecureIgnoreHostKey` for development - **should be replaced with proper host key verification in production**
- Connection timeout: 30 seconds
- Maximum concurrent connections: 10 (configurable)

## Test Program Features

Our Go SFTP test program (`cmd/test-sftp/main.go`) provides:

### 1. **Connection Testing**
- Validates SFTP credentials
- Tests network connectivity
- Verifies authentication

### 2. **Interactive SFTP Browser**
Interactive command-line interface with the following commands:

#### Directory Navigation
- `ls [path]` or `dir [path]` - List files and folders
- `cd <path>` - Change directory
- `pwd` - Print working directory

#### File Operations
- `get <filename>` or `download <filename>` - Download file to local `downloads/` folder
- `info <path>` - Show detailed file/folder information

#### Viewing Options
- `tree [depth]` - Display directory tree (default depth: 2)
- `help` - Show available commands

#### Exit
- `quit`, `exit`, or `q` - Exit the program

### 3. **Visual Feedback**
- Color-coded output for better readability
- File type icons (📁 folders, 📄 files, 📊 CSV, etc.)
- Formatted file sizes (B, KB, MB, GB)
- Progress indicators

## Running the Tests

### Method 1: Using PowerShell Script (Recommended)
```powershell
.\scripts\test-sftp-go.ps1
```

This script will:
1. Build the test program
2. Run it automatically
3. Show build errors if any

### Method 2: Manual Build and Run
```powershell
# Change to backend directory
cd backend

# Build the test program
go build -o bin/test-sftp.exe ./cmd/test-sftp

# Run the test
.\bin\test-sftp.exe
```

## Expected Output

### Successful Connection
```
╔════════════════════════════════════════════════════════╗
║     BSE SFTP Connection Test - Go Implementation      ║
╚════════════════════════════════════════════════════════╝

📡 Step 1: Testing SFTP Connection...
Connecting to 43.228.178.14:3313...
✅ Successfully connected to BSE SFTP server!

📂 Step 2: Listing root directory...
Found X items in '.':
────────────────────────────────────────────────────────
Name                                              Type            Size
────────────────────────────────────────────────────────
📁 folder1                                        Folder          -
📁 folder2                                        Folder          -
📄 file1.csv                                      File            1.2 MB
────────────────────────────────────────────────────────
Total: 2 folders, 1 files

🔍 Step 3: Starting Interactive SFTP Browser...
Commands: ls [path], cd <path>, get <file>, pwd, quit

sftp>
```

### Connection Failures

#### Authentication Error
```
❌ Failed to connect: failed to dial SSH: ssh: handshake failed: ssh: unable to authenticate
```
**Solution**: Verify username and password in the code or configuration

#### Network Error
```
❌ Failed to connect: failed to dial SSH: dial tcp: i/o timeout
```
**Solution**: 
- Check if SFTP server is accessible
- Verify firewall rules
- Confirm network connectivity

#### Port Error
```
❌ Failed to connect: failed to dial SSH: dial tcp: connection refused
```
**Solution**: Verify the port number (should be 3313 for BSE)

## Example Usage Session

```
sftp> ls
Found 5 items in '.':
────────────────────────────────────────────────────────
📁 CASH                    Folder          -
📁 DERIVATIVE             Folder          -
📁 DEBT                   Folder          -
📁 ARCHIVES               Folder          -
📄 README.txt             File            512 B
────────────────────────────────────────────────────────

sftp> cd CASH
Changed directory to: CASH

sftp> ls
Found 10 items in 'CASH':
────────────────────────────────────────────────────────
📊 BHAVCOPY_04112025.csv  File            2.5 MB
📊 SECURITY_MASTER.csv    File            1.8 MB
────────────────────────────────────────────────────────

sftp> get BHAVCOPY_04112025.csv
📥 Downloading: CASH/BHAVCOPY_04112025.csv...
✅ Downloaded BHAVCOPY_04112025.csv (2.5 MB) to downloads/BHAVCOPY_04112025.csv

sftp> tree 2
├─ 📁 CASH
│  ├─ 📄 BHAVCOPY_04112025.csv
│  └─ 📄 SECURITY_MASTER.csv
├─ 📁 DERIVATIVE
│  ├─ 📄 FO_BHAVCOPY.csv
│  └─ 📄 FO_CONTRACTS.csv

sftp> info CASH/BHAVCOPY_04112025.csv
═══════════════════════════════════════
Name:     BHAVCOPY_04112025.csv
Type:     File
Size:     2.5 MB (2621440 bytes)
Modified: 2025-11-04 18:30:00
Mode:     -rw-r--r--
═══════════════════════════════════════

sftp> quit
👋 Goodbye!
```

## Integration with Backend

Once testing is successful, the SFTP functionality will be integrated into the main backend server with:

### 1. API Endpoints
```
POST /api/v1/sftp/browse
POST /api/v1/sftp/download
```

### 2. Service Layer
- Connection pooling for better performance
- Automatic reconnection on failure
- Concurrent download support
- Rate limiting

### 3. Error Handling
- Detailed error responses
- Retry logic with exponential backoff
- Connection timeout handling
- File not found handling

## Configuration in Backend

Update `backend/configs/config.yaml`:

```yaml
sftp:
  host: "43.228.178.14"
  port: 3313
  username: "aspl6405"
  password: "Arham@#2025"
  max_conns: 10
  idle_timeout: "5m"
  timeout: "30s"
```

## Next Steps

1. **Test Connection** ✅
   - Run the SFTP test program
   - Verify connectivity
   - Explore available directories

2. **Document Structure** 📝
   - Map out BSE file structure
   - Document file naming conventions
   - Identify important directories

3. **Implement in Backend** 🔧
   - Add SFTP routes to API
   - Implement service layer
   - Add error handling

4. **Frontend Integration** 🎨
   - Create SFTP browser component
   - Add download functionality
   - Implement file preview

5. **Testing** 🧪
   - Unit tests for SFTP repository
   - Integration tests for API endpoints
   - End-to-end testing

## Troubleshooting

### Issue: "Failed to create SFTP client"
**Possible Causes**:
- SSH connection succeeded but SFTP subsystem failed
- Server doesn't support SFTP
- Permission issues

**Solution**: Verify that the BSE server has SFTP subsystem enabled

### Issue: "Permission denied" when accessing certain directories
**Possible Causes**:
- User doesn't have read permissions
- Directory doesn't exist

**Solution**: Check with BSE for proper directory access permissions

### Issue: Download fails or times out
**Possible Causes**:
- File is too large
- Network issues
- Timeout too short

**Solution**: 
- Increase timeout in configuration
- Implement chunked download for large files
- Add retry logic

## Dependencies

The SFTP test program requires the following Go packages:

```go
github.com/pkg/sftp     v1.13.6
golang.org/x/crypto     v0.17.0
```

These are already included in `go.mod`.

## Security Considerations

### Production Checklist
- [ ] Replace `InsecureIgnoreHostKey` with proper host key verification
- [ ] Store credentials in environment variables or secure vault
- [ ] Implement TLS certificate pinning if supported
- [ ] Add IP whitelisting
- [ ] Implement audit logging for all SFTP operations
- [ ] Rate limiting per user
- [ ] File size limits for downloads
- [ ] Virus scanning for downloaded files

## Support

For issues or questions:
1. Check this documentation
2. Review error messages in the output
3. Check BSE SFTP server status
4. Contact BSE support if server-side issues

## References

- Python Reference Implementation: `backend/reference_code/Extranet/Utils/sftp_utils.py`
- Go SFTP Package Documentation: https://pkg.go.dev/github.com/pkg/sftp
- SSH Configuration: `backend/configs/config.yaml`
