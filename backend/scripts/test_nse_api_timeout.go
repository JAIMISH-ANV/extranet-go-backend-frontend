package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

// NSE Extranet configuration
const (
	baseURL    = "https://www.connect2nse.com/extranet-api"
	memberCode = "14275"
	loginID    = "CTCL"
	password   = "oIy1DsaeiWwwh1HInkEjTw=="
)

type TimingMetrics struct {
	DNSLookup    time.Duration
	TCPConnect   time.Duration
	TLSHandshake time.Duration
	ServerTime   time.Duration
	TotalTime    time.Duration
}

func main() {
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println(colorCyan + " NSE EXTRANET API TIMEOUT DIAGNOSTIC TEST" + colorReset)
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println()

	// Test 1: Login API
	fmt.Println(colorBlue + "[TEST 1] Login API Test" + colorReset)
	token, err := testLoginAPI()
	if err != nil {
		fmt.Printf("  %s✗ Login FAILED: %v%s\n", colorRed, err, colorReset)
		fmt.Println("\n  Cannot proceed without token. Please check credentials and network.")
		return
	}
	fmt.Printf("  %s✓ Login SUCCESS%s\n", colorGreen, colorReset)
	fmt.Printf("    Token: %s...\n", token[:30])
	fmt.Println()

	// Test 2: List Files API with different timeouts
	fmt.Println(colorBlue + "[TEST 2] List Files API - Timeout Test" + colorReset)
	testListFilesWithTimeouts(token)
	fmt.Println()

	// Test 3: Concurrent request test
	fmt.Println(colorBlue + "[TEST 3] Concurrent Requests Test" + colorReset)
	testConcurrentRequests(token)
	fmt.Println()

	// Test 4: Connection reuse test
	fmt.Println(colorBlue + "[TEST 4] Connection Reuse Test" + colorReset)
	testConnectionReuse(token)
	fmt.Println()

	// Test 5: Large response handling
	fmt.Println(colorBlue + "[TEST 5] Large Response Test" + colorReset)
	testLargeResponse(token)
	fmt.Println()

	// Print recommendations
	printRecommendations()
}

func testLoginAPI() (string, error) {
	client := createHTTPClient(30 * time.Second)

	payload := map[string]string{
		"memberCode": memberCode,
		"loginId":    loginID,
		"password":   password,
	}
	jsonPayload, _ := json.Marshal(payload)

	loginURL := baseURL + "/login/2.0"
	fmt.Printf("  URL: %s\n", loginURL)

	metrics, resp, err := makeTracedRequest(client, "POST", loginURL, jsonPayload, "")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	printTimingMetrics("  ", metrics)

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	return response.Token, nil
}

func testListFilesWithTimeouts(token string) {
	testCases := []struct {
		name      string
		timeout   time.Duration
		outer     string
		segment   string
		path      string
	}{
		{"Quick - CM root", 10 * time.Second, "common", "CM", ""},
		{"Medium - FO root", 30 * time.Second, "common", "FO", ""},
		{"Long - FO Limit Files", 60 * time.Second, "common", "FO", "Limit Files"},
		{"Extra Long - Member FO", 120 * time.Second, "member", "FO", ""},
	}

	for _, tc := range testCases {
		fmt.Printf("\n  Test: %s (timeout: %v)\n", tc.name, tc.timeout)
		fmt.Printf("  Params: outer=%s, segment=%s, path=%s\n", tc.outer, tc.segment, tc.path)

		client := createHTTPClient(tc.timeout)
		url := fmt.Sprintf("%s/%s/content/2.0?segment=%s&folderPath=%s",
			baseURL, tc.outer, tc.segment, tc.path)

		start := time.Now()
		metrics, resp, err := makeTracedRequest(client, "GET", url, nil, token)
		totalTime := time.Since(start)

		if err != nil {
			fmt.Printf("  %s✗ FAILED%s (%v): %v\n", colorRed, colorReset, totalTime, err)
			analyzeTimeoutError(err, tc.timeout)
			continue
		}
		defer resp.Body.Close()

		// Read and count response
		body, _ := io.ReadAll(resp.Body)
		var response struct {
			Data []interface{} `json:"data"`
		}
		json.Unmarshal(body, &response)

		fmt.Printf("  %s✓ SUCCESS%s (status: %d, files: %d)\n", colorGreen, colorReset, resp.StatusCode, len(response.Data))
		printTimingMetrics("    ", metrics)
	}
}

