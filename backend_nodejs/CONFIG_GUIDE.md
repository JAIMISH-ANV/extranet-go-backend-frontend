# Configuration Guide

## Supported Formats

The Node.js backend supports **3 configuration formats**:

### 1. JSON (Recommended for Node.js) ✅

**File**: `config/config.json`

**Advantages**:
- ✅ Native JavaScript format (fastest to parse)
- ✅ No external dependencies needed
- ✅ Easy to generate programmatically
- ✅ Strict syntax (catches errors early)
- ✅ Better IDE support (intellisense)

**Example**:
```json
{
  "server": {
    "port": 8085,
    "environment": "development"
  },
  "database": {
    "host": "192.168.102.125",
    "port": 1433,
    "username": "sa",
    "password": "963852"
  }
}
```

**Setup**:
```bash
cp config/config.example.json config/config.json
# Edit config.json with your settings
```

### 2. YAML (Used by Go Backend)

**File**: `config/config.yaml`

**Advantages**:
- ✅ Human-readable (no quotes, cleaner)
- ✅ Supports comments
- ✅ Used by Go backend (for consistency)
- ⚠️ Requires js-yaml package
- ⚠️ More lenient syntax (can hide errors)

**Example**:
```yaml
server:
  port: 8085
  environment: development

database:
  host: 192.168.102.125
  port: 1433
  username: sa
  password: 963852
```

**Setup**:
```bash
cp config/config.example.yaml config/config.yaml
# Edit config.yaml with your settings
```

### 3. Environment Variables (.env)

**File**: `.env`

**Advantages**:
- ✅ Best for secrets (never commit to git)
- ✅ Easy to override in different environments
- ✅ Standard for containerized deployments
- ⚠️ Only for overrides (not full config)

**Example**:
```bash
# .env file
NODE_ENV=production
PORT=8085
DATABASE_HOST=192.168.102.125
DATABASE_PASSWORD=secret123
REDIS_HOST=192.168.119.197
```

**Setup**:
```bash
cp .env.example .env
# Edit .env with your settings
```

## Configuration Priority

The loader checks files in this order:

```
1. config/config.json   (if exists) ✅ Fastest
2. config/config.yaml   (if exists)
3. .env file           (always loaded for overrides)
4. Environment variables (highest priority)
```

**Example**: If you have both `config.json` and `config.yaml`, only `config.json` will be used.

## Which Format Should You Use?

### For New Projects → Use **JSON** 🎯

```bash
# Quick start with JSON
cp config/config.example.json config/config.json
npm run dev
```

**Why JSON?**
- Native to Node.js (no parsing overhead)
- Strict syntax catches errors
- Better tooling support
- Faster startup time

### For Consistency with Go Backend → Use **YAML**

```bash
# Use same format as Go backend
cp config/config.example.yaml config/config.yaml
npm run dev
```

**Why YAML?**
- Same format as Go backend
- Human-readable
- Supports comments
- Easier to read/edit

### For Production/Docker → Use **Environment Variables**

```bash
# Base config in JSON/YAML
# Sensitive data in environment
export DATABASE_PASSWORD=secret123
export REDIS_PASSWORD=redis_secret
npm start
```

**Why Environment Variables?**
- Don't commit secrets to git
- Easy to change per environment
- Standard for Docker/Kubernetes
- CI/CD friendly

## Complete Configuration Reference

### Server Configuration

```json
{
  "server": {
    "port": 8085,                      // HTTP port
    "environment": "development",       // or "production"
    "read_timeout": "120s",            // Request read timeout
    "write_timeout": "120s",           // Response write timeout
    "idle_timeout": "120s",            // Keep-alive timeout
    "max_header_bytes": 1048576        // Max header size (1MB)
  }
}
```

### Database Configuration

```json
{
  "database": {
    "host": "192.168.102.125",        // SQL Server host
    "port": 1433,                      // SQL Server port
    "database": "RTRMS",               // Database name
    "database_rms": "RMS",             // Secondary database
    "username": "sa",                  // SQL Server user
    "password": "963852",              // SQL Server password
    "driver": "ODBC Driver 17 for SQL Server",
    "max_open_conns": 25,              // Max connections
    "max_idle_conns": 5,               // Idle connections
    "conn_max_lifetime": "1h",         // Connection lifetime
    "conn_max_idle_time": "10m"        // Idle timeout
  }
}
```

### Redis Configuration (Optional)

```json
{
  "redis": {
    "host": "192.168.119.197",        // Redis host
    "port": 6379,                      // Redis port
    "password": "anv@123",             // Redis password (optional)
    "db": 0,                           // Redis database number
    "pool_size": 10                    // Connection pool size
  }
}
```

**Note**: Redis is optional. If connection fails, backend continues without cache.

### NSE Extranet Configuration

