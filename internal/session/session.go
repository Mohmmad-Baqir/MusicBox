package session

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
)

var Store *sessions.CookieStore

func Init(secret []byte) {
	Store = sessions.NewCookieStore(secret)

	// Global default options
	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600, // 1 hour
		HttpOnly: true,
		Secure:   false, // true in production
		SameSite: http.SameSiteLaxMode,
	}
}

func EnsureFolder(w http.ResponseWriter, r *http.Request) (string, error) {
	sess, err := Store.Get(r, "musicbox-session")
	if err != nil {
		return "", err
	}

	if sess.Values["session_id"] == nil {
		id := uuid.New().String()

		// ✅ Get current working directory
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}

		// ✅ Create folder path inside project root
		folder := filepath.Join(cwd, "tmp", id)

		err = os.MkdirAll(folder, 0755)
		if err != nil {
			return "", err
		}

		sess.Values["session_id"] = id
		sess.Values["download_folder"] = folder
		sess.Save(r, w)
		return folder, nil
	}

	folder := sess.Values["download_folder"].(string)

	// Optional: update last modified time
	_ = os.Chtimes(folder, time.Now(), time.Now())
	return folder, nil
}
