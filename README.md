# MusicBox

**MusicBox** is an API-only Spotify + YouTube audio downloader built in Go. It uses the [Spotify Web API](https://developer.spotify.com/documentation/web-api) to fetch metadata for tracks, albums, playlists, and artists, and downloads the corresponding MP3 files using [yt-dlp](https://github.com/yt-dlp/yt-dlp). It features session-based folders, embedded metadata and thumbnails, concurrent downloads using goroutines, and a per-IP rate limiter.

## 🚀 Tech Stack
- **Language:** Go (Golang)
- **Frameworks:** `net/http`, [Gorilla Mux](https://github.com/gorilla/mux), [Gorilla Sessions](https://github.com/gorilla/sessions)
- **External Tools:** `yt-dlp`
- **Containerization:** Docker

## 📦 Running the App
```bash
go run .
```

Or with Docker, which includes `yt-dlp`, `ffmpeg` and Deno. The keys are read from `.env` when it starts and songs are saved in the `musicbox` volume:

```bash
docker build -t musicbox .
docker run --rm --env-file .env -p 127.0.0.1:3000:3000 -v musicbox:/app/tmp musicbox
```

## 🛠 Environment Variables
Copy `.env.example` to `.env` and fill it in. `.env` is git-ignored; never commit it.

| Variable | Description |
|----------|-------------|
| `CLIENT_ID`, `CLIENT_SECRET` | Spotify app credentials |
| `SESSION_KEY` | Signs session cookies. A random key is used per run if unset |
| `ADDR` | Listen address, default `127.0.0.1:3000` |

Without Docker, `yt-dlp`, `ffmpeg` and [Deno](https://deno.com), which `yt-dlp` uses for YouTube, must be installed and available in your system path.

## 📡 API Endpoints
All endpoints take form data and rely on the session cookie set by `/download` or `/jobs`.

| Endpoint | Form fields | Description |
|----------|-------------|-------------|
| `POST /download` | `url` | Download a Spotify track, album, playlist or artist, or a YouTube video or playlist. Waits until finished |
| `POST /jobs` | `url` | Same, but in the background. Returns a job with an `id` right away |
| `GET /jobs/{id}` | | Progress of a job: `status`, `total`, `completed`, `failed`, `files` |
| `DELETE /jobs/{id}` | | Cancel a job. Songs already saved are kept |
| `POST /playlist` | `path` | List the MP3s in a folder returned by `/download` |
| `POST /songs` | `path`, `file` | Fetch one MP3 |

`status` is `queued`, `running`, `done`, `failed` or `cancelled`. A `done` job can still have `failed` songs. Two jobs run at a time. Jobs are kept in memory for an hour after finishing and are lost on restart.

`/download` and `/jobs` share a limit of 10 requests per 30 minutes per IP.

`/playlist` and `/songs` only reach files inside your own session's folder.

```bash
curl -c jar -b jar http://127.0.0.1:3000/download -d url=https://youtu.be/VIDEO_ID
```

## 📂 Folder Structure
Files are downloaded under `tmp/{session_id}/`. A session's folder is deleted once it has not been used for 24 hours, so copy anything you want to keep:

| Source | Folder |
|--------|--------|
| Single tracks | `tracks/` |
| Spotify albums, playlists, artists | `album/{name} [{id}]/`, `playlist/{name} [{id}]/`, `artist/{name} [{id}]/`, with the first 6 characters of the Spotify ID |
| YouTube playlists | `{playlist title}/` |

Spotify songs are matched to YouTube videos by length, title and artist, and saved as `Artist - Title.mp3` with Spotify's tags and artwork. Songs without a good match count as failed.

## ⚠️ Limitations
Spotify usage is subject to your current API quota. This project is for **educational and personal use only**.

## 📱 Integration Ready
MusicBox is designed to support mobile or web frontend clients as a backend API.

