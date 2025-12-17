package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Extranet struct {
		BaseURL    string `yaml:"base_url"`
		MemberCode string `yaml:"member_code"`
		LoginID    string `yaml:"login_id"`
		Password   string `yaml:"password"`
	} `yaml:"extranet"`
}

// NSE API Response structures
type NSEResponse struct {
	ResponseCode []string        `json:"responseCode"`
	ResponseDesc string          `json:"responseDesc"`
	Data         json.RawMessage `json:"data"`
}

type FileItem struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	FolderPath  string `json:"folderPath"`
	LastUpdated string `json:"lastUpdated"`
	FileSize    int64  `json:"fileSize,omitempty"`
}

// File analysis data
type FileAnalysis struct {
	Extension    string
	Count        int
	TotalSize    int64
	AvgFetchTime time.Duration
	Files        []FileItem
}

// Performance pattern analysis
type PerformancePattern struct {
	Pattern       string
	Count         int
	AvgDuration   time.Duration
	MaxDuration   time.Duration
	MinDuration   time.Duration
	AffectedPaths []string
}

// Performance metrics
type RequestMetrics struct {
	Endpoint         string
	Segment          string
	FolderPath       string
	FileName         string
	Duration         time.Duration
	StatusCode       int
	ResponseSize     int
	ItemCount        int
	FolderCount      int
	FileCount        int
	Error            string
	HeaderWaitTime   time.Duration
	BodyReadTime     time.Duration
	FirstByteTime    time.Duration
	RequestStartTime time.Time
	DownloadSpeed    float64 // bytes per second
}

// Download test result
type DownloadTestResult struct {
	FileName      string
	Extension     string
	Segment       string
	FolderPath    string
	FileSize      int64
	Duration      time.Duration
	DownloadSpeed float64 // MB/s
	Error         string
}

// Directory tree structure
type DirNode struct {
	Name     string
	Path     string
	IsFolder bool
	Size     int64
	Children map[string]*DirNode
	Files    []FileItem
}

