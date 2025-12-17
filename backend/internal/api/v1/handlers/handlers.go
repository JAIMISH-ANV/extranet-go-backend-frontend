package handlers

import (
	"extranet-go/internal/pkg/errors"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/service"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	services *service.Services
	logger   *logger.Logger
}

func NewHandlers(services *service.Services, log *logger.Logger) *Handlers {
	return &Handlers{
		services: services,
		logger:   log,
	}
}

// Request/Response models
type ListFilesRequest struct {
	Outer   string `json:"outer" binding:"required"`
	Segment string `json:"segment" binding:"required"`
	Path    string `json:"path"`                     // Optional, can be empty string
	Page    int    `json:"page" form:"page"`         // Optional pagination
	PerPage int    `json:"per_page" form:"per_page"` // Optional pagination
}

type BrowseSFTPRequest struct {
	Path string `json:"path"` // Allow empty string for root directory
}

type DownloadSFTPRequest struct {
	Path     string `json:"path" binding:"required" form:"path"`
	FileName string `json:"file_name" binding:"required" form:"file_name"`
}

// Deprecated: Use response.go error handling instead
type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (h *Handlers) ListExtranetFiles(c *gin.Context) {
	var req ListFilesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errors.ValidationError("Invalid request payload", err))
		return
	}

	// Get user ID from context (set by auth middleware)
	userID := getUserID(c)

	// Fetch all files from service
	files, err := h.services.Extranet.ListFiles(c.Request.Context(), req.Outer, req.Segment, req.Path, userID)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to list extranet files", "error", err)

		// Check if it's already an AppError with proper context
		if appErr := errors.GetAppError(err); appErr != nil {
			RespondWithError(c, appErr)
			return
		}

		// Wrap in appropriate error type
		RespondWithError(c, errors.ExternalAPIError("Failed to fetch files from NSE Extranet", err))
		return
	}

	// Check if pagination is requested
	if req.Page > 0 || req.PerPage > 0 {
		page := req.Page
		if page < 1 {
			page = 1
		}
		perPage := req.PerPage
		if perPage < 1 {
			perPage = 50
		}
		if perPage > 1000 {
			perPage = 1000
		}

		// Paginate the results
		paginatedData, paginationMeta := PaginateSlice(files, page, perPage)

		// Add metadata
		meta := map[string]interface{}{
			"outer":   req.Outer,
			"segment": req.Segment,
			"path":    req.Path,
		}

		RespondWithPagination(c, "Files fetched successfully", paginatedData, paginationMeta, meta)
	} else {
		// Return all files without pagination
		meta := map[string]interface{}{
			"total_files": len(files),
			"outer":       req.Outer,
			"segment":     req.Segment,
			"path":        req.Path,
		}

		response := SuccessResponse{
			Status:  "success",
			Message: "Files fetched successfully",
			Data:    files,
			Meta:    meta,
		}

		if requestID, exists := c.Get("request_id"); exists {
			response.RequestID = requestID.(string)
		}
		response.Timestamp = getCurrentTimestamp()

		c.JSON(http.StatusOK, response)
	}
}

func (h *Handlers) DownloadExtranetFile(c *gin.Context) {
	// Support both wildcard path param and query-style params
	fileID := c.Param("fileId")
	if fileID == "" {
		// Try query params: path and file_name
		p := c.Query("path")
		fn := c.Query("file_name")
		if p != "" && fn != "" {
			if strings.HasSuffix(p, "/") {
				fileID = p + fn
			} else {
				fileID = strings.TrimPrefix(p, "/") + "/" + fn
			}
		}
	}

	// Trim leading slash if present (wildcard param starts with '/')
	fileID = strings.TrimPrefix(fileID, "/")

	if fileID == "" {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "File ID is required",
		})
		return
	}

	userID := getUserID(c)

	// Extract filename for Content-Disposition header
	fname := path.Base(fileID)

	// Set response headers for file download
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "attachment; filename=\""+fname+"\"")
	c.Header("Content-Transfer-Encoding", "binary")

	// Stream the file directly to response
	err := h.services.Extranet.DownloadFile(c.Request.Context(), fileID, userID, c.Writer)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to download extranet file", "file_id", fileID, "error", err)

		// Note: Headers already sent, so we can't send JSON error response
		// Client will receive partial data or connection error
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
}

func (h *Handlers) BrowseSFTP(c *gin.Context) {
	var req BrowseSFTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Errorw("Failed to bind SFTP browse request", "error", err)
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid request payload: " + err.Error(),
		})
		return
	}

	userID := getUserID(c)

	files, err := h.services.SFTP.ListFiles(c.Request.Context(), req.Path, userID)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to browse SFTP", "path", req.Path, "error", err)
		resp := APIResponse{
			Status:  "error",
			Message: "Failed to browse directory",
		}
		if c.Query("debug") == "1" || os.Getenv("DEBUG_SFTP_ERRORS") == "1" {
			resp.Data = map[string]string{"error": err.Error()}
		}
		c.JSON(http.StatusInternalServerError, resp)
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Status:  "success",
		Message: "Directory listed successfully",
		Data:    files,
	})
}

func (h *Handlers) DownloadSFTPFile(c *gin.Context) {
	var req DownloadSFTPRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid request parameters",
		})
		return
	}

	userID := getUserID(c)

	// Set headers for file download BEFORE streaming content
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "attachment; filename=\""+req.FileName+"\"")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	err := h.services.SFTP.DownloadFile(c.Request.Context(), req.Path, req.FileName, userID, c.Writer)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to download SFTP file",
			"path", req.Path, "file_name", req.FileName, "error", err)
		// If debug requested, include underlying error message to help troubleshooting
		debugResp := APIResponse{
			Status:  "error",
			Message: "Failed to download file",
		}
		if c.Query("debug") == "1" || os.Getenv("DEBUG_SFTP_ERRORS") == "1" {
			debugResp.Data = map[string]string{"error": err.Error()}
		}
		c.JSON(http.StatusInternalServerError, debugResp)
		return
	}
}

func (h *Handlers) ProcessBhavCopy(c *gin.Context) {
	flag := c.Query("flag")
	if flag == "" {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Flag parameter is required",
		})
		return
	}

	userID := getUserID(c)

	result, err := h.services.BhavCopy.Process(c.Request.Context(), flag, userID)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to process BhavCopy", "flag", flag, "error", err)
		c.JSON(http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Failed to process BhavCopy data",
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Status:  "success",
		Message: "BhavCopy processed successfully",
		Data:    result,
	})
}

func (h *Handlers) FetchBhavCopy(c *gin.Context) {
	flag := c.Query("flag")
	if flag == "" {
		c.JSON(http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Flag parameter is required",
		})
		return
	}

	userID := getUserID(c)

	data, err := h.services.BhavCopy.Fetch(c.Request.Context(), flag, userID)
	if err != nil {
		h.logger.WithUserID(userID).Errorw("Failed to fetch BhavCopy", "flag", flag, "error", err)
		c.JSON(http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Failed to fetch BhavCopy data",
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Status:  "success",
		Message: "BhavCopy data fetched successfully",
		Data:    data,
	})
}

func (h *Handlers) HealthCheck(c *gin.Context) {
	status := h.services.Health.Check(c.Request.Context())

	statusCode := http.StatusOK
	if !status.Healthy {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, status)
}

// Helper functions
func getUserID(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return "anonymous"
}

func getRequestID(c *gin.Context) string {
	if requestID, exists := c.Get("request_id"); exists {
		if rid, ok := requestID.(string); ok {
			return rid
		}
	}
	return ""
}
