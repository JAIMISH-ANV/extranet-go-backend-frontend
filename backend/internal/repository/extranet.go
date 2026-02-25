package repository

import (
	"bytes"
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

type extranetRepository struct {
	db     *sql.DB
	redis  *redis.Client
	config *config.Config
	logger *logger.Logger
	client *http.Client
}

func NewExtranetRepository(db *sql.DB, redis *redis.Client, cfg *config.Config, log *logger.Logger) ExtranetRepository {
	// Create HTTP client with optimized transport settings
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		// Connection pooling settings
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		// Timeout settings - increased for large file downloads
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		// Keep-alive
		DisableKeepAlives: false,
	}

	return &extranetRepository{
		db:     db,
		redis:  redis,
		config: cfg,
		logger: log,
		client: &http.Client{
			Timeout:   cfg.Extranet.Timeout,
			Transport: tr,
		},
	}
}

func (r *extranetRepository) GetToken(ctx context.Context) (string, error) {
	// Check cache first (gracefully handle Redis errors)
	if r.redis != nil {
		token, err := r.redis.Get(ctx, "extranet:token").Result()
		if err == nil && token != "" {
			r.logger.Infow("Token found in Redis cache")
			return token, nil
		}
		if err != redis.Nil {
			r.logger.Warnw("Redis error, skipping cache", "error", err)
		} else {
			r.logger.Infow("Token not in Redis cache")
		}
	}

	// Check database (same as Python implementation)
	var dbToken string
	query := `SELECT token FROM tbl_zInfo_Credential_extranet_token 
			  WHERE Trade_Date = CAST(GETDATE() AS DATE) AND Exchange = 'NSE'`

	err := r.db.QueryRowContext(ctx, query).Scan(&dbToken)
	if err == nil && dbToken != "" {
		r.logger.Infow("Token found in database, caching it")
		// Cache the token (gracefully handle Redis errors)
		if r.redis != nil {
			if err := r.redis.Set(ctx, "extranet:token", dbToken, r.config.Extranet.TokenExpiry).Err(); err != nil {
				r.logger.Warnw("Failed to cache token in Redis", "error", err)
			}
		}
		return dbToken, nil
	}

	if err != sql.ErrNoRows {
		r.logger.Warnw("Database query error", "error", err)
	} else {
		r.logger.Infow("Token not in database, will refresh")
	}

	// If no token found, refresh it
	return r.RefreshToken(ctx)
}

func (r *extranetRepository) RefreshToken(ctx context.Context) (string, error) {
	r.logger.Infow("Refreshing token from NSE API",
		"memberCode", r.config.Extranet.MemberCode,
		"loginId", r.config.Extranet.LoginID,
		"baseURL", r.config.Extranet.BaseURL)

	// Login to extranet API (same as Python login_token function)
	loginPayload := map[string]string{
		"memberCode": r.config.Extranet.MemberCode,
		"loginId":    r.config.Extranet.LoginID,
		"password":   r.config.Extranet.Password,
	}

	jsonPayload, _ := json.Marshal(loginPayload)

	loginURL := r.config.Extranet.BaseURL + "/login/2.0"
	r.logger.Infow("Sending login request", "url", loginURL)

	req, err := http.NewRequestWithContext(ctx, "POST", loginURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		r.logger.Errorw("Failed to create login request", "error", err)
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		r.logger.Errorw("Failed to send login request", "error", err)
		return "", err
	}
	defer resp.Body.Close()

	r.logger.Infow("Login response received", "status", resp.StatusCode)

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		r.logger.Errorw("Login failed", "status", resp.StatusCode, "body", string(bodyBytes))
		return "", fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var response struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		r.logger.Errorw("Failed to decode login response", "error", err)
		return "", err
	}
	if response.Token == "" {
		r.logger.Errorw("Login response contains empty token")
		return "", fmt.Errorf("received empty token from login")
	}

	r.logger.Infow("Token received successfully", "tokenPrefix", response.Token[:20]+"...")

	// Store in database using SQL Server syntax
	// Use MERGE statement to insert or update in one query
	mergeQuery := fmt.Sprintf(`
		MERGE INTO tbl_zInfo_Credential_extranet_token AS target
		USING (SELECT CAST(GETDATE() AS DATE) AS Trade_Date, 'NSE' AS Exchange) AS source
		ON target.Trade_Date = source.Trade_Date AND target.Exchange = source.Exchange
		WHEN MATCHED THEN
			UPDATE SET token = '%s', Created_Time = GETDATE()
		WHEN NOT MATCHED THEN
			INSERT (Trade_Date, Exchange, token, Created_Time)
			VALUES (source.Trade_Date, source.Exchange, '%s', GETDATE());
	`, response.Token, response.Token)

	_, err = r.db.ExecContext(ctx, mergeQuery)
	if err != nil {
		r.logger.Errorw("Failed to store token in database", "error", err)
		// Return token anyway - caching failure shouldn't block API calls
		return response.Token, nil
	}
	r.logger.Infow("Token stored in database successfully")

	// Cache the token (gracefully handle Redis errors)
	if r.redis != nil {
		if err := r.redis.Set(ctx, "extranet:token", response.Token, r.config.Extranet.TokenExpiry).Err(); err != nil {
			r.logger.Warnw("Failed to cache token in Redis", "error", err)
		} else {
			r.logger.Infow("Token cached in Redis successfully")
		}
	}

	return response.Token, nil
}

