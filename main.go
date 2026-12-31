package main

import (
	"MusicBox/internal/Limiter"
	"MusicBox/internal/api"
	"MusicBox/internal/session"
	"MusicBox/internal/youtube"
	"crypto/rand"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

const (
	downloadLimit  = 10
	downloadWindow = 30 * time.Minute
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %s", err)
	}

	session.Init(sessionKey())
	limiter := Limiter.New(downloadLimit, downloadWindow)
	limiter.StartCleaner(time.Minute)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           newRouter(limiter),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

func newRouter(limiter *Limiter.Limiter) http.Handler {
	router := mux.NewRouter()
	router.HandleFunc("/download", rateLimit(limiter, api.DownloadToServer)).Methods("POST")
	router.HandleFunc("/playlist", youtube.HandleListPlaylist).Methods("POST")
	router.HandleFunc("/songs", youtube.HandleServeSong).Methods("POST")
	return router
}

// sessionKey never falls back to a fixed value: a known key lets anyone forge
// a session cookie.
func sessionKey() []byte {
	if key := os.Getenv("SESSION_KEY"); key != "" {
		return []byte(key)
	}
	log.Println("SESSION_KEY is not set; using a random key, so sessions will not survive a restart")
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		log.Fatal(err)
	}
	return key
}
