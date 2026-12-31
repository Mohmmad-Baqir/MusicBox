package session

import (
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
)

const cookieName = "musicbox-session"

// store is replaced while requests are running when the key changes.
var store atomic.Pointer[sessions.CookieStore]

func Init(secret []byte) {
	next := sessions.NewCookieStore(secret)

	// Global default options
	next.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600, // 1 hour
		HttpOnly: true,
		Secure:   false, // true in production
		SameSite: http.SameSiteLaxMode,
	}
	store.Store(next)
}

// downloadRoot holds one folder per session.
func downloadRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(cwd, "tmp"), nil
}

// Folder returns the download folder of the request's session, if it has one, and
// marks it as used so that it is not cleaned up.
func Folder(r *http.Request) (string, bool) {
	// An undecodable cookie (expired, or signed with an old key) comes back as
	// an empty session, which is treated as having none.
	sess, _ := store.Load().Get(r, cookieName)
	id, _ := sess.Values["session_id"].(string)
	if uuid.Validate(id) != nil {
		return "", false
	}
	root, err := downloadRoot()
	if err != nil {
		return "", false
	}
	folder := filepath.Join(root, id)
	// Fails if nothing was downloaded yet, which is fine.
	_ = os.Chtimes(folder, time.Now(), time.Now())
	return folder, true
}

// Refresh restarts the session cookie's expiry.
func Refresh(w http.ResponseWriter, r *http.Request) {
	sess, _ := store.Load().Get(r, cookieName)
	_ = sess.Save(r, w)
}

// EnsureFolder returns the session's download folder, starting a session if needed.
func EnsureFolder(w http.ResponseWriter, r *http.Request) (string, error) {
	folder, ok := Folder(r)
	if !ok {
		sess, _ := store.Load().Get(r, cookieName)
		id := uuid.New().String()
		sess.Values["session_id"] = id
		if err := sess.Save(r, w); err != nil {
			return "", err
		}
		root, err := downloadRoot()
		if err != nil {
			return "", err
		}
		folder = filepath.Join(root, id)
	}
	if err := os.MkdirAll(folder, 0755); err != nil {
		return "", err
	}
	return folder, nil
}
