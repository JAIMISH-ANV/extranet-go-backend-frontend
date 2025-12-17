package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/http/httptrace"
	"os"
	"strings"
	"time"
)

// Colors for terminal output
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

type ConnectionMetrics struct {
	DNSStart         time.Time
	DNSDone          time.Time
	DNSDuration      time.Duration
	ConnectStart     time.Time
	ConnectDone      time.Time
	ConnectDuration  time.Duration
	TLSStart         time.Time
	TLSDone          time.Time
	TLSDuration      time.Duration
	FirstByteTime    time.Time
	TotalDuration    time.Duration
	RemoteAddr       string
	Error            error
}

func main() {
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println(colorCyan + " NSE EXTRANET TCP HANDSHAKE DIAGNOSTIC TEST" + colorReset)
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println()

	baseURL := "https://www.connect2nse.com"
	apiURL := "https://www.connect2nse.com/extranet-api"

	// Test 1: DNS Resolution
	fmt.Println(colorBlue + "[TEST 1] DNS Resolution Test" + colorReset)
	testDNSResolution("www.connect2nse.com")
	fmt.Println()

	// Test 2: Raw TCP Connection Test
	fmt.Println(colorBlue + "[TEST 2] Raw TCP Connection Test (Port 443)" + colorReset)
	testRawTCPConnection("www.connect2nse.com:443")
	fmt.Println()

	// Test 3: TLS Handshake Test
	fmt.Println(colorBlue + "[TEST 3] TLS Handshake Test" + colorReset)
	testTLSHandshake("www.connect2nse.com:443")
	fmt.Println()

	// Test 4: HTTP Connection with Detailed Tracing
	fmt.Println(colorBlue + "[TEST 4] HTTP Connection Tracing (Base URL)" + colorReset)
	testHTTPWithTrace(baseURL)
	fmt.Println()

	// Test 5: HTTP Connection to API Endpoint
	fmt.Println(colorBlue + "[TEST 5] HTTP Connection Tracing (API URL)" + colorReset)
	testHTTPWithTrace(apiURL)
	fmt.Println()

	// Test 6: Multiple Connection Test (to check for connection pool issues)
	fmt.Println(colorBlue + "[TEST 6] Multiple Sequential Connections Test" + colorReset)
	testMultipleConnections(baseURL, 5)
	fmt.Println()

	// Test 7: Connection with Different Timeout Settings
	fmt.Println(colorBlue + "[TEST 7] Timeout Variation Test" + colorReset)
	testTimeoutVariations(baseURL)
	fmt.Println()

	// Test 8: Keep-Alive vs No Keep-Alive
	fmt.Println(colorBlue + "[TEST 8] Keep-Alive Connection Test" + colorReset)
	testKeepAlive(baseURL)
	fmt.Println()

	// Summary
	printSummary()
}

func testDNSResolution(host string) {
	fmt.Printf("  Resolving: %s\n", host)

	start := time.Now()
	ips, err := net.LookupIP(host)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("  %s✗ DNS Resolution FAILED: %v%s\n", colorRed, err, colorReset)
		return
	}

	fmt.Printf("  %s✓ DNS Resolution SUCCESS%s (took %v)\n", colorGreen, colorReset, duration)
	for _, ip := range ips {
		fmt.Printf("    → IP: %s\n", ip.String())
	}

	if duration > 500*time.Millisecond {
		fmt.Printf("  %s⚠ WARNING: DNS resolution is slow (>500ms)%s\n", colorYellow, colorReset)
	}
}

func testRawTCPConnection(addr string) {
	fmt.Printf("  Connecting to: %s\n", addr)

	timeouts := []time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second}

	for _, timeout := range timeouts {
		start := time.Now()
		conn, err := net.DialTimeout("tcp", addr, timeout)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("  %s✗ TCP Connection FAILED%s (timeout: %v, error: %v)\n", colorRed, colorReset, timeout, err)
			
			// Check if it's a timeout error
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				fmt.Printf("    %s→ TIMEOUT detected! TCP handshake took too long%s\n", colorYellow, colorReset)
			}
			continue
		}

		defer conn.Close()
		fmt.Printf("  %s✓ TCP Connection SUCCESS%s (timeout: %v, took: %v)\n", colorGreen, colorReset, timeout, duration)
		fmt.Printf("    → Local:  %s\n", conn.LocalAddr().String())
		fmt.Printf("    → Remote: %s\n", conn.RemoteAddr().String())

		if duration > 3*time.Second {
			fmt.Printf("    %s⚠ WARNING: TCP handshake is slow (>3s)%s\n", colorYellow, colorReset)
		}
		return
	}
}

