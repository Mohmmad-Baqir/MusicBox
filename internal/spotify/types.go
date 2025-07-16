package spotify

type SpotifyMetaData struct {
	Title     string
	Artist    string
	Album     string
	Thumbnail []byte
}

type SongMetadata struct {
	ID          string   // Spotify ID of the track
	Title       string   // Track title
	Artists     []string // List of artists
	Album       string   // Album name
	AlbumID     string   // Album Spotify ID
	AlbumCover  string   // URL of album image
	TrackNumber int      // Track number within album
	ReleaseDate string   // From album
	Genres      []string // From artist
	DurationMS  int      // Duration in ms
	SourceURL   string   // Original Spotify track/album/playlist URL
}
