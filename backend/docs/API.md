# API Documentation

## Overview
This is a modern Go implementation of the NSE Extranet and SFTP utilities API. The API provides secure access to financial market data files and remote file systems.

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All endpoints (except health checks) require authentication through either:
- **JWT Token**: Include `Authorization: Bearer <token>` header
- **API Type**: Include `api_type=scheduler` or `api_type=erp` query parameter

## API Endpoints

### 1. List Extranet Files
Lists files and folders from NSE extranet.

**Endpoint:** `POST /extranet/files`

**Request Body:**
```json
{
  "outer": "common",
  "segment": "CM",
  "path": "bhavcopy/"
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Files fetched successfully",
  "data": [
    {
      "name": "BhavCopy_NSE_CM_0_0_0_20241104_F_0000.csv.zip",
      "lastUpdated": "2024-11-04T15:30:00Z",
      "size": 1024000,
      "is_download": false
    }
  ]
}
```

### 2. Download Extranet File
Downloads a specific file from NSE extranet.

**Endpoint:** `GET /extranet/download/{fileId}`

**Parameters:**
- `fileId`: Encoded file identifier

**Response:** File content (streaming)

### 3. Browse SFTP Directory
Lists files and folders in an SFTP directory.

**Endpoint:** `POST /sftp/browse`

**Request Body:**
```json
{
  "path": "/remote/directory/path"
}
```

**Response:**
```json
{
  "status": "success",
  "message": "SFTP files fetched successfully",
  "data": [
    {
      "name": "data.csv",
      "type": "file",
      "is_download": false
    },
    {
      "name": "subfolder",
      "type": "folder",
      "is_download": false
    }
  ]
}
```

### 4. Download SFTP File
Downloads a file from SFTP server.

**Endpoint:** `GET /sftp/download`

**Query Parameters:**
- `path`: Remote directory path
- `file_name`: Name of the file to download

**Response:** File content (streaming)

### 5. Process BhavCopy Data
Processes and inserts BhavCopy data into the database.

**Endpoint:** `GET /bhavcopy/process`

**Query Parameters:**
- `flag`: Processing flag (CM, FO, etc.)

**Response:**
```json
{
  "status": "success",
  "message": "BhavCopy data processed successfully",
  "data": {
    "processed_records": 1500,
    "timestamp": "2024-11-04T15:30:00Z"
  }
}
```

### 6. Fetch BhavCopy Data
Retrieves processed BhavCopy data from the database.

**Endpoint:** `GET /bhavcopy/fetch`

**Query Parameters:**
- `flag`: Data flag (CM, FO, etc.)

**Response:**
```json
{
  "status": "success",
  "message": "BhavCopy data fetched successfully",
  "data": [
    {
      "symbol": "RELIANCE",
      "open": 2500.00,
      "high": 2550.00,
      "low": 2480.00,
      "close": 2530.00
    }
  ]
}
```

### 7. Health Check
Checks the health status of the service and its dependencies.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "healthy": true,
  "version": "1.0.0",
  "dependencies": {
    "database": {
      "status": "healthy"
    },
    "redis": {
      "status": "healthy"
    }
  }
}
```

## Error Responses
All error responses follow this format:
```json
{
  "status": "error",
  "message": "Error description",
  "data": null
}
```

## Status Codes
- `200` - Success
- `400` - Bad Request
- `401` - Unauthorized
- `404` - Not Found
- `429` - Too Many Requests
- `500` - Internal Server Error
- `503` - Service Unavailable

## Rate Limiting
- 100 requests per minute per IP
- Authenticated users get higher limits

## Request IDs
All responses include an `X-Request-ID` header for tracking and debugging.

## Streaming Downloads
File download endpoints stream content directly to reduce memory usage and improve performance for large files.