func testTLSHandshake(addr string) {
	fmt.Printf("  Connecting to: %s\n", addr)

	dialer := &net.Dialer{
		Timeout: 30 * time.Second,
	}

	// First establish TCP connection
	tcpStart := time.Now()
	conn, err := dialer.Dial("tcp", addr)
	tcpDuration := time.Since(tcpStart)

	if err != nil {
		fmt.Printf("  %s✗ TCP Connection FAILED: %v%s\n", colorRed, err, colorReset)
		return
	}
	fmt.Printf("  ✓ TCP Connection: %v\n", tcpDuration)

	// Now do TLS handshake
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         strings.Split(addr, ":")[0],
	}

	tlsStart := time.Now()
	tlsConn := tls.Client(conn, tlsConfig)
	err = tlsConn.Handshake()
	tlsDuration := time.Since(tlsStart)

	if err != nil {
		fmt.Printf("  %s✗ TLS Handshake FAILED: %v%s\n", colorRed, err, colorReset)
		conn.Close()
		return
	}

	defer tlsConn.Close()

	fmt.Printf("  %s✓ TLS Handshake SUCCESS%s (took: %v)\n", colorGreen, colorReset, tlsDuration)
	state := tlsConn.ConnectionState()
	fmt.Printf("    → TLS Version: %s\n", tlsVersionName(state.Version))
	fmt.Printf("    → Cipher Suite: %s\n", tls.CipherSuiteName(state.CipherSuite))

	if tlsDuration > 5*time.Second {
		fmt.Printf("    %s⚠ WARNING: TLS handshake is slow (>5s)%s\n", colorYellow, colorReset)
	}
}

func testHTTPWithTrace(url string) {
	metrics := &ConnectionMetrics{}

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			metrics.DNSStart = time.Now()
			fmt.Printf("  → DNS lookup starting for: %s\n", info.Host)
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			metrics.DNSDone = time.Now()
			metrics.DNSDuration = metrics.DNSDone.Sub(metrics.DNSStart)
			if info.Err != nil {
				fmt.Printf("  %s→ DNS lookup FAILED: %v%s\n", colorRed, info.Err, colorReset)
			} else {
				fmt.Printf("  → DNS lookup done: %v (addresses: %v)\n", metrics.DNSDuration, info.Addrs)
			}
		},
		ConnectStart: func(network, addr string) {
			metrics.ConnectStart = time.Now()
			fmt.Printf("  → TCP connecting to: %s\n", addr)
		},
		ConnectDone: func(network, addr string, err error) {
			metrics.ConnectDone = time.Now()
			metrics.ConnectDuration = metrics.ConnectDone.Sub(metrics.ConnectStart)
			metrics.RemoteAddr = addr
			if err != nil {
				fmt.Printf("  %s→ TCP connect FAILED: %v%s\n", colorRed, err, colorReset)
				metrics.Error = err
			} else {
				fmt.Printf("  → TCP connected: %v\n", metrics.ConnectDuration)
			}
		},
		TLSHandshakeStart: func() {
			metrics.TLSStart = time.Now()
			fmt.Printf("  → TLS handshake starting...\n")
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			metrics.TLSDone = time.Now()
			metrics.TLSDuration = metrics.TLSDone.Sub(metrics.TLSStart)
			if err != nil {
				fmt.Printf("  %s→ TLS handshake FAILED: %v%s\n", colorRed, err, colorReset)
				metrics.Error = err
			} else {
				fmt.Printf("  → TLS handshake done: %v (version: %s)\n", metrics.TLSDuration, tlsVersionName(state.Version))
			}
		},
		GotFirstResponseByte: func() {
			metrics.FirstByteTime = time.Now()
			fmt.Printf("  → First byte received\n")
		},
	}

	// Create client with trace
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   60 * time.Second,
	}

	ctx := httptrace.WithClientTrace(context.Background(), trace)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)

	start := time.Now()
	resp, err := client.Do(req)
	metrics.TotalDuration = time.Since(start)

	if err != nil {
		fmt.Printf("  %s✗ HTTP Request FAILED: %v%s\n", colorRed, err, colorReset)
		
		// Analyze the error
		analyzeError(err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("  %s✓ HTTP Request SUCCESS%s (status: %d, total: %v)\n", colorGreen, colorReset, resp.StatusCode, metrics.TotalDuration)

	// Print timing breakdown
	fmt.Println("\n  Timing Breakdown:")
	fmt.Printf("    DNS Lookup:      %v\n", metrics.DNSDuration)
	fmt.Printf("    TCP Connect:     %v\n", metrics.ConnectDuration)
	fmt.Printf("    TLS Handshake:   %v\n", metrics.TLSDuration)
	fmt.Printf("    Total Duration:  %v\n", metrics.TotalDuration)

	// Warnings
	if metrics.ConnectDuration > 3*time.Second {
		fmt.Printf("    %s⚠ TCP connection is slow (>3s) - possible network issue%s\n", colorYellow, colorReset)
	}
	if metrics.TLSDuration > 5*time.Second {
		fmt.Printf("    %s⚠ TLS handshake is slow (>5s) - possible SSL/TLS issue%s\n", colorYellow, colorReset)
	}
}

func testMultipleConnections(url string, count int) {
	fmt.Printf("  Testing %d sequential connections...\n", count)

	transport := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
		TLSHandshakeTimeout: 10 * time.Second,
		MaxIdleConns:        10,
		IdleConnTimeout:     90 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	var totalDuration time.Duration
	var successCount, failCount int

	for i := 0; i < count; i++ {
		start := time.Now()
		resp, err := client.Get(url)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("    Connection %d: %sFAILED%s (%v) - %v\n", i+1, colorRed, colorReset, duration, err)
			failCount++
			continue
		}
		resp.Body.Close()

		fmt.Printf("    Connection %d: %sSUCCESS%s (%v)\n", i+1, colorGreen, colorReset, duration)
		totalDuration += duration
		successCount++

		time.Sleep(500 * time.Millisecond)
	}

	fmt.Printf("\n  Results: %d/%d successful\n", successCount, count)
	if successCount > 0 {
		fmt.Printf("  Average response time: %v\n", totalDuration/time.Duration(successCount))
	}
}

