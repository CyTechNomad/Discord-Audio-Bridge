// Package server handles the HTTP server and WebSocket connections.
package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"github.com/CyTechNomad/PipeDream/internal/discord"
	appwebrtc "github.com/CyTechNomad/PipeDream/internal/webrtc"
)

// Server is the HTTP server that serves static files and handles WebRTC signaling.
type Server struct {
	addr          string
	staticDir     string
	webrtcHandler *appwebrtc.Handler
	discordConn   *discord.Connection
	youtubeAPIKey string
	httpServer    *http.Server
	upgrader      websocket.Upgrader
	shutdownFunc  func() // Function to trigger app shutdown
}

// New creates a new Server.
func New(addr, staticDir string, webrtcHandler *appwebrtc.Handler, discordConn *discord.Connection, youtubeAPIKey string, shutdownFunc func()) *Server {
	return &Server{
		addr:          addr,
		staticDir:     staticDir,
		webrtcHandler: webrtcHandler,
		discordConn:   discordConn,
		youtubeAPIKey: youtubeAPIKey,
		shutdownFunc:  shutdownFunc,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in development
			},
		},
	}
}

// Start starts the HTTP server.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// Serve static files
	mux.Handle("/", http.FileServer(http.Dir(s.staticDir)))

	// Handle WebRTC connections
	mux.HandleFunc("/rtc", s.handleRTC)

	// API endpoints
	mux.HandleFunc("/api/youtube-key", s.handleYouTubeKey)
	mux.HandleFunc("/api/guilds", s.handleGuilds)
	mux.HandleFunc("/api/guilds/", s.handleGuildChannels)
	mux.HandleFunc("/api/voice/connect", s.handleVoiceConnect)
	mux.HandleFunc("/api/voice/disconnect", s.handleVoiceDisconnect)
	mux.HandleFunc("/api/voice/status", s.handleVoiceStatus)
	mux.HandleFunc("/api/shutdown", s.handleShutdown)

	s.httpServer = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	// Start the server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		log.Println("Starting web server on", s.addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Wait for context cancellation or error
	select {
	case <-ctx.Done():
		return s.Shutdown()
	case err := <-errChan:
		return err
	}
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown() error {
	log.Println("Shutting down web server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.httpServer.Shutdown(shutdownCtx)
}

func (s *Server) handleRTC(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	s.webrtcHandler.HandleConnection(conn)
}

func (s *Server) handleYouTubeKey(w http.ResponseWriter, r *http.Request) {
	if s.youtubeAPIKey == "" {
		http.Error(w, "YouTube API key not configured", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"key": s.youtubeAPIKey})
}

func (s *Server) handleGuilds(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	guilds, err := s.discordConn.ListGuilds()
	if err != nil {
		log.Printf("Error listing guilds: %v", err)
		http.Error(w, "Failed to list guilds", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(guilds)
}

func (s *Server) handleGuildChannels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract guild ID from path: /api/guilds/{id}/channels
	path := strings.TrimPrefix(r.URL.Path, "/api/guilds/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[1] != "channels" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	guildID := parts[0]

	channels, err := s.discordConn.ListVoiceChannels(guildID)
	if err != nil {
		log.Printf("Error listing channels for guild %s: %v", guildID, err)
		http.Error(w, "Failed to list channels", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(channels)
}

func (s *Server) handleVoiceConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		GuildID   string `json:"guild_id"`
		ChannelID string `json:"channel_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.GuildID == "" || req.ChannelID == "" {
		http.Error(w, "guild_id and channel_id are required", http.StatusBadRequest)
		return
	}

	// Disconnect from current channel if connected
	if s.discordConn.IsReady() {
		if err := s.discordConn.Disconnect(); err != nil {
			log.Printf("Error disconnecting from previous channel: %v", err)
		}
	}

	// Join the new channel
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.discordConn.JoinVoice(ctx, req.GuildID, req.ChannelID, 3); err != nil {
		log.Printf("Error joining voice channel: %v", err)
		http.Error(w, "Failed to join voice channel", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.discordConn.GetVoiceStatus())
}

func (s *Server) handleVoiceDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := s.discordConn.Disconnect(); err != nil {
		log.Printf("Error disconnecting from voice: %v", err)
		http.Error(w, "Failed to disconnect", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (s *Server) handleVoiceStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.discordConn.GetVoiceStatus())
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("Shutdown requested via web UI")

	// Schedule shutdown after response is sent
	defer func() {
		if s.shutdownFunc != nil {
			// Small delay to ensure response is flushed
			time.AfterFunc(100*time.Millisecond, s.shutdownFunc)
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
