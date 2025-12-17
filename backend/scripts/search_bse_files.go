package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func main() {
	// SFTP Configuration from config.yaml
	host := "43.228.178.14"
	port := 3313
	username := "aspl6405"
	password := "Arham@#2025"

	// SSH client configuration
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// Connect to SSH server
	addr := fmt.Sprintf("%s:%d", host, port)
	fmt.Printf("Connecting to SFTP server: %s\n\n", addr)
	conn, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		log.Fatalf("Failed to dial SSH: %v", err)
	}
	defer conn.Close()

	// Create SFTP client
	client, err := sftp.NewClient(conn)
	if err != nil {
		log.Fatalf("Failed to create SFTP client: %v", err)
	}
	defer client.Close()

	// Search in date folders for BSE/BSERISK files
	datePaths := []string{
		"CURRENCY/Common/DEC-2025/16-12-2025",
		"CURRENCY/Common/DEC-2025/17-12-2025",
		"FNO/Common/DEC-2025/16-12-2025",
		"FNO/Common/DEC-2025/17-12-2025",
		"EQ/Common/DEC-2025/16-12-2025",
		"EQ/Common/DEC-2025/17-12-2025",
	}

	for _, datePath := range datePaths {
		files, err := client.ReadDir(datePath)
		if err != nil {
			// Try without date
			parentPath := path.Dir(datePath)
			parentFiles, perr := client.ReadDir(parentPath)
			if perr == nil {
				fmt.Printf("Available dates in %s:\n", parentPath)
				for _, f := range parentFiles {
					if f.IsDir() {
						fmt.Printf("  - %s\n", f.Name())
					}
				}
			} else {
				fmt.Printf("Path not found: %s\n", datePath)
			}
			continue
		}

		fmt.Printf("\n=== %s (%d files) ===\n", datePath, len(files))
		for _, f := range files {
			name := f.Name()
			// Look for BSE-related files
			if strings.Contains(strings.ToUpper(name), "BSE") || strings.Contains(strings.ToUpper(name), "RISK") {
				fmt.Printf("  >>> %s (SIZE: %d) <<<\n", name, f.Size())
			} else {
				fmt.Printf("  %s\n", name)
			}
		}
	}

	// Try specific file paths that the frontend is requesting
	fmt.Println("\n\n=== Testing specific file paths ===")
	testFiles := []string{
		"Common/DEC-2025/16-12-2025/BSERISK_Delta_20251216-00.csv",
		"CURRENCY/Common/DEC-2025/16-12-2025/BSERISK_Delta_20251216-00.csv",
		"FNO/Common/DEC-2025/16-12-2025/BSERISK_Delta_20251216-00.csv",
		"EQ/Common/DEC-2025/16-12-2025/BSERISK_Delta_20251216-00.csv",
	}

	for _, filePath := range testFiles {
		file, err := client.Open(filePath)
		if err != nil {
			fmt.Printf("FAILED: %s -> %v\n", filePath, err)
		} else {
			stat, _ := file.Stat()
			fmt.Printf("SUCCESS: %s (SIZE: %d bytes)\n", filePath, stat.Size())
			file.Close()
		}
	}
	
	fmt.Println("\n=== DONE ===")
	os.Exit(0)
}
