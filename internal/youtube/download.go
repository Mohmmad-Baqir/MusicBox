package youtube

import (
	"MusicBox/internal/matcher"
	"MusicBox/internal/progress"
	"MusicBox/internal/utility"
	"MusicBox/internal/ytdlp"
	"context"
	"errors"
	"log"
	"path/filepath"
)

func GetAudio(ctx context.Context, info matcher.MediaLink, dirPath string, report progress.Reporter) (utility.SuccessfullyDownloadResponse, error) {
	switch info.LinkType {
	case matcher.Track:
		report.Total(1)
		// Many videos have no artist; the prefix is left out for those.
		files, err := ytdlp.DownloadMP3(ctx, report, info.Link, filepath.Join(dirPath, "tracks", "%(artist&{} - |)s%(title)s.%(ext)s"), append([]string{"--no-playlist"}, ytdlp.EmbedTags...)...)
		if err != nil {
			return utility.SuccessfullyDownloadResponse{}, err
		}
		dir, name := filepath.Split(files[len(files)-1])
		return utility.NewSuccessfullyDownloadResponse(filepath.Clean(dir), name, "Track", 1), nil
	case matcher.Playlist:
		files, err := ytdlp.DownloadMP3(ctx, report, info.Link, filepath.Join(dirPath, "%(playlist_title)s", "%(title)s.%(ext)s"), append(ytdlp.EmbedTags, ytdlp.PrintTotal...)...)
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
