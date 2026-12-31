package api

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/progress"
	"MusicBox/internal/session"
	"MusicBox/internal/spotify"
	"MusicBox/internal/utility"
	"MusicBox/internal/youtube"
	"context"
	"encoding/json"
	"log"
	"net/http"
)

// DownloadToServer downloads while the client waits. See JobHandler for the
// background version.
func DownloadToServer(w http.ResponseWriter, r *http.Request) {
	info, dirPath, ok := parseDownload(w, r)
	if !ok {
		return
	}
	result, err := download(r.Context(), info, dirPath, progress.Discard)
	if err != nil {
		// The details can hold server paths, so they only go to the log.
		log.Printf("Download of %s %s failed: %v", info.MediaType, info.LinkType, err)
		utility.RespondWithError(w, http.StatusBadGateway, "Download failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// parseDownload reads the requested link and prepares the session folder. If it
// returns false it has already written the error response.
func parseDownload(w http.ResponseWriter, r *http.Request) (matcher.MediaLink, string, bool) {
	if err := r.ParseForm(); err != nil {
		utility.RespondWithError(w, http.StatusBadRequest, "Invalid form data")
		return matcher.MediaLink{}, "", false
	}
	err, info := matcher.DetermineType(r.Form.Get("url"))
	if err != nil {
		utility.RespondWithError(w, http.StatusBadRequest, err.Error())
		return matcher.MediaLink{}, "", false
	}
	dirPath, err := session.EnsureFolder(w, r)
	if err != nil {
		log.Printf("Could not prepare session folder: %v", err)
		utility.RespondWithError(w, http.StatusInternalServerError, "Could not prepare session folder")
		return matcher.MediaLink{}, "", false
	}
	return info, dirPath, true
}

func download(ctx context.Context, info matcher.MediaLink, dirPath string, report progress.Reporter) (any, error) {
	switch {
	case info.MediaType == matcher.YouTube:
		return youtube.GetAudio(ctx, info, dirPath, report)
	case info.LinkType == matcher.Track:
		return spotify.DownloadTrack(ctx, info.Id, dirPath, report)
	default:
		return spotify.DownloadTrackList(ctx, info.Id, dirPath, string(info.LinkType), report)
	}
}