func main() {
	fmt.Println("=== NSE Extranet API In-Depth Performance Testing ===\n")

	// Load config
	config, err := loadConfig("../configs/config.yaml")
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 120 * time.Second,
		Transport: &http.Transport{
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 120 * time.Second,
			MaxIdleConns:          10,
			IdleConnTimeout:       90 * time.Second,
		},
	}

	// Step 1: Login and get token
	fmt.Println("📡 Step 1: Authenticating with NSE Extranet API...")
	token, metrics, err := login(client, config)
	if err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		return
	}
	fmt.Printf("✅ Login successful (took %v)\n\n", metrics.Duration)

	allMetrics := []RequestMetrics{metrics}
	directoryTree := make(map[string]*DirNode)
	fileAnalysisMap := make(map[string]*FileAnalysis)

	// Step 2: Deep exploration of segments
	segments := []string{"FO", "CM", "CD", "IRD", "MFSS", "SLBM", "SME"}

	fmt.Println("📊 Step 2: Deep exploration of directory structure and files...")
	fmt.Println(strings.Repeat("-", 80))

	for _, segment := range segments {
		fmt.Printf("\n🔍 Exploring segment: %s\n", segment)

		// List root
		items, m, err := listFiles(client, config, token, segment, "")
		allMetrics = append(allMetrics, m)

		if err != nil {
			fmt.Printf("  ❌ Error: %v (took %v)\n", err, m.Duration)
			continue
		}

		fmt.Printf("  ✅ Root: %d items (%d folders, %d files) - %v\n",
			len(items), countFolders(items), countFiles(items), m.Duration)

		// Build tree
		root := &DirNode{
			Name:     segment,
			Path:     "",
			IsFolder: true,
			Children: make(map[string]*DirNode),
			Files:    []FileItem{},
		}

		// Collect files for analysis
		for _, item := range items {
			if item.Type == "File" {
				root.Files = append(root.Files, item)
				analyzeFile(item, fileAnalysisMap)
			} else {
				// The API returns folderPath with trailing slash already, just append name
				root.Children[item.Name] = &DirNode{
					Name:     item.Name,
					Path:     item.FolderPath + item.Name,
					IsFolder: true,
					Children: make(map[string]*DirNode),
					Files:    []FileItem{},
				}
			}
		}

		directoryTree[segment] = root

		// Deep exploration: explore up to 10 subfolders per segment
		exploredCount := 0
		maxExplore := 10
		if len(root.Children) < maxExplore {
			maxExplore = len(root.Children)
		}

		for folderName, folderNode := range root.Children {
			if exploredCount >= maxExplore {
				break
			}

			// Skip NEATPlus folders
			if strings.HasPrefix(folderName, "NEATPlus") || strings.HasPrefix(folderName, "NEATplus") ||
				strings.HasPrefix(folderName, "NEATPLUS") || strings.HasPrefix(folderName, "Neatplus") {
				fmt.Printf("  ⏭️  Skipping: %s/%s (NEATPlus folder ignored)\n", segment, folderName)
				continue
			}

			fmt.Printf("  📁 Level 1: %s/%s\n", segment, folderName)
			subItems, subMetrics, err := listFiles(client, config, token, segment, folderNode.Path)
			allMetrics = append(allMetrics, subMetrics)

			if err != nil {
				fmt.Printf("    ❌ Error: %v (took %v)\n", err, subMetrics.Duration)
			} else {
				fmt.Printf("    ✅ %d items (%d folders, %d files) - %v\n",
					len(subItems), countFolders(subItems), countFiles(subItems), subMetrics.Duration)

				// Add to tree and analyze
				for _, item := range subItems {
					if item.Type == "File" {
						folderNode.Files = append(folderNode.Files, item)
						analyzeFile(item, fileAnalysisMap)
					} else {
						child := &DirNode{
							Name:     item.Name,
							Path:     item.FolderPath + item.Name,
							IsFolder: true,
							Children: make(map[string]*DirNode),
							Files:    []FileItem{},
						}
						folderNode.Children[item.Name] = child
					}
				}

				// Explore level 2 (up to 3 subfolders per level 1 folder)
				level2Count := 0
				maxLevel2 := 3
				for subFolderName, subFolderNode := range folderNode.Children {
					if level2Count >= maxLevel2 {
						break
					}

					// Skip NEATPlus folders at level 2
					if strings.HasPrefix(subFolderName, "NEATPlus") || strings.HasPrefix(subFolderName, "NEATplus") ||
						strings.HasPrefix(subFolderName, "NEATPLUS") || strings.HasPrefix(subFolderName, "Neatplus") {
						fmt.Printf("    ⏭️  Skipping: %s/%s/%s (NEATPlus folder ignored)\n", segment, folderName, subFolderName)
						continue
					}

					fmt.Printf("    📁 Level 2: %s/%s/%s\n", segment, folderName, subFolderName)
					level2Items, level2Metrics, err := listFiles(client, config, token, segment, subFolderNode.Path)
					allMetrics = append(allMetrics, level2Metrics)

					if err != nil {
						fmt.Printf("      ❌ Error: %v (took %v)\n", err, level2Metrics.Duration)
					} else {
						fmt.Printf("      ✅ %d items (%d folders, %d files) - %v\n",
							len(level2Items), countFolders(level2Items), countFiles(level2Items), level2Metrics.Duration)

						// Add to tree and analyze
						for _, item := range level2Items {
							if item.Type == "File" {
								subFolderNode.Files = append(subFolderNode.Files, item)
								analyzeFile(item, fileAnalysisMap)
							} else {
								subFolderNode.Children[item.Name] = &DirNode{
									Name:     item.Name,
									Path:     item.FolderPath + item.Name,
									IsFolder: true,
									Children: make(map[string]*DirNode),
									Files:    []FileItem{},
								}
							}
						}
					}

					level2Count++
				}
			}

			exploredCount++
		}
	}

	// Step 3: Download Performance Testing
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📥 FILE DOWNLOAD PERFORMANCE TESTING")
	fmt.Println(strings.Repeat("=", 80))

	downloadResults := performDownloadTests(client, config, token, directoryTree)
	displayDownloadResults(downloadResults)

	// Step 4: Analyze patterns
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🔬 PERFORMANCE PATTERN ANALYSIS")
	fmt.Println(strings.Repeat("=", 80))

	patterns := analyzePerformancePatterns(allMetrics)
	displayPatternAnalysis(patterns)

	// Step 5: Performance report
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📈 PERFORMANCE ANALYSIS")
	fmt.Println(strings.Repeat("=", 80))

	generatePerformanceReport(allMetrics)

	// Step 6: File type analysis
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📄 FILE TYPE ANALYSIS")
	fmt.Println(strings.Repeat("=", 80))

	displayFileTypeAnalysis(fileAnalysisMap)

	// Step 6: Directory structure
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🗂️  DIRECTORY STRUCTURE")
	fmt.Println(strings.Repeat("=", 80))

	generateDirectoryReport(directoryTree)

	// Step 7: Save detailed report
	fmt.Println("\n📄 Saving comprehensive report to file...")
	err = saveMarkdownReport(allMetrics, directoryTree, fileAnalysisMap, patterns, downloadResults)
	if err != nil {
		fmt.Printf("❌ Error saving report: %v\n", err)
	} else {
		fmt.Println("✅ Report saved to: NSE_EXTRANET_PERFORMANCE_REPORT.md")
	}

	fmt.Println("\n✅ In-depth testing complete!")
	fmt.Printf("📊 Total requests: %d | Downloads: %d | Success rate: %.1f%%\n",
		len(allMetrics), len(downloadResults), calculateSuccessRate(allMetrics))
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	return &config, err
}

