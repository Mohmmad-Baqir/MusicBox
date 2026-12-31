// Package webui holds the settings page and the page phones get the app from.
package webui

import (
	"MusicBox/internal/settings"
	"MusicBox/internal/spotify"
	"bytes"
	"embed"
	"encoding/base64"
	"errors"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/skip2/go-qrcode"
)

//go:embed *.html
var files embed.FS

var pages = template.Must(template.ParseFS(files, "*.html"))

type Config struct {
	Settings *settings.Store
	// Check asks Spotify whether a client ID and secret work.
	Check func(id, secret string) error
	// Changed is called after new settings were saved.
	Changed func(old, new settings.Settings)
	AppFile string
	// Addresses are this computer's own, as "192.168.1.20=Wi-Fi,…", best first.
	// The server can't find them itself from inside a container.
	Addresses string
	// Port is where phones reach the server, which Docker may have changed.
	Port string
}

type address struct{ IP, Network string }

type view struct {
	ClientID  string
	HasSecret bool
	HasApp    bool
	Host      string
	Addresses []address
	Moved     bool // the saved address isn't one of this computer's any more
	PhoneURL  string
	QR        template.URL
	Notice    string
	Problem   string
}

var notices = map[string]string{
	"spotify":   "Saved. Spotify accepted the keys.",
	"unchecked": "Saved, but Spotify couldn't be reached to check the keys.",
	"host":      "Address saved. The QR code is up to date.",
	"key":       "New session key saved.",
}

// Handler serves the settings page. Whoever reaches it can change the keys, so
// it must only be published to this computer.
func Handler(c Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		v := c.view()
		v.Notice = notices[r.URL.Query().Get("saved")]
		render(w, http.StatusOK, "setup.html", v)
	})
	mux.HandleFunc("POST /spotify", c.saveSpotify)
	mux.HandleFunc("POST /host", c.saveHost)
	mux.HandleFunc("POST /session-key", func(w http.ResponseWriter, r *http.Request) {
		c.save(w, r, "key", func(s *settings.Settings) { s.SessionKey = settings.NewKey() })
	})
	return onlyThisComputer(mux)
}

func (c Config) saveSpotify(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PostFormValue("client_id"))
	secret := strings.TrimSpace(r.PostFormValue("client_secret"))
	if secret == "" {
		secret = c.Settings.Get().ClientSecret // the page never shows it
	}
	fail := func(problem string) {
		v := c.view()
		v.ClientID, v.Problem = id, problem
		render(w, http.StatusBadRequest, "setup.html", v)
	}
	if id == "" || secret == "" {
		fail("Enter both the client ID and the client secret.")
		return
	}
	saved := "spotify"
	if err := c.Check(id, secret); errors.Is(err, spotify.ErrRejected) {
		fail("Not saved: Spotify doesn't accept this client ID and secret. Copy both again from the Spotify dashboard.")
		return
	} else if err != nil {
		log.Printf("Could not check the Spotify keys: %v", err)
		saved = "unchecked"
	}
	c.save(w, r, saved, func(s *settings.Settings) { s.ClientID, s.ClientSecret = id, secret })
}

// An IPv4 address or a computer's name. The port is always the server's.
var validHost = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)

func (c Config) saveHost(w http.ResponseWriter, r *http.Request) {
	host := strings.TrimSpace(r.PostFormValue("host"))
	if !validHost.MatchString(host) {
		v := c.view()
		v.Problem = "Enter only the address, such as 192.168.1.20."
		render(w, http.StatusBadRequest, "setup.html", v)
		return
	}
	c.save(w, r, "host", func(s *settings.Settings) { s.Host = host })
}

func (c Config) save(w http.ResponseWriter, r *http.Request, saved string, change func(*settings.Settings)) {
	old := c.Settings.Get()
	if err := c.Settings.Update(change); err != nil {
		log.Printf("Could not save the settings: %v", err)
		v := c.view()
		v.Problem = "The settings couldn't be saved. The server's log has the details."
		render(w, http.StatusInternalServerError, "setup.html", v)
		return
	}
	c.Changed(old, c.Settings.Get())
	http.Redirect(w, r, "/?saved="+saved, http.StatusSeeOther)
}

func (c Config) view() view {
	s := c.Settings.Get()
	_, err := os.Stat(c.AppFile)
	v := view{ClientID: s.ClientID, HasSecret: s.ClientSecret != "", HasApp: err == nil, Host: s.Host}
	for _, entry := range strings.Split(c.Addresses, ",") {
		if ip, network, _ := strings.Cut(entry, "="); validHost.MatchString(ip) {
			v.Addresses = append(v.Addresses, address{ip, network})
		}
	}
	if len(v.Addresses) > 0 {
		if v.Host == "" {
			v.Host = v.Addresses[0].IP
		}
		// Only an IP can go stale. A name keeps pointing at the computer.
		v.Moved = net.ParseIP(v.Host) != nil && !slices.ContainsFunc(v.Addresses, func(a address) bool { return a.IP == v.Host })
	}
	if v.Host != "" {
		port := c.Port
		if port == "" {
			port = "3000"
		}
		v.PhoneURL = "http://" + net.JoinHostPort(v.Host, port) + "/app"
		if png, err := qrcode.Encode(v.PhoneURL, qrcode.Medium, 440); err == nil {
			v.QR = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(png))
		}
	}
	return v
}

// onlyThisComputer stops other websites open in the same browser from using the
// page: by pointing their own name at 127.0.0.1, or by sending it a form.
func onlyThisComputer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "localhost" && host != "127.0.0.1" {
			http.Error(w, "Open this page as http://localhost on the computer that runs MusicBox.", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "This form was sent from another page.", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 10_000)
		next.ServeHTTP(w, r)
	})
}

func render(w http.ResponseWriter, code int, name string, data any) {
	var page bytes.Buffer
	if err := pages.ExecuteTemplate(&page, name, data); err != nil {
		log.Printf("Could not show %s: %v", name, err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.WriteHeader(code)
	page.WriteTo(w)
}
