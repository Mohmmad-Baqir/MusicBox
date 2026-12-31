package matcher

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

type MediaType string
type LinkType string

const (
	Spotify  MediaType = "spotify"
	YouTube  MediaType = "youtube"
	Track    LinkType  = "track"
	Album    LinkType  = "album"
	Playlist LinkType  = "playlist"
	artist   LinkType  = "artist"
)

var (
	UndeterminedPlatformError = errors.New("Platform doesn't fit with available types")
	UndeterminedTypeError     = errors.New("Doesn't contain this type")
)

func IsValidMediaType(m MediaType) bool {
	return m == Spotify || m == YouTube
}
func IsValidLinkType(t LinkType) bool {
	return t == Track || t == Album || t == Playlist
}

type MediaLink struct {
	Link      string
	MediaType `json:"platform"`
	LinkType  `json:"type"`
	Id        string `json:"id"`
}

var spotifyID = regexp.MustCompile(`^[A-Za-z0-9]+$`)

func DetermineType(rawURL string) (error, MediaLink) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err, MediaLink{}
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return UndeterminedPlatformError, MediaLink{}
	}

	// Hosts are matched exactly: YouTube links are handed to yt-dlp, which would
	// otherwise fetch whatever server a lookalike host points at.
	switch strings.ToLower(parsed.Hostname()) {
	case "open.spotify.com":
		return spotifyLink(rawURL, parsed)
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		return youtubeLink(rawURL, parsed)
	case "youtu.be":
		if strings.Trim(parsed.Path, "/") == "" {
			return UndeterminedTypeError, MediaLink{}
		}
		return nil, MediaLink{MediaType: YouTube, LinkType: Track, Link: rawURL}
	default:
		return UndeterminedPlatformError, MediaLink{}
	}
}

func spotifyLink(rawURL string, parsed *url.URL) (error, MediaLink) {
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/") // ["track", "abc123"]
	if strings.HasPrefix(parts[0], "intl-") {                   // localized links: /intl-de/track/abc123
		parts = parts[1:]
	}
	if len(parts) < 2 || !spotifyID.MatchString(parts[1]) {
		return UndeterminedTypeError, MediaLink{}
	}

	info := MediaLink{MediaType: Spotify, Link: rawURL, Id: parts[1]}
	switch parts[0] {
	case "track":
		info.LinkType = Track
	case "album":
		info.LinkType = Album
	case "playlist":
		info.LinkType = Playlist
	case "artist":
		info.LinkType = artist
	default:
		return UndeterminedTypeError, MediaLink{}
	}
	return nil, info
}

func youtubeLink(rawURL string, parsed *url.URL) (error, MediaLink) {
	info := MediaLink{MediaType: YouTube, Link: rawURL}
	query := parsed.Query()
	if strings.Contains(parsed.Path, "watch") && query.Has("v") {
		info.LinkType = Track
	} else if strings.Contains(parsed.Path, "playlist") || query.Has("list") {
		info.LinkType = Playlist
	} else {
		return UndeterminedTypeError, MediaLink{}
	}
	return nil, info
}
