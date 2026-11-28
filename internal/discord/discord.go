// Package discord handles Discord bot connections and voice channels.
package discord

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

// Connection manages the Discord bot session and voice connection.
type Connection struct {
	Session            *discordgo.Session
	VoiceConnection    *discordgo.VoiceConnection
	GuildID            string
	ChannelID          string
	stabilizationDelay time.Duration
	mu                 sync.RWMutex
}

// New creates a new Discord connection with the given bot token.
func New(token string, stabilizationDelayMs int) (*Connection, error) {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("error creating Discord session: %w", err)
	}

	session.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsGuildVoiceStates

	if err := session.Open(); err != nil {
		return nil, fmt.Errorf("error opening Discord connection: %w", err)
	}

	return &Connection{
		Session:            session,
		stabilizationDelay: time.Duration(stabilizationDelayMs) * time.Millisecond,
	}, nil
}

// JoinVoice joins a voice channel with retry logic.
func (c *Connection) JoinVoice(ctx context.Context, guildID, channelID string, maxRetries int) error {
	// Wait for Discord connection to stabilize
	if c.stabilizationDelay > 0 {
		time.Sleep(c.stabilizationDelay)
	}

	var vc *discordgo.VoiceConnection
	var err error

	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("Attempting to join voice channel (attempt %d/%d)", i+1, maxRetries)

		vc, err = c.Session.ChannelVoiceJoin(guildID, channelID, false, false)
		if err == nil {
			break
		}

		if i < maxRetries-1 {
			time.Sleep(time.Second)
		}
	}

	if err != nil {
		return fmt.Errorf("failed to join voice channel after %d attempts: %w", maxRetries, err)
	}

	// Set speaking mode
	if err := vc.Speaking(true); err != nil {
		log.Printf("Failed to set speaking mode: %v", err)
	} else {
		log.Println("Set Discord speaking mode to true")
	}

	log.Printf("Discord voice connection ready: %v", vc.Ready)

	c.mu.Lock()
	c.VoiceConnection = vc
	c.GuildID = guildID
	c.ChannelID = channelID
	c.mu.Unlock()

	log.Println("Joined voice channel successfully")
	return nil
}

// GetVoiceConnection returns the current voice connection.
func (c *Connection) GetVoiceConnection() *discordgo.VoiceConnection {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.VoiceConnection
}

// SendOpus sends Opus audio data to Discord.
// Returns false if the connection is not ready.
func (c *Connection) SendOpus(data []byte, timeout time.Duration) bool {
	c.mu.RLock()
	vc := c.VoiceConnection
	c.mu.RUnlock()

	if vc == nil || !vc.Ready {
		return false
	}

	select {
	case vc.OpusSend <- data:
		return true
	case <-time.After(timeout):
		return false
	}
}

// IsReady returns true if the voice connection is ready.
func (c *Connection) IsReady() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.VoiceConnection != nil && c.VoiceConnection.Ready
}

// Close closes the Discord session.
func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.VoiceConnection != nil {
		c.VoiceConnection.Disconnect()
		c.VoiceConnection = nil
	}

	if c.Session != nil {
		return c.Session.Close()
	}

	return nil
}

// Guild represents a Discord guild (server).
type Guild struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// VoiceChannel represents a Discord voice channel.
type VoiceChannel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// VoiceStatus represents the current voice connection status.
type VoiceStatus struct {
	Connected bool   `json:"connected"`
	GuildID   string `json:"guild_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	GuildName string `json:"guild_name,omitempty"`
	ChannelName string `json:"channel_name,omitempty"`
}

// ListGuilds returns all guilds the bot is a member of.
func (c *Connection) ListGuilds() ([]Guild, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.Session == nil {
		return nil, fmt.Errorf("discord session not initialized")
	}

	var guilds []Guild
	for _, g := range c.Session.State.Guilds {
		guilds = append(guilds, Guild{
			ID:   g.ID,
			Name: g.Name,
			Icon: g.Icon,
		})
	}

	return guilds, nil
}

// ListVoiceChannels returns all voice channels in a guild.
func (c *Connection) ListVoiceChannels(guildID string) ([]VoiceChannel, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.Session == nil {
		return nil, fmt.Errorf("discord session not initialized")
	}

	channels, err := c.Session.GuildChannels(guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get guild channels: %w", err)
	}

	var voiceChannels []VoiceChannel
	for _, ch := range channels {
		if ch.Type == discordgo.ChannelTypeGuildVoice {
			voiceChannels = append(voiceChannels, VoiceChannel{
				ID:   ch.ID,
				Name: ch.Name,
			})
		}
	}

	return voiceChannels, nil
}

// Disconnect disconnects from the current voice channel.
func (c *Connection) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.VoiceConnection == nil {
		return nil // Not connected, nothing to do
	}

	if err := c.VoiceConnection.Disconnect(); err != nil {
		return fmt.Errorf("failed to disconnect: %w", err)
	}

	c.VoiceConnection = nil
	c.GuildID = ""
	c.ChannelID = ""

	log.Println("Disconnected from voice channel")
	return nil
}

// GetVoiceStatus returns the current voice connection status.
func (c *Connection) GetVoiceStatus() VoiceStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := VoiceStatus{
		Connected: c.VoiceConnection != nil && c.VoiceConnection.Ready,
		GuildID:   c.GuildID,
		ChannelID: c.ChannelID,
	}

	// Get guild and channel names if connected
	if status.Connected && c.Session != nil {
		if guild, err := c.Session.State.Guild(c.GuildID); err == nil {
			status.GuildName = guild.Name
		}
		if channel, err := c.Session.State.Channel(c.ChannelID); err == nil {
			status.ChannelName = channel.Name
		}
	}

	return status
}
