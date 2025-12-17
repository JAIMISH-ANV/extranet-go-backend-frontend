package main

import (
	"fmt"
	"log"
	"os"
	"path"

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

	// Get working directory
	wd, err := client.Getwd()
	if err != nil {
		log.Printf("Failed to get working directory: %v", err)
	} else {
		fmt.Printf("Current working directory: %s\n", wd)
	}

	// Directories to explore
	dirsToExplore := []string{
		".",
		"CURRENCY",
		"FNO",
		"EQ",
	}

	for _, dir := range dirsToExplore {
		fmt.Printf("\n=== Listing '%s' ===\n", dir)
		files, err := client.ReadDir(dir)
		if err != nil {
			fmt.Printf("  ERROR: %v\n", err)
			continue
		}
		for i, f := range files {
			if i >= 20 {
				fmt.Printf("  ... and %d more items\n", len(files)-20)
				break
			}
			fileType := "file"
			if f.IsDir() {
				fileType = "DIR "
			}
			fmt.Printf("  [%s] %s (size: %d)\n", fileType, f.Name(), f.Size())
		}
	}

	// Search for Common folder recursively
	fmt.Println("\n=== Searching for 'Common' or 'BSE' related directories ===")
	searchDirs := []string{"CURRENCY", "FNO", "EQ"}
	for _, dir := range searchDirs {
		files, err := client.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() {
				subPath := path.Join(dir, f.Name())
				fmt.Printf("  Checking: %s\n", subPath)
				subFiles, err := client.ReadDir(subPath)
				if err != nil {
					continue
				}
				for _, sf := range subFiles {
					if sf.IsDir() {
						fmt.Printf("    - %s/%s\n", subPath, sf.Name())
					}
				}
			}
		}
	}

	// List files in a sample folder that might contain the date structure
	fmt.Println("\n=== Looking for date folders (DEC-2025 pattern) ===")
	testPaths := []string{
		"CURRENCY/DEC-2025",
		"FNO/DEC-2025",
		"EQ/DEC-2025",
		"CURRENCY/DEC-2025/16-12-2025",
		"FNO/DEC-2025/16-12-2025",
		"EQ/DEC-2025/16-12-2025",
	}

	for _, testPath := range testPaths {
		files, err := client.ReadDir(testPath)
		if err == nil {
			fmt.Printf("\n  FOUND: %s (%d items)\n", testPath, len(files))
			for i, f := range files {
				if i >= 10 {
					fmt.Printf("    ... and %d more\n", len(files)-10)
					break
				}
				fileType := "file"
				if f.IsDir() {
					fileType = "DIR "
				}
				fmt.Printf("    [%s] %s\n", fileType, f.Name())
			}
		}
	}

	fmt.Println("\n=== EXPLORATION COMPLETE ===")
	os.Exit(0)
}
