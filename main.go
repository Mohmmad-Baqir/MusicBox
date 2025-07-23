package main

import (
	"MusicBox/internal/api"
	"MusicBox/internal/limiter"
	"MusicBox/internal/session"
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
	checker := limiter.NewUserTimeoutChecker()
	rateLimiter := logger(checker)

	router := mux.NewRouter()
	checker.StartCleaner(1*time.Minute, 24*time.Hour, 30*time.Minute)
	router.HandleFunc("/download", rateLimiter(api.DownloadToServer)).Methods("POST")
	router.HandleFunc("/playlist", youtube.HandleListPlaylist).Methods("POST")
	router.HandleFunc("/songs", youtube.HandleServeSong).Methods("POST")

	http.ListenAndServe("127.0.0.1:3000", router)
}