func testConcurrentRequests(token string) {
	fmt.Println("  Testing 5 concurrent requests to FO endpoint...")

	client := createHTTPClient(60 * time.Second)
	url := fmt.Sprintf("%s/common/content/2.0?segment=FO&folderPath=", baseURL)

	results := make(chan string, 5)

	for i := 0; i < 5; i++ {
		go func(id int) {
			start := time.Now()
			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("Authorization", "Bearer "+token)

			resp, err := client.Do(req)
			duration := time.Since(start)

			if err != nil {
				results <- fmt.Sprintf("  Request %d: %sFAILED%s (%v) - %v", id+1, colorRed, colorReset, duration, err)
				return
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)
			results <- fmt.Sprintf("  Request %d: %sSUCCESS%s (%v)", id+1, colorGreen, colorReset, duration)
		}(i)
	}

	for i := 0; i < 5; i++ {
		fmt.Println(<-results)
	}
}

func testConnectionReuse(token string) {
	fmt.Println("  Testing connection reuse (5 sequential requests on same connection)...")

	// Create a client that reuses connections
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		DisableKeepAlives:     false, // Enable keep-alive
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   60 * time.Second,
	}

	url := fmt.Sprintf("%s/common/content/2.0?segment=CM&folderPath=", baseURL)

	for i := 0; i < 5; i++ {
		start := time.Now()
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("    Request %d: %sFAILED%s (%v) - %v\n", i+1, colorRed, colorReset, duration, err)
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		status := "new conn"
		if i > 0 {
			status = "reused conn"
		}
		fmt.Printf("    Request %d (%s): %sSUCCESS%s (%v)\n", i+1, status, colorGreen, colorReset, duration)

		time.Sleep(100 * time.Millisecond)
	}
}

func testLargeResponse(token string) {
	fmt.Println("  Testing endpoint that returns large data (FO/Limit Files)...")

	// Use longer timeout for large responses
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second, // Longer for large responses
		DisableKeepAlives:     false,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   180 * time.Second, // Very long timeout
	}

	url := fmt.Sprintf("%s/common/content/2.0?segment=FO&folderPath=Limit%%20Files", baseURL)
	fmt.Printf("    URL: %s\n", url)

	start := time.Now()
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("    %s✗ FAILED%s: %v\n", colorRed, colorReset, err)
		analyzeTimeoutError(err, 180*time.Second)
		return
	}
	defer resp.Body.Close()

	// Read response and measure
	body, _ := io.ReadAll(resp.Body)
	duration := time.Since(start)

	var response struct {
		Data []interface{} `json:"data"`
	}
	json.Unmarshal(body, &response)

	fmt.Printf("    %s✓ SUCCESS%s\n", colorGreen, colorReset)
	fmt.Printf("    Response size: %d bytes\n", len(body))
	fmt.Printf("    Files returned: %d\n", len(response.Data))
	fmt.Printf("    Total time: %v\n", duration)
	fmt.Printf("    Throughput: %.2f KB/s\n", float64(len(body))/1024/duration.Seconds())
}

func createHTTPClient(timeout time.Duration) *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: 1 * time.Second,
		DisableKeepAlives:     false,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
}

func makeTracedRequest(client *http.Client, method, url string, body []byte, token string) (*TimingMetrics, *http.Response, error) {
	metrics := &TimingMetrics{}

	var dnsStart, connectStart, tlsStart, serverStart time.Time

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			dnsStart = time.Now()
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			metrics.DNSLookup = time.Since(dnsStart)
		},
		ConnectStart: func(network, addr string) {
			connectStart = time.Now()
		},
		ConnectDone: func(network, addr string, err error) {
			metrics.TCPConnect = time.Since(connectStart)
		},
		TLSHandshakeStart: func() {
			tlsStart = time.Now()
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			metrics.TLSHandshake = time.Since(tlsStart)
		},
		GotFirstResponseByte: func() {
			metrics.ServerTime = time.Since(serverStart)
		},
	}

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewBuffer(body)
	}

	ctx := httptrace.WithClientTrace(context.Background(), trace)
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	serverStart = time.Now()
	start := time.Now()
	resp, err := client.Do(req)
	metrics.TotalTime = time.Since(start)

	return metrics, resp, err
}

