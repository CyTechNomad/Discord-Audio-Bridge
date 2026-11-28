package discord

import (
	"testing"
	"time"
)

func TestVoiceStatus_Defaults(t *testing.T) {
	status := VoiceStatus{}

	if status.Connected {
		t.Error("Default VoiceStatus.Connected should be false")
	}
	if status.GuildID != "" {
		t.Error("Default VoiceStatus.GuildID should be empty")
	}
	if status.ChannelID != "" {
		t.Error("Default VoiceStatus.ChannelID should be empty")
	}
}

func TestGuild_Struct(t *testing.T) {
	guild := Guild{
		ID:   "123456789",
		Name: "Test Server",
		Icon: "abc123",
	}

	if guild.ID != "123456789" {
		t.Errorf("Guild.ID = %s, expected 123456789", guild.ID)
	}
	if guild.Name != "Test Server" {
		t.Errorf("Guild.Name = %s, expected Test Server", guild.Name)
	}
	if guild.Icon != "abc123" {
		t.Errorf("Guild.Icon = %s, expected abc123", guild.Icon)
	}
}

func TestVoiceChannel_Struct(t *testing.T) {
	channel := VoiceChannel{
		ID:   "987654321",
		Name: "General",
	}

	if channel.ID != "987654321" {
		t.Errorf("VoiceChannel.ID = %s, expected 987654321", channel.ID)
	}
	if channel.Name != "General" {
		t.Errorf("VoiceChannel.Name = %s, expected General", channel.Name)
	}
}

func TestConnection_IsReady_NilConnection(t *testing.T) {
	conn := &Connection{}

	if conn.IsReady() {
		t.Error("IsReady() should return false when VoiceConnection is nil")
	}
}

func TestConnection_GetVoiceStatus_NotConnected(t *testing.T) {
	conn := &Connection{}

	status := conn.GetVoiceStatus()

	if status.Connected {
		t.Error("GetVoiceStatus().Connected should be false when not connected")
	}
}

func TestConnection_GetVoiceStatus_WithGuildAndChannel(t *testing.T) {
	conn := &Connection{
		GuildID:   "123",
		ChannelID: "456",
	}

	status := conn.GetVoiceStatus()

	if status.Connected {
		t.Error("Should not be connected without VoiceConnection")
	}
	if status.GuildID != "123" {
		t.Errorf("GuildID = %s, expected 123", status.GuildID)
	}
	if status.ChannelID != "456" {
		t.Errorf("ChannelID = %s, expected 456", status.ChannelID)
	}
}

func TestConnection_Disconnect_WhenNotConnected(t *testing.T) {
	conn := &Connection{}

	err := conn.Disconnect()

	if err != nil {
		t.Errorf("Disconnect() should return nil when not connected, got: %v", err)
	}
}

func TestConnection_ListGuilds_NilSession(t *testing.T) {
	conn := &Connection{}

	_, err := conn.ListGuilds()

	if err == nil {
		t.Error("ListGuilds() should return error when session is nil")
	}
}

func TestConnection_ListVoiceChannels_NilSession(t *testing.T) {
	conn := &Connection{}

	_, err := conn.ListVoiceChannels("123")

	if err == nil {
		t.Error("ListVoiceChannels() should return error when session is nil")
	}
}

func TestConnection_SendOpus_NotReady(t *testing.T) {
	conn := &Connection{}

	result := conn.SendOpus([]byte{0x01, 0x02}, 100*time.Millisecond)

	if result {
		t.Error("SendOpus() should return false when not ready")
	}
}

func TestConnection_GetVoiceConnection_Nil(t *testing.T) {
	conn := &Connection{}

	vc := conn.GetVoiceConnection()

	if vc != nil {
		t.Error("GetVoiceConnection() should return nil when not connected")
	}
}
