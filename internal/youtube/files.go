package youtube

import (
	"MusicBox/internal/session"
	"MusicBox/internal/utility"
	"encoding/json"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// openInSession opens a file or folder in the caller's own session folder.
// os.Root rejects anything that leaves it, whether by "..", an absolute path
// or a symlink.
func openInSession(r *http.Request, path string) (*os.File, error) {
	folder, ok := session.Folder(r)
	if !ok {
		return nil, os.ErrNotExist
	}
	if filepath.IsAbs(path) { // /download returns absolute paths
		rel, err := filepath.Rel(folder, path)
		if err != nil {
			return nil, err
		}
		path = rel
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Open(path)
}

func HandleListPlaylist(w http.ResponseWriter, r *http.Request) {
	path := r.FormValue("path")
	if path == "" {
		utility.RespondWithError(w, http.StatusBadRequest, "Missing 'path'")
		return
	}

	dir, err := openInSession(r, path)
	if err != nil {
		utility.RespondWithError(w, http.StatusNotFound, "Folder not found")
		return
	}
	defer dir.Close()
	files, err := dir.ReadDir(-1)
	if err != nil {
		utility.RespondWithError(w, http.StatusNotFound, "Folder not found")
		return
	}

	type Song struct {
		Name string `json:"name"`
		Path string `json:"directory"`
	}
	songs := []Song{}
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".mp3") {
			songs = append(songs, Song{Name: f.Name(), Path: path})
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(songs)
}

func HandleServeSong(w http.ResponseWriter, r *http.Request) {
	path, name := r.FormValue("path"), r.FormValue("file")
	if path == "" || name == "" {
		utility.RespondWithError(w, http.StatusBadRequest, "Missing path or file param")
		return
	}
	if !strings.HasSuffix(name, ".mp3") {
		utility.RespondWithError(w, http.StatusForbidden, "Invalid file type")
		return
	}

	file, err := openInSession(r, filepath.Join(path, name))
	if err != nil {
		utility.RespondWithError(w, http.StatusNotFound, "Song not found")
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		utility.RespondWithError(w, http.StatusNotFound, "Song not found")
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filepath.Base(name)}))
	http.ServeContent(w, r, stat.Name(), stat.ModTime(), file)
}
