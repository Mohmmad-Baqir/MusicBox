# MusicBox

**MusicBox** is an API-only Spotify + YouTube audio downloader built in Go. It uses the [Spotify Web API](https://developer.spotify.com/documentation/web-api) to fetch metadata for tracks, albums, playlists, and artists, and downloads the corresponding MP3 files using [yt-dlp](https://github.com/yt-dlp/yt-dlp). It features organized session-based folder structures (`tmp/{session_id}/{type}/{name}/track.mp3`), embedded metadata and thumbnails, concurrent downloads using goroutines, and a custom rate limiter for request control.

## 🚀 Tech Stack
- **Language:** Go (Golang)
- **Frameworks:** `net/http`, [Gorilla Mux](https://github.com/gorilla/mux), [Gorilla Sessions](https://github.com/gorilla/sessions)
- **External Tools:** `yt-dlp`
- **Containerization:** Docker

## 📦 Running the App
```bash
go run .
```

## 🛠 Environment Variables
Set the following environment variables before running:
```env
SPOTIFY_CLIENT_ID=your_client_id
SPOTIFY_CLIENT_SECRET=your_client_secret
```

Ensure that `yt-dlp` is installed and available in your system path.

## 📡 API Endpoints
| Endpoint | Description |
|----------|-------------|
| `/api/download/track?id={spotify_id}` | Download individual track |
| `/api/download/album?id={spotify_id}` | Download album |
| `/api/download/playlist?id={spotify_id}` | Download playlist |
| `/api/download/artist?id={spotify_id}` | Download all top tracks by artist |

## 📂 Folder Structure
Files are downloaded to:
```
tmp/{session_id}/{type}/{name}/track.mp3
```
Where `type` is `track`, `album`, `playlist`, or `artist`.

## ⚠️ Limitations
Spotify usage is subject to your current API quota. This project is for **educational and personal use only**.

## 📱 Integration Ready
MusicBox is designed to support mobile or web frontend clients as a backend API.

