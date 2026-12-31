// Package ytdlp runs the yt-dlp command line tool.
package ytdlp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// DownloadMP3 extracts audio from target (a URL or a yt-dlp search) and returns
// the paths of the files written. Cancelling ctx stops the download.
func DownloadMP3(ctx context.Context, target, outputTemplate string, extraArgs ...string) ([]string, error) {
	args := []string{
		"-x", "--audio-format", "mp3",
		"--embed-metadata",
		"--embed-thumbnail",
		"-o", outputTemplate,
		"--print", "after_move:filepath",
	}
	args = append(args, extraArgs...)
	// "--" stops target from ever being read as an option.
	args = append(args, "--", target)

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	cmd.WaitDelay = 5 * time.Second

	// Kept apart so that a warning is never mistaken for a file path.
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("yt-dlp failed: %w\n%s", err, stderr.String())
	}

	var paths []string
	for _, line := range strings.Split(stdout.String(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			paths = append(paths, line)
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("yt-dlp produced no files")
	}
	return paths, nil
}
