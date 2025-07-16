package youtube

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/utility"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func GetAudio(info matcher.MediaLink, dirPath string) (utility.SuccessfullyDownloadResponse, error) {
	switch info.LinkType {
	case matcher.Track:
		{
			path, err := downloadTrack(info.Link, dirPath)
			if err != nil {
				return utility.SuccessfullyDownloadResponse{}, err
			}
			return path, nil
		}
	case matcher.Playlist:
		{
			path, err := downloadPlaylist(info.Link, dirPath)
			if err != nil {
				return utility.SuccessfullyDownloadResponse{}, err
			}
			return path, nil
		}
	default:
		{
			return utility.SuccessfullyDownloadResponse{}, errors.New("No Youtube option of this type")
		}
	}
}

func downloadTrack(url string, dirPath string) (utility.SuccessfullyDownloadResponse, error) {
	// Output template
	outputTemplate := dirPath + "/%(artist)s - %(title)s.%(ext)s"

	cmd := exec.Command("yt-dlp.exe",
		"-x", // extract audio
		"--audio-format", "mp3",
		"--embed-metadata",
		"--embed-thumbnail",
		"--no-playlist",
		"-o", outputTemplate,
		"--print", "after_move:filepath", // this prints the final filepath
		url,
	)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out // optional: combine both for easier debugging

	err := cmd.Run()
	if err != nil {
		return utility.SuccessfullyDownloadResponse{}, fmt.Errorf("yt-dlp failed: %v\nOutput:\n%s", err, out.String())
	}

	// Get the last non-empty line of the output (the filepath)
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	outputPath := lines[len(lines)-1]
	fmt.Println(lines)
	response := utility.NewSuccessfullyDownloadResponse(outputPath, "Track", 1)
	return response, nil
}

func downloadPlaylist(url string, dirPath string) (utility.SuccessfullyDownloadResponse, error) {
	outputTemplate := dirPath + "/%(playlist_title)s/%(title)s.%(ext)s"

	// Create a pipe to capture printed file paths (after_move)
	var out bytes.Buffer

	cmd := exec.Command("yt-dlp.exe",
		"-x", "--audio-format", "mp3",
		"--embed-metadata",
		"--embed-thumbnail",
		"-o", outputTemplate,
		"--print", "after_move:filepath",
		url,
	)

	cmd.Stdout = &out      // capture --print output
	cmd.Stderr = os.Stderr // stream progress/errors to terminal

	err := cmd.Run()
	if err != nil {
		return utility.SuccessfullyDownloadResponse{}, fmt.Errorf("yt-dlp failed: %v", err)
	}

	// Split output by line and filter paths
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var filePaths []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			filePaths = append(filePaths, line)
		}
	}

	// Use last file path if available
	var outputPath string
	if len(filePaths) > 0 {
		lastSongPath := filePaths[len(filePaths)-1]
		outputPath = filepath.Dir(lastSongPath) // removes filename
	}

	// Return structured result
	response := utility.NewSuccessfullyDownloadResponse(outputPath, "Playlist", len(filePaths))
	return response, nil
}

func HandleListPlaylist(w http.ResponseWriter, r *http.Request) {
	playlistPath := r.URL.Query().Get("path")
	if playlistPath == "" {
		http.Error(w, "Missing 'path'", http.StatusBadRequest)
		return
	}

	files, err := os.ReadDir(playlistPath)
	if err != nil {
		http.Error(w, "Failed to read folder", http.StatusInternalServerError)
		return
	}

	var songs []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".mp3") {
			songs = append(songs, f.Name())
		}
	}

	type Song struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}

	var songList []Song
	for _, song := range songs {
		escapedFile := url.QueryEscape(song)
		escapedPath := url.QueryEscape(playlistPath)
		songList = append(songList, Song{
			Name: song,
			URL:  fmt.Sprintf("/songs?path=%s&file=%s", escapedPath, escapedFile),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(songList)
}

func HandleServeSong(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	file := r.URL.Query().Get("file")
	if path == "" || file == "" {
		http.Error(w, "Missing path or file param", http.StatusBadRequest)
		return
	}

	// Secure file access (avoid directory traversal)
	safePath := filepath.Clean(path)
	safeFile := filepath.Clean(file)
	finalPath := filepath.Join(safePath, safeFile)

	// Optional: check if the file is in path
	if !strings.HasSuffix(finalPath, ".mp3") {
		http.Error(w, "Invalid file type", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", safeFile))
	http.ServeFile(w, r, finalPath)
}
