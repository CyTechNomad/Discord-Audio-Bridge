// Package config handles loading and validating application configuration.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"go.yaml.in/yaml/v3"
)

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port      int    `yaml:"port"`
	StaticDir string `yaml:"static_dir"`
}

// WebRTCConfig holds WebRTC settings.
type WebRTCConfig struct {
	STUNServers []string `yaml:"stun_servers"`
}

// DiscordConfig holds Discord-specific settings.
type DiscordConfig struct {
	StabilizationDelay int `yaml:"stabilization_delay_ms"`
}

// AppConfig holds settings loaded from config.yaml.
type AppConfig struct {
	Server  ServerConfig  `yaml:"server"`
	WebRTC  WebRTCConfig  `yaml:"webrtc"`
	Discord DiscordConfig `yaml:"discord"`
}

// Config holds the application configuration loaded from environment variables.
type Config struct {
	DiscordBotToken  string
	DiscordGuildID   string
	DiscordChannelID string
	YouTubeAPIKey    string
	App              AppConfig
}

// DefaultAppConfig returns the default application configuration.
func DefaultAppConfig() AppConfig {
	return AppConfig{
		Server: ServerConfig{
			Port:      8080,
			StaticDir: "./static",
		},
		WebRTC: WebRTCConfig{
			STUNServers: []string{"stun:stun.l.google.com:19302"},
		},
		Discord: DiscordConfig{
			StabilizationDelay: 2000, // 2 seconds default
		},
	}
}

// Placeholder that indicates unconfigured bot token
const botTokenPlaceholder = "your_discord_bot_token"

// LoadAppConfig loads application settings from a YAML config file.
// If the file doesn't exist, it returns the default configuration.
func LoadAppConfig(path string) (AppConfig, error) {
	cfg := DefaultAppConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // Use defaults if no config file
		}
		return cfg, fmt.Errorf("reading config file: %w", err)
	}

	// Parse into a temporary struct to detect which fields were actually set
	var fileCfg AppConfig
	if err := yaml.Unmarshal(data, &fileCfg); err != nil {
		return cfg, fmt.Errorf("parsing config file: %w", err)
	}

	// Merge file config with defaults (file values take precedence when non-zero)
	if fileCfg.Server.Port != 0 {
		cfg.Server.Port = fileCfg.Server.Port
	}
	if fileCfg.Server.StaticDir != "" {
		cfg.Server.StaticDir = filepath.Clean(fileCfg.Server.StaticDir)
	}
	if len(fileCfg.WebRTC.STUNServers) > 0 {
		cfg.WebRTC.STUNServers = fileCfg.WebRTC.STUNServers
	}
	if fileCfg.Discord.StabilizationDelay != 0 {
		cfg.Discord.StabilizationDelay = fileCfg.Discord.StabilizationDelay
	}

	return cfg, nil
}

// Load loads configuration from .env file and environment variables.
// Returns the config and any warning message (e.g., if .env file not found).
func Load() (*Config, string) {
	var warning string
	if err := godotenv.Load(); err != nil {
		warning = fmt.Sprintf("Warning: Error loading .env file: %v", err)
	}

	// Load app config from YAML
	appCfg, err := LoadAppConfig("config.yaml")
	if err != nil {
		if warning != "" {
			warning += "\n"
		}
		warning += fmt.Sprintf("Warning: Error loading config.yaml: %v", err)
	}

	return &Config{
		DiscordBotToken:  os.Getenv("DISCORD_BOT_TOKEN"),
		DiscordGuildID:   os.Getenv("DISCORD_GUILD_ID"),
		DiscordChannelID: os.Getenv("DISCORD_CHANNEL_ID"),
		YouTubeAPIKey:    os.Getenv("YOUTUBE_API_KEY"),
		App:              appCfg,
	}, warning
}

// Validate checks that all required configuration values are present and not placeholders.
// Returns a list of missing or invalid variable names.
func (c *Config) Validate() []string {
	var missing []string

	if c.DiscordBotToken == "" || c.DiscordBotToken == botTokenPlaceholder {
		missing = append(missing, "DISCORD_BOT_TOKEN")
	}
	// DISCORD_GUILD_ID and DISCORD_CHANNEL_ID are optional
	// Users can select them dynamically via the web UI

	return missing
}

// IsValid returns true if the configuration has all required values.
func (c *Config) IsValid() bool {
	return len(c.Validate()) == 0
}

// ServerAddr returns the server address in :port format.
func (c *Config) ServerAddr() string {
	return fmt.Sprintf(":%d", c.App.Server.Port)
}
