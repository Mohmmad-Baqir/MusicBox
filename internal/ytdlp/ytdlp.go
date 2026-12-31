// Package ytdlp runs the yt-dlp command line tool.
package ytdlp

import (
	"MusicBox/internal/progress"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const totalPrefix = "musicbox-total:"

// PrintTotal makes yt-dlp announce the playlist size, which is then reported.
var PrintTotal = []string{"--print", "before_dl:" + totalPrefix + "%(n_entries)s"}

// EmbedTags fills in the MP3's tags and artwork from the video.
var EmbedTags = []string{"--embed-metadata", "--embed-thumbnail"}

// Video is a search result.
type Video struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Channel  string  `json:"channel"`
	Duration float64 `json:"duration"` // seconds, 0 if unknown
}

func (v Video) URL() string { return "https://www.youtube.com/watch?v=" + v.ID }

// Search returns up to limit YouTube videos, in YouTube's order.
func Search(ctx context.Context, query string, limit int) ([]Video, error) {
	cmd, done := command(ctx, "--flat-playlist", "--encoding", "utf-8",
		"--print", "%(.{id,title,channel,duration})j",
		"--", fmt.Sprintf("ytsearch%d:%s", limit, query))
	defer done()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("yt-dlp search failed: %w\n%s", err, stderr.String())
	}
	var videos []Video
	for decoder := json.NewDecoder(bytes.NewReader(out)); decoder.More(); {
		var v Video
		if err := decoder.Decode(&v); err != nil {
			return nil, fmt.Errorf("yt-dlp search: %w", err)
		}
		videos = append(videos, v)
	}
	return videos, nil
}

var (
	base, stopAll = context.WithCancel(context.Background())
	running       sync.WaitGroup
)

// Shutdown stops every running yt-dlp. Call it before exiting: they would
// otherwise carry on without the server.
func Shutdown() {
	stopAll()
	stopped := make(chan struct{})
	go func() {
		running.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
	}
}

// command prepares a yt-dlp run that ends when ctx is cancelled or on Shutdown.
// Call done once it has finished.
func command(ctx context.Context, args ...string) (cmd *exec.Cmd, done func()) {
	ctx, cancel := context.WithCancel(ctx)
	unlink := context.AfterFunc(base, cancel)
	running.Add(1)
	cmd = exec.CommandContext(ctx, "yt-dlp", args...)
	prepare(cmd)
	cmd.Cancel = func() error { return kill(cmd.Process) }
	cmd.WaitDelay = 5 * time.Second
	return cmd, func() {
		unlink()
		cancel()
		running.Done()
	}
}

// DownloadMP3 extracts audio from target (a URL or a yt-dlp search) and returns
// the paths of the files written, reporting each one as it is saved. On error it
// still returns the files saved so far. Cancelling ctx stops the download.
func DownloadMP3(ctx context.Context, report progress.Reporter, target, outputTemplate string, extraArgs ...string) ([]string, error) {
	args := []string{
		"-x", "--audio-format", "mp3",
		"-o", outputTemplate,
		"--print", "after_move:filepath",
		// Windows would otherwise print paths in a legacy code page, mangling
		// titles that are not plain English.
		"--encoding", "utf-8",
	}
	args = append(args, extraArgs...)
	// "--" stops target from ever being read as an option.
	args = append(args, "--", target)

	cmd, done := command(ctx, args...)
	defer done()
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
