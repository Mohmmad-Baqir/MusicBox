package main

import (
	"MusicBox/internal/Limiter"
	"MusicBox/internal/api"
	"MusicBox/internal/jobs"
	"MusicBox/internal/session"
	"MusicBox/internal/youtube"
	"MusicBox/internal/ytdlp"
	"crypto/rand"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

const (
	downloadLimit  = 10
	downloadWindow = 30 * time.Minute

	maxRunningJobs = 2
	keepJobs       = time.Hour

	keepDownloads = 24 * time.Hour
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %s", err)
	}

	session.Init(sessionKey())
	session.StartCleaner(time.Hour, keepDownloads)
	limiter := Limiter.New(downloadLimit, downloadWindow)
	limiter.StartCleaner(time.Minute)

	manager := jobs.NewManager(maxRunningJobs)
	manager.StartCleaner(time.Minute, keepJobs)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           newRouter(limiter, manager),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		ytdlp.Shutdown()
		os.Exit(0)
	}()
	log.Printf("Listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

func newRouter(limiter *Limiter.Limiter, manager *jobs.Manager) http.Handler {
	router := mux.NewRouter()
	router.HandleFunc("/download", rateLimit(limiter, api.DownloadToServer)).Methods("POST")
	job := api.JobHandler{Jobs: manager}
	router.HandleFunc("/jobs", rateLimit(limiter, job.Start)).Methods("POST")
	router.HandleFunc("/jobs/{id}", job.Get).Methods("GET")
	router.HandleFunc("/jobs/{id}", job.Cancel).Methods("DELETE")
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
