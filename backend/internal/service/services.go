package service

import (
	"context"
	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/repository"
	"io"
	"sort"
	"strings"
	"time"
)

type Services struct {
	Auth     *AuthService
	Extranet *ExtranetService
	SFTP     *SFTPService
	BhavCopy *BhavCopyService
	Health   *HealthService
}

func NewServices(repos *repository.Repositories, cfg *config.Config, log *logger.Logger) *Services {
	return &Services{
		Auth:     NewAuthService(repos, cfg, log),
		Extranet: NewExtranetService(repos, cfg, log),
		SFTP:     NewSFTPService(repos, cfg, log),
		BhavCopy: NewBhavCopyService(repos, cfg, log),
		Health:   NewHealthService(repos, cfg, log),
	}
}

// AuthService handles authentication - mirrors Python implementation
type AuthService struct {
	repos  *repository.Repositories
	config *config.Config
	logger *logger.Logger
}

func NewAuthService(repos *repository.Repositories, cfg *config.Config, log *logger.Logger) *AuthService {
	return &AuthService{
		repos:  repos,
		config: cfg,
		logger: log,
	}
}

func (s *AuthService) VerifyUser(ctx context.Context, token string) (string, error) {
	// This mirrors the verify_user function from the Python implementation
	// Makes HTTP call to ERP system for token verification
	return s.repos.Auth.VerifyUserToken(ctx, token)
}

// ExtranetService handles NSE extranet operations
type ExtranetService struct {
	repos  *repository.Repositories
	config *config.Config
	logger *logger.Logger
}

func NewExtranetService(repos *repository.Repositories, cfg *config.Config, log *logger.Logger) *ExtranetService {
	return &ExtranetService{
		repos:  repos,
		config: cfg,
		logger: log,
	}
}

type FileInfo struct {
	Name        string `json:"name"`
	LastUpdated string `json:"lastUpdated"`
	Size        int64  `json:"size"`
	IsDownload  bool   `json:"is_download"`
	IsFolder    bool   `json:"is_folder"`
}

// hasFileExtension checks if a name has a file extension
// Files have extensions like .csv, .gz, .txt, .zip, etc.
// Folders typically don't have extensions
func hasFileExtension(name string) bool {
	// Common file extensions in NSE extranet
	fileExtensions := []string{
		".csv", ".gz", ".zip", ".txt", ".dat", ".pdf",
		".xls", ".xlsx", ".xml", ".json", ".html", ".htm",
		".log", ".CSV", ".GZ", ".ZIP", ".TXT", ".DAT",
	}

	nameLower := strings.ToLower(name)
	for _, ext := range fileExtensions {
		if strings.HasSuffix(nameLower, strings.ToLower(ext)) {
			return true
		}
	}

	// Also check for compound extensions like .csv.gz
	if strings.Contains(nameLower, ".") {
		parts := strings.Split(nameLower, ".")
		if len(parts) >= 2 {
			// If it has a dot and the last part looks like an extension (short alphanumeric)
			lastPart := parts[len(parts)-1]
			if len(lastPart) >= 2 && len(lastPart) <= 5 {
				return true
			}
		}
	}

	return false
}

func (s *ExtranetService) ListFiles(ctx context.Context, outer, segment, path, userID string) ([]FileInfo, error) {
	// Get token and make API call to NSE extranet
	rawFiles, err := s.repos.Extranet.ListFiles(ctx, outer, segment, path)
	if err != nil {
		return nil, err
	}
	// Convert interface{} to FileInfo structs
	files := make([]FileInfo, 0, len(rawFiles))
	for _, rawFile := range rawFiles {
		if fileMap, ok := rawFile.(map[string]interface{}); ok {
			file := FileInfo{
				IsDownload: false, // Always set to false as per Python implementation
			}

			if name, ok := fileMap["name"].(string); ok {
				file.Name = name
			}
			if lastUpdated, ok := fileMap["lastUpdated"].(string); ok {
				file.LastUpdated = lastUpdated
			}
			if size, ok := fileMap["size"].(float64); ok {
				file.Size = int64(size)
			}

			// Use the 'type' field from NSE API to determine if it's a folder
			// NSE API returns "File" or "Folder" in the type field
			if itemType, ok := fileMap["type"].(string); ok {
				file.IsFolder = strings.EqualFold(itemType, "Folder")
			} else {
				// Fallback: if no type field, use file extension check
				file.IsFolder = !hasFileExtension(file.Name)
			}

			files = append(files, file)
		}
	}

	// Sort by date (descending order - newest first) as per Python implementation
	sort.Slice(files, func(i, j int) bool {
		// Parse ISO 8601 timestamps
		timeI, errI := time.Parse(time.RFC3339, files[i].LastUpdated)
		timeJ, errJ := time.Parse(time.RFC3339, files[j].LastUpdated)

		if errI != nil || errJ != nil {
			// If parsing fails, maintain original order
			return false
		}

		// Descending order (newest first)
		return timeI.After(timeJ)
	})

	return files, nil
}

