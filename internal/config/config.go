package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	BitbucketUsername string
	BitbucketAPIToken string
	BitbucketDefaultWorkspace string
	Transport                 string
	HTTPPort                  string
}

func Load() *Config {
	godotenv.Load()

	cfg := &Config{
		BitbucketUsername:         os.Getenv("BITBUCKET_USERNAME"),
		BitbucketAPIToken:        os.Getenv("BITBUCKET_API_TOKEN"),
		BitbucketDefaultWorkspace: os.Getenv("BITBUCKET_DEFAULT_WORKSPACE"),
		Transport:                 os.Getenv("MCP_TRANSPORT"),
		HTTPPort:                  os.Getenv("MCP_HTTP_PORT"),
	}

	if cfg.Transport == "" {
		cfg.Transport = "stdio"
	}
	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8080"
	}
	return cfg
}
