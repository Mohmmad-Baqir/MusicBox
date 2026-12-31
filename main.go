package main

import (
	"MusicBox/internal/Limiter"
	"MusicBox/internal/api"
	"MusicBox/internal/jobs"
	"MusicBox/internal/session"
	"MusicBox/internal/settings"
	"MusicBox/internal/spotify"
	"MusicBox/internal/webui"
	"MusicBox/internal/youtube"
	"MusicBox/internal/ytdlp"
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

	settingsFile = "data/settings.json"
	appFile      = "phone-app/MusicBox.apk"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file loaded: %s", err)
	}

	saved, err := settings.Open(settingsFile, settings.Settings{
		ClientID:     os.Getenv("CLIENT_ID"),
		ClientSecret: os.Getenv("CLIENT_SECRET"),
		SessionKey:   os.Getenv("SESSION_KEY"),
	})
	if err != nil {
		log.Fatalf("Could not read the settings: %v", err)
	}
	setupAddr := os.Getenv("SETUP_ADDR")
	if setupAddr != "" && saved.Get().SessionKey == "" {
		if err := saved.Update(func(s *settings.Settings) { s.SessionKey = settings.NewKey() }); err != nil {
			log.Fatalf("Could not save the settings: %v", err)
		}
	}
	spotify.SetCredentials(saved.Get().ClientID, saved.Get().ClientSecret)
	session.Init(sessionKey(saved.Get().SessionKey))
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
	if setupAddr != "" {
		page := &http.Server{
			Addr: setupAddr,
			Handler: webui.Handler(webui.Config{
				Settings:  saved,
				Check:     spotify.CheckCredentials,
				AppFile:   appFile,
				Addresses: os.Getenv("HOST_ADDRESSES"),
				Port:      os.Getenv("PUBLIC_PORT"),
				Changed: func(old, new settings.Settings) {
					spotify.SetCredentials(new.ClientID, new.ClientSecret)
					if old.SessionKey != new.SessionKey {
						session.Init([]byte(new.SessionKey))
					}
				},
			}),
			ReadHeaderTimeout: 10 * time.Second,
		}
		go func() { log.Fatal(page.ListenAndServe()) }()
		log.Printf("Settings page on %s", setupAddr)
	}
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
	router.HandleFunc("/app", webui.PhonePage(appFile)).Methods("GET")
	router.HandleFunc("/app/MusicBox.apk", webui.PhoneApp(appFile)).Methods("GET", "HEAD")
	return router
}

// sessionKey never falls back to a fixed value: a known key lets anyone forge
// a session cookie.
func sessionKey(saved string) []byte {
	if saved != "" {
		return []byte(saved)
	}
	log.Println("SESSION_KEY is not set; using a random key, so sessions will not survive a restart")
	return []byte(settings.NewKey())
}
