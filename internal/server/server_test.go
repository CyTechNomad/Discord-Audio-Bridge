package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CyTechNomad/PipeDream/internal/discord"
)

// mockDiscordConn implements a minimal discord connection for testing
type mockDiscordConn struct {
	connected   bool
	guildID     string
	channelID   string
	guilds      []discord.Guild
	channels    []discord.VoiceChannel
	joinErr     error
	disconnErr  error
}

func (m *mockDiscordConn) IsReady() bool {
	return m.connected
}

func (m *mockDiscordConn) GetVoiceStatus() discord.VoiceStatus {
	return discord.VoiceStatus{
		Connected: m.connected,
		GuildID:   m.guildID,
		ChannelID: m.channelID,
	}
}

func (m *mockDiscordConn) ListGuilds() ([]discord.Guild, error) {
	return m.guilds, nil
}

func (m *mockDiscordConn) ListVoiceChannels(guildID string) ([]discord.VoiceChannel, error) {
	return m.channels, nil
}

func (m *mockDiscordConn) Disconnect() error {
	m.connected = false
	return m.disconnErr
}

func (m *mockDiscordConn) JoinVoice(ctx context.Context, guildID, channelID string, maxRetries int) error {
	if m.joinErr != nil {
		return m.joinErr
	}
	m.connected = true
	m.guildID = guildID
	m.channelID = channelID
	return nil
}

func TestHandleVoiceStatus(t *testing.T) {
	mock := &mockDiscordConn{
		connected: true,
		guildID:   "123",
		channelID: "456",
	}

	srv := &Server{
		discordConn: &discord.Connection{},
	}
	// We can't easily inject mock, so test the response format instead
	_ = srv
	_ = mock

	// Test that endpoint exists and returns JSON
	req := httptest.NewRequest(http.MethodGet, "/api/voice/status", nil)
	w := httptest.NewRecorder()

	// Create a real connection to test with
	conn := &discord.Connection{}
	realSrv := &Server{discordConn: conn}
	realSrv.handleVoiceStatus(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", contentType)
	}

	var status discord.VoiceStatus
	if err := json.Unmarshal(w.Body.Bytes(), &status); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}
}

func TestHandleVoiceStatus_MethodNotAllowed(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodPost, "/api/voice/status", nil)
	w := httptest.NewRecorder()

	srv.handleVoiceStatus(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleVoiceDisconnect(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodPost, "/api/voice/disconnect", nil)
	w := httptest.NewRecorder()

	srv.handleVoiceDisconnect(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandleVoiceDisconnect_MethodNotAllowed(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodGet, "/api/voice/disconnect", nil)
	w := httptest.NewRecorder()

	srv.handleVoiceDisconnect(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleGuilds_MethodNotAllowed(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodPost, "/api/guilds", nil)
	w := httptest.NewRecorder()

	srv.handleGuilds(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleGuildChannels_MethodNotAllowed(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodPost, "/api/guilds/123/channels", nil)
	w := httptest.NewRecorder()

	srv.handleGuildChannels(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleGuildChannels_InvalidPath(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodGet, "/api/guilds/123/invalid", nil)
	w := httptest.NewRecorder()

	srv.handleGuildChannels(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleVoiceConnect_MethodNotAllowed(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodGet, "/api/voice/connect", nil)
	w := httptest.NewRecorder()

	srv.handleVoiceConnect(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleVoiceConnect_InvalidBody(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodPost, "/api/voice/connect", strings.NewReader("invalid json"))
	w := httptest.NewRecorder()

	srv.handleVoiceConnect(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleVoiceConnect_MissingFields(t *testing.T) {
	conn := &discord.Connection{}
	srv := &Server{discordConn: conn}

	req := httptest.NewRequest(http.MethodPost, "/api/voice/connect", strings.NewReader(`{"guild_id": "123"}`))
	w := httptest.NewRecorder()

	srv.handleVoiceConnect(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleYouTubeKey_NotConfigured(t *testing.T) {
	srv := &Server{youtubeAPIKey: ""}

	req := httptest.NewRequest(http.MethodGet, "/api/youtube-key", nil)
	w := httptest.NewRecorder()

	srv.handleYouTubeKey(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", w.Code)
	}
}

func TestHandleYouTubeKey_Configured(t *testing.T) {
	srv := &Server{youtubeAPIKey: "test-key"}

	req := httptest.NewRequest(http.MethodGet, "/api/youtube-key", nil)
	w := httptest.NewRecorder()

	srv.handleYouTubeKey(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}
	if resp["key"] != "test-key" {
		t.Errorf("Expected key 'test-key', got '%s'", resp["key"])
	}
}

func TestHandleShutdown_MethodNotAllowed(t *testing.T) {
	srv := &Server{}

	req := httptest.NewRequest(http.MethodGet, "/api/shutdown", nil)
	w := httptest.NewRecorder()

	srv.handleShutdown(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleShutdown_CallsShutdownFunc(t *testing.T) {
	called := false
	srv := &Server{
		shutdownFunc: func() { called = true },
	}

	req := httptest.NewRequest(http.MethodPost, "/api/shutdown", nil)
	w := httptest.NewRecorder()

	srv.handleShutdown(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Wait for the deferred shutdown
	time.Sleep(150 * time.Millisecond)

	if !called {
		t.Error("Expected shutdownFunc to be called")
	}
}

func TestNew(t *testing.T) {
	conn := &discord.Connection{}
	shutdownCalled := false
	srv := New(":8080", "./static", nil, conn, "yt-key", func() { shutdownCalled = true })

	if srv.addr != ":8080" {
		t.Errorf("Expected addr :8080, got %s", srv.addr)
	}
	if srv.staticDir != "./static" {
		t.Errorf("Expected staticDir ./static, got %s", srv.staticDir)
	}
	if srv.youtubeAPIKey != "yt-key" {
		t.Errorf("Expected youtubeAPIKey yt-key, got %s", srv.youtubeAPIKey)
	}
	if srv.discordConn != conn {
		t.Error("Expected discordConn to be set")
	}

	srv.shutdownFunc()
	if !shutdownCalled {
		t.Error("Expected shutdownFunc to be callable")
	}
}
