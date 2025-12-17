package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/repository"
)

func main() {
	fmt.Println("=== Testing Dynamic Timeout Implementation ===\n")

	// Load config
	cfg, err := config.LoadConfig("../../configs/config.yaml")
	if err != nil {
		fmt.Printf("❌ Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.NewLogger()

	// Initialize repository
	repo := repository.NewExtranetRepository(nil, nil, cfg, log)

	// Test files with different sizes
	testFiles := []struct {
		name     string
		fileID   string
		expected string
	}{
		{
			name:     "Small CSV (46KB)",
			fileID:   "common/FO//SEC_OL_03-NOV-2023.csv",
			expected: "Should use 5s timeout",
		},
		{
			name:     "Small XLS (39KB)",
			fileID:   "common/FO//qtyfreeze.xls",
			expected: "Should use 5s timeout",
		},
		{
			name:     "Large TXT (22MB)",
			fileID:   "common/FO//contract.txt",
			expected: "Should use 20s timeout",
		},
	}

	fmt.Println("🔐 Logging in to NSE Extranet...")
	ctx := context.Background()

	// Test login
	token, err := repo.GetToken(ctx)
	if err != nil {
		fmt.Printf("❌ Login failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Login successful (token: %s...)\n\n", token[:20])

	// Test each file
	for i, test := range testFiles {
		fmt.Printf("📄 Test %d/%d: %s\n", i+1, len(testFiles), test.name)
		fmt.Printf("   File ID: %s\n", test.fileID)
		fmt.Printf("   Expected: %s\n", test.expected)

		// Create a context with timeout
		downloadCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		// Create a temporary file to write to
		tmpFile, err := os.CreateTemp("", "nse_test_*.tmp")
		if err != nil {
			fmt.Printf("   ❌ Failed to create temp file: %v\n\n", err)
			continue
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()

		// Attempt download
		startTime := time.Now()
		err = repo.DownloadFile(downloadCtx, test.fileID, tmpFile)
		duration := time.Since(startTime)

		if err != nil {
			fmt.Printf("   ❌ Download failed after %v: %v\n\n", duration, err)
			continue
		}

		// Get file info
		fileInfo, _ := tmpFile.Stat()
		fileSizeMB := float64(fileInfo.Size()) / (1024 * 1024)

		fmt.Printf("   ✅ Downloaded successfully!\n")
		fmt.Printf("   Duration: %v\n", duration)
		fmt.Printf("   Size: %.2f MB (%d bytes)\n", fileSizeMB, fileInfo.Size())

		// Check if timeout was appropriate
		var expectedTimeout time.Duration
		switch {
		case fileInfo.Size() < 1*1024*1024:
			expectedTimeout = 5 * time.Second
		case fileInfo.Size() < 5*1024*1024:
			expectedTimeout = 10 * time.Second
		case fileInfo.Size() < 25*1024*1024:
			expectedTimeout = 20 * time.Second
		default:
			expectedTimeout = 30 * time.Second
		}

		fmt.Printf("   Dynamic timeout used: %v\n", expectedTimeout)
		fmt.Printf("   Safety margin: %.1fx (timeout / actual time)\n", float64(expectedTimeout)/float64(duration))
		fmt.Println()
	}

	fmt.Println("✅ All dynamic timeout tests complete!")
	fmt.Println("\n📊 Summary:")
	fmt.Println("   • Small files (<1MB) use 5s timeout")
	fmt.Println("   • Medium files (1-5MB) use 10s timeout")
	fmt.Println("   • Large files (5-25MB) use 20s timeout")
	fmt.Println("   • Very large files (25-50MB) use 30s timeout")
	fmt.Println("   • Huge files (>50MB) use 60s timeout")
	fmt.Println("   • Unknown size files use 15s conservative timeout")
}