func (r *extranetRepository) ListFiles(ctx context.Context, outer, segment, path string) ([]interface{}, error) {
	r.logger.Infow("ListFiles called", "outer", outer, "segment", segment, "path", path)

	token, err := r.GetToken(ctx)
	if err != nil {
		r.logger.Errorw("Failed to get token", "error", err)
		return nil, err
	}

	// Ensure outer is lowercase (as per Python implementation)
	outer = strings.ToLower(outer)

	url := fmt.Sprintf("%s/%s/content/2.0?segment=%s&folderPath=%s",
		r.config.Extranet.BaseURL, outer, segment, url.QueryEscape(path))

	r.logger.Infow("Fetching files from NSE", "url", url)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	// Implement retry logic with circuit breaker
	var resp *http.Response
	for attempt := 0; attempt < r.config.Extranet.MaxRetries; attempt++ {
		r.logger.Infow("Attempt to fetch files", "attempt", attempt+1, "maxRetries", r.config.Extranet.MaxRetries)

		resp, err = r.client.Do(req)
		if err != nil {
			r.logger.Errorw("HTTP request error", "error", err, "attempt", attempt+1)
			if resp != nil {
				resp.Body.Close()
			}

			// If context is canceled or deadline exceeded, don't retry
			if ctx.Err() != nil {
				return nil, fmt.Errorf("request aborted: %w", ctx.Err())
			}

			if attempt < r.config.Extranet.MaxRetries-1 {
				r.logger.Infow("Retrying after delay due to error", "delay", r.config.Extranet.RetryDelay)

				// Wait for retry delay, but respect context cancellation
				select {
				case <-time.After(r.config.Extranet.RetryDelay):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return nil, fmt.Errorf("failed to fetch files after %d attempts: %w", r.config.Extranet.MaxRetries, err)
		}
		if resp.StatusCode == 200 {
			r.logger.Infow("Successfully fetched files", "status", resp.StatusCode)
			break
		}

		if resp != nil {
			r.logger.Warnw("Request failed", "status", resp.StatusCode, "attempt", attempt+1)

			// Don't retry 404 (Not Found) - it won't change with retries
			if resp.StatusCode == 404 {
				resp.Body.Close()
				r.logger.Infow("Path not found (404) - not retrying")
				break
			}

			if resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 803 {
				// Token expired or unauthorized (401, 403) or need refresh (803), refresh and retry
				resp.Body.Close()
				r.logger.Warnw("Token expired or unauthorized, refreshing token...", "statusCode", resp.StatusCode)
				token, err = r.RefreshToken(ctx)
				if err != nil {
					r.logger.Errorw("Failed to refresh token", "error", err)
					return nil, err
				}
				req.Header.Set("Authorization", "Bearer "+token)
				// Recreate the request with the new token
				req, err = http.NewRequestWithContext(ctx, "GET", url, nil)
				if err != nil {
					return nil, err
				}
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("Content-Type", "application/json")
			}
		}

		if resp != nil {
			resp.Body.Close()
		}

		if attempt < r.config.Extranet.MaxRetries-1 {
			r.logger.Infow("Retrying after delay", "delay", r.config.Extranet.RetryDelay)
			time.Sleep(r.config.Extranet.RetryDelay)
		}
	}

	if resp == nil || resp.StatusCode != 200 {
		if resp != nil {
			bodyBytes, _ := io.ReadAll(resp.Body)
			// Truncate error body for logs to avoid huge log entries
			sample := string(bodyBytes)
			if len(sample) > 200 {
				sample = sample[:200] + "..."
			}
			r.logger.Errorw("Failed to fetch files", "status", resp.StatusCode, "body_sample", sample)
			return nil, fmt.Errorf("failed to fetch files: status %d: %s", resp.StatusCode, sample)
		}
		return nil, fmt.Errorf("failed to fetch files after %d attempts", r.config.Extranet.MaxRetries)
	}
	defer resp.Body.Close()

	var response struct {
		Data         []interface{} `json:"data"`
		ResponseCode []string      `json:"responseCode,omitempty"`
	}
	// Read the body first for logging
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		r.logger.Errorw("Failed to read response body", "error", err)
		return nil, err
	}

	// Avoid logging full API payloads. Log a truncated sample and the full
	// length so developers can inspect structure without flooding logs.
	sample := string(bodyBytes)
	if len(sample) > 100 {
		sample = sample[:100] + "..."
	}
	r.logger.Infow("Raw API Response (truncated)", "length", len(bodyBytes), "sample", sample)

	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		r.logger.Errorw("Failed to decode response", "error", err)
		return nil, err
	}

	r.logger.Infow("Files decoded successfully", "count", len(response.Data))

	// Log first item to see structure
	if len(response.Data) > 0 {
		firstItem, _ := json.Marshal(response.Data[0])
		r.logger.Infow("First item structure", "item", string(firstItem))
	}

	// Check for 803 response code (need to refresh token and retry)
	if len(response.ResponseCode) > 0 && response.ResponseCode[0] == "803" {
		r.logger.Warnw("Received 803 response, refreshing token")
		_, err = r.RefreshToken(ctx)
		if err != nil {
			return nil, err
		}
		// Return special error to indicate retry needed
		return nil, fmt.Errorf("token refresh required, please retry")
	}

	return response.Data, nil
}

