package webui

import (
	"html/template"
	"net/http"
	"net/url"
	"os"
)

// PhonePage installs the app on a phone and tells it where this server is.
func PhonePage(appFile string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		info, err := os.Stat(appFile)
		data := struct {
			HasApp  bool
			SizeMB  int64
			Address string
			Connect template.URL
		}{HasApp: err == nil, Address: r.Host}
		if err == nil {
			data.SizeMB = info.Size() / 1_000_000
		}
		// The template refuses links to apps unless they are marked as safe.
		data.Connect = template.URL("musicbox://settings?server=" + url.QueryEscape("http://"+r.Host))
		render(w, http.StatusOK, "phone.html", data)
	}
}

// PhoneApp serves the Android app.
func PhoneApp(appFile string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(appFile); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.android.package-archive")
		w.Header().Set("Content-Disposition", `attachment; filename="MusicBox.apk"`)
		http.ServeFile(w, r, appFile)
	}
}
