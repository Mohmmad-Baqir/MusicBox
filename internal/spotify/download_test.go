package spotify

import (
	"MusicBox/internal/progress"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for yt-dlp.
func TestMain(m *testing.M) {
	if song := os.Getenv("FAKE_YTDLP_SONG"); song != "" {
		os.Exit(fakeYtDlp(os.Args[1:], song))
	}
	os.Exit(m.Run())
}

// fakeYtDlp finds two videos. The first breaks off part way. Like the real one,
// it resumes a partial file of the same name, which ruins the result.
func fakeYtDlp(args []string, song string) int {
	target := args[len(args)-1]
	if strings.HasPrefix(target, "ytsearch") {
		fmt.Println(`{"id":"broken","title":"Band - Song","channel":"Band","duration":100}`)
		fmt.Println(`{"id":"good","title":"Band - Song","channel":"Band","duration":101}`)
		return 0
	}
	output := strings.TrimSuffix(args[slices.Index(args, "-o")+1], "%(ext)s")
	if _, err := os.Stat(output + "webm.part"); err == nil {
		return 1
	}
	if strings.HasSuffix(target, "broken") {
		os.WriteFile(output+"webm.part", []byte("half"), 0644)
		return 1
	}
	data, err := os.ReadFile(song)
	if err != nil || os.WriteFile(output+"mp3", data, 0644) != nil {
		return 1
	}
	fmt.Println(output + "mp3")
	return 0
}

// The first video fails, the artwork is not an image and an older copy of the
// song is being played. None of that should lose the song.
func TestDownloadAudioRecovers(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	song := filepath.Join(t.TempDir(), "song.mp3")
	if out, err := exec.Command("ffmpeg", "-f", "lavfi", "-i", "sine=duration=1", song).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	name := "yt-dlp"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(bin, name), binary, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_YTDLP_SONG", song)
	cover := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html>oops</html>") }))
	defer cover.Close()

	dir := t.TempDir()
	track := TrackInfo{Title: "Song", Artist: "Band", Artists: []string{"Band"}, Duration: 100 * time.Second, CoverURL: cover.URL}
	if _, err := downloadAudio(context.Background(), track, dir, "Band - Song", progress.Discard); err != nil {
		t.Fatalf("first download: %v", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	playing, err := root.Open("Band - Song.mp3")
	if err != nil {
		t.Fatal(err)
	}
	defer playing.Close()
	if _, err := downloadAudio(context.Background(), track, dir, "Band - Song", progress.Discard); err != nil {
		t.Errorf("download while playing: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("expected only the song, got %v, %v", entries, err)
	}
}
