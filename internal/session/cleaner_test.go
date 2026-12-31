package session

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestClean(t *testing.T) {
	t.Chdir(t.TempDir())
	Init([]byte("test-key"))
	old := time.Now().Add(-25 * time.Hour)

	// add creates tmp/name/tracks/song.mp3 and ages all of it.
	add := func(name string) string {
		folder := filepath.Join("tmp", name)
		tracks := filepath.Join(folder, "tracks")
		song := filepath.Join(tracks, "song.mp3")
		if err := os.MkdirAll(tracks, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(song, nil, 0644); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{song, tracks, folder} {
			if err := os.Chtimes(path, old, old); err != nil {
				t.Fatal(err)
			}
		}
		return folder
	}

	unused := add(uuid.NewString())
	notSession := add("my music")
	downloading := add(uuid.NewString())
	now := time.Now()
	if err := os.Chtimes(filepath.Join(downloading, "tracks", "song.mp3"), now, now); err != nil {
		t.Fatal(err)
	}

	// A request from the session counts as use.
	w := httptest.NewRecorder()
	if _, err := EnsureFolder(w, httptest.NewRequest("POST", "/", nil)); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/songs", nil)
	r.AddCookie(w.Result().Cookies()[0])
	requested, _ := Folder(r)
	if err := os.Chtimes(requested, old, old); err != nil {
		t.Fatal(err)
	}
	Folder(r)

	clean(24 * time.Hour)

	if _, err := os.Stat(unused); !os.IsNotExist(err) {
		t.Errorf("unused session was kept: %v", err)
	}
	for name, path := range map[string]string{"other folder": notSession, "active download": downloading, "requested session": requested} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was deleted: %v", name, err)
		}
	}
}
