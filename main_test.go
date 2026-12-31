package main

import (
	"MusicBox/internal/Limiter"
	"MusicBox/internal/session"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Stands in for yt-dlp: writes one mp3 to the output folder, warns on stderr,
// and fails for URLs containing "broken".
const fakeYtDlp = `#!/bin/sh
for last; do :; done
case "$last" in *broken*) echo nope >&2; exit 1;; esac
while [ "$1" != "-o" ]; do shift; done
dir=$(dirname "$2")
mkdir -p "$dir"
printf audio > "$dir/song.mp3"
echo "$dir/song.mp3"
echo "WARNING: something" >&2
`

func setup(t *testing.T) (server *httptest.Server, workDir string) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte(fakeYtDlp), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	workDir = t.TempDir()
	t.Chdir(workDir)
	session.Init([]byte("test-key"))
	server = httptest.NewServer(newRouter(Limiter.New(4, time.Hour)))
	t.Cleanup(server.Close)
	return server, workDir
}

func newClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func post(t *testing.T, c *http.Client, target string, form url.Values) (int, string) {
	t.Helper()
	resp, err := c.PostForm(target, form)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestDownloadListAndServe(t *testing.T) {
	server, workDir := setup(t)
	owner := newClient()

	code, body := post(t, owner, server.URL+"/download", url.Values{"url": {"https://youtu.be/abc"}})
	var saved struct{ Path, Name string }
	if err := json.Unmarshal([]byte(body), &saved); err != nil || code != 200 || saved.Name != "song.mp3" {
		t.Fatalf("download: %d %s", code, body)
	}

	if code, body := post(t, owner, server.URL+"/playlist", url.Values{"path": {saved.Path}}); code != 200 || body == "[]\n" {
		t.Errorf("list: %d %s", code, body)
	}
	song := url.Values{"path": {saved.Path}, "file": {saved.Name}}
	if code, body := post(t, owner, server.URL+"/songs", song); code != 200 || body != "audio" {
		t.Errorf("serve: %d %s", code, body)
	}

	if code, _ := post(t, newClient(), server.URL+"/songs", song); code != 404 {
		t.Errorf("another session read the song: %d", code)
	}

	outside := filepath.Join(workDir, "private")
	os.Mkdir(outside, 0755)
	os.WriteFile(filepath.Join(outside, "secret.mp3"), []byte("secret"), 0644)
	os.Symlink(outside, filepath.Join(saved.Path, "link"))
	for _, path := range []string{outside, "../../private", "tracks/link"} {
		if code, _ := post(t, owner, server.URL+"/songs", url.Values{"path": {path}, "file": {"secret.mp3"}}); code != 404 {
			t.Errorf("read outside the session via %q: %d", path, code)
		}
		if code, _ := post(t, owner, server.URL+"/playlist", url.Values{"path": {path}}); code != 404 {
			t.Errorf("listed outside the session via %q: %d", path, code)
		}
	}
}

func TestDownloadErrorsAndRateLimit(t *testing.T) {
	server, _ := setup(t)
	for i, tc := range []struct {
		url  string
		code int
	}{
		{"https://example.com", 400},
		{"https://open.spotify.com", 400},
		{"https://youtu.be/broken", 502},
		{"https://youtu.be/abc", 200},
		{"https://youtu.be/abc", 429},
	} {
		// A new client each time means a new connection, and so a new port.
		c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
		if code, body := post(t, c, server.URL+"/download", url.Values{"url": {tc.url}}); code != tc.code {
			t.Errorf("request %d: got %d %s, want %d", i+1, code, body, tc.code)
		}
	}
}

func TestCookieFromOldKeyStartsNewSession(t *testing.T) {
	server, _ := setup(t)
	c := newClient()
	form := url.Values{"url": {"https://youtu.be/abc"}}
	post(t, c, server.URL+"/download", form)
	session.Init([]byte("rotated-key"))
	if code, body := post(t, c, server.URL+"/download", form); code != 200 {
		t.Errorf("got %d %s", code, body)
	}
}