func login(client *http.Client, config *Config) (string, RequestMetrics, error) {
	start := time.Now()

	url := fmt.Sprintf("%s/login/2.0", config.Extranet.BaseURL)
	payload := map[string]string{
		"memberCode": config.Extranet.MemberCode,
		"loginId":    config.Extranet.LoginID,
		"password":   config.Extranet.Password,
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	metrics := RequestMetrics{
		Endpoint: "login",
		Duration: time.Since(start),
	}

	if err != nil {
		metrics.Error = err.Error()
		return "", metrics, err
	}
	defer resp.Body.Close()

	metrics.StatusCode = resp.StatusCode
	responseBody, _ := io.ReadAll(resp.Body)
	metrics.ResponseSize = len(responseBody)

	// Debug: show response
	fmt.Printf("  Status: %d, Size: %d bytes\n", resp.StatusCode, len(responseBody))
	if len(responseBody) > 0 {
		sample := string(responseBody)
		if len(sample) > 200 {
			sample = sample[:200] + "..."
		}
		fmt.Printf("  Response: %s\n", sample)
	}

	if resp.StatusCode != 200 {
		metrics.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(responseBody))
		return "", metrics, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	// For login endpoint, response is directly the data object, not wrapped in NSEResponse
	var tokenResp struct {
		Token        string   `json:"token"`
		MemberCode   string   `json:"memberCode"`
		LoginID      string   `json:"loginId"`
		ResponseCode []string `json:"responseCode"`
	}
	if err := json.Unmarshal(responseBody, &tokenResp); err != nil {
		metrics.Error = fmt.Sprintf("JSON parse error: %v - Response: %s", err, string(responseBody))
		return "", metrics, err
	}

	if tokenResp.Token == "" {
		metrics.Error = "Empty token received"
		return "", metrics, fmt.Errorf("empty token received")
	}

	return tokenResp.Token, metrics, nil
}

func listFiles(client *http.Client, config *Config, token, segment, folderPath string) ([]FileItem, RequestMetrics, error) {
	start := time.Now()

	// URL encode folderPath parameter
	encodedPath := url.QueryEscape(folderPath)
	requestURL := fmt.Sprintf("%s/common/content/2.0?segment=%s&folderPath=%s",
		config.Extranet.BaseURL, segment, encodedPath)

	req, _ := http.NewRequest("GET", requestURL, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	headerTime := time.Since(start)

	metrics := RequestMetrics{
		Endpoint:         "content",
		Segment:          segment,
		FolderPath:       folderPath,
		Duration:         time.Since(start),
		HeaderWaitTime:   headerTime,
		RequestStartTime: start,
	}

	if err != nil {
		metrics.Error = err.Error()
		return nil, metrics, err
	}
	defer resp.Body.Close()

	metrics.StatusCode = resp.StatusCode
	bodyReadStart := time.Now()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		metrics.Error = fmt.Sprintf("Failed to read response body: %v", err)
		return nil, metrics, err
	}
	metrics.BodyReadTime = time.Since(bodyReadStart)
	metrics.ResponseSize = len(responseBody)
	metrics.Duration = time.Since(start)

	// Debug: Check if response is empty or too small
	if len(responseBody) == 0 {
		metrics.Error = "Empty response body"
		return nil, metrics, fmt.Errorf("empty response body")
	}

	// Check for non-200 status codes
	if resp.StatusCode != 200 {
		sample := string(responseBody)
		if len(sample) > 200 {
			sample = sample[:200] + "..."
		}
		metrics.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, sample)
		return nil, metrics, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var nseResp NSEResponse
	if err := json.Unmarshal(responseBody, &nseResp); err != nil {
		// Log what we actually received for debugging
		sample := string(responseBody)
		if len(sample) > 300 {
			sample = sample[:300] + "..."
		}
		metrics.Error = fmt.Sprintf("JSON parse error: %v (received: %s)", err, sample)
		return nil, metrics, err
	}

	var items []FileItem
	if err := json.Unmarshal(nseResp.Data, &items); err != nil {
		metrics.Error = fmt.Sprintf("Failed to parse items: %v", err)
		return nil, metrics, err
	}

	metrics.ItemCount = len(items)
	metrics.FolderCount = countFolders(items)
	metrics.FileCount = countFiles(items)

	return items, metrics, nil
}

func downloadFile(client *http.Client, config *Config, token, segment, folderPath, fileName string) DownloadTestResult {
	start := time.Now()
	result := DownloadTestResult{
		FileName:   fileName,
		Extension:  getFileExtension(fileName),
		Segment:    segment,
		FolderPath: folderPath,
	}

	downloadURL := fmt.Sprintf("%s/common/file/download/2.0?segment=%s&folderPath=%s&filename=%s",
		config.Extranet.BaseURL,
		segment,
		url.QueryEscape(folderPath),
		url.QueryEscape(fileName))

	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		result.Duration = time.Since(start)
		return result
	}

	// Read the entire file to measure download performance
	downloaded, err := io.ReadAll(resp.Body)
	result.Duration = time.Since(start)

	if err != nil {
		result.Error = err.Error()
		return result
	}

	result.FileSize = int64(len(downloaded))

	// Calculate download speed in MB/s
	if result.Duration > 0 {
		bytesPerSecond := float64(result.FileSize) / result.Duration.Seconds()
		result.DownloadSpeed = bytesPerSecond / 1024 / 1024 // Convert to MB/s
	}

	return result
}

func performDownloadTests(client *http.Client, config *Config, token string, tree map[string]*DirNode) []DownloadTestResult {
	results := []DownloadTestResult{}

	fmt.Println("\n🎯 Testing file downloads (sampling strategy):")
	fmt.Println("  - Test different file types (csv, gz, txt, pdf, etc.)")
	fmt.Println("  - Test small, medium, and large files")
	fmt.Println("  - Maximum 20 download tests to avoid overload\n")

	maxDownloads := 20
	downloadCount := 0
	targetExtensions := map[string]int{
		"csv": 3, "gz": 3, "txt": 2, "pdf": 2, "trg": 2,
		"dat": 1, "xls": 1, "md": 1, "tmp": 1,
	}
	extensionCounts := make(map[string]int)

	// Collect sample files from explored directories
	for segment, node := range tree {
		if downloadCount >= maxDownloads {
			break
		}

		// Sample from root files
		for _, file := range node.Files {
			if downloadCount >= maxDownloads {
				break
			}

			ext := getFileExtension(file.Name)
			if targetExtensions[ext] > 0 && extensionCounts[ext] < targetExtensions[ext] {
				fmt.Printf("  📥 Downloading: %s/%s (%s)\n", segment, file.Name, ext)
				result := downloadFile(client, config, token, segment, file.FolderPath, file.Name)
				results = append(results, result)
				extensionCounts[ext]++
				downloadCount++

				if result.Error != "" {
					fmt.Printf("     ❌ Failed: %s\n", result.Error)
				} else {
					fmt.Printf("     ✅ Success: %s in %v (%.2f MB/s)\n",
						formatBytes(result.FileSize), result.Duration, result.DownloadSpeed)
				}
			}
		}

		// Sample from subfolders
		for _, child := range node.Children {
			if downloadCount >= maxDownloads {
				break
			}

			for _, file := range child.Files {
				if downloadCount >= maxDownloads {
					break
				}

				ext := getFileExtension(file.Name)
				if targetExtensions[ext] > 0 && extensionCounts[ext] < targetExtensions[ext] {
					fmt.Printf("  📥 Downloading: %s%s/%s (%s)\n", segment, child.Path, file.Name, ext)
					result := downloadFile(client, config, token, segment, file.FolderPath, file.Name)
					results = append(results, result)
					extensionCounts[ext]++
					downloadCount++

					if result.Error != "" {
						fmt.Printf("     ❌ Failed: %s\n", result.Error)
					} else {
						fmt.Printf("     ✅ Success: %s in %v (%.2f MB/s)\n",
							formatBytes(result.FileSize), result.Duration, result.DownloadSpeed)
					}
				}
			}

			// Check sub-subfolders
			for _, subChild := range child.Children {
				if downloadCount >= maxDownloads {
					break
				}

				for _, file := range subChild.Files {
					if downloadCount >= maxDownloads {
						break
					}

					ext := getFileExtension(file.Name)
					if targetExtensions[ext] > 0 && extensionCounts[ext] < targetExtensions[ext] {
						fmt.Printf("  📥 Downloading: %s%s/%s (%s)\n", segment, subChild.Path, file.Name, ext)
						result := downloadFile(client, config, token, segment, file.FolderPath, file.Name)
						results = append(results, result)
						extensionCounts[ext]++
						downloadCount++

						if result.Error != "" {
							fmt.Printf("     ❌ Failed: %s\n", result.Error)
						} else {
							fmt.Printf("     ✅ Success: %s in %v (%.2f MB/s)\n",
								formatBytes(result.FileSize), result.Duration, result.DownloadSpeed)
						}
					}
				}
			}
		}
	}

	fmt.Printf("\n✅ Completed %d download tests\n", len(results))
	return results
}