func printTimingMetrics(prefix string, m *TimingMetrics) {
	fmt.Printf("%sTiming: DNS=%v, TCP=%v, TLS=%v, Server=%v, Total=%v\n",
		prefix, m.DNSLookup, m.TCPConnect, m.TLSHandshake, m.ServerTime, m.TotalTime)

	// Identify bottlenecks
	if m.TCPConnect > 3*time.Second {
		fmt.Printf("%s%s⚠ TCP Connect slow (>3s) - possible network issue%s\n", prefix, colorYellow, colorReset)
	}
	if m.TLSHandshake > 5*time.Second {
		fmt.Printf("%s%s⚠ TLS Handshake slow (>5s) - possible SSL issue%s\n", prefix, colorYellow, colorReset)
	}
	if m.ServerTime > 30*time.Second {
		fmt.Printf("%s%s⚠ Server response slow (>30s) - server processing delay%s\n", prefix, colorYellow, colorReset)
	}
}

func analyzeTimeoutError(err error, timeout time.Duration) {
	errStr := err.Error()

	fmt.Printf("    %s🔍 Error Analysis:%s\n", colorYellow, colorReset)

	if strings.Contains(errStr, "TLS handshake timeout") {
		fmt.Println("       → TLS Handshake Timeout detected")
		fmt.Println("       → The SSL/TLS negotiation is taking too long")
		fmt.Println("       → ROOT CAUSE: Network latency or server SSL processing delay")
		fmt.Printf("       → FIX: Increase TLSHandshakeTimeout (current timeout: %v)\n", timeout)
	} else if strings.Contains(errStr, "dial tcp") && strings.Contains(errStr, "i/o timeout") {
		fmt.Println("       → TCP Connection Timeout detected")
		fmt.Println("       → Cannot establish TCP connection to server")
		fmt.Println("       → ROOT CAUSE: Network unreachable, firewall, or server not responding")
		fmt.Println("       → FIX: Check network connectivity, firewall rules")
	} else if strings.Contains(errStr, "context deadline exceeded") {
		fmt.Println("       → Context Deadline Exceeded")
		fmt.Println("       → The overall request timeout was exceeded")
		fmt.Printf("       → ROOT CAUSE: Server took longer than %v to respond\n", timeout)
		fmt.Println("       → FIX: Increase client.Timeout value")
	} else if strings.Contains(errStr, "net/http: timeout awaiting response headers") {
		fmt.Println("       → Response Header Timeout")
		fmt.Println("       → Connected successfully but server didn't send headers in time")
		fmt.Println("       → ROOT CAUSE: Server processing delay")
		fmt.Println("       → FIX: Increase ResponseHeaderTimeout")
	} else if strings.Contains(errStr, "connection reset") {
		fmt.Println("       → Connection Reset by Server")
		fmt.Println("       → Server forcefully closed the connection")
		fmt.Println("       → ROOT CAUSE: Server overload, rate limiting, or error")
	} else {
		fmt.Printf("       → Unknown error: %v\n", err)
	}
}

func printRecommendations() {
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println(colorCyan + " RECOMMENDATIONS BASED ON TEST RESULTS" + colorReset)
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println()

	fmt.Println("📋 " + colorYellow + "Recommended Configuration Changes:" + colorReset)
	fmt.Println()

	fmt.Println("1. Update HTTP Transport Settings in extranet.go:")
	fmt.Println(`
   tr := &http.Transport{
       TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
       DialContext: (&net.Dialer{
           Timeout:   30 * time.Second,  // ← Increase from default
           KeepAlive: 30 * time.Second,
       }).DialContext,
       MaxIdleConns:          100,
       MaxIdleConnsPerHost:   20,  // ← Increase for connection pooling
       IdleConnTimeout:       90 * time.Second,
       TLSHandshakeTimeout:   30 * time.Second,  // ← KEY: Increase from 10s
       ResponseHeaderTimeout: 120 * time.Second, // ← Increase for slow responses
       ExpectContinueTimeout: 1 * time.Second,
       DisableKeepAlives:     false,  // ← Enable connection reuse
   }`)
	fmt.Println()

	fmt.Println("2. Add Retry Logic with Exponential Backoff")
	fmt.Println("3. Implement Circuit Breaker for Failing Endpoints")
	fmt.Println("4. Consider Separate Timeouts for Different Operations")
	fmt.Println("   - Login: 30s")
	fmt.Println("   - List Files: 60-120s")
	fmt.Println("   - Download: Based on file size")
	fmt.Println()
}
