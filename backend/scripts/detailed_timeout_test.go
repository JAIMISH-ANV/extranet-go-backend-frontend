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

// NSE Extranet configuration
const (
	nseBaseURL    = "https://www.connect2nse.com/extranet-api"
	nseMemberCode = "14275"
	nseLoginID    = "CTCL"
	nsePassword   = "oIy1DsaeiWwwh1HInkEjTw=="
)

func main() {
	fmt.Println("=" + strings.Repeat("=", 70))
	fmt.Println(" NSE EXTRANET - DETAILED TIMEOUT ANALYSIS")
	fmt.Println("=" + strings.Repeat("=", 70))
	fmt.Println()

	// Test with increasing timeouts
	timeouts := []time.Duration{
		30 * time.Second,
		60 * time.Second,
		90 * time.Second,
		120 * time.Second,
		180 * time.Second,
	}

	for _, timeout := range timeouts {
		fmt.Printf("\n[TEST] Login with %v timeout\n", timeout)
		testLoginWithDetailedTrace(timeout)
	}

	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println(" ANALYSIS COMPLETE")
	fmt.Println(strings.Repeat("=", 70))
}

func testLoginWithDetailedTrace(timeout time.Duration) {
	var (
		dnsStart, dnsEnd         time.Time
		connectStart, connectEnd time.Time
		tlsStart, tlsEnd         time.Time
		reqStart                 time.Time
		firstByte                time.Time
		gotConn                  bool
		remoteAddr               string
	)

	trace := &httptrace.ClientTrace{
		DNSStart: func(info httptrace.DNSStartInfo) {
			dnsStart = time.Now()
			fmt.Printf("  [%v] DNS lookup starting for: %s\n", time.Since(reqStart).Round(time.Millisecond), info.Host)
		},
		DNSDone: func(info httptrace.DNSDoneInfo) {
			dnsEnd = time.Now()
			if info.Err != nil {
				fmt.Printf("  [%v] DNS lookup FAILED: %v\n", time.Since(reqStart).Round(time.Millisecond), info.Err)
			} else {
				fmt.Printf("  [%v] DNS lookup done (%v): %v\n", time.Since(reqStart).Round(time.Millisecond), dnsEnd.Sub(dnsStart).Round(time.Millisecond), info.Addrs)
			}
		},
		ConnectStart: func(network, addr string) {
			connectStart = time.Now()
			fmt.Printf("  [%v] TCP connecting to: %s\n", time.Since(reqStart).Round(time.Millisecond), addr)
		},
		ConnectDone: func(network, addr string, err error) {
			connectEnd = time.Now()
			remoteAddr = addr
			if err != nil {
				fmt.Printf("  [%v] TCP connect FAILED (%v): %v\n", time.Since(reqStart).Round(time.Millisecond), connectEnd.Sub(connectStart).Round(time.Millisecond), err)
			} else {
				fmt.Printf("  [%v] TCP connected (%v)\n", time.Since(reqStart).Round(time.Millisecond), connectEnd.Sub(connectStart).Round(time.Millisecond))
			}
		},
		TLSHandshakeStart: func() {
			tlsStart = time.Now()
			fmt.Printf("  [%v] TLS handshake starting...\n", time.Since(reqStart).Round(time.Millisecond))
		},
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			tlsEnd = time.Now()
			if err != nil {
				fmt.Printf("  [%v] TLS handshake FAILED (%v): %v\n", time.Since(reqStart).Round(time.Millisecond), tlsEnd.Sub(tlsStart).Round(time.Millisecond), err)
			} else {
				fmt.Printf("  [%v] TLS handshake done (%v) - %s\n", time.Since(reqStart).Round(time.Millisecond), tlsEnd.Sub(tlsStart).Round(time.Millisecond), tlsVersionName(state.Version))
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			gotConn = true
			reused := "new"
			if info.Reused {
				reused = "reused"
			}
			fmt.Printf("  [%v] Got connection (%s)\n", time.Since(reqStart).Round(time.Millisecond), reused)
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err != nil {
				fmt.Printf("  [%v] Write request FAILED: %v\n", time.Since(reqStart).Round(time.Millisecond), info.Err)
			} else {
				fmt.Printf("  [%v] Request written, waiting for response...\n", time.Since(reqStart).Round(time.Millisecond))
			}
		},
		GotFirstResponseByte: func() {
			firstByte = time.Now()
			fmt.Printf("  [%v] First byte received!\n", time.Since(reqStart).Round(time.Millisecond))
		},
	}

	// Create transport with specific dial timeout
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}

	payload := map[string]string{
		"memberCode": nseMemberCode,
		"loginId":    nseLoginID,
		"password":   nsePassword,
	}
	jsonPayload, _ := json.Marshal(payload)

	ctx := httptrace.WithClientTrace(context.Background(), trace)
	req, _ := http.NewRequestWithContext(ctx, "POST", nseBaseURL+"/login/2.0", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")

	reqStart = time.Now()
	resp, err := client.Do(req)
	totalDuration := time.Since(reqStart)

	fmt.Println()
	fmt.Printf("  RESULT: ")

	if err != nil {
		fmt.Printf("FAILED after %v\n", totalDuration.Round(time.Millisecond))
		fmt.Printf("  Error: %v\n", err)

		// Detailed error analysis
		errStr := err.Error()
		fmt.Println("\n  ERROR ANALYSIS:")

		if strings.Contains(errStr, "Client.Timeout exceeded while awaiting headers") {
			fmt.Println("  → Type: Response Header Timeout")
			fmt.Println("  → The TCP and TLS handshake completed but server didn't respond in time")
			fmt.Println("  → ROOT CAUSE: NSE server is slow to process the login request")
			fmt.Printf("  → Server response time exceeded %v\n", timeout)

			if gotConn {
				fmt.Println("\n  DIAGNOSIS:")
				fmt.Println("  ✓ DNS resolution: OK")
				fmt.Println("  ✓ TCP connection: OK")
				fmt.Println("  ✓ TLS handshake: OK")
				fmt.Println("  ✗ Server response: TIMEOUT")
				fmt.Println("\n  → The issue is NOT TCP handshake but SERVER PROCESSING TIME")
			}
		} else if strings.Contains(errStr, "TLS handshake timeout") {
			fmt.Println("  → Type: TLS Handshake Timeout")
			fmt.Println("  → The SSL/TLS negotiation took too long")
			fmt.Printf("  → TLS handshake exceeded %v\n", timeout)
		} else if strings.Contains(errStr, "i/o timeout") || strings.Contains(errStr, "dial tcp") {
			fmt.Println("  → Type: TCP Connection Timeout")
			fmt.Println("  → Cannot establish TCP connection")
			fmt.Println("  → Check network connectivity and firewall")
		} else if strings.Contains(errStr, "connection refused") {
			fmt.Println("  → Type: Connection Refused")
			fmt.Println("  → Server is not accepting connections")
		}

		return
	}

	defer resp.Body.Close()

	// Read response
	body, _ := io.ReadAll(resp.Body)
	var response struct {
		Token string `json:"token"`
	}
	json.Unmarshal(body, &response)

	fmt.Printf("SUCCESS in %v\n", totalDuration.Round(time.Millisecond))
	fmt.Printf("  Status: %d\n", resp.StatusCode)
	if response.Token != "" {
		fmt.Printf("  Token: %s...\n", response.Token[:min(30, len(response.Token))])
	}

	// Timing breakdown
	fmt.Println("\n  TIMING BREAKDOWN:")
	fmt.Printf("  DNS:       %v\n", dnsEnd.Sub(dnsStart).Round(time.Millisecond))
	fmt.Printf("  TCP:       %v\n", connectEnd.Sub(connectStart).Round(time.Millisecond))
	fmt.Printf("  TLS:       %v\n", tlsEnd.Sub(tlsStart).Round(time.Millisecond))
	if !firstByte.IsZero() {
		serverTime := firstByte.Sub(tlsEnd)
		fmt.Printf("  Server:    %v\n", serverTime.Round(time.Millisecond))
	}
	fmt.Printf("  Total:     %v\n", totalDuration.Round(time.Millisecond))
	fmt.Printf("  Remote:    %s\n", remoteAddr)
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