```json
{
  "extranet": {
    "base_url": "https://www.connect2nse.com/extranet-api",
    "member_code": "14275",            // Your NSE member code
    "login_id": "CTCL",                // Your login ID
    "password": "oIy1DsaeiWwwh1HInkEjTw==",  // Encrypted password
    "timeout": "120s",                 // API timeout
    "max_retries": 3,                  // Retry attempts
    "retry_delay": "5s",               // Delay between retries
    "token_expiry": "10h"              // Token cache duration
  }
}
```

### SFTP Configuration

```json
{
  "sftp": {
    "host": "43.228.178.14",          // SFTP server host
    "port": 3313,                      // SFTP port
    "username": "aspl6405",            // SFTP username
    "password": "Mehta@#258",          // SFTP password
    "max_conns": 10,                   // Max connections
    "idle_timeout": "5m",              // Connection idle timeout
    "timeout": "30s"                   // Operation timeout
  }
}
```

### Authentication Configuration

```json
{
  "auth": {
    "jwt_secret": "your-secret-key",   // JWT signing secret
    "token_expiry": "24h",             // Token validity
    "erp_verify_url": "http://192.168.102.167:3008/v1/user/verify-user",
    "allowed_roles": ["user", "admin", "scheduler", "erp"]
  }
}
```

### Logger Configuration

```json
{
  "logger": {
    "level": "info",                   // debug, info, warn, error
    "format": "json",                  // or "text"
    "output_path": "",                 // Log file (empty = console)
    "error_path": ""                   // Error log file
  }
}
```

### Circuit Breaker Configuration

```json
{
  "circuit": {
    "max_requests": 5,                 // Max requests before trip
    "interval": "60s",                 // Time window
    "timeout": "60s"                   // Operation timeout
  }
}
```

## Environment Variable Overrides

All config values can be overridden with environment variables:

```bash
# Server
PORT=8085
NODE_ENV=production

# Database
DATABASE_HOST=192.168.102.125
DATABASE_PORT=1433
DATABASE_NAME=RTRMS
DATABASE_USER=sa
DATABASE_PASSWORD=secret123

# Redis
REDIS_HOST=192.168.119.197
REDIS_PORT=6379
REDIS_PASSWORD=redis_secret

# NSE Extranet
NSE_EXTRANET_BASE_URL=https://www.connect2nse.com/extranet-api
NSE_MEMBER_CODE=14275
NSE_LOGIN_ID=CTCL
NSE_PASSWORD=encrypted_password

# SFTP
SFTP_HOST=43.228.178.14
SFTP_PORT=3313
SFTP_USERNAME=aspl6405
SFTP_PASSWORD=sftp_password

# Auth
AUTH_JWT_SECRET=jwt_secret_key
AUTH_ERP_VERIFY_URL=http://192.168.102.167:3008/v1/user/verify-user
```

## Best Practices

### Development
```bash
# Use JSON for local development
config/config.json  (git ignored)

# Or YAML if matching Go backend
config/config.yaml  (git ignored)

# Store .env for local overrides
.env  (git ignored)
```

### Production
```bash
# Base config in repository (sanitized)
config/config.json  (committed, no secrets)

# Secrets in environment
export DATABASE_PASSWORD=...
export REDIS_PASSWORD=...

# Or use .env file
.env  (never commit)
```

### Docker
```dockerfile
# Dockerfile
COPY config/config.json /app/config/

# Pass secrets at runtime
docker run -e DATABASE_PASSWORD=secret extranet-backend
```

### Kubernetes
```yaml
# ConfigMap for non-sensitive data
apiVersion: v1
kind: ConfigMap
metadata:
  name: extranet-config
data:
  config.json: |
    { ... }

# Secret for sensitive data
apiVersion: v1
kind: Secret
metadata:
  name: extranet-secrets
type: Opaque
data:
  DATABASE_PASSWORD: base64_encoded_password
```

## Migration from YAML to JSON

If you want to switch from YAML to JSON:

```bash
# Install yq (YAML to JSON converter)
npm install -g yq

# Convert
yq eval -o=json config/config.yaml > config/config.json

# Test
npm run dev

# If working, remove YAML
rm config/config.yaml
```

## FAQ

**Q: Can I use both JSON and YAML?**  
A: The loader will use JSON if it exists, otherwise YAML. Only one is loaded.

**Q: Why did you use YAML initially?**  
A: To match the Go backend structure. But JSON is more native to Node.js.

**Q: Is Redis required?**  
A: No! If Redis connection fails, the backend continues without cache. Token will be fetched from database instead.

**Q: How do I know which config file was loaded?**  
A: Check the startup log: `✓ Configuration loaded from config.json`

**Q: Can I use INI files?**  
A: Not out of the box, but you can add `ini` package and update `config.js` to support `.ini` files.

## Recommendation

**For Node.js backend**: Use **config.json** ✅

- It's faster (native format)
- No external dependencies
- Better error checking
- Easier to debug

The YAML support is mainly for consistency with the Go backend if needed.
