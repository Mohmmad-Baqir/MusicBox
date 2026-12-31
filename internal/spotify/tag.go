package spotify

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// writeTags copies the MP3 at source to target with Spotify's tags and, if
// cover is not empty, that image as artwork.
func writeTags(ctx context.Context, track TrackInfo, source, cover, target string) error {
	args := []string{"-nostdin", "-y", "-v", "error", "-i", source}
	if cover != "" {
		args = append(args, "-i", cover, "-map", "0:a", "-map", "1:v", "-disposition:v", "attached_pic", "-metadata:s:v", "comment=Cover (front)")
	} else {
		args = append(args, "-map", "0:a")
	}
	args = append(args, "-c", "copy", "-map_metadata", "-1", "-id3v2_version", "3")
	for _, tag := range [][2]string{
		{"title", track.Title},
		{"artist", strings.Join(track.Artists, ", ")},
		{"album", track.Album},
		{"album_artist", track.AlbumArtist},
		{"date", track.ReleaseDate},
		{"track", number(track.TrackNumber)},
		{"disc", number(track.DiscNumber)},
	} {
		if tag[1] != "" {
			args = append(args, "-metadata", tag[0]+"="+tag[1])
		}
	}
	if out, err := exec.CommandContext(ctx, "ffmpeg", append(args, target)...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg failed: %w\n%s", err, out)
	}
	return nil
}

func number(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// saveCover downloads the artwork into dir and returns its path.
func saveCover(ctx context.Context, url, dir string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status %s", resp.Status)
	}
	path := filepath.Join(dir, "cover.jpg")
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, io.LimitReader(resp.Body, 10<<20))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return path, err
}
