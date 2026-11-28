package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/CyTechNomad/PipeDream/internal/config"
	"github.com/CyTechNomad/PipeDream/internal/discord"
	"github.com/CyTechNomad/PipeDream/internal/server"
	"github.com/CyTechNomad/PipeDream/internal/updater"
	"github.com/CyTechNomad/PipeDream/internal/webrtc"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")
	doUpdate := flag.Bool("update", false, "Update to the latest version")
	flag.Parse()

	if *showVersion {
		fmt.Println("discord-audio-bridge", version)
		os.Exit(0)
	}

	if *doUpdate {
		u := updater.New(version)
		if err := u.Update(); err != nil {
			log.Printf("Update failed: %v", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Check for updates in background (non-blocking)
	go func() {
		u := updater.New(version)
		if latest := u.CheckForUpdates(); latest != "" {
			fmt.Printf("\n*** New version %s available! Run with -update to upgrade ***\n\n", latest)
		}
	}()

	// Load and validate configuration
	cfg, warning := config.Load()
	if warning != "" {
		log.Println(warning)
		log.Println("Continuing with existing environment variables...")
	}

	// Print startup banner with configured port
	printBanner(cfg.App.Server.Port)

	if missing := cfg.Validate(); len(missing) > 0 {
		log.Println("ERROR: Missing required environment variables:")
		for _, v := range missing {
			log.Printf("  - %s", v)
		}
		log.Println("\nPlease edit your .env file and add the missing values.")
		log.Println("Press Enter to exit...")
		fmt.Scanln()
		os.Exit(1)
	}

	// Set up context and signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Received shutdown signal, cancelling tasks...")
		cancel()
	}()

	// Initialize Discord connection
	discordConn, err := discord.New(cfg.DiscordBotToken)
	if err != nil {
		log.Fatalf("Failed to create Discord session: %v", err)
	}
	defer discordConn.Close()

	log.Println("Discord session created successfully")

	// Initialize WebRTC handler with STUN servers from config
	webrtcHandler := webrtc.NewHandler(discordConn, cfg.App.WebRTC.STUNServers)

	// Initialize HTTP server with settings from config
	srv := server.New(cfg.ServerAddr(), cfg.App.Server.StaticDir, webrtcHandler, discordConn, cfg.YouTubeAPIKey, cancel)

	// Start services
	var wg sync.WaitGroup

	// Start web server
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := srv.Start(ctx); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	// Auto-join voice channel if configured in .env (optional - can also select via web UI)
	if cfg.DiscordGuildID != "" && cfg.DiscordChannelID != "" &&
		cfg.DiscordGuildID != "your_discord_guild_id" && cfg.DiscordChannelID != "your_discord_channel_id" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := discordConn.JoinVoice(ctx, cfg.DiscordGuildID, cfg.DiscordChannelID, 3); err != nil {
				log.Printf("Failed to auto-join voice channel: %v", err)
				log.Println("You can select a voice channel from the web UI")
			}
			// Wait for context cancellation
			<-ctx.Done()
		}()
	} else {
		log.Println("No voice channel configured - select one from the web UI")
	}

	// Wait for context cancellation
	<-ctx.Done()
	wg.Wait()
	log.Println("All tasks completed")
}

func printBanner(port int) {
	fmt.Println("╔═══════════════════════════════════════════╗")
	fmt.Println("║       Discord Audio Bridge                ║")
	fmt.Printf("║       Version: %-26s ║\n", version)
	fmt.Println("╠═══════════════════════════════════════════╣")
	fmt.Printf("║  Web UI:     http://localhost:%-12s ║\n", fmt.Sprintf("%d", port))
	fmt.Printf("║  Mixer:      http://localhost:%d/mixer  ║\n", port)
	fmt.Println("╚═══════════════════════════════════════════╝")
	fmt.Println()
}
