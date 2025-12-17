package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"extranet-go/internal/config"
	"strconv"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// SFTP configuration (defaults can be overridden by config file or environment)
var (
	SFTP_HOST     = "43.228.178.14"
	SFTP_PORT     = 3313
	SFTP_USERNAME = "aspl6405"
	SFTP_PASSWORD = "Arham@#2025"
)

// Colors for terminal output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

type SFTPClient struct {
	client *sftp.Client
	conn   *ssh.Client
}

func main() {
	// Try to load backend config to pick SFTP defaults (if available)
	if cfg, err := config.Load(); err == nil {
		// Use config values as defaults
		if cfg.SFTP.Host != "" {
			SFTP_HOST = cfg.SFTP.Host
		}
		if cfg.SFTP.Port != 0 {
			SFTP_PORT = cfg.SFTP.Port
		}
		if cfg.SFTP.Username != "" {
			SFTP_USERNAME = cfg.SFTP.Username
		}
		if cfg.SFTP.Password != "" {
			SFTP_PASSWORD = cfg.SFTP.Password
		}
	}

	// Allow environment variables to override
	if h := os.Getenv("SFTP_HOST"); h != "" {
		SFTP_HOST = h
	}
	if p := os.Getenv("SFTP_PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			SFTP_PORT = v
		}
	}
	if u := os.Getenv("SFTP_USERNAME"); u != "" {
		SFTP_USERNAME = u
	}
	if pw := os.Getenv("SFTP_PASSWORD"); pw != "" {
		SFTP_PASSWORD = pw
	}

	fmt.Println(ColorCyan + "╔════════════════════════════════════════════════════════╗" + ColorReset)
	fmt.Println(ColorCyan + "║     BSE SFTP Connection Test - Go Implementation      ║" + ColorReset)
	fmt.Println(ColorCyan + "╚════════════════════════════════════════════════════════╝" + ColorReset)
	fmt.Println()

	// Step 1: Test connection
	fmt.Println(ColorYellow + "📡 Step 1: Testing SFTP Connection..." + ColorReset)
	sftpClient, err := connectSFTP()
	if err != nil {
		fmt.Printf(ColorRed+"❌ Failed to connect: %v\n"+ColorReset, err)
		os.Exit(1)
	}
	defer sftpClient.Close()
	fmt.Println(ColorGreen + "✅ Successfully connected to BSE SFTP server!" + ColorReset)
	fmt.Println()

	// Step 2: List root directory
	fmt.Println(ColorYellow + "📂 Step 2: Listing root directory..." + ColorReset)
	err = listDirectory(sftpClient, ".")
	if err != nil {
		fmt.Printf(ColorRed+"❌ Failed to list directory: %v\n"+ColorReset, err)
	}
	fmt.Println()

	// Step 3: Interactive browser
	fmt.Println(ColorYellow + "🔍 Step 3: Starting Interactive SFTP Browser..." + ColorReset)
	fmt.Println(ColorBlue + "Commands: ls [path], cd <path>, get <file>, pwd, quit" + ColorReset)
	fmt.Println()
	currentPath := "."
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(ColorGreen + "sftp> " + ColorReset)
		command, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println()
				break
			}
			fmt.Printf(ColorRed+"Error reading input: %v\n"+ColorReset, err)
			continue
		}

		command = strings.TrimSpace(command)
		if command == "" {
			continue
		}

		parts := strings.Fields(command)
		cmd := parts[0]
		args := parts[1:]

		switch cmd {
		case "ls", "dir":
			path := currentPath
			if len(args) > 0 {
				path = args[0]
			}
			err := listDirectory(sftpClient, path)
			if err != nil {
				fmt.Printf(ColorRed+"Error: %v\n"+ColorReset, err)
			}

		case "cd":
			if len(args) == 0 {
				fmt.Println(ColorRed + "Usage: cd <path>" + ColorReset)
				continue
			}
			newPath := args[0]
			// Support relative paths by joining with currentPath (use POSIX path semantics)
			candidate := newPath
			if !strings.HasPrefix(newPath, "/") {
				candidate = path.Join(currentPath, newPath)
			}
			// Test if directory exists
			_, err := sftpClient.client.ReadDir(candidate)
			if err != nil {
				fmt.Printf(ColorRed+"Error: %v\n"+ColorReset, err)
				continue
			}
			currentPath = candidate
			fmt.Printf(ColorGreen+"Changed directory to: %s\n"+ColorReset, currentPath)

		case "pwd":
			fmt.Printf(ColorCyan+"Current directory: %s\n"+ColorReset, currentPath)

		case "get", "download":
			if len(args) == 0 {
				fmt.Println(ColorRed + "Usage: get <filename>" + ColorReset)
				continue
			}
			filename := args[0]
			// Build remote path using POSIX-style join (SFTP server expects '/').
			fullPath := path.Join(currentPath, filename)
			err := downloadFile(sftpClient, fullPath, filename)
			if err != nil {
				fmt.Printf(ColorRed+"Error downloading file: %v\n"+ColorReset, err)
			}

		case "tree":
			depth := 2
			if len(args) > 0 {
				fmt.Sscanf(args[0], "%d", &depth)
			}
			printTree(sftpClient, currentPath, "", depth, 0)

		case "info":
			if len(args) == 0 {
				fmt.Println(ColorRed + "Usage: info <file/folder>" + ColorReset)
				continue
			}
			path := filepath.Join(currentPath, args[0])
			showFileInfo(sftpClient, path)

		case "help":
			showHelp()

		case "quit", "exit", "q":
			fmt.Println(ColorYellow + "👋 Goodbye!" + ColorReset)
			return

		default:
			fmt.Printf(ColorRed+"Unknown command: %s. Type 'help' for available commands.\n"+ColorReset, cmd)
		}
	}
}