func displayDownloadResults(results []DownloadTestResult) {
	if len(results) == 0 {
		fmt.Println("\n⚠️  No download tests performed")
		return
	}

	successCount := 0
	var totalSize int64
	var totalDuration time.Duration
	var speeds []float64
	extensionStats := make(map[string]struct {
		count     int
		totalSize int64
		avgSpeed  float64
	})

	for _, r := range results {
		if r.Error == "" {
			successCount++
			totalSize += r.FileSize
			totalDuration += r.Duration
			speeds = append(speeds, r.DownloadSpeed)

			stat := extensionStats[r.Extension]
			stat.count++
			stat.totalSize += r.FileSize
			stat.avgSpeed += r.DownloadSpeed
			extensionStats[r.Extension] = stat
		}
	}

	fmt.Println("\n📊 Download Performance Summary:")
	fmt.Printf("  Total Downloads:  %d\n", len(results))
	fmt.Printf("  Successful:       %d (%.1f%%)\n", successCount, float64(successCount)/float64(len(results))*100)
	fmt.Printf("  Failed:           %d\n", len(results)-successCount)
	fmt.Printf("  Total Data:       %s\n", formatBytes(totalSize))

	if len(speeds) > 0 {
		sort.Float64s(speeds)
		avgSpeed := 0.0
		for _, s := range speeds {
			avgSpeed += s
		}
		avgSpeed /= float64(len(speeds))

		fmt.Println("\n📈 Download Speed Statistics:")
		fmt.Printf("  Min Speed:  %.2f MB/s\n", speeds[0])
		fmt.Printf("  Avg Speed:  %.2f MB/s\n", avgSpeed)
		fmt.Printf("  p50 Speed:  %.2f MB/s\n", speeds[len(speeds)*50/100])
		fmt.Printf("  p95 Speed:  %.2f MB/s\n", speeds[len(speeds)*95/100])
		fmt.Printf("  Max Speed:  %.2f MB/s\n", speeds[len(speeds)-1])
	}

	// Performance by file type
	if len(extensionStats) > 0 {
		fmt.Println("\n📄 Performance by File Type:")
		for ext, stat := range extensionStats {
			if stat.count > 0 {
				avgSpeed := stat.avgSpeed / float64(stat.count)
				fmt.Printf("  .%-6s: %d files, %s total, %.2f MB/s avg\n",
					ext, stat.count, formatBytes(stat.totalSize), avgSpeed)
			}
		}
	}

	// Show slowest downloads
	if len(results) > 0 {
		fmt.Println("\n🐌 Slowest Downloads:")
		sortedResults := make([]DownloadTestResult, len(results))
		copy(sortedResults, results)
		sort.Slice(sortedResults, func(i, j int) bool {
			return sortedResults[i].Duration > sortedResults[j].Duration
		})

		displayCount := 5
		if len(sortedResults) < displayCount {
			displayCount = len(sortedResults)
		}

		for i := 0; i < displayCount; i++ {
			r := sortedResults[i]
			if r.Error == "" {
				fmt.Printf("  %d. %s - %s in %v (%.2f MB/s)\n",
					i+1, r.FileName, formatBytes(r.FileSize), r.Duration, r.DownloadSpeed)
			} else {
				fmt.Printf("  %d. %s - FAILED: %s\n", i+1, r.FileName, r.Error)
			}
		}
	}
}

func countFolders(items []FileItem) int {
	count := 0
	for _, item := range items {
		if item.Type == "Folder" {
			count++
		}
	}
	return count
}

func countFiles(items []FileItem) int {
	count := 0
	for _, item := range items {
		if item.Type == "File" {
			count++
		}
	}
	return count
}

func analyzeFile(item FileItem, analysisMap map[string]*FileAnalysis) {
	ext := getFileExtension(item.Name)
	if ext == "" {
		ext = "no_extension"
	}

	if _, exists := analysisMap[ext]; !exists {
		analysisMap[ext] = &FileAnalysis{
			Extension: ext,
			Files:     []FileItem{},
		}
	}

	analysis := analysisMap[ext]
	analysis.Count++
	analysis.TotalSize += item.FileSize
	analysis.Files = append(analysis.Files, item)
}

func getFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return strings.ToLower(parts[len(parts)-1])
	}
	return ""
}

