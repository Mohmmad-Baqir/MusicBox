package main

import (
	"MusicBox/internal/api"
	"MusicBox/internal/matcher"
	"MusicBox/internal/session"
	"MusicBox/internal/spotify"
	"MusicBox/internal/youtube"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func foo(w http.ResponseWriter, r *http.Request) {
	response := []byte("foo")
	w.Write(response)
}
func bar(w http.ResponseWriter, r *http.Request) {
	response := []byte("bar")
	w.Write(response)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Error when loading .env file: %s", err)
	}
	sessionID := os.Getenv("SESSION_KEY")
	if sessionID == "" {
		sessionID = "my_session_key"
	}
	fmt.Println("-Session ID: ", sessionID)
	session.Init([]byte(sessionID))
	checker := NewUserTimeoutChecker()
	router := mux.NewRouter()
	checker.StartCleaner(1 * time.Minute)
	router.HandleFunc("/", logger(checker)(foo))
	router.HandleFunc("/getVideo", convertHandler)
	router.HandleFunc("/handleURL", matcher.ParseRawURL).Methods("POST")
	router.HandleFunc("/download", api.DownloadToServer).Methods("POST")
	router.HandleFunc("/playlist", youtube.HandleListPlaylist).Methods("GET")
	router.HandleFunc("/songs", youtube.HandleServeSong).Methods("GET")
	router.HandleFunc("/accessToken", spotify.Access).Methods("GET")

	// router.HandleFunc("/getTrack", api.DownloadTrack).Methods("POST")
	// router.HandleFunc("/getArtist", api.DownloadArtist).Methods("POST")
	// router.HandleFunc("/getAlbum", api.DownloadAlbum).Methods("POST")
	// router.HandleFunc("/getPlaylist", api.DownloadPlaylist).Methods("POST")

	http.ListenAndServe("127.0.0.1:3000", router)
}
