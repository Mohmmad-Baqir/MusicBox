package youtube

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/progress"
	"MusicBox/internal/utility"
	"MusicBox/internal/ytdlp"
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
)

func GetAudio(ctx context.Context, info matcher.MediaLink, dirPath string, report progress.Reporter) (utility.SuccessfullyDownloadResponse, error) {
	// Work in a folder of our own: another download may want the same video.
	workDir, err := os.MkdirTemp(dirPath, ".p-") // short, as paths can get long
	if err != nil {
		return utility.SuccessfullyDownloadResponse{}, err
	}
	defer os.RemoveAll(workDir)
	saved := &mover{Reporter: report, from: workDir, to: dirPath}

	switch info.LinkType {
	case matcher.Track:
		report.Total(1)
		// Many videos have no artist; the prefix is left out for those.
		_, err := ytdlp.DownloadMP3(ctx, saved, info.Link, filepath.Join(workDir, "tracks", "%(artist&{} - |)s%(title)s.%(ext)s"), append([]string{"--no-playlist"}, ytdlp.EmbedTags...)...)
		if err == nil {
			err = saved.err
		}
		if err != nil {
			return utility.SuccessfullyDownloadResponse{}, err
		}
		files := saved.files
		dir, name := filepath.Split(files[len(files)-1])
		return utility.NewSuccessfullyDownloadResponse(filepath.Clean(dir), name, "Track", 1), nil
	case matcher.Playlist:
		_, err := ytdlp.DownloadMP3(ctx, saved, info.Link, filepath.Join(workDir, "%(playlist_title)s", "%(title)s.%(ext)s"), append(ytdlp.EmbedTags, ytdlp.PrintTotal...)...)
		if err == nil {
			err = saved.err
		}
		files := saved.files
		// One unavailable video makes yt-dlp fail even if the rest were saved.
		if err != nil && len(files) > 0 && ctx.Err() == nil {
			log.Printf("Playlist only partly downloaded: %v", err)
			err = nil
		}
		if err != nil {
			return utility.SuccessfullyDownloadResponse{}, err
		}
		return utility.NewSuccessfullyDownloadResponse(filepath.Dir(files[len(files)-1]), "", "Playlist", len(files)), nil
	default:
		return utility.SuccessfullyDownloadResponse{}, errors.New("No Youtube option of this type")
	}
}

// mover moves each finished song to the same place below another folder before
// reporting it.
type mover struct {
	progress.Reporter
	from, to string
	files    []string
	err      error // the last song that could not be moved
}

func (m *mover) Saved(path string) {
	target, err := m.move(path)
	if err != nil {
		m.err = err
		return
	}
	m.files = append(m.files, target)
	m.Reporter.Saved(target)
}

func (m *mover) move(path string) (string, error) {
	rel, err := filepath.Rel(m.from, path)
	if err != nil {
		return "", err
	}
	target := filepath.Join(m.to, rel)
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return "", err
	}
	return target, utility.ReplaceFile(path, target)
}
