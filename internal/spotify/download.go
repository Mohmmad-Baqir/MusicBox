package spotify

import (
	"MusicBox/internal/ytdlp"
	"context"
	"fmt"
	"log"
	"path/filepath"
	"sync"
)

// downloadAudio finds the track on YouTube and returns the folder it was saved in.
func downloadAudio(ctx context.Context, track TrackInfo, outputDir string) (string, error) {
	files, err := ytdlp.DownloadMP3(ctx, "ytsearch1:"+track.Query, filepath.Join(outputDir, "%(title)s.%(ext)s"))
	if err != nil {
		return "", err
	}
	return filepath.Dir(files[len(files)-1]), nil
}

func DownloadTrack(ctx context.Context, id, baseFolder string) (string, error) {
	track, err := GetTrack(id)
	if err != nil {
		return "", err
	}
	return downloadAudio(ctx, track, filepath.Join(baseFolder, "tracks"))
}

func DownloadTrackList(ctx context.Context, id, baseFolder, style string) ([]string, error) {
	var (
		tracks []TrackInfo
		err    error
	)
	switch style {
	case "playlist":
		tracks, err = GetPlaylistTracks(id)
	case "album":
		tracks, err = GetAlbum(id)
	case "artist":
		tracks, err = GetArtist(id)
	default:
		err = fmt.Errorf("unsupported Spotify type %q", style)
	}
	if err != nil {
		return nil, err
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var paths []string
	sem := make(chan struct{}, 5) // limit concurrency to 5 goroutines

	for _, t := range tracks {
		wg.Add(1)
		go func(t TrackInfo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			path, err := downloadAudio(ctx, t, filepath.Join(baseFolder, style))
			if err != nil {
				log.Printf("Error downloading %q: %v", t.Query, err)
				return
			}
			mu.Lock()
			paths = append(paths, path)
			mu.Unlock()
		}(t)
	}
	wg.Wait()
	if len(paths) == 0 {
		return nil, fmt.Errorf("all %d tracks failed", len(tracks))
	}
	return paths, nil
}
