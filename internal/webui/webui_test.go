package webui

import (
	"MusicBox/internal/settings"
	"MusicBox/internal/spotify"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type page struct {
	t       *testing.T
	handler http.Handler
	store   *settings.Store
	changed int
	checked [2]string
	answer  error
}

func open(t *testing.T, defaults settings.Settings) *page {
	store, err := settings.Open(filepath.Join(t.TempDir(), "data", "settings.json"), defaults)
	if err != nil {
		t.Fatal(err)
	}
	p := &page{t: t, store: store}
	p.handler = Handler(Config{
		Settings:  store,
		Check:     func(id, secret string) error { p.checked = [2]string{id, secret}; return p.answer },
		Changed:   func(_, _ settings.Settings) { p.changed++ },
		AppFile:   "missing.apk",
		Addresses: "192.168.1.20=Wi-Fi,10.1.1.5=Ethernet",
		Port:      "3005",
	})
	return p
}

func (p *page) send(method, path string, form url.Values, change func(*http.Request)) (int, string) {
	r := httptest.NewRequest(method, "http://localhost:3001"+path, strings.NewReader(form.Encode()))
	if method == "POST" {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", "http://localhost:3001")
	}
	if change != nil {
		change(r)
	}
	w := httptest.NewRecorder()
	p.handler.ServeHTTP(w, r)
	body, _ := io.ReadAll(w.Body)
	return w.Code, string(body)
}

func TestSpotifyKeys(t *testing.T) {
	p := open(t, settings.Settings{ClientID: "old-id", ClientSecret: "old-secret"})
	if _, body := p.send("GET", "/", nil, nil); !strings.Contains(body, "old-id") || strings.Contains(body, "old-secret") {
		t.Error("the page should show the ID and never the secret")
	}

	p.answer = spotify.ErrRejected
	code, body := p.send("POST", "/spotify", url.Values{"client_id": {"typo"}, "client_secret": {"typed-secret"}}, nil)
	if code != 400 || !strings.Contains(body, "typo") || strings.Contains(body, "typed-secret") || p.changed != 0 || p.store.Get().ClientID != "old-id" {
		t.Errorf("rejected keys: %d, saved %+v", code, p.store.Get())
	}

	p.answer = nil
	if code, _ := p.send("POST", "/spotify", url.Values{"client_id": {" new-id "}, "client_secret": {""}}, nil); code != 303 {
		t.Errorf("got %d", code)
	}
	if s := p.store.Get(); s.ClientID != "new-id" || s.ClientSecret != "old-secret" || p.checked != [2]string{"new-id", "old-secret"} || p.changed != 1 {
		t.Errorf("an empty secret should keep the old one: %+v", s)
	}

	p.answer = errors.New("offline")
	if p.send("POST", "/spotify", url.Values{"client_id": {"id"}, "client_secret": {"secret"}}, nil); p.store.Get().ClientSecret != "secret" {
		t.Error("keys should be saved when Spotify can't be reached")
	}
}

func TestOtherSitesAreRefused(t *testing.T) {
	p := open(t, settings.Settings{SessionKey: "key"})
	for name, change := range map[string]func(*http.Request){
		"other name": func(r *http.Request) {
			r.Host = "attacker.example:3001"
			r.Header.Set("Origin", "http://attacker.example:3001")
		},
		"LAN address":  func(r *http.Request) { r.Host = "192.168.1.20:3001" },
		"other origin": func(r *http.Request) { r.Header.Set("Origin", "https://attacker.example") },
		"other port":   func(r *http.Request) { r.Header.Set("Origin", "http://localhost:8080") },
		"no origin":    func(r *http.Request) { r.Header.Del("Origin") },
	} {
		if code, _ := p.send("POST", "/session-key", nil, change); code != 403 {
			t.Errorf("%s: got %d", name, code)
		}
	}
	if p.store.Get().SessionKey != "key" {
		t.Error("the key was changed")
	}
	if code, _ := p.send("POST", "/session-key", nil, nil); code != 303 || len(p.store.Get().SessionKey) != 64 {
		t.Errorf("own form: %d", code)
	}
}

func TestPhoneAddress(t *testing.T) {
	p := open(t, settings.Settings{})
	if _, body := p.send("GET", "/", nil, nil); !strings.Contains(body, "http://192.168.1.20:3005/app") || !strings.Contains(body, "data:image/png;base64,") {
		t.Error("the first address should be used until one is chosen")
	}
	for _, bad := range []string{"", "http://10.0.0.1", "10.0.0.1:3000", "a b", "x/../y", `"><script>`} {
		if code, _ := p.send("POST", "/host", url.Values{"host": {bad}}, nil); code != 400 {
			t.Errorf("%q: got %d", bad, code)
		}
	}
	p.send("POST", "/host", url.Values{"host": {"10.9.9.9"}}, nil)
	if _, body := p.send("GET", "/", nil, nil); !strings.Contains(body, "http://10.9.9.9:3005/app") || !strings.Contains(body, "no longer has the address") {
		t.Error("an address the computer lost should be pointed out")
	}
}

func TestPhonePages(t *testing.T) {
	apk := filepath.Join(t.TempDir(), "MusicBox.apk")
	get := func(h http.HandlerFunc) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "http://192.168.1.20:3005/app", nil))
		return w
	}
	if w := get(PhoneApp(apk)); w.Code != 404 {
		t.Errorf("missing app: %d", w.Code)
	}
	if body := get(PhonePage(apk)).Body.String(); strings.Contains(body, "Download the app") {
		t.Error("offers an app that isn't there")
	}
	os.WriteFile(apk, []byte("apk"), 0644)
	if w := get(PhoneApp(apk)); w.Body.String() != "apk" || w.Header().Get("Content-Type") != "application/vnd.android.package-archive" {
		t.Errorf("app: %d %v", w.Code, w.Header())
	}
	body := get(PhonePage(apk)).Body.String()
	if !strings.Contains(body, `href="musicbox://settings?server=http%3A%2F%2F192.168.1.20%3A3005"`) || !strings.Contains(body, "Download the app") {
		t.Error(body)
	}
}