func connectSFTP() (*SFTPClient, error) {
	// SSH client configuration
	config := &ssh.ClientConfig{
		User: SFTP_USERNAME,
		Auth: []ssh.AuthMethod{
			ssh.Password(SFTP_PASSWORD),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         30 * time.Second,
	}

	// Connect to SSH server
	addr := fmt.Sprintf("%s:%d", SFTP_HOST, SFTP_PORT)
	fmt.Printf(ColorBlue+"Connecting to %s...\n"+ColorReset, addr)

	conn, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("failed to dial SSH: %w", err)
	}

	// Create SFTP client
	client, err := sftp.NewClient(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}

	return &SFTPClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *SFTPClient) Close() {
	if c.client != nil {
		c.client.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}

func listDirectory(client *SFTPClient, path string) error {
	files, err := client.client.ReadDir(path)
	if err != nil {
		return err
	}

	if len(files) == 0 {
		fmt.Println(ColorYellow + "  (empty directory)" + ColorReset)
		return nil
	}

	fmt.Printf(ColorCyan+"Found %d items in '%s':\n"+ColorReset, len(files), path)
	fmt.Println(strings.Repeat("─", 80))
	fmt.Printf("%-50s %-15s %-15s\n", "Name", "Type", "Size")
	fmt.Println(strings.Repeat("─", 80))

	var folders, regularFiles []os.FileInfo
	for _, file := range files {
		if file.IsDir() {
			folders = append(folders, file)
		} else {
			regularFiles = append(regularFiles, file)
		}
	}

	// List folders first
	for _, file := range folders {
		fmt.Printf(ColorBlue+"📁 %-47s "+ColorReset+"%-15s %-15s\n",
			file.Name(), "Folder", "-")
	}

	// Then list files
	for _, file := range regularFiles {
		icon := getFileIcon(file.Name())
		size := formatSize(file.Size())
		fmt.Printf("%s %-47s "+ColorReset+"%-15s %-15s\n",
			icon, file.Name(), "File", size)
	}

	fmt.Println(strings.Repeat("─", 80))
	fmt.Printf(ColorGreen+"Total: %d folders, %d files\n"+ColorReset, len(folders), len(regularFiles))

	return nil
}

func downloadFile(client *SFTPClient, remotePath, localName string) error {
	fmt.Printf(ColorYellow+"📥 Downloading: %s...\n"+ColorReset, remotePath)

	// Open remote file
	remoteFile, err := client.client.Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file: %w", err)
	}
	defer remoteFile.Close()

	// Create local file
	localPath := filepath.Join("downloads", localName)
	os.MkdirAll("downloads", 0755)

	localFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer localFile.Close()

	// Copy content
	written, err := io.Copy(localFile, remoteFile)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	fmt.Printf(ColorGreen+"✅ Downloaded %s (%s) to %s\n"+ColorReset,
		localName, formatSize(written), localPath)

	return nil
}

