package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"extranet-go/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.Logger)
	defer log.Sync()

	repo := repository.NewSFTPRepository(cfg, log)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	p := "EQ/Transaction/DEC-2025/17-12-2025"
	fmt.Printf("Listing path: %s\n", p)
	files, err := repo.ListFiles(ctx, p)
	if err != nil {
		fmt.Printf("ListFiles error: %v\n", err)
		os.Exit(1)
	}

	for i, f := range files {
		if i >= 10 {
			break
		}
		fmt.Printf("- %v\n", f)
	}

	// Try download a known file if present
	if len(files) > 0 {
		first := files[0].(map[string]interface{})
		name := first["name"].(string)
		fmt.Printf("Attempting download of: %s\n", name)
		os.MkdirAll("downloads", 0755)
		outPath := filepath.Join("downloads", name)
		out, err := os.Create(outPath)
		if err != nil {
			fmt.Printf("Failed to create local file: %v\n", err)
			os.Exit(1)
		}
		defer out.Close()

		err = repo.DownloadFile(ctx, p, name, out)
		if err != nil {
			fmt.Printf("DownloadFile error: %v\n", err)
			os.Exit(1)
		}
		io.Copy(os.Stdout, out)
		fmt.Printf("\nDownloaded to %s\n", outPath)
	} else {
		fmt.Println("No files found to download")
	}
}
