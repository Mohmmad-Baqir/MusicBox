package youtube

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/utility"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	outputTemplate := dirPath + "/tracks/%(artist)s - %(title)s.%(ext)s"

	cmd := exec.Command("yt-dlp",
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
	dir := filepath.Dir(outputPath)
	base := filepath.Base(outputPath)
	response := utility.NewSuccessfullyDownloadResponse(dir, base, "Track", 1)
	return response, nil
}

func downloadPlaylist(url string, dirPath string) (utility.SuccessfullyDownloadResponse, error) {
	outputTemplate := dirPath + "/%(playlist_title)s/%(title)s.%(ext)s"

	// Create a pipe to capture printed file paths (after_move)
	var out bytes.Buffer

	cmd := exec.Command("yt-dlp",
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
	response := utility.NewSuccessfullyDownloadResponse(outputPath, "", "Playlist", len(filePaths))
	return response, nil
}

func HandleListPlaylist(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	playlistPath := r.Form.Get("path")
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
		Path string `json:"directory"`
	}

	var songList []Song
	for _, song := range songs {

		songList = append(songList, Song{
			Name: song,
			Path: playlistPath,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Println(songList)
	json.NewEncoder(w).Encode(songList)
}

func HandleServeSong(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Println("Error when parsing form: ", err)
		http.Error(w, fmt.Sprintf("Error when parsing form: %s", err.Error()), http.StatusBadRequest)
	}
	path := r.Form.Get("path")
	file := r.Form.Get("file")

	if path == "" || file == "" {
		http.Error(w, "Missing path or file param", http.StatusBadRequest)
		fmt.Println(path, file)
		return
	}

	// Secure file access (avoid directory traversal)
	safePath := filepath.Clean(path)
	safeFile := filepath.Clean(file)
	finalPath := filepath.Join(safePath, safeFile)
	fmt.Println("Safe file dir: ", safePath)
	fmt.Println("Safe file file: ", safeFile)
	fmt.Println("Final Path: ", finalPath)

	// Optional: check if the file is in path
	if !strings.HasSuffix(finalPath, ".mp3") {
		http.Error(w, "Invalid file type", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", safeFile))
	http.ServeFile(w, r, finalPath)
}
