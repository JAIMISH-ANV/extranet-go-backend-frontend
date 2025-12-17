package main

import (
	"fmt"
	"io"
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

	// Test with FIXED path (including segment)
	testPath := "FNO/Common/DEC-2025/16-12-2025"
	testFileName := "BSERISK_Delta_20251216-00.csv"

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
	fmt.Printf("Connecting to SFTP server: %s\n", addr)
	conn, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		log.Fatalf("Failed to dial SSH: %v", err)
	}
	defer conn.Close()
	fmt.Println("SSH connection established successfully!")

	// Create SFTP client
	client, err := sftp.NewClient(conn)
	if err != nil {
		log.Fatalf("Failed to create SFTP client: %v", err)
	}
	defer client.Close()
	fmt.Println("SFTP client created successfully!")

	// Normalize path and build remote file path
	posixPath := strings.ReplaceAll(testPath, "\\", "/")
	posixPath = path.Clean(posixPath)
	fullPath := path.Join(posixPath, testFileName)

	fmt.Printf("\n=== Testing Download with FIXED path ===\n")
	fmt.Printf("Path: %s\n", testPath)
	fmt.Printf("FileName: %s\n", testFileName)
	fmt.Printf("Full Path: %s\n", fullPath)

	// Open remote file
	remoteFile, err := client.Open(fullPath)
	if err != nil {
		fmt.Printf("\n❌ FAILED to open file: %v\n", err)
		os.Exit(1)
	}
	defer remoteFile.Close()

	stat, _ := remoteFile.Stat()
	fmt.Printf("\n✅ SUCCESS! File opened successfully\n")
	fmt.Printf("   File size: %d bytes (%.2f MB)\n", stat.Size(), float64(stat.Size())/(1024*1024))

	// Download first 1KB to verify content
	buf := make([]byte, 1024)
	n, err := remoteFile.Read(buf)
	if err != nil && err != io.EOF {
		fmt.Printf("\n❌ FAILED to read file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("   First %d bytes of content:\n", n)
	fmt.Println("   " + strings.Repeat("-", 60))
	fmt.Printf("   %s...\n", string(buf[:min(n, 200)]))
	fmt.Println("   " + strings.Repeat("-", 60))

	fmt.Println("\n✅ VERIFICATION COMPLETE: SFTP download works correctly!")
	fmt.Println("   The fix (keeping segment prefix in path) is correct.")
	os.Exit(0)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