func analyzePerformancePatterns(metrics []RequestMetrics) []PerformancePattern {
	patterns := make(map[string]*PerformancePattern)

	// Pattern 1: Slow requests (>500ms)
	slowKey := "Slow Requests (>500ms)"
	patterns[slowKey] = &PerformancePattern{
		Pattern:       slowKey,
		MinDuration:   time.Hour,
		AffectedPaths: []string{},
	}

	// Pattern 2: Very slow requests (>1s)
	verySlowKey := "Very Slow Requests (>1s)"
	patterns[verySlowKey] = &PerformancePattern{
		Pattern:       verySlowKey,
		MinDuration:   time.Hour,
		AffectedPaths: []string{},
	}

	// Pattern 3: Large response (>500KB)
	largeRespKey := "Large Responses (>500KB)"
	patterns[largeRespKey] = &PerformancePattern{
		Pattern:       largeRespKey,
		MinDuration:   time.Hour,
		AffectedPaths: []string{},
	}

	// Pattern 4: High item count (>5000 items)
	highItemKey := "High Item Count (>5000)"
	patterns[highItemKey] = &PerformancePattern{
		Pattern:       highItemKey,
		MinDuration:   time.Hour,
		AffectedPaths: []string{},
	}

	for _, m := range metrics {
		if m.Error != "" {
			continue
		}

		path := fmt.Sprintf("%s%s", m.Segment, m.FolderPath)
		if path == "" {
			path = m.Endpoint
		}

		// Check slow requests
		if m.Duration > 500*time.Millisecond {
			p := patterns[slowKey]
			p.Count++
			p.AvgDuration += m.Duration
			if m.Duration > p.MaxDuration {
				p.MaxDuration = m.Duration
			}
			if m.Duration < p.MinDuration {
				p.MinDuration = m.Duration
			}
			p.AffectedPaths = append(p.AffectedPaths, fmt.Sprintf("%s (%v)", path, m.Duration))
		}

		// Check very slow requests
		if m.Duration > 1*time.Second {
			p := patterns[verySlowKey]
			p.Count++
			p.AvgDuration += m.Duration
			if m.Duration > p.MaxDuration {
				p.MaxDuration = m.Duration
			}
			if m.Duration < p.MinDuration {
				p.MinDuration = m.Duration
			}
			p.AffectedPaths = append(p.AffectedPaths, fmt.Sprintf("%s (%v)", path, m.Duration))
		}

		// Check large responses
		if m.ResponseSize > 500*1024 {
			p := patterns[largeRespKey]
			p.Count++
			p.AvgDuration += m.Duration
			if m.Duration > p.MaxDuration {
				p.MaxDuration = m.Duration
			}
			if m.Duration < p.MinDuration {
				p.MinDuration = m.Duration
			}
			sizeMB := float64(m.ResponseSize) / 1024 / 1024
			p.AffectedPaths = append(p.AffectedPaths, fmt.Sprintf("%s (%.2fMB, %v)", path, sizeMB, m.Duration))
		}

		// Check high item count
		if m.ItemCount > 5000 {
			p := patterns[highItemKey]
			p.Count++
			p.AvgDuration += m.Duration
			if m.Duration > p.MaxDuration {
				p.MaxDuration = m.Duration
			}
			if m.Duration < p.MinDuration {
				p.MinDuration = m.Duration
			}
			p.AffectedPaths = append(p.AffectedPaths, fmt.Sprintf("%s (%d items, %v)", path, m.ItemCount, m.Duration))
		}
	}

	// Calculate averages
	result := []PerformancePattern{}
	for _, p := range patterns {
		if p.Count > 0 {
			p.AvgDuration = p.AvgDuration / time.Duration(p.Count)
			result = append(result, *p)
		}
	}

	return result
}

func displayPatternAnalysis(patterns []PerformancePattern) {
	if len(patterns) == 0 {
		fmt.Println("✅ No performance issues detected!")
		return
	}

	for _, p := range patterns {
		fmt.Printf("\n⚠️  Pattern: %s\n", p.Pattern)
		fmt.Printf("   Occurrences: %d\n", p.Count)
		fmt.Printf("   Avg Duration: %v\n", p.AvgDuration)
		fmt.Printf("   Min Duration: %v\n", p.MinDuration)
		fmt.Printf("   Max Duration: %v\n", p.MaxDuration)

		if len(p.AffectedPaths) > 0 {
			fmt.Println("   Affected paths:")
			displayLimit := 10
			if len(p.AffectedPaths) < displayLimit {
				displayLimit = len(p.AffectedPaths)
			}
			for i := 0; i < displayLimit; i++ {
				fmt.Printf("     - %s\n", p.AffectedPaths[i])
			}
			if len(p.AffectedPaths) > displayLimit {
				fmt.Printf("     ... and %d more\n", len(p.AffectedPaths)-displayLimit)
			}
		}
	}
}

