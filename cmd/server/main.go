package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hieubm/version-control-hub-mcp/internal/config"
	"github.com/hieubm/version-control-hub-mcp/internal/mcp"
	"github.com/hieubm/version-control-hub-mcp/internal/provider/bitbucket"
)

const (
	serverName    = "version-control-hub-mcp"
	serverVersion = "0.1.0"
)

func main() {
	cfg := config.Load()

	if cfg.BitbucketUsername == "" || cfg.BitbucketAPIToken == "" {
		log.Fatal("BITBUCKET_USERNAME and BITBUCKET_API_TOKEN are required. See .env.example.")
	}
	bbClient := bitbucket.NewClient(cfg.BitbucketUsername, cfg.BitbucketAPIToken, cfg.BitbucketDefaultWorkspace)

	// Create MCP server
	server := mcp.NewServer(serverName, serverVersion)
	bbProvider := bitbucket.NewProvider(bbClient)
	bbProvider.RegisterTools(server)

	// Context with cancellation on signal
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	// Start server based on transport mode
	switch cfg.Transport {
	case "http":
		if err := mcp.ServeHTTP(ctx, server, cfg.HTTPPort); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	default:
		if err := mcp.ServeStdio(ctx, server); err != nil {
			log.Fatalf("Stdio server error: %v", err)
		}
	}
}
