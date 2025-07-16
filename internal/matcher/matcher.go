package matcher

import (
	"MusicBox/internal/session"
	"MusicBox/internal/spotify"
	"MusicBox/internal/utility"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
)

func ParseRawURL(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	url := r.Form.Get("url")
	err, info := DetermineType(url)
	if err != nil {
		utility.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	json.NewEncoder(w).Encode(info)
}

func DownloadBySearchParameterSpotify(metadata spotify.SpotifyMetaData, w http.ResponseWriter, r *http.Request, searchQuery string) (string, error) {
	path, err := session.EnsureFolder(w, r)
	if err != nil {
		return "", err
	}
	outputTemplate := fmt.Sprintf("%s/%s", path, metadata.Title)
	cmd := exec.Command("yt-dlp.exe",
		"-x", // extract audio
		"--audio-format", "mp3",
		"--embed-metadata",
		"--embed-thumbnail",
		"--no-playlist",
		"-o", outputTemplate,
		searchQuery,
	)
	cmd.Stdout = os.Stdout // stream progress -> Terminal
	cmd.Stderr = os.Stderr // stream progress/errors -> Terminal

	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("yt-dlp failed: %v", err)
	}
	return outputTemplate, nil
}
