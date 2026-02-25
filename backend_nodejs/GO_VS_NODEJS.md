# Go vs Node.js Backend Comparison

This document maps the Go backend structure to the equivalent Node.js implementation.

## Project Structure Mapping

| Go Backend | Node.js Backend | Purpose |
|------------|-----------------|---------|
| `cmd/server/main.go` | `src/server.js` | Server entry point |
| `internal/config/config.go` | `src/config/config.js` | Configuration management |
| `internal/pkg/logger/logger.go` | `src/utils/logger.js` | Logging utilities |
| `internal/pkg/errors/errors.go` | `src/utils/errors.js` | Error types |
| `internal/repository/*.go` | `src/repositories/*.repository.js` | Data access layer |
| `internal/service/services.go` | `src/services/*.service.js` | Business logic layer |
| `internal/api/v1/handlers/handlers.go` | `src/controllers/*.controller.js` | HTTP request handlers |
| `internal/api/v1/routes.go` | `src/routes/index.js` | Route definitions |
| `internal/middleware/middleware.go` | `src/middleware/index.js` | Middleware functions |
| `configs/config.yaml` | `config/config.yaml` | Configuration file |
| `go.mod` | `package.json` | Dependencies |

## Architecture Comparison

### Go Backend
```
cmd/server/main.go
    ↓
internal/api/server.go (Gin Router)
    ↓
internal/api/v1/routes.go
    ↓
internal/api/v1/handlers/handlers.go
    ↓
internal/service/services.go
    ↓
internal/repository/*.go
    ↓
External Systems (DB, Redis, APIs)
```

### Node.js Backend
```
src/server.js
    ↓
src/routes/index.js (Express Router)
    ↓
src/controllers/*.controller.js
    ↓
src/services/*.service.js
    ↓
src/repositories/*.repository.js
    ↓
External Systems (DB, Redis, APIs)
```

## Key Component Mapping

### Configuration

**Go:**
```go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    // ...
}

func Load() (*Config, error) {
    viper.SetConfigName("config")
    // ...
}
```

**Node.js:**
```javascript
export function loadConfig() {
    const config = yaml.load(fileContents);
    applyEnvOverrides(config);
    return config;
}
```

### Logger

**Go:**
```go
logger := logger.New(cfg.Logger)
logger.Info("message", "key", value)
logger.WithUserID(userID).Errorw("error", "key", value)
```

**Node.js:**
```javascript
const logger = createLogger(config.logger);
logger.info('message', { key: value });
logger.withUserID(userId).error('error', { key: value });
```

### Database Connection

**Go:**
```go
db, err := sql.Open("sqlserver", connectionString)
redisClient := redis.NewClient(&redis.Options{...})
```

**Node.js:**
```javascript
import sql from 'mssql';
import { createClient } from 'redis';

await sql.connect(dbConfig);
const redisClient = createClient(redisConfig);
await redisClient.connect();
```

### Repository Pattern

**Go:**
```go
type ExtranetRepository interface {
    GetToken(ctx context.Context) (string, error)
    ListFiles(ctx context.Context, outer, segment, path string) ([]interface{}, error)
}

type extranetRepository struct {
    db     *sql.DB
    redis  *redis.Client
    config *config.Config
    logger *logger.Logger
    client *http.Client
}
```

**Node.js:**
```javascript
export class ExtranetRepository {
    constructor(config, logger) {
        this.config = config;
        this.logger = logger;
        this.client = axios.create({...});
    }
    
    async getToken() { /* ... */ }
    async listFiles(outer, segment, path) { /* ... */ }
}
```

### Service Layer

**Go:**
```go
type ExtranetService struct {
    repos  *repository.Repositories
    config *config.Config
    logger *logger.Logger
}

func (s *ExtranetService) ListFiles(ctx context.Context, outer, segment, path, userID string) ([]FileInfo, error) {
    // Business logic
}
```

**Node.js:**
```javascript
export class ExtranetService {
    constructor(extranetRepo, logger) {
        this.extranetRepo = extranetRepo;
        this.logger = logger;
    }
    
    async listFiles(outer, segment, path, userId) {
        // Business logic
    }
}
```

### HTTP Handlers

**Go:**
```go
func (h *Handlers) ListExtranetFiles(c *gin.Context) {
    var req ListFilesRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        RespondWithError(c, errors.ValidationError("Invalid request", err))
        return
    }
    // Handle request
    c.JSON(http.StatusOK, response)
}
```

**Node.js:**
```javascript
export class ExtranetController {
    listFiles = async (req, res, next) => {
        try {
            const { outer, segment, path } = req.body;
            // Handle request
            res.json(response);
        } catch (error) {
            next(error);
        }
    };
}
```

### Middleware

**Go:**
```go
func Auth(authService *service.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Authentication logic
        c.Set("user_id", userID)
        c.Next()
    }
}
```

**Node.js:**
```javascript
export function auth(authService) {
    return async (req, res, next) => {
        // Authentication logic
        req.userId = userId;
        next();
    };
}
```

### Routes

