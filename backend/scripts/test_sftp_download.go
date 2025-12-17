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

	// Test path
	testPath := "Common/DEC-2025/16-12-2025"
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

	// Get working directory
	wd, err := client.Getwd()
	if err != nil {
		log.Printf("Failed to get working directory: %v", err)
	} else {
		fmt.Printf("Current working directory: %s\n", wd)
	}

	// List root directory to see what's available
	fmt.Println("\n=== Listing root directory ===")
	rootFiles, err := client.ReadDir(".")
	if err != nil {
		log.Printf("Failed to list root directory: %v", err)
	} else {
		for _, f := range rootFiles {
			fileType := "file"
			if f.IsDir() {
				fileType = "folder"
			}
			fmt.Printf("  [%s] %s\n", fileType, f.Name())
		}
	}

	// Check if "Common" directory exists
	commonPath := "Common"
	fmt.Printf("\n=== Checking if '%s' exists ===\n", commonPath)
	commonFiles, err := client.ReadDir(commonPath)
	if err != nil {
		fmt.Printf("Cannot access '%s': %v\n", commonPath, err)
	} else {
		fmt.Printf("'%s' directory found with %d items\n", commonPath, len(commonFiles))
		for i, f := range commonFiles {
			if i >= 10 {
				fmt.Printf("  ... and %d more files\n", len(commonFiles)-10)
				break
			}
			fileType := "file"
			if f.IsDir() {
				fileType = "folder"
			}
			fmt.Printf("  [%s] %s\n", fileType, f.Name())
		}
	}

	// Check the full test path
	fmt.Printf("\n=== Checking test path: '%s' ===\n", testPath)
	
	// Normalize path
	posixPath := strings.ReplaceAll(testPath, "\\", "/")
	posixPath = path.Clean(posixPath)
	fmt.Printf("Normalized path: %s\n", posixPath)

	testFiles, err := client.ReadDir(posixPath)
	if err != nil {
		fmt.Printf("Cannot access '%s': %v\n", posixPath, err)
	} else {
		fmt.Printf("'%s' directory found with %d files:\n", posixPath, len(testFiles))
		fileFound := false
		for _, f := range testFiles {
			fileType := "file"
			if f.IsDir() {
				fileType = "folder"
			}
			if f.Name() == testFileName {
				fileFound = true
				fmt.Printf("  >>> [%s] %s (SIZE: %d bytes) <<< TARGET FILE FOUND!\n", fileType, f.Name(), f.Size())
			} else {
				fmt.Printf("  [%s] %s\n", fileType, f.Name())
			}
		}
		if !fileFound {
			fmt.Printf("\n>>> WARNING: File '%s' NOT FOUND in directory! <<<\n", testFileName)
		}
	}

	// Try to open the file
	fullPath := path.Join(posixPath, testFileName)
	fmt.Printf("\n=== Attempting to open file: '%s' ===\n", fullPath)
	
	file, err := client.Open(fullPath)
	if err != nil {
		fmt.Printf("FAILED to open file: %v\n", err)
		
		// Try alternative paths
		fmt.Println("\n=== Trying alternative paths ===")
		alternatePaths := []string{
			"/" + fullPath,
			"./" + fullPath,
			fullPath,
		}
		for _, altPath := range alternatePaths {
			fmt.Printf("Trying: %s ... ", altPath)
			f, err := client.Open(altPath)
			if err != nil {
				fmt.Printf("FAILED: %v\n", err)
			} else {
				fmt.Printf("SUCCESS!\n")
				f.Close()
				break
			}
		}
	} else {
		stat, _ := file.Stat()
		fmt.Printf("SUCCESS! File size: %d bytes\n", stat.Size())
		file.Close()
	}

	// Also try with the zip file mentioned in the request
	zipFileName := "BSERISK20251216-01.zip"
	zipFullPath := path.Join(posixPath, zipFileName)
	fmt.Printf("\n=== Attempting to open zip file: '%s' ===\n", zipFullPath)
	
	zipFile, err := client.Open(zipFullPath)
	if err != nil {
		fmt.Printf("FAILED to open file: %v\n", err)
	} else {
		stat, _ := zipFile.Stat()
		fmt.Printf("SUCCESS! File size: %d bytes\n", stat.Size())
		zipFile.Close()
	}

	fmt.Println("\n=== TEST COMPLETE ===")
	os.Exit(0)
}
