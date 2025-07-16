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
	switch info.MediaType {
	case matcher.YouTube:
		loc, err := youtube.GetAudio(info, dirPath)
		if err != nil {
			fmt.Println("-Error when downloading on Youtube", err.Error())
		}
		fmt.Println("Successfully downloaded song at this location: ", loc.Path)
		json.NewEncoder(w).Encode(loc)
	case matcher.Spotify:
		fmt.Println("Implement Spotify later")
	default:
		fmt.Println("Error, platform isn't included")

	}

}

func DownloadTrack(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id := r.Form.Get("track_id")
	// token, err := spotify.AccessToken()
	// if err != nil {
	// 	fmt.Println("Error when acquiring tokens: ", err)
	// 	http.Error(w, err.Error(), http.StatusBadRequest)
	// }
	resp, err := spotify.GetTrack(id)
	if err != nil {
		fmt.Println("Error when acquiring Track: ", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	fmt.Println(json.Marshal(resp))
	json.NewEncoder(w).Encode(resp)
}
func DownloadAlbum(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id := r.Form.Get("album_id")
	// token, err := spotify.AccessToken()
	// if err != nil {
	// 	fmt.Println("Error when acquiring tokens: ", err)
	// 	http.Error(w, err.Error(), http.StatusBadRequest)
	// }
	resp, err := spotify.GetAlbum(id)
	if err != nil {
		fmt.Println("Error when acquiring Track: ", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	fmt.Println(json.Marshal(resp))
	json.NewEncoder(w).Encode(resp)
}
func DownloadPlaylist(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id := r.Form.Get("playlist_id")
	// token, err := spotify.AccessToken()
	// if err != nil {
	// 	fmt.Println("Error when acquiring tokens: ", err)
	// 	http.Error(w, err.Error(), http.StatusBadRequest)
	// }
	resp, err := spotify.GetPlaylistTracks(id)
	if err != nil {
		fmt.Println("Error when acquiring Track: ", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	fmt.Println(json.Marshal(resp))
	json.NewEncoder(w).Encode(resp)
}
func DownloadArtist(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id := r.Form.Get("artist_id")
	resp, err := spotify.GetArtist(id)
	if err != nil {
		fmt.Println("Error when acquiring Track: ", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	fmt.Println(json.Marshal(resp))
	json.NewEncoder(w).Encode(resp)
}