**Go:**
```go
func RegisterRoutes(router *gin.RouterGroup, services *service.Services, log *logger.Logger) {
    h := handlers.NewHandlers(services, log)
    
    extranet := router.Group("/extranet")
    {
        extranet.POST("/files", h.ListExtranetFiles)
        extranet.GET("/download/*fileId", h.DownloadExtranetFile)
    }
    
    sftp := router.Group("/sftp")
    sftp.Use(middleware.Auth(services.Auth))
    {
        sftp.POST("/browse", h.BrowseSFTP)
    }
}
```

**Node.js:**
```javascript
export function createRoutes(controllers, middleware, authService) {
    const router = express.Router();
    
    router.post('/extranet/files', 
        controllers.extranet.listFiles
    );
    
    router.get('/extranet/download/*', 
        controllers.extranet.downloadFile
    );
    
    router.post('/sftp/browse', 
        middleware.auth(authService),
        controllers.sftp.browse
    );
    
    return router;
}
```

## Technology Stack Comparison

| Feature | Go Backend | Node.js Backend |
|---------|-----------|-----------------|
| **Language** | Go 1.21+ | JavaScript (ES Modules) |
| **Runtime** | Compiled binary | Node.js 18+ |
| **Web Framework** | Gin | Express.js |
| **HTTP Client** | net/http | Axios |
| **SQL Server** | database/sql + go-mssqldb | mssql |
| **Redis** | go-redis/redis/v8 | redis |
| **SFTP** | pkg/sftp + golang.org/x/crypto/ssh | ssh2-sftp-client |
| **Config** | Viper (YAML) | js-yaml |
| **Logger** | Zap | Winston |
| **Async** | Goroutines + Channels | Promises + async/await |
| **Package Manager** | Go modules | npm |

## Performance Characteristics

### Go Backend
- ✅ Compiled to native binary (faster startup, lower memory)
- ✅ True concurrency with goroutines (better CPU utilization)
- ✅ Lower memory footprint
- ✅ Built-in race detector
- ⚠️ Larger binary size
- ⚠️ Longer compilation time

### Node.js Backend
- ✅ Faster iteration (no compilation)
- ✅ Rich npm ecosystem
- ✅ Familiar to web developers
- ✅ Easy to deploy (just copy files)
- ⚠️ Single-threaded event loop (use clustering for multi-core)
- ⚠️ Higher memory usage
- ⚠️ Runtime overhead

## API Compatibility

Both backends expose **identical APIs**:

- Same endpoints (`/api/v1/*`)
- Same request/response formats
- Same authentication methods
- Same error response structure
- Same status codes

You can switch between backends without changing the frontend.

## When to Use Each

### Use Go Backend When:
- Maximum performance is critical
- Need to handle very high concurrency (10K+ simultaneous connections)
- Deploying as a single binary
- Team prefers strongly-typed languages
- Need low memory footprint

### Use Node.js Backend When:
- Team is more familiar with JavaScript/Node.js
- Rapid development and iteration is priority
- Need access to specific npm packages
- Easier deployment (no compilation step)
- Integrating with other Node.js services

## Migration Path

To migrate from Go to Node.js backend:

1. Update environment/config to point to Node.js backend port
2. No frontend changes needed (APIs are compatible)
3. Run both backends in parallel during transition
4. Gradually shift traffic to Node.js backend
5. Monitor performance and error rates
6. Deprecate Go backend when stable

To migrate from Node.js to Go backend: reverse the above steps.

## Development Workflow Comparison

### Go Backend
```bash
# Install dependencies
go mod download

# Run server
go run ./cmd/server/main.go

# Build binary
go build -o bin/extranet-server cmd/server/main.go

# Run binary
./bin/extranet-server
```

### Node.js Backend
```bash
# Install dependencies
npm install

# Run server (dev mode with auto-reload)
npm run dev

# Run server (production)
npm start

# No build step needed (interpreted)
```

## Testing Comparison

### Go Backend
```go
func TestListFiles(t *testing.T) {
    // Setup
    service := NewExtranetService(...)
    
    // Execute
    files, err := service.ListFiles(ctx, "CM", "Reports", "")
    
    // Assert
    assert.NoError(t, err)
    assert.NotEmpty(t, files)
}
```

### Node.js Backend
```javascript
describe('ExtranetService', () => {
    it('should list files', async () => {
        // Setup
        const service = new ExtranetService(...);
        
        // Execute
        const files = await service.listFiles('CM', 'Reports', '');
        
        // Assert
        expect(files).toBeDefined();
        expect(files.length).toBeGreaterThan(0);
    });
});
```

## Deployment Comparison

### Go Backend
```bash
# Build for production
CGO_ENABLED=0 GOOS=linux go build -o extranet-server cmd/server/main.go

# Copy binary + config to server
scp extranet-server config.yaml user@server:/app/

# Run with systemd
systemctl start extranet-backend
```

### Node.js Backend
```bash
# Copy source + dependencies to server
rsync -av --exclude node_modules . user@server:/app/

# Install production dependencies
npm ci --production

# Run with PM2
pm2 start src/server.js --name extranet-backend
pm2 save
```

## Conclusion

Both backends are functionally equivalent and can be used interchangeably. Choose based on your team's expertise, performance requirements, and operational preferences.
