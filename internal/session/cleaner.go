package session

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// StartCleaner deletes the downloads of sessions unused for longer than keep,
// right away and then once per interval.
func StartCleaner(interval, keep time.Duration) {
	go func() {
		for ; ; time.Sleep(interval) {
			clean(keep)
		}
	}()
}

func clean(keep time.Duration) {
	root, err := downloadRoot()
	if err != nil {
		log.Printf("Cleanup skipped: %v", err)
		return
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Cleanup skipped: %v", err)
		}
		return
	}
	for _, e := range entries {
		// Anything that is not a session folder was put there by someone else.
		if !e.IsDir() || uuid.Validate(e.Name()) != nil {
			continue
		}
		folder := filepath.Join(root, e.Name())
		used, err := lastUsed(folder)
		if err != nil {
			log.Printf("Could not check session %s: %v", e.Name(), err)
			continue
		}
		if time.Since(used) < keep {
			continue
		}
		if err := os.RemoveAll(folder); err != nil {
			log.Printf("Could not delete session %s: %v", e.Name(), err)
			continue
		}
		log.Printf("Deleted session %s, last used %s", e.Name(), used.Format(time.DateTime))
	}
}

// lastUsed is the newest change to the folder or anything in it. Requests touch
// the folder itself, and a running job keeps writing files below it.
func lastUsed(folder string) (time.Time, error) {
	var newest time.Time
	err := filepath.WalkDir(folder, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		return nil
	})
	return newest, err
}
