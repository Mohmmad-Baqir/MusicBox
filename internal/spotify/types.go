package spotify

type SpotifyMetaData struct {
	Title     string
	Artist    string
	Album     string
	Thumbnail []byte
}

type TrackInfo struct {
	Title  string
	Artist string
	Query  string // used for yt-dlp
}
