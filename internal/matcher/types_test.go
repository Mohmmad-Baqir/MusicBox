package matcher

import "testing"

func TestDetermineType(t *testing.T) {
	for _, tc := range []struct {
		url      string
		platform MediaType
		link     LinkType
		id       string
	}{
		{"https://open.spotify.com/track/abc123?si=x", Spotify, Track, "abc123"},
		{"https://open.spotify.com/intl-de/album/abc123", Spotify, Album, "abc123"},
		{"https://open.spotify.com/playlist/abc123", Spotify, Playlist, "abc123"},
		{"https://open.spotify.com/artist/abc123", Spotify, artist, "abc123"},
		{"https://www.youtube.com/watch?v=abc&list=def", YouTube, Track, ""},
		{"https://music.youtube.com/playlist?list=def", YouTube, Playlist, ""},
		{"https://youtu.be/abc", YouTube, Track, ""},
		// Rejected
		{"", "", "", ""},
		{"https://open.spotify.com", "", "", ""},
		{"https://open.spotify.com/track", "", "", ""},
		{"https://open.spotify.com/intl-de", "", "", ""},
		{"https://open.spotify.com/track/..%2F..%2Fme", "", "", ""},
		{"https://youtu.be/", "", "", ""},
		{"https://youtu.attacker.example/watch?v=1", "", "", ""},
		{"https://youtube.com@attacker.example/watch?v=1", "", "", ""},
		{"file://youtube.com/watch?v=1", "", "", ""},
	} {
		err, got := DetermineType(tc.url)
		if (err != nil) != (tc.platform == "") {
			t.Errorf("%q: unexpected error %v", tc.url, err)
		}
		if got.MediaType != tc.platform || got.LinkType != tc.link || got.Id != tc.id {
			t.Errorf("%q: got %+v", tc.url, got)
		}
	}
}
