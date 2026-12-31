// Package ytdlp runs the yt-dlp command line tool.
package ytdlp

import (
	"MusicBox/internal/progress"
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const totalPrefix = "musicbox-total:"

// PrintTotal makes yt-dlp announce the playlist size, which is then reported.
var PrintTotal = []string{"--print", "before_dl:" + totalPrefix + "%(n_entries)s"}

// DownloadMP3 extracts audio from target (a URL or a yt-dlp search) and returns
// the paths of the files written, reporting each one as it is saved. On error it
// still returns the files saved so far. Cancelling ctx stops the download.
func DownloadMP3(ctx context.Context, report progress.Reporter, target, outputTemplate string, extraArgs ...string) ([]string, error) {
	args := []string{
		"-x", "--audio-format", "mp3",
		"--embed-metadata",
		"--embed-thumbnail",
		"-o", outputTemplate,
		"--print", "after_move:filepath",
		// Windows would otherwise print paths in a legacy code page, mangling
		// titles that are not plain English.
		"--encoding", "utf-8",
	}
	args = append(args, extraArgs...)
	// "--" stops target from ever being read as an option.
	args = append(args, "--", target)

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	cmd.Cancel = func() error { return kill(cmd.Process) }
	cmd.WaitDelay = 5 * time.Second

	// Kept apart so that a warning is never mistaken for a file path.
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("yt-dlp failed: %w", err)
	}

	var paths []string
	lines := bufio.NewScanner(stdout)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if total, ok := strings.CutPrefix(line, totalPrefix); ok {
			if n, err := strconv.Atoi(total); err == nil {
				report.Total(n)
			}
		} else if line != "" {
			paths = append(paths, line)
			report.Saved(line)
		}
	}
	if err := cmd.Wait(); err != nil {
		return paths, fmt.Errorf("yt-dlp failed: %w\n%s", err, stderr.String())
	}
	if len(paths) == 0 {
		return nil, errors.New("yt-dlp produced no files")
	}
	return paths, nil
}