func displayFileTypeAnalysis(analysisMap map[string]*FileAnalysis) {
	if len(analysisMap) == 0 {
		fmt.Println("No files found for analysis.")
		return
	}

	// Convert to slice for sorting
	analyses := []*FileAnalysis{}
	for _, a := range analysisMap {
		analyses = append(analyses, a)
	}

	// Sort by count descending
	sort.Slice(analyses, func(i, j int) bool {
		return analyses[i].Count > analyses[j].Count
	})

	fmt.Println("\n📊 File Type Distribution:")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("%-20s %10s %15s %15s\n", "Extension", "Count", "Total Size", "Avg Size")
	fmt.Println(strings.Repeat("-", 80))

	totalFiles := 0
	totalSize := int64(0)

	for i, a := range analyses {
		if i >= 20 {
			break // Show top 20
		}

		avgSize := int64(0)
		if a.Count > 0 {
			avgSize = a.TotalSize / int64(a.Count)
		}

		totalFiles += a.Count
		totalSize += a.TotalSize

		fmt.Printf("%-20s %10d %15s %15s\n",
			"."+a.Extension,
			a.Count,
			formatBytes(a.TotalSize),
			formatBytes(avgSize))
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("%-20s %10d %15s\n", "TOTAL", totalFiles, formatBytes(totalSize))

	// Show examples for top extensions
	fmt.Println("\n📄 Sample Files by Type (Top 5 Extensions):")
	for i, a := range analyses {
		if i >= 5 {
			break
		}
		fmt.Printf("\n.%s files (%d total):\n", a.Extension, a.Count)
		sampleLimit := 5
		if len(a.Files) < sampleLimit {
			sampleLimit = len(a.Files)
		}
		for j := 0; j < sampleLimit; j++ {
			file := a.Files[j]
			fmt.Printf("  - %s (%s)\n", file.Name, formatBytes(file.FileSize))
		}
		if len(a.Files) > sampleLimit {
			fmt.Printf("  ... and %d more\n", len(a.Files)-sampleLimit)
		}
	}
}

func formatBytes(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	size := float64(bytes)
	unitIndex := 0

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}

	if unitIndex == 0 {
		return fmt.Sprintf("%d %s", int64(size), units[unitIndex])
	}
	return fmt.Sprintf("%.2f %s", size, units[unitIndex])
}

func calculateSuccessRate(metrics []RequestMetrics) float64 {
	if len(metrics) == 0 {
		return 0
	}
	successCount := 0
	for _, m := range metrics {
		if m.Error == "" {
			successCount++
		}
	}
	return float64(successCount) / float64(len(metrics)) * 100
}

func generatePerformanceReport(allMetrics []RequestMetrics) {
	// Calculate statistics
	var durations []time.Duration
	var responseSizes []int
	successCount := 0
	errorCount := 0

	for _, m := range allMetrics {
		durations = append(durations, m.Duration)
		responseSizes = append(responseSizes, m.ResponseSize)
		if m.Error == "" {
			successCount++
		} else {
			errorCount++
		}
	}

	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	fmt.Printf("\n📊 Request Statistics:\n")
	fmt.Printf("  Total Requests:  %d\n", len(allMetrics))
	fmt.Printf("  Successful:      %d (%.1f%%)\n", successCount, float64(successCount)/float64(len(allMetrics))*100)
	fmt.Printf("  Failed:          %d (%.1f%%)\n", errorCount, float64(errorCount)/float64(len(allMetrics))*100)

	if len(durations) > 0 {
		p50 := durations[len(durations)*50/100]
		p95 := durations[len(durations)*95/100]
		p99 := durations[len(durations)*99/100]
		max := durations[len(durations)-1]
		min := durations[0]

		fmt.Printf("\n⏱️  Response Time Percentiles:\n")
		fmt.Printf("  Min:  %v\n", min)
		fmt.Printf("  p50:  %v\n", p50)
		fmt.Printf("  p95:  %v\n", p95)
		fmt.Printf("  p99:  %v\n", p99)
		fmt.Printf("  Max:  %v\n", max)
	}

	// Response size stats
	sort.Ints(responseSizes)
	if len(responseSizes) > 0 {
		avgSize := 0
		for _, size := range responseSizes {
			avgSize += size
		}
		avgSize /= len(responseSizes)

		fmt.Printf("\n📦 Response Size Statistics:\n")
		fmt.Printf("  Min:     %d bytes\n", responseSizes[0])
		fmt.Printf("  Average: %d bytes\n", avgSize)
		fmt.Printf("  Max:     %d bytes\n", responseSizes[len(responseSizes)-1])
	}

	// Slowest requests
	fmt.Printf("\n🐌 Top 10 Slowest Requests:\n")
	sortedMetrics := make([]RequestMetrics, len(allMetrics))
	copy(sortedMetrics, allMetrics)
	sort.Slice(sortedMetrics, func(i, j int) bool {
		return sortedMetrics[i].Duration > sortedMetrics[j].Duration
	})

	for i := 0; i < 10 && i < len(sortedMetrics); i++ {
		m := sortedMetrics[i]
		path := m.Segment + m.FolderPath
		if path == "" {
			path = m.Endpoint
		}
		fmt.Printf("  %d. %s - %v (%d items, %s)\n",
			i+1,
			path,
			m.Duration,
			m.ItemCount,
			formatBytes(int64(m.ResponseSize)))
	}
}

func generateDirectoryReport(tree map[string]*DirNode) {
	fmt.Println("\n📁 Segment Overview:")
	fmt.Println(strings.Repeat("-", 80))

	for _, segment := range []string{"FO", "CM", "CD", "IRD", "MFSS", "SLBM", "SME"} {
		node, exists := tree[segment]
		if !exists {
			fmt.Printf("\n%s: Not explored\n", segment)
			continue
		}

		fmt.Printf("\n%s/\n", segment)
		fmt.Printf("  📁 Folders: %d\n", len(node.Children))
		fmt.Printf("  📄 Files:   %d\n", len(node.Files))

		if len(node.Children) > 0 {
			fmt.Println("  Subfolders:")
			folderNames := make([]string, 0, len(node.Children))
			for name := range node.Children {
				folderNames = append(folderNames, name)
			}
			sort.Strings(folderNames)

			for _, name := range folderNames {
				child := node.Children[name]
				if len(child.Children) > 0 || len(child.Files) > 0 {
					fmt.Printf("    - %s/ (%d folders, %d files)\n",
						name, len(child.Children), len(child.Files))
				} else {
					fmt.Printf("    - %s/ (not explored)\n", name)
				}
			}
		}

		if len(node.Files) > 0 && len(node.Files) <= 10 {
			fmt.Println("  Files:")
			for _, file := range node.Files {
				fmt.Printf("    - %s\n", file.Name)
			}
		}
	}
}

