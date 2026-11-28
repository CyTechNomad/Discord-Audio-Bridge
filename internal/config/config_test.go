package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected []string
	}{
		{
			name: "all valid",
			config: Config{
				DiscordBotToken:  "valid_token",
				DiscordGuildID:   "123456789",
				DiscordChannelID: "987654321",
			},
			expected: []string{},
		},
		{
			name: "all empty",
			config: Config{
				DiscordBotToken:  "",
				DiscordGuildID:   "",
				DiscordChannelID: "",
			},
			expected: []string{"DISCORD_BOT_TOKEN", "DISCORD_GUILD_ID", "DISCORD_CHANNEL_ID"},
		},
		{
			name: "all placeholders",
			config: Config{
				DiscordBotToken:  "your_discord_bot_token",
				DiscordGuildID:   "your_discord_guild_id",
				DiscordChannelID: "your_discord_channel_id",
			},
			expected: []string{"DISCORD_BOT_TOKEN", "DISCORD_GUILD_ID", "DISCORD_CHANNEL_ID"},
		},
		{
			name: "partial valid",
			config: Config{
				DiscordBotToken:  "valid_token",
				DiscordGuildID:   "",
				DiscordChannelID: "your_discord_channel_id",
			},
			expected: []string{"DISCORD_GUILD_ID", "DISCORD_CHANNEL_ID"},
		},
		{
			name: "token placeholder only",
			config: Config{
				DiscordBotToken:  "your_discord_bot_token",
				DiscordGuildID:   "123456789",
				DiscordChannelID: "987654321",
			},
			expected: []string{"DISCORD_BOT_TOKEN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			missing := tt.config.Validate()

			if len(missing) != len(tt.expected) {
				t.Errorf("Validate() returned %d missing vars, expected %d", len(missing), len(tt.expected))
				t.Errorf("Got: %v, Expected: %v", missing, tt.expected)
				return
			}

			for i, v := range missing {
				if v != tt.expected[i] {
					t.Errorf("Validate()[%d] = %s, expected %s", i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestConfig_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected bool
	}{
		{
			name: "valid config",
			config: Config{
				DiscordBotToken:  "valid_token",
				DiscordGuildID:   "123456789",
				DiscordChannelID: "987654321",
			},
			expected: true,
		},
		{
			name: "invalid config - empty",
			config: Config{
				DiscordBotToken:  "",
				DiscordGuildID:   "123456789",
				DiscordChannelID: "987654321",
			},
			expected: false,
		},
		{
			name: "invalid config - placeholder",
			config: Config{
				DiscordBotToken:  "your_discord_bot_token",
				DiscordGuildID:   "123456789",
				DiscordChannelID: "987654321",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.config.IsValid(); got != tt.expected {
				t.Errorf("IsValid() = %v, expected %v", got, tt.expected)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	// Save original env vars
	origToken := os.Getenv("DISCORD_BOT_TOKEN")
	origGuild := os.Getenv("DISCORD_GUILD_ID")
	origChannel := os.Getenv("DISCORD_CHANNEL_ID")
	origYT := os.Getenv("YOUTUBE_API_KEY")

	defer func() {
		// Restore original env vars
		os.Setenv("DISCORD_BOT_TOKEN", origToken)
		os.Setenv("DISCORD_GUILD_ID", origGuild)
		os.Setenv("DISCORD_CHANNEL_ID", origChannel)
		os.Setenv("YOUTUBE_API_KEY", origYT)
	}()

	// Set test env vars
	os.Setenv("DISCORD_BOT_TOKEN", "test_token")
	os.Setenv("DISCORD_GUILD_ID", "test_guild")
	os.Setenv("DISCORD_CHANNEL_ID", "test_channel")
	os.Setenv("YOUTUBE_API_KEY", "test_yt_key")

	cfg, _ := Load()

	if cfg.DiscordBotToken != "test_token" {
		t.Errorf("DiscordBotToken = %s, expected test_token", cfg.DiscordBotToken)
	}
	if cfg.DiscordGuildID != "test_guild" {
		t.Errorf("DiscordGuildID = %s, expected test_guild", cfg.DiscordGuildID)
	}
	if cfg.DiscordChannelID != "test_channel" {
		t.Errorf("DiscordChannelID = %s, expected test_channel", cfg.DiscordChannelID)
	}
	if cfg.YouTubeAPIKey != "test_yt_key" {
		t.Errorf("YouTubeAPIKey = %s, expected test_yt_key", cfg.YouTubeAPIKey)
	}
}

func TestDefaultAppConfig(t *testing.T) {
	cfg := DefaultAppConfig()

	if cfg.Server.Port != 8080 {
		t.Errorf("Default port = %d, expected 8080", cfg.Server.Port)
	}
	if cfg.Server.StaticDir != "./static" {
		t.Errorf("Default static_dir = %s, expected ./static", cfg.Server.StaticDir)
	}
	if len(cfg.WebRTC.STUNServers) != 1 || cfg.WebRTC.STUNServers[0] != "stun:stun.l.google.com:19302" {
		t.Errorf("Default stun_servers = %v, expected [stun:stun.l.google.com:19302]", cfg.WebRTC.STUNServers)
	}
}

func TestLoadAppConfig_FileNotFound(t *testing.T) {
	cfg, err := LoadAppConfig("nonexistent.yaml")
	if err != nil {
		t.Errorf("LoadAppConfig should not return error for missing file, got: %v", err)
	}

	// Should return defaults
	if cfg.Server.Port != 8080 {
		t.Errorf("Port = %d, expected default 8080", cfg.Server.Port)
	}
}

func TestLoadAppConfig_ValidFile(t *testing.T) {
	// Create a temp config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `
server:
  port: 9000
  static_dir: "/custom/static"
webrtc:
  stun_servers:
    - "stun:stun1.example.com:3478"
    - "stun:stun2.example.com:3478"
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	cfg, err := LoadAppConfig(configPath)
	if err != nil {
		t.Fatalf("LoadAppConfig returned error: %v", err)
	}

	if cfg.Server.Port != 9000 {
		t.Errorf("Port = %d, expected 9000", cfg.Server.Port)
	}
	if cfg.Server.StaticDir != "/custom/static" {
		t.Errorf("StaticDir = %s, expected /custom/static", cfg.Server.StaticDir)
	}
	if len(cfg.WebRTC.STUNServers) != 2 {
		t.Errorf("STUNServers count = %d, expected 2", len(cfg.WebRTC.STUNServers))
	}
	if cfg.WebRTC.STUNServers[0] != "stun:stun1.example.com:3478" {
		t.Errorf("STUNServers[0] = %s, expected stun:stun1.example.com:3478", cfg.WebRTC.STUNServers[0])
	}
}

func TestLoadAppConfig_PartialConfig(t *testing.T) {
	// Create a temp config file with only port
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `
server:
  port: 3000
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	cfg, err := LoadAppConfig(configPath)
	if err != nil {
		t.Fatalf("LoadAppConfig returned error: %v", err)
	}

	// Custom value
	if cfg.Server.Port != 3000 {
		t.Errorf("Port = %d, expected 3000", cfg.Server.Port)
	}

	// Should keep defaults for unspecified values
	if cfg.Server.StaticDir != "./static" {
		t.Errorf("StaticDir = %s, expected default ./static", cfg.Server.StaticDir)
	}
	if len(cfg.WebRTC.STUNServers) != 1 {
		t.Errorf("STUNServers count = %d, expected default 1", len(cfg.WebRTC.STUNServers))
	}
}

func TestLoadAppConfig_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	invalidContent := `
server:
  port: "not a number"
  invalid yaml here
`
	if err := os.WriteFile(configPath, []byte(invalidContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	_, err := LoadAppConfig(configPath)
	if err == nil {
		t.Error("LoadAppConfig should return error for invalid YAML")
	}
}

func TestConfig_ServerAddr(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			Server: ServerConfig{
				Port: 9090,
			},
		},
	}

	if addr := cfg.ServerAddr(); addr != ":9090" {
		t.Errorf("ServerAddr() = %s, expected :9090", addr)
	}
}
