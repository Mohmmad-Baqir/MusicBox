package main

import (
	"log"
	"net/http"
	"os"
	"os/exec"
)

func convertHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "Missing URL", http.StatusBadRequest)
		return
	}
	log.Println("-Video Url: ", url)

	filename := "audio.mp3"
	cmd := exec.Command("./yt-dlp_x86.exe", "-x", "--audio-format", "mp3", "-o", "output.mp3", url)

	_, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("yt-dlp failed: %s\n", err)
		http.Error(w, "Conversion failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Content-Disposition", "attachment; filename=audio.mp3")
	http.ServeFile(w, r, filename)
	os.Remove(filename)
}
