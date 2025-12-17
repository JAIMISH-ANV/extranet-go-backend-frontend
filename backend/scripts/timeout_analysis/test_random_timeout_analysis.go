package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"strings"
	"sync"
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

type TestResult struct {
	TestType       string
	FileName       string
	Segment        string
	FolderPath     string
	Attempt        int
	StatusCode     int
	Duration       time.Duration
	FileSize       int
	Success        bool
	Error          string
	Timestamp      time.Time
	TimeOfDay      string
	NetworkMetrics NetworkMetrics
}

type NetworkMetrics struct {
	DNSLookup       time.Duration
	TCPConnection   time.Duration
	TLSHandshake    time.Duration
	FirstByte       time.Duration
	ContentTransfer time.Duration
	TotalTime       time.Duration
}

type TimeoutPattern struct {
	FileName      string
	TotalAttempts int
	Timeouts      int
	Successes     int
	TimeoutRate   float64
	AvgSuccess    time.Duration
	AvgTimeout    time.Duration
	TimeoutsAt    []string // Time of day when timeouts occurred
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile("../../configs/config.yaml")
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

func testDownload(client *http.Client, config *Config, token, segment, folderPath, fileName string, attempt int) TestResult {
	start := time.Now()

	downloadURL := fmt.Sprintf("%s/common/file/download/2.0?segment=%s&folderPath=%s&filename=%s",
		config.Extranet.BaseURL, segment,
		url.QueryEscape(folderPath),
		url.QueryEscape(fileName))

	req, _ := http.NewRequest("GET", downloadURL, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	result := TestResult{
		TestType:   "Download",
		FileName:   fileName,
		Segment:    segment,
		FolderPath: folderPath,
		Attempt:    attempt,
		Timestamp:  start,
		TimeOfDay:  start.Format("15:04:05"),
	}

	// Measure network timings
	var dnsStart, connectStart, tlsStart, firstByteStart time.Time

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			dnsStart = time.Now()
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			if !dnsStart.IsZero() {
				result.NetworkMetrics.DNSLookup = time.Since(dnsStart)
			}
		},
		ConnectStart: func(network, addr string) {
			connectStart = time.Now()
		},
		ConnectDone: func(network, addr string, err error) {
			if !connectStart.IsZero() {
				result.NetworkMetrics.TCPConnection = time.Since(connectStart)
			}
		},
		TLSHandshakeStart: func() {
			tlsStart = time.Now()
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			if !tlsStart.IsZero() {
				result.NetworkMetrics.TLSHandshake = time.Since(tlsStart)
			}
		},
		GotFirstResponseByte: func() {
			firstByteStart = time.Now()
			if !start.IsZero() {
				result.NetworkMetrics.FirstByte = time.Since(start)
			}
		},
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	resp, err := client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		result.Success = false

		// Check if it's a timeout
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
			result.Error = "TIMEOUT: " + err.Error()
		}

		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	transferStart := time.Now()
	responseBody, err := io.ReadAll(resp.Body)
	if !firstByteStart.IsZero() {
		result.NetworkMetrics.ContentTransfer = time.Since(transferStart)
	}

	result.FileSize = len(responseBody)
	result.Duration = time.Since(start)
	result.NetworkMetrics.TotalTime = result.Duration

	if resp.StatusCode != 200 {
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		result.Success = false
	} else {
		result.Success = true
	}

	return result
}

func testConcurrentDownloads(client *http.Client, config *Config, token, segment, folderPath, fileName string, concurrency int) []TestResult {
	var wg sync.WaitGroup
	results := make([]TestResult, concurrency)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(attempt int) {
			defer wg.Done()
			results[attempt] = testDownload(client, config, token, segment, folderPath, fileName, attempt+1)
		}(i)
	}

	wg.Wait()
	return results
}

