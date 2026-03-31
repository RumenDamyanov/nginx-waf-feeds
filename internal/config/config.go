package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration.
type Config struct {
	General GeneralConfig `yaml:"general"`
	Server  ServerConfig  `yaml:"server"`
	Feeds   []FeedConfig  `yaml:"feeds"`
}

// GeneralConfig holds global settings.
type GeneralConfig struct {
	ListsDir      string `yaml:"lists_dir"`
	ReloadCommand string `yaml:"reload_command"`
	LogLevel      string `yaml:"log_level"`
	LogFormat     string `yaml:"log_format"`
}

// ServerConfig holds the health/metrics server settings.
type ServerConfig struct {
	Listen  string `yaml:"listen"`
	Enabled bool   `yaml:"enabled"`
}

// FeedConfig defines a single feed source.
type FeedConfig struct {
	Name     string   `yaml:"name"`
	URL      string   `yaml:"url"`
	Output   string   `yaml:"output"`
	Schedule string   `yaml:"schedule"`
	Parser   string   `yaml:"parser"`
	Append   bool     `yaml:"append"`
	Tags     []string `yaml:"tags"`
}

// Load reads and parses the configuration file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	// Expand environment variables in config
	expanded := os.ExpandEnv(string(data))

	cfg := &Config{
		General: GeneralConfig{
			ListsDir:  "/etc/nginx/waf-lists",
			LogLevel:  "info",
			LogFormat: "text",
		},
		Server: ServerConfig{
			Listen: ":9101",
		},
	}

	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

// Validate checks the configuration for errors.
func (c *Config) Validate() error {
	if c.General.ListsDir == "" {
		return fmt.Errorf("general.lists_dir is required")
	}

	if len(c.Feeds) == 0 {
		return fmt.Errorf("at least one feed must be configured")
	}

	seen := make(map[string]bool)
	for i, f := range c.Feeds {
		if f.Name == "" {
			return fmt.Errorf("feed[%d]: name is required", i)
		}
		if seen[f.Name] {
			return fmt.Errorf("feed[%d]: duplicate name %q", i, f.Name)
		}
		seen[f.Name] = true

		if f.URL == "" {
			return fmt.Errorf("feed %q: url is required", f.Name)
		}
		if !strings.HasPrefix(f.URL, "http://") && !strings.HasPrefix(f.URL, "https://") {
			return fmt.Errorf("feed %q: url must be http:// or https://", f.Name)
		}
		if f.Output == "" {
			return fmt.Errorf("feed %q: output is required", f.Name)
		}
		if f.Schedule == "" {
			return fmt.Errorf("feed %q: schedule is required", f.Name)
		}
	}

	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[strings.ToLower(c.General.LogLevel)] {
		return fmt.Errorf("general.log_level must be one of: debug, info, warn, error")
	}

	return nil
}
