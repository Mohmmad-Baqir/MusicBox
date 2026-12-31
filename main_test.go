package main

import (
	"MusicBox/internal/Limiter"
	"MusicBox/internal/jobs"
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

// Stands in for yt-dlp: writes one mp3 to the output folder and warns on stderr.
// URLs containing "broken" fail, "slow" ones hang after saving the song, and
// "partial" ones save one song of three and then fail.
const fakeYtDlp = `#!/bin/sh
for last; do :; done
case "$last" in *broken*) echo nope >&2; exit 1;; esac
while [ "$1" != "-o" ]; do shift; done
dir=$(dirname "$2")
mkdir -p "$dir"
printf audio > "$dir/song.mp3"
case "$last" in *partial*) echo "musicbox-total:3";; esac
echo "$dir/song.mp3"
case "$last" in *slow*) exec sleep 30;; *partial*) exit 1;; esac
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
	server = httptest.NewServer(newRouter(Limiter.New(4, time.Hour), jobs.NewManager(1)))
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

func waitForJob(t *testing.T, c *http.Client, url string, ready func(jobs.Snapshot) bool) jobs.Snapshot {
	t.Helper()
	var job jobs.Snapshot
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		resp, err := c.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		err = json.NewDecoder(resp.Body).Decode(&job)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("status %d, %v", resp.StatusCode, err)
		}
		if ready(job) {
			return job
		}
	}
	t.Fatalf("timed out, last state %+v", job)
	return job
}

func startJob(t *testing.T, c *http.Client, server, link string) string {
	t.Helper()
	code, body := post(t, c, server+"/jobs", url.Values{"url": {link}})
	var job jobs.Snapshot
	if err := json.Unmarshal([]byte(body), &job); err != nil || code != 202 || job.ID == "" {
		t.Fatalf("start: %d %s", code, body)
	}
	return server + "/jobs/" + job.ID
}

func hasStatus(s jobs.Status) func(jobs.Snapshot) bool {
	return func(j jobs.Snapshot) bool { return j.Status == s }
}

func TestJobResults(t *testing.T) {
	server, _ := setup(t)
	c := newClient()

	job := waitForJob(t, c, startJob(t, c, server.URL, "https://youtu.be/abc"), hasStatus(jobs.Done))
	if job.Total != 1 || job.Completed != 1 || job.Failed != 0 || len(job.Files) != 1 {
		t.Fatalf("got %+v", job)
	}
	song := url.Values{"path": {job.Files[0].Path}, "file": {job.Files[0].Name}}
	if code, body := post(t, c, server.URL+"/songs", song); code != 200 || body != "audio" {
		t.Errorf("serve: %d %s", code, body)
	}

	job = waitForJob(t, c, startJob(t, c, server.URL, "https://youtube.com/playlist?list=partial"), hasStatus(jobs.Done))
	if job.Total != 3 || job.Completed != 1 || job.Failed != 2 {
		t.Errorf("partial playlist: %+v", job)
	}
	job = waitForJob(t, c, startJob(t, c, server.URL, "https://youtu.be/broken"), hasStatus(jobs.Failed))
	if job.Error == "" {
		t.Error("failed job should have an error")
	}
}

func TestJobProgressQueueAndCancel(t *testing.T) {
	server, _ := setup(t) // runs one job at a time
	c := newClient()
	cancel := func(c *http.Client, url string) int {
		req, _ := http.NewRequest("DELETE", url, nil)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	slow := startJob(t, c, server.URL, "https://youtu.be/slow")
	waitForJob(t, c, slow, func(j jobs.Snapshot) bool { return j.Status == jobs.Running && j.Completed == 1 })
	queued := startJob(t, c, server.URL, "https://youtu.be/abc")
	waitForJob(t, c, queued, hasStatus(jobs.Queued))

	if code := cancel(newClient(), slow); code != 404 {
		t.Errorf("another session cancelled the job: %d", code)
	}
	if resp, _ := newClient().Get(slow); resp.StatusCode != 404 {
		t.Errorf("another session read the job: %d", resp.StatusCode)
	}

	if code := cancel(c, slow); code != 202 {
		t.Errorf("cancel: %d", code)
	}
	if job := waitForJob(t, c, slow, hasStatus(jobs.Cancelled)); len(job.Files) != 1 {
		t.Errorf("saved songs should be kept: %+v", job)
	}
	waitForJob(t, c, queued, hasStatus(jobs.Done))
}
