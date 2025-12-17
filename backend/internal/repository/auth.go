package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"fmt"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
)

type authRepository struct {
	db     *sql.DB
	redis  *redis.Client
	config *config.Config
	logger *logger.Logger
	client *http.Client
}

func NewAuthRepository(db *sql.DB, redis *redis.Client, cfg *config.Config, log *logger.Logger) AuthRepository {
	return &authRepository{
		db:     db,
		redis:  redis,
		config: cfg,
		logger: log,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// VerifyUserToken implements the same logic as Python verify_user function
func (r *authRepository) VerifyUserToken(ctx context.Context, token string) (string, error) {
	// Check cache first
	cachedUserID, err := r.redis.Get(ctx, fmt.Sprintf("auth:token:%s", token)).Result()
	if err == nil && cachedUserID != "" {
		return cachedUserID, nil
	}

	// Make HTTP request to ERP system (same as Python implementation)
	req, err := http.NewRequestWithContext(ctx, "POST", r.config.Auth.ERPVerifyURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ERP verification failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("invalid token")
	}

	// Parse response (assuming same format as Python)
	var response struct {
		Status string `json:"status"`
		Data   struct {
			UID string `json:"uid"`
		} `json:"data"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if response.Status != "success" {
		return "", fmt.Errorf("authentication failed: %s", response.Message)
	}

	// Cache the result
	r.redis.Set(ctx, fmt.Sprintf("auth:token:%s", token), response.Data.UID, r.config.Auth.TokenExpiry)

	return response.Data.UID, nil
}
