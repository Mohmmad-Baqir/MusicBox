package session

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
)

const cookieName = "musicbox-session"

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

// Folder returns the download folder of the request's session, if it has one.
func Folder(r *http.Request) (string, bool) {
	// An undecodable cookie (expired, or signed with an old key) comes back as
	// an empty session, which is treated as having none.
	sess, _ := Store.Get(r, cookieName)
	id, _ := sess.Values["session_id"].(string)
	if uuid.Validate(id) != nil {
		return "", false
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	return filepath.Join(cwd, "tmp", id), true
}

// Refresh restarts the session cookie's expiry.
func Refresh(w http.ResponseWriter, r *http.Request) {
	sess, _ := Store.Get(r, cookieName)
	_ = sess.Save(r, w)
}

// EnsureFolder returns the session's download folder, starting a session if needed.
func EnsureFolder(w http.ResponseWriter, r *http.Request) (string, error) {
	folder, ok := Folder(r)
	if !ok {
		sess, _ := Store.Get(r, cookieName)
		id := uuid.New().String()
		sess.Values["session_id"] = id
		if err := sess.Save(r, w); err != nil {
			return "", err
		}
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		folder = filepath.Join(cwd, "tmp", id)
	}
	if err := os.MkdirAll(folder, 0755); err != nil {
		return "", err
	}
	_ = os.Chtimes(folder, time.Now(), time.Now())
	return folder, nil
}
