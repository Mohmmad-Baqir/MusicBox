# MusicBox

**MusicBox** is an API-only Spotify + YouTube audio downloader built in Go. It uses the [Spotify Web API](https://developer.spotify.com/documentation/web-api) to fetch metadata for tracks, albums, playlists, and artists, and downloads the corresponding MP3 files using [yt-dlp](https://github.com/yt-dlp/yt-dlp). It features session-based folders, embedded metadata and thumbnails, concurrent downloads using goroutines, and a per-IP rate limiter.

**[See the showcase](https://claude.ai/artifact/1GrHpQWCu4T2j5G6CbuvDP)**: a short demo video, and how the server and its Android app were built.

[![Library, player, queue and downloads in the Android app](docs/screenshots.jpg)](https://claude.ai/artifact/1GrHpQWCu4T2j5G6CbuvDP)

The songs, artists and covers in the pictures are made up.

## 🚀 Tech Stack
- **Language:** Go (Golang)
- **Frameworks:** `net/http`, [Gorilla Mux](https://github.com/gorilla/mux), [Gorilla Sessions](https://github.com/gorilla/sessions)
- **External Tools:** `yt-dlp`
- **Containerization:** Docker

## 📦 Running the App

### Server and phone app together
You only need [Docker Desktop](https://www.docker.com/products/docker-desktop/). It runs the server with `yt-dlp`, `ffmpeg` and Deno included.

1. Double-click `start.cmd`. The first start takes a few minutes, and then the settings page opens.
2. Enter your Spotify client ID and secret there. MusicBox checks them with Spotify before saving.
3. Scan the QR code with your phone. The page it opens installs the [Android app](https://github.com/Mohmmad-ow/Music-Player) and connects it to this computer.

On macOS and Linux, run `docker compose up -d`, open <http://127.0.0.1:3001> and enter the computer's address yourself.

The app isn't part of this repository. To offer it for download, [build it](https://github.com/Mohmmad-ow/Music-Player#run-it) and copy the file to `phone-app/MusicBox.apk`.

| To | Run |
|----|-----|
| Stop MusicBox | `docker compose down` |
| Apply new code, or update `yt-dlp` | `docker compose build --pull --no-cache`, then start again |
| See what it is doing | `docker compose logs -f` |
| Delete all settings and downloaded songs too | `docker compose down -v` |

MusicBox starts again with Docker until you stop it. If port 3000 or 3001 is taken, set `PORT` or `SETUP_PORT` in `.env`.

> [!WARNING]
> The settings page only opens on the computer itself, but **anyone on the same network can use the server**. It has no login and no encryption. Only run it at home, and never open port 3000 to the internet.

### Server only
```bash
go run .
```

This listens on `127.0.0.1:3000`, has no settings page and reads its keys from `.env`.

## 🛠 Environment Variables
Copy `.env.example` to `.env` and fill it in. `.env` is git-ignored; never commit it. With Docker the file is optional: it gives the starting values, and whatever you save on the settings page is used instead from then on.

| Variable | Description |
|----------|-------------|
| `CLIENT_ID`, `CLIENT_SECRET` | Spotify app credentials |
| `SESSION_KEY` | Signs session cookies. A random key is used per run if unset |
| `ADDR` | Listen address, default `127.0.0.1:3000`. Fixed with Docker |
| `SETUP_ADDR` | Listen address of the settings page. Off if unset. Whoever reaches it can change the keys |
| `PORT`, `SETUP_PORT` | Docker only: ports on this computer, default 3000 and 3001 |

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

`/download` and `/jobs` share a limit of 10 requests per 30 minutes per IP. With Docker Desktop all devices share it, because the server only sees Docker's own address.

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