func showFileInfo(client *SFTPClient, path string) error {
	info, err := client.client.Stat(path)
	if err != nil {
		return err
	}

	fmt.Println(ColorCyan + "═══════════════════════════════════════" + ColorReset)
	fmt.Printf(ColorGreen+"Name:     "+ColorReset+"%s\n", info.Name())
	fmt.Printf(ColorGreen+"Type:     "+ColorReset+"%s\n", getType(info))
	fmt.Printf(ColorGreen+"Size:     "+ColorReset+"%s (%d bytes)\n", formatSize(info.Size()), info.Size())
	fmt.Printf(ColorGreen+"Modified: "+ColorReset+"%s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	fmt.Printf(ColorGreen+"Mode:     "+ColorReset+"%s\n", info.Mode().String())
	fmt.Println(ColorCyan + "═══════════════════════════════════════" + ColorReset)

	return nil
}

func printTree(client *SFTPClient, path string, prefix string, maxDepth, currentDepth int) {
	if currentDepth >= maxDepth {
		return
	}

	files, err := client.client.ReadDir(path)
	if err != nil {
		fmt.Printf("%s└─ Error: %v\n", prefix, err)
		return
	}

	for i, file := range files {
		isLast := i == len(files)-1
		marker := "├─"
		childPrefix := prefix + "│  "
		if isLast {
			marker = "└─"
			childPrefix = prefix + "   "
		}

		icon := "📄"
		if file.IsDir() {
			icon = "📁"
		}

		fmt.Printf("%s%s %s %s\n", prefix, marker, icon, file.Name())

		if file.IsDir() {
			newPath := filepath.Join(path, file.Name())
			printTree(client, newPath, childPrefix, maxDepth, currentDepth+1)
		}
	}
}

func getType(info os.FileInfo) string {
	if info.IsDir() {
		return "Directory"
	}
	return "File"
}

func getFileIcon(filename string) string {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".csv"):
		return ColorGreen + "📊"
	case strings.HasSuffix(lower, ".txt"):
		return ColorWhite + "📝"
	case strings.HasSuffix(lower, ".zip"), strings.HasSuffix(lower, ".gz"), strings.HasSuffix(lower, ".7z"):
		return ColorYellow + "🗜️"
	case strings.HasSuffix(lower, ".pdf"):
		return ColorRed + "📕"
	case strings.HasSuffix(lower, ".xls"), strings.HasSuffix(lower, ".xlsx"):
		return ColorGreen + "📈"
	case strings.HasSuffix(lower, ".xml"):
		return ColorBlue + "⚙️"
	case strings.HasSuffix(lower, ".json"):
		return ColorCyan + "⚙️"
	case strings.HasSuffix(lower, ".dat"):
		return ColorPurple + "💾"
	default:
		return ColorWhite + "📄"
	}
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func showHelp() {
	fmt.Println(ColorCyan + "╔════════════════════════════════════════════════════════╗" + ColorReset)
	fmt.Println(ColorCyan + "║               Available Commands                       ║" + ColorReset)
	fmt.Println(ColorCyan + "╚════════════════════════════════════════════════════════╝" + ColorReset)
	fmt.Println(ColorGreen + "  ls [path]      " + ColorReset + "- List files in directory")
	fmt.Println(ColorGreen + "  cd <path>      " + ColorReset + "- Change directory")
	fmt.Println(ColorGreen + "  pwd            " + ColorReset + "- Print working directory")
	fmt.Println(ColorGreen + "  get <file>     " + ColorReset + "- Download a file")
	fmt.Println(ColorGreen + "  info <path>    " + ColorReset + "- Show file/folder information")
	fmt.Println(ColorGreen + "  tree [depth]   " + ColorReset + "- Show directory tree (default depth: 2)")
	fmt.Println(ColorGreen + "  help           " + ColorReset + "- Show this help message")
	fmt.Println(ColorGreen + "  quit/exit/q    " + ColorReset + "- Exit the program")
	fmt.Println()
}
