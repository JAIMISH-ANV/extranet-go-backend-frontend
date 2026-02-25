package repository

import (
	"context"
	"database/sql"
	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"fmt"
	"io"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/go-redis/redis/v8"
)

type Repositories struct {
	Auth     AuthRepository
	Extranet ExtranetRepository
	SFTP     SFTPRepository
	BhavCopy BhavCopyRepository
	Health   HealthRepository
	DB       *sql.DB
	Redis    *redis.Client
}

func NewRepositories(cfg *config.Config, log *logger.Logger) (*Repositories, func(), error) {
	// Initialize database connection
	db, err := initDatabase(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize Redis connection
	redisClient := initRedis(cfg)

	repos := &Repositories{
		DB:    db,
		Redis: redisClient,
	}

	// Initialize repositories
	repos.Auth = NewAuthRepository(db, redisClient, cfg, log)
	repos.Extranet = NewExtranetRepository(db, redisClient, cfg, log)
	repos.SFTP = NewSFTPRepository(cfg, log)
	repos.BhavCopy = NewBhavCopyRepository(db, cfg, log)
	repos.Health = NewHealthRepository(db, redisClient, log)

	cleanup := func() {
		if db != nil {
			db.Close()
		}
		if redisClient != nil {
			redisClient.Close()
		}
	}

	return repos, cleanup, nil
}

func initDatabase(cfg *config.Config) (*sql.DB, error) {
	// Build connection string for SQL Server
	connStr := fmt.Sprintf("server=%s;port=%d;database=%s;user id=%s;password=%s;encrypt=false;TrustServerCertificate=true;connection timeout=30",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.Username,
		cfg.Database.Password,
	)

	db, err := sql.Open("sqlserver", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}
	// Configure connection pool
	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.Database.ConnMaxIdleTime)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func initRedis(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     cfg.Redis.PoolSize,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})
}

// Interface definitions for repositories

type AuthRepository interface {
	VerifyUserToken(ctx context.Context, token string) (string, error)
}

type ExtranetRepository interface {
	ListFiles(ctx context.Context, outer, segment, path string) ([]interface{}, error)
	DownloadFile(ctx context.Context, fileID string, writer io.Writer) error
	GetToken(ctx context.Context) (string, error)
	RefreshToken(ctx context.Context) (string, error)
}

type SFTPRepository interface {
	ListFiles(ctx context.Context, path string) ([]interface{}, error)
	DownloadFile(ctx context.Context, path, fileName string, writer io.Writer) error
}

type BhavCopyRepository interface {
	ProcessData(ctx context.Context, flag string) (interface{}, error)
	FetchData(ctx context.Context, flag string) (interface{}, error)
}

type HealthRepository interface {
	CheckDatabase(ctx context.Context) error
	CheckRedis(ctx context.Context) error
}
