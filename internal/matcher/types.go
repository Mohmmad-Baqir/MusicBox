package matcher

import (
	"errors"
	"fmt"
	"net/url"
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

func DetermineType(rawURL string) (error, MediaLink) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err, MediaLink{}
	}

	host := parsed.Host                                             // e.g. open.spotify.com
	pathParts := strings.Split(strings.Trim(parsed.Path, "/"), "/") // ["track", "abc123"]

	if len(pathParts) < 1 {
		return UndeterminedTypeError, MediaLink{}
	}

	if strings.Contains(host, "spotify") {

		info := MediaLink{MediaType: Spotify, Link: rawURL, Id: pathParts[1]}

		switch pathParts[0] {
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
		fmt.Println(info)
		return nil, info
	} else if strings.Contains(host, "youtu") {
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
	} else {
		return UndeterminedPlatformError, MediaLink{}
	}
}
