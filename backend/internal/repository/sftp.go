package repository

import (
	"context"
	"extranet-go/internal/config"
	"extranet-go/internal/pkg/logger"
	"fmt"
	"io"
	pathpkg "path"
	"strings"
	"sync"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type sftpRepository struct {
	config   *config.Config
	logger   *logger.Logger
	connPool *sftpPool
}

type sftpPool struct {
	mu      sync.RWMutex
	clients []*sftp.Client
	config  *config.Config
}

func NewSFTPRepository(cfg *config.Config, log *logger.Logger) SFTPRepository {
	pool := &sftpPool{
		clients: make([]*sftp.Client, 0, cfg.SFTP.MaxConns),
		config:  cfg,
	}

	return &sftpRepository{
		config:   cfg,
		logger:   log,
		connPool: pool,
	}
}

func (p *sftpPool) getClient(ctx context.Context) (*sftp.Client, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Reuse existing client if available
	if len(p.clients) > 0 {
		client := p.clients[len(p.clients)-1]
		p.clients = p.clients[:len(p.clients)-1]
		return client, nil
	}

	// Create new client
	return p.createClient()
}

func (p *sftpPool) putClient(client *sftp.Client) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.clients) < p.config.SFTP.MaxConns {
		p.clients = append(p.clients, client)
	} else {
		client.Close()
	}
}

func (p *sftpPool) createClient() (*sftp.Client, error) {
	// SSH client configuration
	config := &ssh.ClientConfig{
		User: p.config.SFTP.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(p.config.SFTP.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // In production, use proper host key verification
		Timeout:         p.config.SFTP.Timeout,
	}

	// Connect to SSH server
	addr := fmt.Sprintf("%s:%d", p.config.SFTP.Host, p.config.SFTP.Port)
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

	return client, nil
}

func (r *sftpRepository) ListFiles(ctx context.Context, path string) ([]interface{}, error) {
	// Handle empty path as root directory
	if path == "" {
		path = "."
	}

	// Normalize incoming path to POSIX-style and clean it
	posixPath := strings.ReplaceAll(path, "\\", "/")
	posixPath = pathpkg.Clean(posixPath)

	r.logger.Infow("SFTP ListFiles request", "requested_path", path, "posix_path", posixPath)

	client, err := r.connPool.getClient(ctx)
	if err != nil {
		return nil, err
	}
	defer r.connPool.putClient(client)

	files, err := client.ReadDir(posixPath)
	if err != nil {
		r.logger.Errorw("SFTP ReadDir failed, will retry with new client", "path", posixPath, "error", err)
		// If connection failed, try with new client
		client.Close()
		client, err = r.connPool.createClient()
		if err != nil {
			r.logger.Errorw("SFTP createClient failed during retry", "error", err)
			return nil, err
		}
		files, err = client.ReadDir(posixPath)
		if err != nil {
			r.logger.Errorw("SFTP ReadDir retry failed", "path", posixPath, "error", err)
			return nil, err
		}
	}

	result := make([]interface{}, 0, len(files))
	for _, file := range files {
		fileType := "file"
		if file.IsDir() {
			fileType = "folder"
		}

		result = append(result, map[string]interface{}{
			"name":        file.Name(),
			"type":        fileType,
			"is_download": false,
		})
	}

	return result, nil
}

func (r *sftpRepository) DownloadFile(ctx context.Context, path, fileName string, writer io.Writer) error {
	client, err := r.connPool.getClient(ctx)
	if err != nil {
		return err
	}
	defer r.connPool.putClient(client)
	// Normalize path and build remote file path using POSIX join
	posixPath := strings.ReplaceAll(path, "\\", "/")
	posixPath = pathpkg.Clean(posixPath)
	// If path is "." or empty, Join will return fileName
	fullPath := pathpkg.Join(posixPath, fileName)

	r.logger.Infow("SFTP DownloadFile request", "requested_path", path, "posix_path", posixPath, "full_path", fullPath, "file", fileName)

	remoteFile, err := client.Open(fullPath)
	if err != nil {
		r.logger.Errorw("SFTP Open failed, will retry with new client", "full_path", fullPath, "error", err)
		// Retry with new connection if failed
		client.Close()
		client, err = r.connPool.createClient()
		if err != nil {
			r.logger.Errorw("SFTP createClient failed during retry", "error", err)
			return err
		}
		remoteFile, err = client.Open(fullPath)
		if err != nil {
			r.logger.Errorw("SFTP Open retry failed", "full_path", fullPath, "error", err)
			return err
		}
	}
	defer remoteFile.Close()

	// Stream file content to writer
	_, err = io.Copy(writer, remoteFile)
	return err
}
