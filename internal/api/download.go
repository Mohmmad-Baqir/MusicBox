package api

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/session"
	"MusicBox/internal/spotify"
	"MusicBox/internal/utility"
	"MusicBox/internal/youtube"
	"encoding/json"
	"fmt"
	"net/http"
)

func DownloadToServer(w http.ResponseWriter, r *http.Request) {
	dirPath, err := session.EnsureFolder(w, r)
	r.ParseForm()
	url := r.Form.Get("url")
	err, info := matcher.DetermineType(url)
	if err != nil {
		utility.RespondWithError(w, http.StatusBadRequest, err.Error())
	}
	fmt.Println("Matcher Info: ", info)
	switch info.MediaType {
	case matcher.YouTube:
		loc, err := youtube.GetAudio(info, dirPath)
		if err != nil {
			fmt.Println("-Error when downloading on Youtube", err.Error())
		}
		fmt.Println("Successfully downloaded song at this location: ", loc.Path)
		json.NewEncoder(w).Encode(loc)
	case matcher.Spotify:
		if info.LinkType == matcher.Track {
			path, err := spotify.DownloadTrack(info.Id, w, r)
			if err != nil {
				fmt.Println("Error when downloading Spotify Track")
			} else {
				json.NewEncoder(w).Encode(path)
			}
		} else {
			paths, err := spotify.DownloadTrackList(info.Id, w, r, string(info.LinkType))
			if err != nil {
				fmt.Println("Error when downloading Spotify Track")
			} else {
				json.NewEncoder(w).Encode(paths)
			}

		}

	default:
		fmt.Println("Error, platform isn't included")

	}

}

func DownloadSpotifyTrack(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	url := r.Form.Get("track_url")
	resp, err := spotify.DownloadTrack(url, w, r)
	if err != nil {
		fmt.Println("Error when acquiring Track: ", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	fmt.Println(json.Marshal(resp))
	json.NewEncoder(w).Encode(resp)
}

// func DownloadSpotifyLists(w http.ResponseWriter, r *http.Request) {
// 	r.ParseForm()
// 	url := r.Form.Get("track_url")
// 	err, info := matcher.DetermineType(url)
// 	if err != nil {
// 		fmt.Println("Error when determining url: ", err)
// 	}
// 	resp, err := spotify.DownloadTrackList(info.Link, w, r, i)
// 	if err != nil {
// 		fmt.Println("Error when acquiring Track: ", err)
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 	}
// 	fmt.Println(json.Marshal(resp))
// 	json.NewEncoder(w).Encode(resp)
// }