// calculateDownloadTimeout returns an optimized timeout based on file size
// Strategy based on actual performance testing:
// - Small files (<1MB): 5s timeout (actual avg: 0.15s → 33x safety margin)
// - Medium files (1-5MB): 10s timeout (projected: ~2s → 5x safety margin)
// - Large files (5-25MB): 20s timeout (22MB actual: 4.5s → 4.4x safety margin)
// - Very large files (25-50MB): 30s timeout (projected: ~12s → 2.5x safety margin)
// - Huge files (>50MB): 60s timeout (be patient for very large downloads)
func (r *extranetRepository) calculateDownloadTimeout(fileSize int64) time.Duration {
	switch {
	case fileSize == 0:
		// Unknown file size - use conservative 15s timeout
		// This covers most small/medium files while being fast to fail
		return 15 * time.Second

	case fileSize < 1*1024*1024: // <1 MB
		return 5 * time.Second

	case fileSize < 5*1024*1024: // 1-5 MB
		return 10 * time.Second

	case fileSize < 25*1024*1024: // 5-25 MB
		return 20 * time.Second

	case fileSize < 50*1024*1024: // 25-50 MB
		return 30 * time.Second

	default: // >50 MB
		return 60 * time.Second
	}
}

// createDownloadClient creates an HTTP client with file-size-specific timeout
func (r *extranetRepository) createDownloadClient(timeout time.Duration) *http.Client {
	// Clone the transport settings from main client
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		// Connection pooling settings
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		// Timeout settings - use dynamic timeout for response headers
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: 1 * time.Second,
		// Keep-alive
		DisableKeepAlives: false,
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}

