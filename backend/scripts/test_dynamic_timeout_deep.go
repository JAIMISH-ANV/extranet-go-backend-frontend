package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"os"
	"strings"
	"time"
)

type TestResult struct {
	TestName           string
	FileID             string
	ExpectedTimeout    time.Duration
	ActualDuration     time.Duration
	FileSize           int64
	FileSizeMB         float64
	Success            bool
	Error              string
	StatusCode         int
	NetworkMetrics     NetworkMetrics
	TimeoutExceeded    bool
	SafetyMargin       float64
	ServerResponseTime time.Duration
	BodyTransferTime   time.Duration
}

type NetworkMetrics struct {
	DNSLookup       time.Duration
	TCPConnection   time.Duration
	TLSHandshake    time.Duration
	FirstByte       time.Duration
	ContentTransfer time.Duration
	TotalTime       time.Duration
}

var baseURL = "http://localhost:8085"

func main() {
	fmt.Println("╔═══════════════════════════════════════════════════════════════╗")
	fmt.Println("║   DYNAMIC TIMEOUT - IN-DEPTH TEST & ANALYSIS                  ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Test cases with expected timeout thresholds
	testCases := []struct {
		name            string
		fileID          string
		expectedSize    string
		expectedTimeout time.Duration
		description     string
	}{
		{
			name:            "Tiny File (10KB)",
			fileID:          "common/FO//NSE_FO_spdcontract_06112023.csv.gz",
			expectedSize:    "~10 KB",
			expectedTimeout: 5 * time.Second,
			description:     "Very small compressed file - should use 5s timeout",
		},
		{
			name:            "Small File (39KB)",
			fileID:          "common/FO//qtyfreeze.xls",
			expectedSize:    "~39 KB",
			expectedTimeout: 5 * time.Second,
			description:     "Small Excel file - should use 5s timeout",
		},
		{
			name:            "Medium File (46KB)",
			fileID:          "common/FO//SEC_OL_03-NOV-2023.csv",
			expectedSize:    "~46 KB",
			expectedTimeout: 5 * time.Second,
			description:     "Small CSV file - should use 5s timeout",
		},
		{
			name:            "Large File (22MB)",
			fileID:          "common/FO//contract.txt",
			expectedSize:    "~22 MB",
			expectedTimeout: 20 * time.Second,
			description:     "Large text file - should use 20s timeout",
		},
	}

	results := []TestResult{}

	// Run all tests
	for i, tc := range testCases {
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("TEST %d/%d: %s\n", i+1, len(testCases), tc.name)
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("File ID:          %s\n", tc.fileID)
		fmt.Printf("Expected Size:    %s\n", tc.expectedSize)
		fmt.Printf("Expected Timeout: %v\n", tc.expectedTimeout)
		fmt.Printf("Description:      %s\n\n", tc.description)

		result := testDownload(tc.name, tc.fileID, tc.expectedTimeout)
		results = append(results, result)

		printTestResult(result)
		fmt.Println()
	}

	// Analysis
	fmt.Println("╔═══════════════════════════════════════════════════════════════╗")
	fmt.Println("║   COMPREHENSIVE ANALYSIS                                      ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	analyzeResults(results)

	// Save detailed report
	saveReport(results)

	fmt.Println("\n✅ Test complete! Detailed report saved to: DYNAMIC_TIMEOUT_TEST_REPORT.md")
}

func testDownload(testName, fileID string, expectedTimeout time.Duration) TestResult {
	result := TestResult{
		TestName:        testName,
		FileID:          fileID,
		ExpectedTimeout: expectedTimeout,
	}

	// Create download URL
	downloadURL := fmt.Sprintf("%s/api/v1/extranet/download/%s", baseURL, fileID)

	// Network timing tracking
	var (
		dnsStart     time.Time
		dnsDone      time.Time
		connectStart time.Time
		connectDone  time.Time
		tlsStart     time.Time
		tlsDone      time.Time
		gotFirstByte time.Time
		bodyStart    time.Time
	)

	// Create HTTP client with tracing
	trace := &httptrace.ClientTrace{
		DNSStart:             func(_ httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:              func(_ httptrace.DNSDoneInfo) { dnsDone = time.Now() },
		ConnectStart:         func(_, _ string) { connectStart = time.Now() },
		ConnectDone:          func(_, _ string, _ error) { connectDone = time.Now() },
		TLSHandshakeStart:    func() { tlsStart = time.Now() },
		TLSHandshakeDone:     func(_ tls.ConnectionState, _ error) { tlsDone = time.Now() },
		GotFirstResponseByte: func() { gotFirstByte = time.Now() },
	}

	// Create client with generous timeout to let server-side dynamic timeout work
	client := &http.Client{
		Timeout: 60 * time.Second, // Client timeout is higher to observe server behavior
		Transport: &http.Transport{
			TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 60 * time.Second,
		},
	}

	// Create request with tracing
	ctx := httptrace.WithClientTrace(context.Background(), trace)
	req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("Failed to create request: %v", err)
		return result
	}

	// Execute request and measure time
	startTime := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		result.Success = false
		result.Error = err.Error()
		result.ActualDuration = time.Since(startTime)

		// Check if timeout occurred
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline") {
			result.TimeoutExceeded = true
		}
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	if resp.StatusCode != 200 {
		result.Success = false
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		result.ActualDuration = time.Since(startTime)
		return result
	}

	// Get file size from Content-Length header
	result.FileSize = resp.ContentLength
	result.FileSizeMB = float64(result.FileSize) / (1024 * 1024)

	// Read response body to temp file
	bodyStart = time.Now()
	tmpFile, err := os.CreateTemp("", "download_test_*.tmp")
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("Failed to create temp file: %v", err)
		result.ActualDuration = time.Since(startTime)
		return result
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	written, err := io.Copy(tmpFile, resp.Body)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("Failed to read body: %v", err)
		result.ActualDuration = time.Since(startTime)
		return result
	}

	endTime := time.Now()
	result.ActualDuration = endTime.Sub(startTime)
	result.Success = true

	// Calculate network metrics
	if !dnsStart.IsZero() && !dnsDone.IsZero() {
		result.NetworkMetrics.DNSLookup = dnsDone.Sub(dnsStart)
	}
	if !connectStart.IsZero() && !connectDone.IsZero() {
		result.NetworkMetrics.TCPConnection = connectDone.Sub(connectStart)
	}
	if !tlsStart.IsZero() && !tlsDone.IsZero() {
		result.NetworkMetrics.TLSHandshake = tlsDone.Sub(tlsStart)
	}
	if !gotFirstByte.IsZero() {
		result.NetworkMetrics.FirstByte = gotFirstByte.Sub(startTime)
		result.ServerResponseTime = gotFirstByte.Sub(startTime)
	}
	if !bodyStart.IsZero() {
		result.NetworkMetrics.ContentTransfer = endTime.Sub(bodyStart)
		result.BodyTransferTime = endTime.Sub(bodyStart)
	}
	result.NetworkMetrics.TotalTime = result.ActualDuration

	// Check if we exceeded expected timeout
	if result.ActualDuration > expectedTimeout {
		result.TimeoutExceeded = true
	}

	// Calculate safety margin
	if result.ActualDuration > 0 {
		result.SafetyMargin = float64(expectedTimeout) / float64(result.ActualDuration)
	}

	// Verify written size matches
	if written != result.FileSize {
		result.Error = fmt.Sprintf("Size mismatch: expected %d, got %d bytes", result.FileSize, written)
	}

	return result
}

