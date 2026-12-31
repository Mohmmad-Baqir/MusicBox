package utility

import (
	"log"
	"os"
	"time"
)

// ReplaceFile moves source to target, replacing an older copy. Windows refuses
// that while the older copy is being played. If it stays in use, it is kept.
func ReplaceFile(source, target string) error {
	var err error
	for range 5 {
		if err = os.Rename(source, target); err == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	if info, statErr := os.Stat(target); statErr == nil && info.Mode().IsRegular() {
		log.Printf("Keeping the older copy: %v", err)
		return nil
	}
	return err
}