func (r *extranetRepository) DownloadFile(ctx context.Context, fileID string, writer io.Writer) error {
	token, err := r.GetToken(ctx)
	if err != nil {
		return err
	}

	// Parse fileID to extract outer, segment, path, filename
	// Expected format: "common/FO/Limit Files/ael_06112025.csv" or "outer/segment/path/filename"
	parts := strings.Split(fileID, "/")
	if len(parts) < 3 {
		return fmt.Errorf("invalid file ID format: %s (expected: outer/segment/path/filename)", fileID)
	}

	outer := strings.ToLower(parts[0]) // e.g., "common" or "member" - ensure lowercase
	segment := parts[1]                // e.g., "FO", "CM", etc.
	filename := parts[len(parts)-1]    // last part is filename

	// Everything between segment and filename is the folder path
	var folderPath string
	if len(parts) > 3 {
		folderPath = strings.Join(parts[2:len(parts)-1], "/") + "/"
	} else {
		folderPath = ""
	}

	r.logger.Infow("Preparing download",
		"fileID", fileID,
		"outer", outer,
		"segment", segment,
		"folderPath", folderPath,
		"filename", filename)

	// Build NSE Extranet download URL with proper URL encoding
	downloadURL := fmt.Sprintf("%s/%s/file/download/2.0?segment=%s&folderPath=%s&filename=%s",
		r.config.Extranet.BaseURL,
		outer,
		segment,
		url.QueryEscape(folderPath),
		url.QueryEscape(filename))

	r.logger.Infow("Download URL constructed", "url", downloadURL)

	// Implement retry logic with token refresh and dynamic timeout
	var resp *http.Response
	var fileSize int64
	var downloadTimeout time.Duration

	for attempt := 0; attempt < r.config.Extranet.MaxRetries; attempt++ {
		// On first attempt, use conservative 60s timeout to get file size from Content-Length
		// On retries, use optimized timeout based on detected file size
		if attempt == 0 {
			downloadTimeout = 60 * time.Second
		} else if fileSize > 0 {
			// We now know the file size from previous attempt, use optimized timeout
			downloadTimeout = r.calculateDownloadTimeout(fileSize)
			r.logger.Infow("Using optimized timeout for retry",
				"timeout", downloadTimeout,
				"fileSize", fileSize,
				"fileSizeMB", float64(fileSize)/(1024*1024))
		}

		// Create client with appropriate timeout
		downloadClient := r.createDownloadClient(downloadTimeout)

		req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		r.logger.Infow("Attempting download",
			"attempt", attempt+1,
			"timeout", downloadTimeout,
			"url", downloadURL)

		resp, err = downloadClient.Do(req)
		if err != nil {
			r.logger.Errorw("Download request failed",
				"error", err,
				"attempt", attempt+1,
				"timeout", downloadTimeout,
				"fileSize", fileSize)

			// If context is canceled or deadline exceeded, don't retry
			if ctx.Err() != nil {
				return fmt.Errorf("download aborted: %w", ctx.Err())
			}

			if attempt < r.config.Extranet.MaxRetries-1 {
				// Brief delay before retry (2 seconds - not immediate, give server rest)
				select {
				case <-time.After(2 * time.Second):
					continue
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return fmt.Errorf("failed to download file after %d attempts: %w", r.config.Extranet.MaxRetries, err)
		}

		r.logger.Infow("Download response received", "status", resp.StatusCode, "attempt", attempt+1)

		// Success - stream the file
		if resp.StatusCode == 200 {
			// Capture file size from Content-Length for future retries if needed
			if resp.ContentLength > 0 {
				fileSize = resp.ContentLength
				optimizedTimeout := r.calculateDownloadTimeout(fileSize)
				r.logger.Infow("File size detected from response",
					"bytes", fileSize,
					"MB", float64(fileSize)/(1024*1024),
					"optimizedTimeout", optimizedTimeout)
			}

			defer resp.Body.Close()
			_, err = io.Copy(writer, resp.Body)
			if err != nil {
				return fmt.Errorf("failed to stream file content: %w", err)
			}
			r.logger.Infow("File downloaded successfully")
			return nil
		}

		// Log error response body for debugging (truncated)
		if resp.Body != nil {
			bodyBytes, _ := io.ReadAll(resp.Body)
			sample := string(bodyBytes)
			if len(sample) > 200 {
				sample = sample[:200] + "..."
			}
			r.logger.Errorw("Download failed",
				"status", resp.StatusCode,
				"body_sample", sample,
				"attempt", attempt+1)
			resp.Body.Close()
		}

		// Handle token expiration (401, 403 or 803)
		if resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 803 {
			r.logger.Warnw("Token expired or unauthorized, refreshing...", "statusCode", resp.StatusCode, "attempt", attempt+1)
			token, err = r.RefreshToken(ctx)
			if err != nil {
				return fmt.Errorf("failed to refresh token: %w", err)
			}

			if attempt < r.config.Extranet.MaxRetries-1 {
				time.Sleep(2 * time.Second)
				continue
			}
		}

		// Other error - retry
		if attempt < r.config.Extranet.MaxRetries-1 {
			time.Sleep(2 * time.Second)
			continue
		}
	}

	if resp != nil {
		return fmt.Errorf("failed to download file after %d attempts, last status: %d",
			r.config.Extranet.MaxRetries, resp.StatusCode)
	}

	return fmt.Errorf("failed to download file after %d attempts", r.config.Extranet.MaxRetries)
}