func printTestResult(r TestResult) {
	if r.Success {
		fmt.Printf("✅ SUCCESS\n\n")
	} else {
		fmt.Printf("❌ FAILED: %s\n\n", r.Error)
	}

	fmt.Printf("📊 Results:\n")
	fmt.Printf("   Status Code:       %d\n", r.StatusCode)
	fmt.Printf("   File Size:         %.2f MB (%d bytes)\n", r.FileSizeMB, r.FileSize)
	fmt.Printf("   Duration:          %v\n", r.ActualDuration)
	fmt.Printf("   Expected Timeout:  %v\n", r.ExpectedTimeout)

	if r.TimeoutExceeded {
		fmt.Printf("   ⚠️  TIMEOUT STATUS:  EXCEEDED EXPECTED TIMEOUT by %v\n", r.ActualDuration-r.ExpectedTimeout)
	} else {
		fmt.Printf("   ✅ TIMEOUT STATUS:  Within expected timeout (margin: %.1fx)\n", r.SafetyMargin)
	}

	fmt.Printf("\n🌐 Network Breakdown:\n")
	fmt.Printf("   DNS Lookup:        %v\n", r.NetworkMetrics.DNSLookup)
	fmt.Printf("   TCP Connection:    %v\n", r.NetworkMetrics.TCPConnection)
	fmt.Printf("   TLS Handshake:     %v\n", r.NetworkMetrics.TLSHandshake)
	fmt.Printf("   Server Response:   %v (time to first byte)\n", r.ServerResponseTime)
	fmt.Printf("   Body Transfer:     %v\n", r.BodyTransferTime)
	fmt.Printf("   Total Time:        %v\n", r.NetworkMetrics.TotalTime)

	if r.Success {
		connectionSetup := r.NetworkMetrics.DNSLookup + r.NetworkMetrics.TCPConnection + r.NetworkMetrics.TLSHandshake
		fmt.Printf("\n📈 Performance Analysis:\n")
		fmt.Printf("   Connection Setup:  %v (%.1f%% of total)\n", connectionSetup,
			float64(connectionSetup)/float64(r.ActualDuration)*100)
		fmt.Printf("   Server Processing: %v (%.1f%% of total)\n", r.ServerResponseTime-connectionSetup,
			float64(r.ServerResponseTime-connectionSetup)/float64(r.ActualDuration)*100)
		fmt.Printf("   Data Transfer:     %v (%.1f%% of total)\n", r.BodyTransferTime,
			float64(r.BodyTransferTime)/float64(r.ActualDuration)*100)

		if r.FileSize > 0 && r.BodyTransferTime > 0 {
			speedMBps := r.FileSizeMB / r.BodyTransferTime.Seconds()
			fmt.Printf("   Transfer Speed:    %.2f MB/s\n", speedMBps)
		}
	}
}

