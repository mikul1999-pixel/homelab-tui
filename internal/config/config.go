package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	// API 
	APIURL         string
	APITimeout     time.Duration
	
	// UI 
	RefreshInterval time.Duration
	LogTailLines    int
	
	// Feature flags
	EnableAutoRefresh bool
	EnableMouseSupport bool
}

// Set defaults
func Default() *Config {
	return &Config{
		APIURL:             getEnvOrDefault("HOMELAB_API_URL", "http://localhost:3000/api"),
		APITimeout:         30 * time.Second,
		RefreshInterval:    5 * time.Second,
		LogTailLines:       100,
		EnableAutoRefresh:  false, // Manual refresh by default
		EnableMouseSupport: true,
	}
}

// Load config from env
func Load() (*Config, error) {
	cfg := Default()
	
	// Validate api url
	if cfg.APIURL == "" {
		return nil, fmt.Errorf("API URL cannot be empty")
	}
	
	return cfg, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *Config) SetAPIURL(url string) {
	c.APIURL = url
}

func (c *Config) ToggleAutoRefresh() {
	c.EnableAutoRefresh = !c.EnableAutoRefresh
}