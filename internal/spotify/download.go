package spotify

import (
	"MusicBox/internal/session"
	"MusicBox/internal/utility"
	"bytes"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

func DownloadAudio(track TrackInfo, baseFolder, typ, name string) (utility.SuccessfullyDownloadResponse, error) {
	// Build: tmp/{session_id}/{type}/{name}
	outputDir := filepath.Join(baseFolder, utility.Sanitize(typ))
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return utility.SuccessfullyDownloadResponse{}, err
	}

	cmd := exec.Command("yt-dlp",
		"ytsearch1:"+track.Query,
		"-x", "--audio-format", "mp3",
		"--embed-metadata",
		"--embed-thumbnail",
		"--output", fmt.Sprintf("%s/%%(title)s.%%(ext)s", outputDir),
		"--print", "after_move:filepath",
	)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if err != nil {
		return utility.SuccessfullyDownloadResponse{}, fmt.Errorf("yt-dlp failed: %v\nOutput:\n%s", err, out.String())
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	outputPath := lines[len(lines)-1]
	dir := filepath.Dir(outputPath)
	base := filepath.Base(outputPath)

	return utility.NewSuccessfullyDownloadResponse(dir, base, "Track", 1), nil
}

func DownloadTrack(id string, w http.ResponseWriter, r *http.Request) (string, error) {
	track, err := GetTrack(id)
	if err != nil {
		return "", err
	}
	primaryPath, err := session.EnsureFolder(w, r)
	res, err := DownloadAudio(track, primaryPath, "tracks", track.Title)
	if err != nil {
		return "", err
	}
	return res.Path, nil
}

func DownloadTrackList(id string, w http.ResponseWriter, r *http.Request, style string) ([]string, error) {
	// Get Spotify playlist metadata
	var (
		tracks []TrackInfo
		name   string
		err    error
	)
	switch style {
	case "playlist":
		tracks, name, err = GetPlaylistTracks(id)
	case "album":
		tracks, name, err = GetAlbum(id)
	case "artist":
		tracks, name, err = GetArtist(id)
	}
	if err != nil {
		return nil, err
	}

	primaryPath, err := session.EnsureFolder(w, r)
	if err != nil {
		return nil, err
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var paths []string
	sem := make(chan struct{}, 5) // limit concurrency to 5 goroutines

	for _, t := range tracks {
		wg.Add(1)
		go func(t TrackInfo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			resp, err := DownloadAudio(t, primaryPath, style, name)
			if err == nil {
				mu.Lock()
				paths = append(paths, resp.Path)
				mu.Unlock()
			} else {
				fmt.Println("Error downloading:", t.Query, err)
			}
		}(t)
	}
	wg.Wait()
	return paths, nil
}