func testTimeoutVariations(url string) {
	timeouts := []struct {
		dial      time.Duration
		tls       time.Duration
		total     time.Duration
		name      string
	}{
		{5 * time.Second, 5 * time.Second, 10 * time.Second, "Aggressive (5s/5s/10s)"},
		{10 * time.Second, 10 * time.Second, 30 * time.Second, "Standard (10s/10s/30s)"},
		{30 * time.Second, 30 * time.Second, 60 * time.Second, "Conservative (30s/30s/60s)"},
	}

	for _, t := range timeouts {
		fmt.Printf("  Testing: %s\n", t.name)

		transport := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			DialContext: (&net.Dialer{
				Timeout: t.dial,
			}).DialContext,
			TLSHandshakeTimeout: t.tls,
		}

		client := &http.Client{
			Transport: transport,
			Timeout:   t.total,
		}

		start := time.Now()
		resp, err := client.Get(url)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("    %s✗ FAILED%s (%v): %v\n", colorRed, colorReset, duration, err)
		} else {
			resp.Body.Close()
			fmt.Printf("    %s✓ SUCCESS%s (%v)\n", colorGreen, colorReset, duration)
		}
	}
}

func testKeepAlive(url string) {
	// Test with Keep-Alive enabled
	fmt.Println("  With Keep-Alive enabled:")
	transportKA := &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
		DisableKeepAlives: false,
		MaxIdleConns:      10,
		IdleConnTimeout:   90 * time.Second,
	}
	clientKA := &http.Client{Transport: transportKA, Timeout: 30 * time.Second}

	for i := 0; i < 3; i++ {
		start := time.Now()
		resp, err := clientKA.Get(url)
		duration := time.Since(start)
		if err != nil {
			fmt.Printf("    Request %d: %sFAILED%s (%v)\n", i+1, colorRed, colorReset, err)
		} else {
			resp.Body.Close()
			fmt.Printf("    Request %d: %sSUCCESS%s (%v)\n", i+1, colorGreen, colorReset, duration)
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Test with Keep-Alive disabled
	fmt.Println("\n  With Keep-Alive disabled:")
	transportNoKA := &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
		DisableKeepAlives: true,
	}
	clientNoKA := &http.Client{Transport: transportNoKA, Timeout: 30 * time.Second}

	for i := 0; i < 3; i++ {
		start := time.Now()
		resp, err := clientNoKA.Get(url)
		duration := time.Since(start)
		if err != nil {
			fmt.Printf("    Request %d: %sFAILED%s (%v)\n", i+1, colorRed, colorReset, err)
		} else {
			resp.Body.Close()
			fmt.Printf("    Request %d: %sSUCCESS%s (%v)\n", i+1, colorGreen, colorReset, duration)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func analyzeError(err error) {
	errStr := err.Error()

	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "Timeout") {
		fmt.Printf("\n  %s🔍 DIAGNOSIS: TIMEOUT ERROR DETECTED%s\n", colorYellow, colorReset)

		if strings.Contains(errStr, "handshake") || strings.Contains(errStr, "TLS") {
			fmt.Println("     → Issue: TLS Handshake Timeout")
			fmt.Println("     → Cause: SSL/TLS negotiation taking too long")
			fmt.Println("     → Fix: Increase TLSHandshakeTimeout setting")
		} else if strings.Contains(errStr, "dial") || strings.Contains(errStr, "connect") {
			fmt.Println("     → Issue: TCP Connection Timeout")
			fmt.Println("     → Cause: Server not responding to TCP SYN packets")
			fmt.Println("     → Possible causes:")
			fmt.Println("       • Firewall blocking connection")
			fmt.Println("       • Server overloaded")
			fmt.Println("       • Network routing issues")
			fmt.Println("       • DNS resolution to wrong IP")
		} else if strings.Contains(errStr, "response header") {
			fmt.Println("     → Issue: Response Header Timeout")
			fmt.Println("     → Cause: Server not sending response headers in time")
			fmt.Println("     → Fix: Increase ResponseHeaderTimeout setting")
		}
	} else if strings.Contains(errStr, "connection refused") {
		fmt.Printf("\n  %s🔍 DIAGNOSIS: CONNECTION REFUSED%s\n", colorYellow, colorReset)
		fmt.Println("     → Server is reachable but refusing connections")
		fmt.Println("     → Possible causes:")
		fmt.Println("       • Service not running on server")
		fmt.Println("       • Wrong port")
		fmt.Println("       • Firewall rule blocking")
	} else if strings.Contains(errStr, "no route to host") {
		fmt.Printf("\n  %s🔍 DIAGNOSIS: NETWORK UNREACHABLE%s\n", colorYellow, colorReset)
		fmt.Println("     → Cannot reach the server's network")
		fmt.Println("     → Check network routing and connectivity")
	} else if strings.Contains(errStr, "certificate") {
		fmt.Printf("\n  %s🔍 DIAGNOSIS: CERTIFICATE ERROR%s\n", colorYellow, colorReset)
		fmt.Println("     → SSL/TLS certificate validation failed")
	}
}

func printSummary() {
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println(colorCyan + " DIAGNOSTIC SUMMARY & RECOMMENDATIONS" + colorReset)
	fmt.Println(colorCyan + "=" + strings.Repeat("=", 70) + colorReset)
	fmt.Println()

	fmt.Println("If you're experiencing TCP handshake timeouts, consider these fixes:")
	fmt.Println()
	fmt.Println("1. " + colorYellow + "Increase Dial Timeout" + colorReset)
	fmt.Println("   Current: 10s → Recommended: 30s for slow networks")
	fmt.Println()
	fmt.Println("2. " + colorYellow + "Increase TLS Handshake Timeout" + colorReset)
	fmt.Println("   Current: 10s → Recommended: 30s")
	fmt.Println()
	fmt.Println("3. " + colorYellow + "Add Connection Retry with Backoff" + colorReset)
	fmt.Println("   Implement exponential backoff for retries")
	fmt.Println()
	fmt.Println("4. " + colorYellow + "Check Network/Firewall" + colorReset)
	fmt.Println("   Ensure outbound HTTPS (443) is allowed")
	fmt.Println()
	fmt.Println("5. " + colorYellow + "Use Connection Pooling" + colorReset)
	fmt.Println("   Reuse connections with Keep-Alive")
	fmt.Println()

	os.Exit(0)
}

func tlsVersionName(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("Unknown (0x%04x)", version)
	}
}
