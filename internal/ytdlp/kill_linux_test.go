package ytdlp

import (
	"MusicBox/internal/progress"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Cancelling must also stop the processes yt-dlp starts, such as ffmpeg.
func TestCancelStopsChildren(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "child")
	script := "#!/bin/sh\nsleep 60 >/dev/null 2>&1 &\necho $! > " + pidFile + ".new\nmv " + pidFile + ".new " + pidFile + "\nwait\n"
	if err := os.WriteFile(filepath.Join(dir, "yt-dlp"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() {
		_, err := DownloadMP3(ctx, progress.Discard, "x", "y")
		finished <- err
	}()
	var pid []byte
	for deadline := time.Now().Add(5 * time.Second); len(pid) == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the child never started")
		}
		pid, _ = os.ReadFile(pidFile)
	}
	cancel()
	if err := <-finished; err == nil {
		t.Error("expected an error after cancelling")
	}

	stat := "/proc/" + strings.TrimSpace(string(pid)) + "/stat"
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		// A dead process may linger as a zombie until something collects it.
		if state, err := os.ReadFile(stat); err != nil || strings.Contains(string(state), ") Z ") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the child is still running")
		}
	}
}