func main() {
	fmt.Println("=== Deep Analysis: Random Timeout Investigation ===")
	fmt.Println()

	config, err := loadConfig()
	if err != nil {
		fmt.Printf("❌ Failed to load config: %v\n", err)
		return
	}

	// Create multiple clients with different timeout configurations
	clients := map[string]*http.Client{
		"60s":  createClient(60 * time.Second),
		"120s": createClient(120 * time.Second),
		"180s": createClient(180 * time.Second),
	}

	allResults := []TestResult{}

	// Login
	fmt.Println("🔐 Logging in...")
	token, err := login(clients["120s"], config)
	if err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		return
	}
	fmt.Printf("✅ Login successful\n\n")

	// Test 1: Repeatedly test the file that timed out (qtyfreeze.xls)
	fmt.Println("📊 Test 1: Intensive Testing of Previously Failed File (qtyfreeze.xls)")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("Testing 20 times to identify timeout frequency...")

	problemFile := "qtyfreeze.xls"
	for i := 1; i <= 20; i++ {
		fmt.Printf("  Attempt %2d/20: ", i)
		result := testDownload(clients["120s"], config, token, "FO", "", problemFile, i)
		allResults = append(allResults, result)

		if result.Success {
			fmt.Printf("✅ Success (%v, %d bytes)\n", result.Duration, result.FileSize)
		} else {
			fmt.Printf("❌ FAILED: %s (%v)\n", result.Error, result.Duration)
		}

		time.Sleep(2 * time.Second) // Delay between requests
	}

	// Test 2: Test multiple files to see if timeout is file-specific or random
	fmt.Println("\n📊 Test 2: Testing Multiple Files (10 attempts each)")
	fmt.Println(strings.Repeat("-", 80))

	testFiles := []struct {
		Name       string
		Segment    string
		FolderPath string
	}{
		{"SEC_OL_03-NOV-2023.csv", "FO", ""},
		{"NSE_FO_spdcontract_06112023.csv.gz", "FO", ""},
		{"contract.txt", "FO", ""},
		{"qtyfreeze.xls", "FO", ""},
	}

	for _, tf := range testFiles {
		fmt.Printf("\n  Testing: %s\n", tf.Name)
		for i := 1; i <= 10; i++ {
			fmt.Printf("    Attempt %2d/10: ", i)
			result := testDownload(clients["120s"], config, token, tf.Segment, tf.FolderPath, tf.Name, i)
			allResults = append(allResults, result)

			if result.Success {
				fmt.Printf("✅ %v (%d bytes)\n", result.Duration, result.FileSize)
			} else {
				fmt.Printf("❌ %s (%v)\n", result.Error, result.Duration)
			}

			time.Sleep(1 * time.Second)
		}
	}

	// Test 3: Concurrent requests to test rate limiting
	fmt.Println("\n📊 Test 3: Concurrent Request Testing (Rate Limit Detection)")
	fmt.Println(strings.Repeat("-", 80))

	concurrencyLevels := []int{2, 5, 10}
	testFile := "SEC_OL_03-NOV-2023.csv"

	for _, concurrency := range concurrencyLevels {
		fmt.Printf("\n  Testing with %d concurrent requests...\n", concurrency)

		// Refresh token
		token, _ = login(clients["120s"], config)

		results := testConcurrentDownloads(clients["120s"], config, token, "FO", "", testFile, concurrency)
		allResults = append(allResults, results...)

		successCount := 0
		for i, r := range results {
			if r.Success {
				successCount++
				fmt.Printf("    Request %2d: ✅ Success (%v, %d bytes)\n", i+1, r.Duration, r.FileSize)
			} else {
				fmt.Printf("    Request %2d: ❌ FAILED: %s (%v)\n", i+1, r.Error, r.Duration)
			}
		}

		fmt.Printf("  Result: %d/%d successful (%.1f%%)\n", successCount, concurrency,
			float64(successCount)/float64(concurrency)*100)

		time.Sleep(3 * time.Second)
	}

	// Test 4: Different timeout configurations
	fmt.Println("\n📊 Test 4: Testing Different Client Timeout Configurations")
	fmt.Println(strings.Repeat("-", 80))

	for timeoutStr, client := range clients {
		fmt.Printf("\n  Testing with %s timeout...\n", timeoutStr)

		// Refresh token
		token, _ = login(client, config)

		for i := 1; i <= 3; i++ {
			fmt.Printf("    Attempt %d/3: ", i)
			result := testDownload(client, config, token, "FO", "", problemFile, i)
			allResults = append(allResults, result)
			result.TestType = "Timeout-" + timeoutStr

			if result.Success {
				fmt.Printf("✅ Success (%v)\n", result.Duration)
			} else {
				fmt.Printf("❌ FAILED: %s (%v)\n", result.Error, result.Duration)
			}

			time.Sleep(1 * time.Second)
		}
	}

	// Test 5: Back-to-back rapid requests (no delay)
	fmt.Println("\n📊 Test 5: Rapid-Fire Requests (No Delay Between Requests)")
	fmt.Println(strings.Repeat("-", 80))

	fmt.Println("  Testing 10 rapid requests to same file...")
	for i := 1; i <= 10; i++ {
		fmt.Printf("    Request %2d/10: ", i)
		result := testDownload(clients["120s"], config, token, "FO", "", testFile, i)
		allResults = append(allResults, result)
		result.TestType = "Rapid-Fire"

		if result.Success {
			fmt.Printf("✅ %v\n", result.Duration)
		} else {
			fmt.Printf("❌ %s (%v)\n", result.Error, result.Duration)
		}
		// NO DELAY - immediate next request
	}

	// Analysis
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📈 COMPREHENSIVE TIMEOUT ANALYSIS")
	fmt.Println(strings.Repeat("=", 80))

	// Analyze by file
	filePatterns := make(map[string]*TimeoutPattern)
	for _, r := range allResults {
		if r.FileName == "" {
			continue
		}

		if _, exists := filePatterns[r.FileName]; !exists {
			filePatterns[r.FileName] = &TimeoutPattern{
				FileName:   r.FileName,
				TimeoutsAt: []string{},
			}
		}

		pattern := filePatterns[r.FileName]
		pattern.TotalAttempts++

		if r.Success {
			pattern.Successes++
			if pattern.AvgSuccess == 0 {
				pattern.AvgSuccess = r.Duration
			} else {
				pattern.AvgSuccess = (pattern.AvgSuccess + r.Duration) / 2
			}
		} else {
			if strings.Contains(r.Error, "TIMEOUT") || strings.Contains(r.Error, "timeout") ||
				strings.Contains(r.Error, "deadline exceeded") {
				pattern.Timeouts++
				pattern.TimeoutsAt = append(pattern.TimeoutsAt, r.TimeOfDay)
				if pattern.AvgTimeout == 0 {
					pattern.AvgTimeout = r.Duration
				} else {
					pattern.AvgTimeout = (pattern.AvgTimeout + r.Duration) / 2
				}
			}
		}

		pattern.TimeoutRate = float64(pattern.Timeouts) / float64(pattern.TotalAttempts) * 100
	}

	// Display file-specific patterns
	fmt.Println("\n🔍 Per-File Timeout Analysis:")
	fmt.Println(strings.Repeat("-", 80))

	for fileName, pattern := range filePatterns {
		fmt.Printf("\n📄 %s\n", fileName)
		fmt.Printf("   Total Attempts:  %d\n", pattern.TotalAttempts)
		fmt.Printf("   Successes:       %d (%.1f%%)\n", pattern.Successes,
			float64(pattern.Successes)/float64(pattern.TotalAttempts)*100)
		fmt.Printf("   Timeouts:        %d (%.1f%%)\n", pattern.Timeouts, pattern.TimeoutRate)

		if pattern.Successes > 0 {
			fmt.Printf("   Avg Success Time: %v\n", pattern.AvgSuccess)
		}
		if pattern.Timeouts > 0 {
			fmt.Printf("   Avg Timeout Time: %v\n", pattern.AvgTimeout)
			fmt.Printf("   Timeout Times:    %v\n", pattern.TimeoutsAt)
		}

		// Diagnosis
		if pattern.TimeoutRate == 0 {
			fmt.Printf("   ✅ DIAGNOSIS: File is STABLE - no timeouts detected\n")
		} else if pattern.TimeoutRate < 10 {
			fmt.Printf("   ⚠️  DIAGNOSIS: RARE TIMEOUTS (%.1f%%) - likely network jitter\n", pattern.TimeoutRate)
		} else if pattern.TimeoutRate < 30 {
			fmt.Printf("   ⚠️  DIAGNOSIS: MODERATE TIMEOUTS (%.1f%%) - possible file/server issue\n", pattern.TimeoutRate)
		} else {
			fmt.Printf("   🔴 DIAGNOSIS: HIGH TIMEOUT RATE (%.1f%%) - SERIOUS ISSUE\n", pattern.TimeoutRate)
		}
	}

	// Network timing analysis
	fmt.Println("\n🌐 Network Timing Breakdown (Successful Requests):")
	fmt.Println(strings.Repeat("-", 80))

	var avgDNS, avgTCP, avgTLS, avgFirstByte, avgTransfer time.Duration
	successCount := 0

	for _, r := range allResults {
		if r.Success && r.NetworkMetrics.TotalTime > 0 {
			avgDNS += r.NetworkMetrics.DNSLookup
			avgTCP += r.NetworkMetrics.TCPConnection
			avgTLS += r.NetworkMetrics.TLSHandshake
			avgFirstByte += r.NetworkMetrics.FirstByte
			avgTransfer += r.NetworkMetrics.ContentTransfer
			successCount++
		}
	}

	if successCount > 0 {
		fmt.Printf("  Avg DNS Lookup:       %v\n", avgDNS/time.Duration(successCount))
		fmt.Printf("  Avg TCP Connection:   %v\n", avgTCP/time.Duration(successCount))
		fmt.Printf("  Avg TLS Handshake:    %v\n", avgTLS/time.Duration(successCount))
		fmt.Printf("  Avg Time to First Byte: %v\n", avgFirstByte/time.Duration(successCount))
		fmt.Printf("  Avg Content Transfer:  %v\n", avgTransfer/time.Duration(successCount))
	}

	// Concurrency analysis
	fmt.Println("\n⚡ Concurrency Impact Analysis:")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  (Results analyzed above in Test 3 - Concurrent Request Testing)")

	// Save detailed results
	fmt.Println("\n📄 Saving detailed results...")
	saveTimeoutAnalysis(allResults, filePatterns)

	fmt.Println("\n✅ Deep timeout analysis complete!")
	fmt.Println("\n💡 Key Recommendations:")

	totalTimeouts := 0
	totalRequests := len(allResults)
	for _, pattern := range filePatterns {
		totalTimeouts += pattern.Timeouts
	}

	overallTimeoutRate := float64(totalTimeouts) / float64(totalRequests) * 100

	fmt.Printf("\n   Overall Timeout Rate: %.2f%% (%d/%d requests)\n",
		overallTimeoutRate, totalTimeouts, totalRequests)

	if overallTimeoutRate < 5 {
		fmt.Println("   ✅ Timeout rate is ACCEPTABLE (<5%) - implement retry logic")
	} else if overallTimeoutRate < 15 {
		fmt.Println("   ⚠️  Timeout rate is MODERATE (5-15%) - investigate network/server")
	} else {
		fmt.Println("   🔴 Timeout rate is HIGH (>15%) - REQUIRES IMMEDIATE ATTENTION")
	}
}

func createClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: timeout,
			MaxIdleConns:          10,
			IdleConnTimeout:       90 * time.Second,
			DisableKeepAlives:     false,
		},
	}
}

func saveTimeoutAnalysis(results []TestResult, patterns map[string]*TimeoutPattern) {
	file, err := os.Create("RANDOM_TIMEOUT_DEEP_ANALYSIS.md")
	if err != nil {
		fmt.Printf("❌ Failed to save results: %v\n", err)
		return
	}
	defer file.Close()

	fmt.Fprintf(file, "# Random Timeout Deep Analysis - Detailed Results\n\n")
	fmt.Fprintf(file, "**Generated:** %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	// Summary table
	fmt.Fprintf(file, "## Executive Summary\n\n")
	fmt.Fprintf(file, "| Metric | Value |\n")
	fmt.Fprintf(file, "|--------|-------|\n")
	fmt.Fprintf(file, "| Total Requests | %d |\n", len(results))

	successCount := 0
	timeoutCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		} else if strings.Contains(r.Error, "timeout") || strings.Contains(r.Error, "deadline") {
			timeoutCount++
		}
	}

	fmt.Fprintf(file, "| Successful | %d (%.1f%%) |\n", successCount,
		float64(successCount)/float64(len(results))*100)
	fmt.Fprintf(file, "| Timeouts | %d (%.1f%%) |\n", timeoutCount,
		float64(timeoutCount)/float64(len(results))*100)
	fmt.Fprintf(file, "| Other Failures | %d |\n\n", len(results)-successCount-timeoutCount)

	// Per-file analysis
	fmt.Fprintf(file, "## Per-File Timeout Patterns\n\n")
	for fileName, pattern := range patterns {
		fmt.Fprintf(file, "### %s\n\n", fileName)
		fmt.Fprintf(file, "- **Total Attempts:** %d\n", pattern.TotalAttempts)
		fmt.Fprintf(file, "- **Success Rate:** %.1f%% (%d/%d)\n",
			float64(pattern.Successes)/float64(pattern.TotalAttempts)*100,
			pattern.Successes, pattern.TotalAttempts)
		fmt.Fprintf(file, "- **Timeout Rate:** %.1f%% (%d/%d)\n",
			pattern.TimeoutRate, pattern.Timeouts, pattern.TotalAttempts)

		if pattern.Successes > 0 {
			fmt.Fprintf(file, "- **Avg Success Duration:** %v\n", pattern.AvgSuccess)
		}
		if pattern.Timeouts > 0 {
			fmt.Fprintf(file, "- **Avg Timeout Duration:** %v\n", pattern.AvgTimeout)
			fmt.Fprintf(file, "- **Timeout Occurred At:** %v\n", pattern.TimeoutsAt)
		}
		fmt.Fprintf(file, "\n")
	}

	// All results table
	fmt.Fprintf(file, "## Detailed Request Log\n\n")
	fmt.Fprintf(file, "| # | Test Type | File | Attempt | Time | Duration | Size | Status | Error |\n")
	fmt.Fprintf(file, "|---|-----------|------|---------|------|----------|------|--------|-------|\n")

	for i, r := range results {
		status := "✅"
		if !r.Success {
			status = "❌"
		}

		errMsg := r.Error
		if len(errMsg) > 50 {
			errMsg = errMsg[:47] + "..."
		}

		fmt.Fprintf(file, "| %d | %s | %s | %d | %s | %v | %d | %s | %s |\n",
			i+1, r.TestType, r.FileName, r.Attempt, r.TimeOfDay,
			r.Duration, r.FileSize, status, errMsg)
	}

	fmt.Println("✅ Detailed analysis saved to: RANDOM_TIMEOUT_DEEP_ANALYSIS.md")
}
