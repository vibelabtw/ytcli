# ytcli - YouTube CLI Tool

A modern command-line interface for YouTube content creators, built with Go and inspired by [gogcli](https://github.com/gogcli/gogcli)'s architecture.

## Features

- 🔐 **OAuth2 Authentication** with multi-account support
- 📺 **Channel Management** - View channel info and statistics
- 🎬 **Video Operations** - Upload, list, search, update, delete, schedule videos
- 🖼️ **Thumbnail Management** - Set and get video thumbnails
- 📝 **Caption Management** - Upload, download, update, delete subtitles
- 💬 **Comment Management** - List, post, reply, update, delete comments
- 📋 **Playlist Management** - Create, update, delete playlists; add/remove videos
- 📊 **Analytics** - Channel analytics, custom reports, video stats, revenue, real-time data
- 🌐 **URL Uploads** - Upload from local files or remote URLs
- ⚡ **Resumable Uploads** - Handle large files with chunked uploading
- 🎯 **Rate Limiting** - Control upload bandwidth
- 📄 **Multiple Output Formats** - JSON, table, or plain text
- 🔄 **Metadata JSON** - Batch operations with JSON configuration

## Installation

### Download Pre-built Binaries

Download the latest release for your platform from the [releases page](https://github.com/vibelab/ytcli/releases).

### Build from Source

```bash
# Clone the repository
git clone https://github.com/vibelab/ytcli.git
cd ytcli

# Build and install
make install

# Or build for all platforms
make build-all
```

### Install via Go

```bash
go install github.com/vibelab/ytcli/cmd/yt@latest
```

## Quick Start

1. **Set up YouTube API credentials**:
   - Go to [Google Cloud Console](https://console.cloud.google.com/)
   - Create a new project or select existing
   - Enable **YouTube Data API v3** and **YouTube Analytics API**
   - Create OAuth 2.0 credentials (Desktop Application)
   - Download the credentials as `credentials.json`
   - Place in `~/.config/ytcli/` or current directory

2. **Authenticate**:
   ```bash
   yt auth login
   ```

3. **Check your channel**:
   ```bash
   yt channel info
   ```

4. **Upload a video**:
   ```bash
   yt video upload my-video.mp4 --title "My Amazing Video" --privacy public
   ```

## Usage

### Authentication

```bash
# Login (opens browser)
yt auth login

# Login in headless/remote mode
yt auth login --remote

# Login manually (enter code)
yt auth login --manual

# Check auth status
yt auth status

# Multi-account support
yt auth login --account work
yt auth status --account work
```

### Channel Management

```bash
# Show channel information
yt channel info

# JSON output
yt channel info --json
```

### Video Operations

```bash
# List recent videos
yt video list
yt video list --max 20

# Search your videos
yt video search "tutorial"

# Upload video
yt video upload video.mp4 --title "My Video" --description "Description here"

# Upload with metadata JSON
yt video upload video.mp4 --meta-json metadata.json

# Upload from URL
yt video upload "https://example.com/video.mp4" --title "Remote Video"

# Upload with custom settings
yt video upload video.mp4 \\
  --title "My Video" \\
  --description "Full description" \\
  --tags "tag1,tag2,tag3" \\
  --privacy public \\
  --thumbnail thumb.jpg \\
  --chunk-size 32 \\
  --rate-limit 5000

# Update video
yt video update VIDEO_ID --title "New Title" --privacy unlisted

# Delete video
yt video delete VIDEO_ID
```

### Playlist Management

```bash
# List playlists
yt playlist list

# Create playlist
yt playlist create "My New Playlist" --description "Playlist description" --privacy public

# Update playlist
yt playlist update PLAYLIST_ID --name "New Name" --privacy unlisted

# Delete playlist
yt playlist delete PLAYLIST_ID

# List videos in playlist
yt playlist items PLAYLIST_ID

# Add video to playlist
yt playlist add PLAYLIST_ID VIDEO_ID
yt playlist add PLAYLIST_ID VIDEO_ID --position 0  # Add to beginning

# Remove video from playlist (use item ID from 'playlist items')
yt playlist remove PLAYLIST_ITEM_ID
```

### Thumbnail Management

```bash
# Set video thumbnail
yt video thumbnail VIDEO_ID thumbnail.jpg

# Get video thumbnail URL
yt video thumbnail-get VIDEO_ID --size maxres
```

### Caption/Subtitle Management

```bash
# List captions for a video
yt caption list VIDEO_ID

# Upload captions
yt caption upload VIDEO_ID subtitles.srt --language zh-TW --name "Chinese (Taiwan)"
yt caption upload VIDEO_ID subtitles.srt --language en --draft  # Upload as draft

# Update captions
yt caption update CAPTION_ID new-subtitles.srt --name "Updated Title"
yt caption update CAPTION_ID --draft  # Toggle draft status

# Download captions
yt caption download VIDEO_ID --language en --out subtitles.srt

# Delete caption
yt caption delete CAPTION_ID
```

### Comment Management

```bash
# List comments for a video
yt comment list VIDEO_ID
yt comment list VIDEO_ID --max 50

# Post a top-level comment
yt comment post VIDEO_ID "Great video! Thanks for sharing."

# Reply to a comment
yt comment reply PARENT_COMMENT_ID "Thanks for watching!"

# Update/edit a comment
yt comment update COMMENT_ID "Updated comment text"

# Delete a comment
yt comment delete COMMENT_ID
```

### Analytics

```bash
# Basic channel analytics
yt analytics overview
yt analytics overview --days 7

# Custom analytics report
yt analytics report --metrics "views,likes,comments" --dimensions day --days 30
yt analytics report --start-date 2024-01-01 --end-date 2024-01-31

# Video-specific analytics
yt analytics video VIDEO_ID
yt analytics video VIDEO_ID --start-date 2024-01-01

# Revenue analytics (requires monetary scope)
yt analytics revenue
yt analytics revenue --video VIDEO_ID

# Real-time analytics (last 48 hours)
yt analytics realtime
yt analytics realtime --metrics "views,redViews"
```

## Configuration

### Metadata JSON Format

Use JSON files to define video metadata for batch uploads:

```json
{
  "title": "My Video Title",
  "description": "Detailed video description\\nWith multiple lines",
  "tags": ["tag1", "tag2", "gaming"],
  "privacyStatus": "public",
  "categoryId": "20",
  "language": "en",
  "madeForKids": false,
  "embeddable": true,
  "license": "youtube",
  "publicStatsViewable": true,
  "publishAt": "2024-12-25T10:00:00+00:00",
  "localizations": {
    "es": {
      "title": "Mi Título en Español",
      "description": "Descripción en español"
    }
  }
}
```

### Configuration Directories

- **Linux/macOS**: `~/.config/ytcli/`
- **Windows**: `%APPDATA%\\ytcli\\`

Files stored:
- `credentials.json` - OAuth client credentials
- `token_ACCOUNT.json` - OAuth tokens per account

## Advanced Usage

### Multi-Account Workflow

```bash
# Setup multiple accounts
yt auth login --account personal
yt auth login --account business

# Use specific account
yt --account business channel info
yt --account personal video list
```

### Rate-Limited Uploads

```bash
# Limit upload to 1 Mbps
yt video upload large-video.mp4 --rate-limit 1000

# 32MB chunks for better resumability
yt video upload large-video.mp4 --chunk-size 32
```

### Batch Operations with JSON

```bash
# Upload multiple videos with metadata
for file in *.mp4; do
  yt video upload "$file" --meta-json "${file%.mp4}.json"
done
```

## OAuth Credentials Setup

1. **Google Cloud Console Setup**:
   - Visit [Google Cloud Console](https://console.cloud.google.com/)
   - Create/select project
   - Enable "YouTube Data API v3"
   - Go to "Credentials" → "Create Credentials" → "OAuth client ID"
   - Choose "Desktop application"
   - Download JSON file

2. **Place credentials**:
   ```bash
   # System-wide
   mkdir -p ~/.config/ytcli
   cp ~/Downloads/client_*.json ~/.config/ytcli/credentials.json
   
   # Or current directory
   cp ~/Downloads/client_*.json ./credentials.json
   ```

3. **Enable YouTube Analytics API** (for analytics features):
   - In Google Cloud Console, go to "Library"
   - Search and enable "YouTube Analytics API"
   - For revenue data, also enable "YouTube Reporting API"

## Development

### Building

```bash
# Development build
make build

# All platforms
make build-all

# Run locally
make run ARGS="channel info"

# Hot reload (requires air)
make dev
```

### Testing

```bash
make test
make lint
```

## Troubleshooting

### Common Issues

1. **"No valid token found"**:
   ```bash
   yt auth login
   ```

2. **"Failed to create YouTube service"**:
   - Check credentials.json exists and is valid
   - Ensure YouTube Data API v3 is enabled

3. **"Upload failed"**:
   - Check file exists and is readable
   - Verify internet connection
   - Try reducing chunk size: `--chunk-size 8`

4. **"Rate limit exceeded"**:
   - YouTube has daily quotas
   - Wait or request quota increase from Google

### Debug Mode

```bash
export DEBUG=1
yt video upload video.mp4
```

## API Limits

YouTube API has the following limits:

- **Daily Quota**: 10,000 units per day (default)
- **Upload Quota**: ~6 videos per 24 hours for new projects
- **File Size**: Max 128GB per video
- **Duration**: Max 12 hours per video

To increase limits, submit a quota extension request to Google.

## Contributing

1. Fork the repository
2. Create feature branch: `git checkout -b feature-name`
3. Commit changes: `git commit -am 'Add feature'`
4. Push branch: `git push origin feature-name`
5. Create Pull Request

## License

MIT License - see [LICENSE](LICENSE) file.

## Acknowledgments

- Inspired by [gogcli](https://github.com/gogcli/gogcli) architecture
- Based on [youtubeuploader](https://github.com/porjo/youtubeuploader) upload patterns
- Uses [Kong](https://github.com/alecthomas/kong) CLI framework

---

Built with ❤️ by [VibeLab](https://github.com/vibelab)