func saveMarkdownReport(metrics []RequestMetrics, tree map[string]*DirNode, fileAnalysisMap map[string]*FileAnalysis, patterns []PerformancePattern, downloadResults []DownloadTestResult) error {
	var sb strings.Builder

	sb.WriteString("# NSE Extranet API In-Depth Performance Test Report\n\n")
	sb.WriteString(fmt.Sprintf("**Generated:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**Total Requests:** %d\n", len(metrics)))
	sb.WriteString(fmt.Sprintf("**Success Rate:** %.1f%%\n\n", calculateSuccessRate(metrics)))

	// Performance patterns
	if len(patterns) > 0 {
		sb.WriteString("## 🔬 Performance Patterns Detected\n\n")
		for _, p := range patterns {
			sb.WriteString(fmt.Sprintf("### %s\n\n", p.Pattern))
			sb.WriteString(fmt.Sprintf("- **Occurrences:** %d\n", p.Count))
			sb.WriteString(fmt.Sprintf("- **Avg Duration:** %v\n", p.AvgDuration))
			sb.WriteString(fmt.Sprintf("- **Min Duration:** %v\n", p.MinDuration))
			sb.WriteString(fmt.Sprintf("- **Max Duration:** %v\n\n", p.MaxDuration))

			if len(p.AffectedPaths) > 0 {
				sb.WriteString("**Affected Paths:**\n\n")
				for i, path := range p.AffectedPaths {
					if i >= 15 {
						sb.WriteString(fmt.Sprintf("- ... and %d more\n\n", len(p.AffectedPaths)-15))
						break
					}
					sb.WriteString(fmt.Sprintf("- %s\n", path))
				}
				sb.WriteString("\n")
			}
		}
	}

	// Performance metrics
	sb.WriteString("## 📈 Performance Metrics\n\n")

	var durations []time.Duration
	successCount := 0
	for _, m := range metrics {
		durations = append(durations, m.Duration)
		if m.Error == "" {
			successCount++
		}
	}
	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	sb.WriteString("### Request Summary\n\n")
	sb.WriteString("| Metric | Value |\n")
	sb.WriteString("|--------|-------|\n")
	sb.WriteString(fmt.Sprintf("| Total Requests | %d |\n", len(metrics)))
	sb.WriteString(fmt.Sprintf("| Successful | %d (%.1f%%) |\n",
		successCount, float64(successCount)/float64(len(metrics))*100))
	sb.WriteString(fmt.Sprintf("| Failed | %d (%.1f%%) |\n\n",
		len(metrics)-successCount, float64(len(metrics)-successCount)/float64(len(metrics))*100))

	if len(durations) > 0 {
		sb.WriteString("### Response Time Percentiles\n\n")
		sb.WriteString("| Percentile | Duration |\n")
		sb.WriteString("|------------|----------|\n")
		sb.WriteString(fmt.Sprintf("| Min | %v |\n", durations[0]))
		sb.WriteString(fmt.Sprintf("| p50 | %v |\n", durations[len(durations)*50/100]))
		sb.WriteString(fmt.Sprintf("| p95 | %v |\n", durations[len(durations)*95/100]))
		sb.WriteString(fmt.Sprintf("| p99 | %v |\n", durations[len(durations)*99/100]))
		sb.WriteString(fmt.Sprintf("| Max | %v |\n\n", durations[len(durations)-1]))
	}

	// Download performance results
	if len(downloadResults) > 0 {
		sb.WriteString("## 📥 Download Performance Results\n\n")

		successDownloads := 0
		var totalSize int64
		var speeds []float64
		for _, r := range downloadResults {
			if r.Error == "" {
				successDownloads++
				totalSize += r.FileSize
				speeds = append(speeds, r.DownloadSpeed)
			}
		}

		sb.WriteString("### Download Summary\n\n")
		sb.WriteString("| Metric | Value |\n")
		sb.WriteString("|--------|-------|\n")
		sb.WriteString(fmt.Sprintf("| Total Downloads | %d |\n", len(downloadResults)))
		sb.WriteString(fmt.Sprintf("| Successful | %d (%.1f%%) |\n",
			successDownloads, float64(successDownloads)/float64(len(downloadResults))*100))
		sb.WriteString(fmt.Sprintf("| Failed | %d |\n", len(downloadResults)-successDownloads))
		sb.WriteString(fmt.Sprintf("| Total Data Downloaded | %s |\n\n", formatBytes(totalSize)))

		if len(speeds) > 0 {
			sort.Float64s(speeds)
			avgSpeed := 0.0
			for _, s := range speeds {
				avgSpeed += s
			}
			avgSpeed /= float64(len(speeds))

			sb.WriteString("### Download Speed Statistics\n\n")
			sb.WriteString("| Metric | Speed (MB/s) |\n")
			sb.WriteString("|--------|-------------|\n")
			sb.WriteString(fmt.Sprintf("| Min | %.2f |\n", speeds[0]))
			sb.WriteString(fmt.Sprintf("| Average | %.2f |\n", avgSpeed))
			sb.WriteString(fmt.Sprintf("| p50 | %.2f |\n", speeds[len(speeds)*50/100]))
			sb.WriteString(fmt.Sprintf("| p95 | %.2f |\n", speeds[len(speeds)*95/100]))
			sb.WriteString(fmt.Sprintf("| Max | %.2f |\n\n", speeds[len(speeds)-1]))
		}

		// Detailed download results
		sb.WriteString("### Download Details\n\n")
		sb.WriteString("| File Name | Extension | Size | Duration | Speed (MB/s) | Status |\n")
		sb.WriteString("|-----------|-----------|------|----------|--------------|--------|\n")

		for _, r := range downloadResults {
			status := "✅"
			speedStr := fmt.Sprintf("%.2f", r.DownloadSpeed)
			if r.Error != "" {
				status = "❌ " + r.Error
				speedStr = "-"
			}
			sb.WriteString(fmt.Sprintf("| %s | .%s | %s | %v | %s | %s |\n",
				r.FileName, r.Extension, formatBytes(r.FileSize), r.Duration, speedStr, status))
		}
		sb.WriteString("\n")
	}

	// File type analysis
	if len(fileAnalysisMap) > 0 {
		sb.WriteString("## 📄 File Type Analysis\n\n")

		analyses := []*FileAnalysis{}
		for _, a := range fileAnalysisMap {
			analyses = append(analyses, a)
		}
		sort.Slice(analyses, func(i, j int) bool {
			return analyses[i].Count > analyses[j].Count
		})

		sb.WriteString("### File Type Distribution\n\n")
		sb.WriteString("| Extension | Count | Total Size | Avg Size |\n")
		sb.WriteString("|-----------|-------|------------|----------|\n")

		totalFiles := 0
		totalSize := int64(0)
		for i, a := range analyses {
			if i >= 30 {
				break
			}
			avgSize := int64(0)
			if a.Count > 0 {
				avgSize = a.TotalSize / int64(a.Count)
			}
			totalFiles += a.Count
			totalSize += a.TotalSize

			sb.WriteString(fmt.Sprintf("| .%s | %d | %s | %s |\n",
				a.Extension, a.Count, formatBytes(a.TotalSize), formatBytes(avgSize)))
		}
		sb.WriteString(fmt.Sprintf("| **TOTAL** | **%d** | **%s** | - |\n\n", totalFiles, formatBytes(totalSize)))

		// Sample files
		sb.WriteString("### Sample Files by Type\n\n")
		for i, a := range analyses {
			if i >= 10 {
				break
			}
			sb.WriteString(fmt.Sprintf("#### .%s files (%d total)\n\n", a.Extension, a.Count))
			sampleLimit := 10
			if len(a.Files) < sampleLimit {
				sampleLimit = len(a.Files)
			}
			for j := 0; j < sampleLimit; j++ {
				file := a.Files[j]
				sb.WriteString(fmt.Sprintf("- `%s` (%s) - %s\n", file.Name, formatBytes(file.FileSize), file.FolderPath))
			}
			if len(a.Files) > sampleLimit {
				sb.WriteString(fmt.Sprintf("- ... and %d more\n", len(a.Files)-sampleLimit))
			}
			sb.WriteString("\n")
		}
	}

	// Directory structure
	sb.WriteString("## 🗂️ Directory Structure\n\n")

	for _, segment := range []string{"FO", "CM", "CD", "IRD", "MFSS", "SLBM", "SME"} {
		node, exists := tree[segment]
		if !exists {
			continue
		}

		sb.WriteString(fmt.Sprintf("### %s\n\n", segment))
		sb.WriteString(fmt.Sprintf("- **Folders:** %d\n", len(node.Children)))
		sb.WriteString(fmt.Sprintf("- **Files:** %d\n\n", len(node.Files)))

		if len(node.Children) > 0 {
			sb.WriteString("**Subfolders:**\n\n")
			folderNames := make([]string, 0, len(node.Children))
			for name := range node.Children {
				folderNames = append(folderNames, name)
			}
			sort.Strings(folderNames)

			for _, name := range folderNames {
				child := node.Children[name]
				totalChildFiles := len(child.Files)
				// Count files in subfolders too
				for _, subChild := range child.Children {
					totalChildFiles += len(subChild.Files)
				}

				sb.WriteString(fmt.Sprintf("- `%s/` - %d subfolders, %d files", name, len(child.Children), totalChildFiles))

				// Show structure of explored folders
				if len(child.Children) > 0 {
					sb.WriteString("\n")
					subNames := make([]string, 0, len(child.Children))
					for subName := range child.Children {
						subNames = append(subNames, subName)
					}
					sort.Strings(subNames)

					displayLimit := 5
					if len(subNames) < displayLimit {
						displayLimit = len(subNames)
					}
					for i := 0; i < displayLimit; i++ {
						subChild := child.Children[subNames[i]]
						sb.WriteString(fmt.Sprintf("  - `%s/` - %d files\n", subNames[i], len(subChild.Files)))
					}
					if len(subNames) > displayLimit {
						sb.WriteString(fmt.Sprintf("  - ... and %d more subfolders\n", len(subNames)-displayLimit))
					}
				} else {
					sb.WriteString("\n")
				}
			}
			sb.WriteString("\n")
		}

		// Show sample files
		if len(node.Files) > 0 {
			sb.WriteString(fmt.Sprintf("**Sample Files in Root** (showing %d of %d):\n\n", min(10, len(node.Files)), len(node.Files)))
			for i := 0; i < min(10, len(node.Files)); i++ {
				file := node.Files[i]
				sb.WriteString(fmt.Sprintf("- `%s` (%s)\n", file.Name, formatBytes(file.FileSize)))
			}
			sb.WriteString("\n")
		}
	}

	// Detailed request log
	sb.WriteString("## 📋 Detailed Request Log\n\n")
	sb.WriteString("| Endpoint | Segment | Path | Duration | Header Wait | Body Read | Status | Size | Items | Error |\n")
	sb.WriteString("|----------|---------|------|----------|-------------|-----------|--------|------|-------|-------|\n")

	for _, m := range metrics {
		path := m.FolderPath
		if path == "" {
			path = "/"
		}
		errorStr := "✅"
		if m.Error != "" {
			errorStr = "❌"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %v | %v | %v | %d | %s | %d | %s |\n",
			m.Endpoint, m.Segment, path, m.Duration, m.HeaderWaitTime, m.BodyReadTime,
			m.StatusCode, formatBytes(int64(m.ResponseSize)), m.ItemCount, errorStr))
	}

	return os.WriteFile("NSE_EXTRANET_PERFORMANCE_REPORT.md", []byte(sb.String()), 0644)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