func analyzeResults(results []TestResult) {
	successCount := 0
	timeoutExceededCount := 0
	totalDuration := time.Duration(0)

	fmt.Println("📋 Summary Table:")
	fmt.Println("┌────────────────────────────┬──────────┬──────────┬──────────┬──────────┬─────────┐")
	fmt.Println("│ Test Name                  │ Size     │ Duration │ Timeout  │ Margin   │ Status  │")
	fmt.Println("├────────────────────────────┼──────────┼──────────┼──────────┼──────────┼─────────┤")

	for _, r := range results {
		if r.Success {
			successCount++
		}
		if r.TimeoutExceeded {
			timeoutExceededCount++
		}
		totalDuration += r.ActualDuration

		status := "✅"
		if r.TimeoutExceeded {
			status = "⚠️"
		}
		if !r.Success {
			status = "❌"
		}

		marginStr := "N/A"
		if r.SafetyMargin > 0 {
			marginStr = fmt.Sprintf("%.1fx", r.SafetyMargin)
		}

		fmt.Printf("│ %-26s │ %7.2fM │ %7.2fs │ %7.0fs │ %8s │ %-7s │\n",
			truncate(r.TestName, 26),
			r.FileSizeMB,
			r.ActualDuration.Seconds(),
			r.ExpectedTimeout.Seconds(),
			marginStr,
			status)
	}

	fmt.Println("└────────────────────────────┴──────────┴──────────┴──────────┴──────────┴─────────┘")
	fmt.Println()

	fmt.Printf("📊 Overall Statistics:\n")
	fmt.Printf("   Total Tests:              %d\n", len(results))
	fmt.Printf("   Successful:               %d (%.1f%%)\n", successCount, float64(successCount)/float64(len(results))*100)
	fmt.Printf("   Failed:                   %d\n", len(results)-successCount)
	fmt.Printf("   Timeout Exceeded:         %d\n", timeoutExceededCount)
	fmt.Printf("   Average Duration:         %v\n", totalDuration/time.Duration(len(results)))

	fmt.Println()
	fmt.Println("🔍 Key Findings:")

	// Analyze timeout efficiency
	if timeoutExceededCount > 0 {
		fmt.Printf("\n   ⚠️  WARNING: %d test(s) exceeded expected timeout!\n", timeoutExceededCount)
		fmt.Println("   This indicates the dynamic timeout thresholds may need adjustment.")
		fmt.Println("   Details:")
		for _, r := range results {
			if r.TimeoutExceeded {
				fmt.Printf("      • %s: took %v but timeout was %v\n", r.TestName, r.ActualDuration, r.ExpectedTimeout)
				fmt.Printf("        File size: %.2f MB - Consider adjusting threshold for this size range\n", r.FileSizeMB)
			}
		}
	} else {
		fmt.Println("\n   ✅ All tests completed within expected timeout thresholds!")
	}

	// Analyze safety margins
	fmt.Println("\n   📈 Safety Margin Analysis:")
	for _, r := range results {
		if r.Success && r.SafetyMargin > 0 {
			assessment := "Good"
			if r.SafetyMargin < 1.5 {
				assessment = "⚠️  TOO TIGHT - Risk of false timeouts"
			} else if r.SafetyMargin < 3.0 {
				assessment = "⚠️  Marginal - May need adjustment"
			} else if r.SafetyMargin > 10 {
				assessment = "✅ Excellent - Very safe"
			} else {
				assessment = "✅ Good - Safe margin"
			}
			fmt.Printf("      • %s: %.1fx margin - %s\n", r.TestName, r.SafetyMargin, assessment)
		}
	}

	// Performance insights
	fmt.Println("\n   ⚡ Performance Insights:")
	for _, r := range results {
		if r.Success && r.FileSize > 0 && r.BodyTransferTime > 0 {
			speedMBps := r.FileSizeMB / r.BodyTransferTime.Seconds()
			fmt.Printf("      • %s: %.2f MB/s transfer speed\n", r.TestName, speedMBps)
		}
	}
}