func (s *ExtranetService) DownloadFile(ctx context.Context, fileID, userID string, writer io.Writer) error {
	// Stream file download from NSE extranet
	return s.repos.Extranet.DownloadFile(ctx, fileID, writer)
}

// SFTPService handles SFTP operations
type SFTPService struct {
	repos  *repository.Repositories
	config *config.Config
	logger *logger.Logger
}

func NewSFTPService(repos *repository.Repositories, cfg *config.Config, log *logger.Logger) *SFTPService {
	return &SFTPService{
		repos:  repos,
		config: cfg,
		logger: log,
	}
}

type SFTPFileInfo struct {
	Name       string `json:"name"`
	Type       string `json:"type"` // "file" or "folder"
	IsDownload bool   `json:"is_download"`
}

func (s *SFTPService) ListFiles(ctx context.Context, path, userID string) ([]SFTPFileInfo, error) {
	rawFiles, err := s.repos.SFTP.ListFiles(ctx, path)
	if err != nil {
		return nil, err
	}

	// Convert interface{} to SFTPFileInfo structs
	files := make([]SFTPFileInfo, 0, len(rawFiles))
	for _, rawFile := range rawFiles {
		if fileMap, ok := rawFile.(map[string]interface{}); ok {
			file := SFTPFileInfo{
				IsDownload: false, // Default value as per Python implementation
			}

			if name, ok := fileMap["name"].(string); ok {
				file.Name = name
			}
			if fileType, ok := fileMap["type"].(string); ok {
				file.Type = fileType
			}

			files = append(files, file)
		}
	}

	return files, nil
}

func (s *SFTPService) DownloadFile(ctx context.Context, path, fileName, userID string, writer io.Writer) error {
	return s.repos.SFTP.DownloadFile(ctx, path, fileName, writer)
}

// BhavCopyService handles BhavCopy operations
type BhavCopyService struct {
	repos  *repository.Repositories
	config *config.Config
	logger *logger.Logger
}

func NewBhavCopyService(repos *repository.Repositories, cfg *config.Config, log *logger.Logger) *BhavCopyService {
	return &BhavCopyService{
		repos:  repos,
		config: cfg,
		logger: log,
	}
}

func (s *BhavCopyService) Process(ctx context.Context, flag, userID string) (interface{}, error) {
	// Process BhavCopy data and insert into database
	return s.repos.BhavCopy.ProcessData(ctx, flag)
}

func (s *BhavCopyService) Fetch(ctx context.Context, flag, userID string) (interface{}, error) {
	// Fetch BhavCopy data from database
	return s.repos.BhavCopy.FetchData(ctx, flag)
}

// HealthService handles health checks
type HealthService struct {
	repos  *repository.Repositories
	config *config.Config
	logger *logger.Logger
}

func NewHealthService(repos *repository.Repositories, cfg *config.Config, log *logger.Logger) *HealthService {
	return &HealthService{
		repos:  repos,
		config: cfg,
		logger: log,
	}
}

type HealthStatus struct {
	Healthy      bool                   `json:"healthy"`
	Version      string                 `json:"version"`
	Dependencies map[string]interface{} `json:"dependencies"`
}

func (s *HealthService) Check(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Healthy:      true,
		Version:      "1.0.0",
		Dependencies: make(map[string]interface{}),
	}

	// Check database connectivity
	if err := s.repos.Health.CheckDatabase(ctx); err != nil {
		status.Healthy = false
		status.Dependencies["database"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	} else {
		status.Dependencies["database"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	// Check Redis connectivity
	if err := s.repos.Health.CheckRedis(ctx); err != nil {
		status.Healthy = false
		status.Dependencies["redis"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	} else {
		status.Dependencies["redis"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	return status
}
