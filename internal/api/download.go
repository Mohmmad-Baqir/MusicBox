package api

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/session"
	"MusicBox/internal/spotify"
	"MusicBox/internal/utility"
	"MusicBox/internal/youtube"
	"encoding/json"
	"log"
	"net/http"
)

func DownloadToServer(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		utility.RespondWithError(w, http.StatusBadRequest, "Invalid form data")
		return
	}
	err, info := matcher.DetermineType(r.Form.Get("url"))
	if err != nil {
		utility.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	dirPath, err := session.EnsureFolder(w, r)
	if err != nil {
		log.Printf("Could not prepare session folder: %v", err)
		utility.RespondWithError(w, http.StatusInternalServerError, "Could not prepare session folder")
		return
	}

	var result any
	switch {
	case info.MediaType == matcher.YouTube:
		result, err = youtube.GetAudio(r.Context(), info, dirPath)
	case info.LinkType == matcher.Track:
		result, err = spotify.DownloadTrack(r.Context(), info.Id, dirPath)
	default:
		result, err = spotify.DownloadTrackList(r.Context(), info.Id, dirPath, string(info.LinkType))
	}
	if err != nil {
		// The details can hold server paths, so they only go to the log.
		log.Printf("Download of %s %s failed: %v", info.MediaType, info.LinkType, err)
		utility.RespondWithError(w, http.StatusBadGateway, "Download failed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
