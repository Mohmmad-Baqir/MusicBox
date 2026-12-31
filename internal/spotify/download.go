package spotify

import (
	"MusicBox/internal/progress"
	"MusicBox/internal/utility"
	"MusicBox/internal/ytdlp"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	searchResults = 10
	maxAttempts   = 2 // YouTube sometimes refuses a video, so try the runner-up
)

// downloadAudio finds the track on YouTube, saves it as name.mp3 in outputDir
// and returns that folder.
func downloadAudio(ctx context.Context, track TrackInfo, outputDir, name string, report progress.Reporter) (string, error) {
	videos, err := ytdlp.Search(ctx, track.Query, searchResults)
	if err != nil {
		return "", err
	}
	videos = rank(track, videos)
	if len(videos) == 0 {
		return "", errors.New("no YouTube video matches the track")
	}

	// Work in a folder of our own: another track may use the same video, and
	// nothing half-finished is left behind.
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}
	workDir, err := os.MkdirTemp(outputDir, ".partial-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(workDir)

	var files []string
	for _, video := range videos[:min(maxAttempts, len(videos))] {
		// Named after the video, or yt-dlp would resume the previous one's file.
		files, err = ytdlp.DownloadMP3(ctx, progress.Discard, video.URL(), filepath.Join(workDir, video.ID+".%(ext)s"), "--no-playlist")
		if err == nil || ctx.Err() != nil {
			break
		}
		log.Printf("Video %s for %q failed: %v", video.ID, track.Query, err)
	}
	if err != nil {
		return "", err
	}

	cover := ""
	if track.CoverURL != "" {
		if cover, err = saveCover(ctx, track.CoverURL, workDir); err != nil {
			log.Printf("No artwork for %q: %v", track.Query, err)
			cover = ""
		}
	}
	tagged := filepath.Join(workDir, "tagged.mp3")
	err = writeTags(ctx, track, files[len(files)-1], cover, tagged)
	if err != nil && cover != "" && ctx.Err() == nil {
		log.Printf("Leaving out the artwork for %q: %v", track.Query, err)
		err = writeTags(ctx, track, files[len(files)-1], "", tagged)
	}
	if err != nil {
		return "", err
	}
	target := filepath.Join(outputDir, name+".mp3")
	if err := utility.ReplaceFile(tagged, target); err != nil {
		return "", err
	}
	report.Saved(target)
	return outputDir, nil
}

// fileNames names each track "Artist - Title", numbering any repeats.
func fileNames(tracks []TrackInfo) []string {
	names := make([]string, len(tracks))
	used := make(map[string]bool)
	for i, t := range tracks {
		base := fileName(t)
		name := base
		// Windows ignores case in file names.
		for n := 2; used[strings.ToLower(name)]; n++ {
			name = fmt.Sprintf("%s (%d)", base, n)
		}
		used[strings.ToLower(name)] = true
		names[i] = name
	}
	return names
}

func fileName(t TrackInfo) string {
	name := t.Title
	if t.Artist != "" {
		name = t.Artist + " - " + t.Title
	}
	return safeName(name, 80)
}

// folderName includes part of the Spotify ID, as different playlists can share a
// name. Downloading the same one again reuses its folder.
func folderName(name, id string) string {
	return strings.TrimSpace(safeName(name, 40) + " [" + id[:min(6, len(id))] + "]")
}

// safeName makes name usable as a file or folder name on any system, keeping at
// most limit characters.
func safeName(name string, limit int) string {
	name = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, name)
	// Short names keep the whole path near Windows' 260 character limit. Linux
	// allows 255 bytes per name.
	count := 0
	for i := range name {
		if count == limit || i > 200 {
			name = name[:i]
			break
		}
		count++
	}
	return strings.Trim(name, " .")
}

func DownloadTrack(ctx context.Context, id, baseFolder string, report progress.Reporter) (string, error) {
	track, err := GetTrack(id)
	if err != nil {
		return "", err
	}
	report.Total(1)
	return downloadAudio(ctx, track, filepath.Join(baseFolder, "tracks"), fileName(track), report)
}

func DownloadTrackList(ctx context.Context, id, baseFolder, style string, report progress.Reporter) ([]string, error) {
	var (
		list TrackList
		err  error
	)
	switch style {
	case "playlist":
		list, err = GetPlaylist(id)
	case "album":
		list, err = GetAlbum(id)
	case "artist":
		list, err = GetArtist(id)
	default:
		err = fmt.Errorf("unsupported Spotify type %q", style)
	}
	if err != nil {
		return nil, err
	}

	tracks := list.Tracks
	folder := filepath.Join(baseFolder, style, folderName(list.Name, id))
	report.Total(len(tracks))

	var wg sync.WaitGroup
	var mu sync.Mutex
	var paths []string
	sem := make(chan struct{}, 5) // limit concurrency to 5 goroutines

	names := fileNames(tracks)
	for i, t := range tracks {
		wg.Add(1)
		go func(t TrackInfo, name string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			path, err := downloadAudio(ctx, t, folder, name, report)
			if err != nil {
				log.Printf("Error downloading %q: %v", t.Query, err)
				return
			}
			mu.Lock()
			paths = append(paths, path)
			mu.Unlock()
		}(t, names[i])
	}
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("all %d tracks failed", len(tracks))
	}
	return paths, nil
}
