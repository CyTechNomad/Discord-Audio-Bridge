# Discord Audio Bridge

A WebRTC to Discord audio bridge that allows you to stream audio from a web interface directly to a Discord voice channel.

## Description

This is a BYOB (Bring Your Own Bot) application that creates a bridge between WebRTC audio streams and Discord voice channels. It enables:

- Real-time audio forwarding from a web browser to Discord
- Seamless Opus audio codec compatibility
- Simple web interface for establishing connections

## Features

- WebRTC audio capture from browser
- Discord voice channel integration with DAVE (E2EE) protocol support
- Automatic Opus codec handling
- Web-based control interface
- Dynamic server/channel selection from the web UI
- YouTube audio mixer with search and playlist support

## Requirements

- Go 1.26+
- Discord Bot with proper permissions (Connect, Speak)
- STUN server access (defaults to Google's public STUN server)

### Supported Browsers

Tab audio capture requires a Chromium-based browser:

| Browser | Supported | Notes |
|---------|-----------|-------|
| Chrome | ✅ | Recommended |
| Edge | ✅ | |
| Brave | ✅ | |
| Opera | ✅ | |
| Firefox | ❌ | No tab audio capture support |
| Safari | ❌ | No tab audio capture support |

> **Note:** When sharing a tab, make sure to check "Share tab audio" in the browser dialog.

## Environment Variables

Copy the example environment file and fill in your values:

```bash
cp .env.example .env
```

| Variable | Description | Required |
|----------|-------------|----------|
| `DISCORD_BOT_TOKEN` | Your Discord bot token | Yes |
| `DISCORD_GUILD_ID` | Discord server ID (for auto-join) | No |
| `DISCORD_CHANNEL_ID` | Voice channel ID (for auto-join) | No |
| `YOUTUBE_API_KEY` | YouTube Data API key | No |

> **Note:** `DISCORD_GUILD_ID` and `DISCORD_CHANNEL_ID` are optional. If not set, you can select the server and voice channel from the web UI.

## Configuration File

For additional settings, copy the example config file:

```bash
cp config.yaml.example config.yaml
```

| Setting | Description | Default |
|---------|-------------|---------|
| `server.port` | Web server port | `8080` |
| `server.static_dir` | Static files directory | `./static` |
| `webrtc.stun_servers` | STUN servers for NAT traversal | Google's public STUN |
| `discord.stabilization_delay_ms` | Delay before joining voice channel (ms) | `2000` |

Example `config.yaml`:

```yaml
server:
  port: 8080
  static_dir: "./static"

webrtc:
  stun_servers:
    - "stun:stun.l.google.com:19302"

discord:
  stabilization_delay_ms: 2000
```

## Download

Pre-built binaries are available on the [Releases](https://github.com/CyTechNomad/discord-audio-bridge/releases) page.

Each release includes:
- Binary for your platform
- `.env` file (edit with your Discord credentials)
- `static/` folder (web interface)
- Launcher script (`start.sh` or `start.bat`)

## Installation

### From Release (Recommended)

1. Download the archive for your platform from [Releases](https://github.com/CyTechNomad/discord-audio-bridge/releases)
2. Extract the archive
3. Edit `.env` with your Discord bot token and channel IDs
4. Run `start.sh` (Linux/macOS) or `start.bat` (Windows)

> **Windows Users:** You may see a SmartScreen warning since the binary isn't signed. Click "More info" → "Run anyway" to proceed.

### From Source

1. Clone the repository:

   ```bash
   git clone https://github.com/CyTechNomad/discord-audio-bridge.git
   cd discord-audio-bridge
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

3. Build the application:
   ```bash
   go build
   ```

### With Docker

1. Clone the repository and create your config files:

   ```bash
   git clone https://github.com/CyTechNomad/discord-audio-bridge.git
   cd discord-audio-bridge
   cp .env.example .env
   cp config.yaml.example config.yaml
   ```

2. Edit `.env` with your Discord bot token

3. Run with Docker Compose:

   ```bash
   docker compose up -d
   ```

   Or build and run manually:

   ```bash
   docker build -t discord-audio-bridge .
   docker run -p 8080:8080 --env-file .env -v ./config.yaml:/app/config.yaml:ro discord-audio-bridge
   ```

4. Open http://localhost:8080 in your browser

> **Note:** If you change `server.port` in `config.yaml`, update the port mapping accordingly (e.g., `-p 9000:9000` for port 9000).

> **Restart Behavior:** The Docker Compose configuration uses `restart: on-failure`, which means the container will automatically restart if it crashes, but will stay stopped when you use the shutdown button in the web UI.

## Usage

1. Start the server:

   ```bash
   ./discord-audio-bridge
   ```

2. Open your web browser and navigate to:

   ```
   http://localhost:8080
   ```

   Or for the YouTube mixer:

   ```
   http://localhost:8080/mixer.html
   ```

3. Select a Discord server and voice channel from the dropdown menus (if not configured in `.env`)

4. Click "Connect" to join the voice channel

5. Click "Start Streaming" and grant permission to capture tab audio

## Development

The server runs on port 8080 by default and provides:

- Static file serving from the `./static` directory
- WebRTC signaling via WebSocket at `/rtc`
- YouTube API key endpoint at `/api/youtube-key` (if configured)

## Contributing

This project uses [just](https://github.com/casey/just) as a command runner. Available commands:

```bash
just format   # Format all code (Go, HTML, YAML)
just build    # Build the application
just run      # Run the application
just deps     # Update dependencies
just clean    # Clean build artifacts
```

To format code before committing:

```bash
just format
```

## Acknowledgements

- [discordgo](https://github.com/bwmarrin/discordgo) - Discord API wrapper
- [yeongaori/discordgo](https://github.com/yeongaori/discordgo) - DAVE (E2EE) protocol support
- [Pion WebRTC](https://github.com/pion/webrtc) - WebRTC implementation
- [Gorilla WebSocket](https://github.com/gorilla/websocket) - WebSocket implementation
