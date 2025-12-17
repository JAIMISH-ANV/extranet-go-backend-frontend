package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Extranet struct {
		BaseURL    string `yaml:"base_url"`
		MemberCode string `yaml:"member_code"`
		LoginID    string `yaml:"login_id"`
		Password   string `yaml:"password"`
	} `yaml:"extranet"`
}

type NSEResponse struct {
	ResponseCode []string        `json:"responseCode"`
	ResponseDesc string          `json:"responseDesc"`
	Data         json.RawMessage `json:"data"`
}

type TestResult struct {
	TestName     string
	Endpoint     string
	Segment      string
	FolderPath   string
	FileName     string
	Attempt      int
	StatusCode   int
	Duration     time.Duration
	ResponseSize int
	ItemCount    int
	Error        string
	Timestamp    time.Time
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile("../configs/config.yaml")
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func login(client *http.Client, config *Config) (string, error) {
	loginPayload := map[string]string{
		"memberCode": config.Extranet.MemberCode,
		"loginId":    config.Extranet.LoginID,
		"password":   config.Extranet.Password,
	}

	jsonPayload, _ := json.Marshal(loginPayload)
	loginURL := config.Extranet.BaseURL + "/login/2.0"

	req, _ := http.NewRequest("POST", loginURL, strings.NewReader(string(jsonPayload)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var response struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	return response.Token, nil
}

func testListFiles(client *http.Client, config *Config, token, segment, folderPath string) TestResult {
	start := time.Now()

	encodedPath := url.QueryEscape(folderPath)
	requestURL := fmt.Sprintf("%s/common/content/2.0?segment=%s&folderPath=%s",
		config.Extranet.BaseURL, segment, encodedPath)

	req, _ := http.NewRequest("GET", requestURL, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	result := TestResult{
		TestName:   "ListFiles",
		Endpoint:   "content",
		Segment:    segment,
		FolderPath: folderPath,
		Timestamp:  start,
	}

	resp, err := client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	responseBody, _ := io.ReadAll(resp.Body)
	result.ResponseSize = len(responseBody)
	result.Duration = time.Since(start)

	if resp.StatusCode != 200 {
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return result
	}

	var nseResp NSEResponse
	if err := json.Unmarshal(responseBody, &nseResp); err != nil {
		result.Error = fmt.Sprintf("JSON parse error: %v", err)
		return result
	}

	var items []interface{}
	if err := json.Unmarshal(nseResp.Data, &items); err == nil {
		result.ItemCount = len(items)
	}

	return result
}

func testDownloadFile(client *http.Client, config *Config, token, segment, folderPath, fileName string) TestResult {
	start := time.Now()

	downloadURL := fmt.Sprintf("%s/common/file/download/2.0?segment=%s&folderPath=%s&filename=%s",
		config.Extranet.BaseURL, segment,
		url.QueryEscape(folderPath),
		url.QueryEscape(fileName))

	req, _ := http.NewRequest("GET", downloadURL, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	result := TestResult{
		TestName:   "Download",
		Endpoint:   "download",
		Segment:    segment,
		FolderPath: folderPath,
		FileName:   fileName,
		Timestamp:  start,
	}

	resp, err := client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	responseBody, _ := io.ReadAll(resp.Body)
	result.ResponseSize = len(responseBody)
	result.Duration = time.Since(start)

	if resp.StatusCode != 200 {
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	return result
}

func main() {
	fmt.Println("=== NSE Extranet API Bottleneck Analysis ===")
	fmt.Println()

	config, err := loadConfig()
	if err != nil {
		fmt.Printf("❌ Failed to load config: %v\n", err)
		return
	}

	client := &http.Client{
		Timeout: 120 * time.Second,
		Transport: &http.Transport{
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 120 * time.Second,
			MaxIdleConns:          10,
			IdleConnTimeout:       90 * time.Second,
		},
	}

	// Login and get token
	fmt.Println("🔐 Logging in to get fresh JWT token...")
	token, err := login(client, config)
	if err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		return
	}
	fmt.Printf("✅ Login successful\n")
	fmt.Printf("🎫 Token: %s...\n\n", token[:50])

	allResults := []TestResult{}

	// Test 1: Repeatedly test the very slow endpoint (CMFeedback) to see if it's consistently slow
	fmt.Println("📊 Test 1: Repeated testing of slow endpoint (CM/Feedback)")
	fmt.Println(strings.Repeat("-", 80))

	for i := 1; i <= 5; i++ {
		fmt.Printf("  Attempt %d/5: CM/Feedback...", i)
		result := testListFiles(client, config, token, "CM", "Feedback")
		result.Attempt = i
		allResults = append(allResults, result)

		if result.Error != "" {
			fmt.Printf(" ❌ Error: %s (took %v)\n", result.Error, result.Duration)
		} else {
			fmt.Printf(" ✅ Success: %d items, %d bytes (took %v)\n",
				result.ItemCount, result.ResponseSize, result.Duration)
		}

		time.Sleep(1 * time.Second) // Small delay between attempts
	}

	// Test 2: Test other potentially slow folders
	fmt.Println("\n📊 Test 2: Testing other folders (3 attempts each)")
	fmt.Println(strings.Repeat("-", 80))

	testCases := []struct {
		Segment string
		Path    string
		Name    string
	}{
		{"FO", "", "FO Root (large response)"},
		{"CM", "", "CM Root"},
		{"FO", "Bhavcopy", "FO/Bhavcopy (2159 files)"},
		{"CM", "Grouping", "CM/Grouping (424 files)"},
		{"CM", "auction", "CM/auction (957 files)"},
	}

	for _, tc := range testCases {
		fmt.Printf("\n  Testing: %s\n", tc.Name)
		for i := 1; i <= 3; i++ {
			fmt.Printf("    Attempt %d/3...", i)
			result := testListFiles(client, config, token, tc.Segment, tc.Path)
			result.Attempt = i
			allResults = append(allResults, result)

			if result.Error != "" {
				fmt.Printf(" ❌ Error: %s (took %v)\n", result.Error, result.Duration)
			} else {
				fmt.Printf(" ✅ %d items, %d bytes (took %v)\n",
					result.ItemCount, result.ResponseSize, result.Duration)
			}

			time.Sleep(500 * time.Millisecond)
		}
	}

	// Test 3: Download performance with fresh token
	fmt.Println("\n📊 Test 3: Download performance with fresh token")
	fmt.Println(strings.Repeat("-", 80))

	// Refresh token for downloads
	fmt.Println("  🔄 Refreshing token for downloads...")
	token, err = login(client, config)
	if err != nil {
		fmt.Printf("  ❌ Token refresh failed: %v\n", err)
	} else {
		fmt.Println("  ✅ Token refreshed")
	}

	downloadTests := []struct {
		Segment    string
		FolderPath string
		FileName   string
	}{
		{"FO", "", "SEC_OL_03-NOV-2023.csv"},
		{"FO", "", "NSE_FO_spdcontract_06112023.csv.gz"},
		{"FO", "", "qtyfreeze.xls"},
		{"FO", "", "contract.txt"},
		{"FO", "Test_Environment/Master_Files", "fo_token_location_file.csv"},
	}

	for _, dt := range downloadTests {
		fmt.Printf("\n  Downloading: %s/%s%s\n", dt.Segment, dt.FolderPath, dt.FileName)
		for i := 1; i <= 3; i++ {
			fmt.Printf("    Attempt %d/3...", i)
			result := testDownloadFile(client, config, token, dt.Segment, dt.FolderPath, dt.FileName)
			result.Attempt = i
			allResults = append(allResults, result)

			if result.Error != "" {
				fmt.Printf(" ❌ Error: %s (took %v)\n", result.Error, result.Duration)
			} else {
				speedMBps := float64(result.ResponseSize) / (1024 * 1024) / result.Duration.Seconds()
				fmt.Printf(" ✅ %d bytes, %.2f MB/s (took %v)\n",
					result.ResponseSize, speedMBps, result.Duration)
			}

			time.Sleep(500 * time.Millisecond)
		}
	}

	// Analysis
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📈 ANALYSIS RESULTS")
	fmt.Println(strings.Repeat("=", 80))

	// Analyze CMFeedback consistency
	fmt.Println("\n🔍 CM/Feedback Slowness Analysis:")
	feedbackResults := []TestResult{}
	for _, r := range allResults {
		if r.Segment == "CM" && r.FolderPath == "Feedback" {
			feedbackResults = append(feedbackResults, r)
		}
	}

	if len(feedbackResults) > 0 {
		var total, min, max time.Duration
		min = feedbackResults[0].Duration
		max = feedbackResults[0].Duration

		for _, r := range feedbackResults {
			total += r.Duration
			if r.Duration < min {
				min = r.Duration
			}
			if r.Duration > max {
				max = r.Duration
			}
		}

		avg := total / time.Duration(len(feedbackResults))
		variance := max - min

		fmt.Printf("  Attempts: %d\n", len(feedbackResults))
		fmt.Printf("  Average:  %v\n", avg)
		fmt.Printf("  Min:      %v\n", min)
		fmt.Printf("  Max:      %v\n", max)
		fmt.Printf("  Variance: %v\n", variance)

		if variance > 1*time.Second {
			fmt.Println("  ⚠️  HIGH VARIANCE - slowness appears RANDOM")
		} else {
			fmt.Println("  ✅ LOW VARIANCE - slowness is CONSISTENT")
		}
	}

	// Group results by endpoint and calculate stats
	fmt.Println("\n🔍 Endpoint Performance Comparison:")
	endpointMap := make(map[string][]TestResult)
	for _, r := range allResults {
		key := fmt.Sprintf("%s/%s", r.Segment, r.FolderPath)
		if r.FolderPath == "" {
			key = r.Segment + " (root)"
		}
		if r.TestName == "Download" {
			key = fmt.Sprintf("Download: %s", r.FileName)
		}
		endpointMap[key] = append(endpointMap[key], r)
	}

	for endpoint, results := range endpointMap {
		if len(results) == 0 {
			continue
		}

		var total, min, max time.Duration
		min = results[0].Duration
		max = results[0].Duration
		successCount := 0

		for _, r := range results {
			total += r.Duration
			if r.Duration < min {
				min = r.Duration
			}
			if r.Duration > max {
				max = r.Duration
			}
			if r.Error == "" {
				successCount++
			}
		}

		avg := total / time.Duration(len(results))
		variance := max - min

		fmt.Printf("\n  %s:\n", endpoint)
		fmt.Printf("    Attempts:     %d\n", len(results))
		fmt.Printf("    Success Rate: %d/%d (%.1f%%)\n", successCount, len(results),
			float64(successCount)/float64(len(results))*100)
		fmt.Printf("    Avg Duration: %v\n", avg)
		fmt.Printf("    Min Duration: %v\n", min)
		fmt.Printf("    Max Duration: %v\n", max)
		fmt.Printf("    Variance:     %v\n", variance)

		if len(results) > 1 {
			if variance > avg/2 { // If variance is more than 50% of average
				fmt.Printf("    Pattern:      ⚠️  RANDOM (high variance)\n")
			} else {
				fmt.Printf("    Pattern:      ✅ CONSISTENT (low variance)\n")
			}
		}
	}

	// Save detailed results
	fmt.Println("\n📄 Saving detailed results...")
	saveDetailedResults(allResults)

	fmt.Println("\n✅ Bottleneck analysis complete!")
}

func saveDetailedResults(results []TestResult) {
	file, err := os.Create("BOTTLENECK_ANALYSIS_RESULTS.md")
	if err != nil {
		fmt.Printf("❌ Failed to save results: %v\n", err)
		return
	}
	defer file.Close()

	fmt.Fprintf(file, "# NSE Extranet API Bottleneck Analysis - Detailed Results\n\n")
	fmt.Fprintf(file, "**Generated:** %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	fmt.Fprintf(file, "## All Test Results\n\n")
	fmt.Fprintf(file, "| Test Name | Segment | Folder Path | File Name | Attempt | Status | Duration | Size | Items | Error |\n")
	fmt.Fprintf(file, "|-----------|---------|-------------|-----------|---------|--------|----------|------|-------|-------|\n")

	for _, r := range results {
		status := "✅"
		if r.Error != "" {
			status = "❌"
		}

		fmt.Fprintf(file, "| %s | %s | %s | %s | %d | %s | %v | %d | %d | %s |\n",
			r.TestName, r.Segment, r.FolderPath, r.FileName, r.Attempt,
			status, r.Duration, r.ResponseSize, r.ItemCount, r.Error)
	}

	fmt.Fprintf(file, "\n## Timestamps\n\n")
	for i, r := range results {
		fmt.Fprintf(file, "%d. %s - %s/%s - %v\n",
			i+1, r.Timestamp.Format("15:04:05"), r.Segment, r.FolderPath, r.Duration)
	}

	fmt.Println("✅ Results saved to: BOTTLENECK_ANALYSIS_RESULTS.md")
}
