package spotify

import "time"

type TrackInfo struct {
	Title       string
	Artist      string   // main artist
	Artists     []string // everyone credited
	Query       string   // used for yt-dlp
	Duration    time.Duration
	Album       string
	AlbumArtist string
	ReleaseDate string
	TrackNumber int
	DiscNumber  int
	CoverURL    string
}

// TrackList is a playlist, an album or some songs by one artist.
type TrackList struct {
	Name   string
	Tracks []TrackInfo
}
