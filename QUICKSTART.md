# Quick Start Guide

## What We Built

### 1. **Complete Download API**
- ✅ Real NSE Extranet API integration
- ✅ Streaming file downloads (no memory loading)
- ✅ Automatic token refresh
- ✅ Retry logic with exponential backoff

### 2. **Modern Frontend**
- ✅ File explorer UI with breadcrumb navigation
- ✅ Dynamic file listing from API
- ✅ One-click downloads
- ✅ Recent files tracking

### 3. **Production Features**
- ✅ Connection pooling
- ✅ Circuit breakers
- ✅ Structured logging
- ✅ Health monitoring

## How to Use

### Option 1: Development Mode (Mock Data)
```powershell
# Frontend is already running on http://localhost:3000
# Open your browser and navigate to:
http://localhost:3000

# Click "ExtraNet Files" to explore
# Click any file's download button to test
```

### Option 2: Production Mode (Real API)

1. **Configure Credentials** (`backend/configs/config.yaml`):
```yaml
extranet:
  member_code: "YOUR_CODE"
  login_id: "YOUR_ID"
  password: "YOUR_PASSWORD"

database:
  host: "your-server"
  database: "your-db"
  username: "user"
  password: "pass"
```

2. **Start Backend**:
```powershell
cd c:\Users\Administrator\Desktop\extranet_go\backend
go run cmd/server/main.go
```

3. **Open Frontend**:
```
http://localhost:3000
```

## API Endpoints

### Download File (Two Ways)

**Method 1: Path Parameter**
```
GET http://localhost:8080/api/v1/extranet/download/Common/FO/spd_contract.gz
```

**Method 2: Query Parameters**
```
GET http://localhost:8080/api/v1/extranet/download?path=Common/FO&file_name=spd_contract.gz
```

### List Files
```
POST http://localhost:8080/api/v1/extranet/files
Content-Type: application/json

{
  "outer": "common",
  "segment": "CM",
  "path": ""
}
```

### Health Check
```
GET http://localhost:8080/health
GET http://localhost:8080/api/v1/health
```

## File Structure

```
extranet_go/
├── backend/
│   ├── bin/
│   │   └── extranet-server.exe          ← Compiled server
│   ├── internal/
│   │   ├── api/v1/
│   │   │   ├── routes.go               ← Routes with wildcards
│   │   │   └── handlers/handlers.go    ← Download handler
│   │   └── repository/extranet.go      ← NSE API integration
│   └── configs/config.yaml              ← Configuration
│
├── frontend/
│   ├── index.html                       ← Modern UI
│   └── server.go                        ← Frontend server
│
└── scripts/
    ├── test-integration.ps1             ← Full test suite
    └── test-simple.ps1                  ← Quick tests
```

## Key Features

### Frontend UI
- **Utilities Panel**: Switch between ExtraNet, SFTP, and API Tester
- **Breadcrumb Navigation**: Shows current path
- **Folder Tiles**: Click to navigate
- **File Table**: List with download buttons
- **Recent Files**: Track download history
- **Search**: Filter files and folders

### Backend API
- **Streaming Downloads**: No memory overhead
- **Auto Token Refresh**: Seamless authentication
- **Retry Logic**: Handles transient failures
- **Error Handling**: Detailed logging
- **Connection Pooling**: Efficient resource usage

## Testing

### Quick Test
```powershell
# Check if backend is running
Invoke-WebRequest -Uri "http://localhost:8080/health"

# Test download (will fail without credentials, but route works)
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/extranet/download/Common/FO/test.gz" -OutFile "test.gz"
```

### Full Test Suite
```powershell
cd c:\Users\Administrator\Desktop\extranet_go
.\scripts\test-simple.ps1
```

## Current Status

### ✅ Working
- Frontend UI (fully functional)
- API routes (wildcard + query params)
- Download handler (complete)
- NSE API integration (implemented)
- File streaming (no memory loading)
- Token management (with refresh)

### ⚠️ Needs Configuration
- Database connection
- NSE Extranet credentials  
- Redis cache (optional for dev)

## Demo Mode

The frontend is currently running in **demo mode** with mock data. You can:
1. Navigate through folders
2. See file listings
3. Click download buttons (will fail without backend config)
4. Test the UI/UX

To enable real downloads, configure the backend with proper credentials.

## Screenshots Reference

Based on your provided screenshots, the UI includes:
1. **Top Bar**: Logo, title, user info
2. **Breadcrumb**: Path navigation
3. **Utilities**: 3 cards (ExtraNet, SFTP, API Tester)
4. **Explorer**: Folder tiles or file table
5. **Sidebar**: Quick info and recent files

## Support

- **Documentation**: See `IMPLEMENTATION_STATUS.md`
- **API Docs**: See `backend/docs/API.md`
- **Logs**: Check `backend/logs/app.log`
- **Config**: Edit `backend/configs/config.yaml`

---

**Current Browser URL**: http://localhost:3000  
**Backend API**: http://localhost:8080  
**Status**: Frontend running, Backend needs credentials