func saveReport(results []TestResult) {
	report := `# Dynamic Timeout Test Report

**Generated:** ` + time.Now().Format("2006-01-02 15:04:05") + `

---

## Test Results

`

	for i, r := range results {
		status := "✅ SUCCESS"
		if !r.Success {
			status = "❌ FAILED"
		} else if r.TimeoutExceeded {
			status = "⚠️ SUCCESS (Timeout Exceeded)"
		}

		report += fmt.Sprintf(`
### Test %d: %s

**Status:** %s

**File Information:**
- File ID: %s
- Size: %.2f MB (%d bytes)

**Timing:**
- Duration: %v
- Expected Timeout: %v
- Timeout Exceeded: %v
- Safety Margin: %.2fx

**Network Breakdown:**
- DNS Lookup: %v
- TCP Connection: %v
- TLS Handshake: %v
- Server Response Time: %v
- Body Transfer Time: %v
- Total Time: %v

`, i+1, r.TestName, status, r.FileID, r.FileSizeMB, r.FileSize,
			r.ActualDuration, r.ExpectedTimeout, r.TimeoutExceeded, r.SafetyMargin,
			r.NetworkMetrics.DNSLookup, r.NetworkMetrics.TCPConnection,
			r.NetworkMetrics.TLSHandshake, r.ServerResponseTime,
			r.BodyTransferTime, r.NetworkMetrics.TotalTime)

		if !r.Success {
			report += fmt.Sprintf("**Error:** %s\n\n", r.Error)
		}

		if r.Success && r.FileSize > 0 {
			speedMBps := r.FileSizeMB / r.BodyTransferTime.Seconds()
			report += fmt.Sprintf("**Transfer Speed:** %.2f MB/s\n\n", speedMBps)
		}

		report += "---\n"
	}

	// Add recommendations
	report += `
## Recommendations

`

	hasIssues := false
	for _, r := range results {
		if r.TimeoutExceeded {
			hasIssues = true
			report += fmt.Sprintf(`
### ⚠️ Timeout Threshold Adjustment Needed

**File:** %s (%.2f MB)
**Issue:** Took %v but timeout was %v
**Recommendation:** 
`, r.TestName, r.FileSizeMB, r.ActualDuration, r.ExpectedTimeout)

			if r.FileSizeMB < 1 {
				report += "- Increase timeout for files <1 MB from 5s to 10s\n"
			} else if r.FileSizeMB < 5 {
				report += "- Increase timeout for files 1-5 MB from 10s to 15s\n"
			} else if r.FileSizeMB < 25 {
				report += "- Increase timeout for files 5-25 MB from 20s to 30s\n"
			} else {
				report += "- Increase timeout for files >25 MB accordingly\n"
			}
		}
	}

	if !hasIssues {
		report += "✅ All timeout thresholds are working well! No adjustments needed.\n"
	}

	os.WriteFile("DYNAMIC_TIMEOUT_TEST_REPORT.md", []byte(report), 0644)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
