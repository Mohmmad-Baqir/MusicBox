package spotify

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func fakeSpotify(t *testing.T, tokenStatus int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(tokenStatus)
		w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
	})
	mux.HandleFunc("/playlists/ok", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Error("missing bearer token")
		}
		w.Write([]byte(`{"items":{"items":[{"item":{"name":"Song","artists":[{"name":"Band"}]}},{"item":null}]}}`))
	})
	mux.HandleFunc("/playlists/empty", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) })
	// a3 shares its name with a1, whose songs fill the first search page.
	mux.HandleFunc("/artists/a3", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"name":"Band"}`)) })
	mux.HandleFunc("/artists/a1/albums", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"items":[]}`)) })
	mux.HandleFunc("/artists/a3/albums", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"items":[{"id":"lp"}]}`)) })
	mux.HandleFunc("/albums/lp", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"LP","tracks":{"items":[
			{"name":"namesake","artists":[{"id":"a3","name":"Band"}]},
			{"name":"Deep Cut","artists":[{"id":"a3","name":"Band"}]},
			{"name":"Guest","artists":[{"id":"a9","name":"Other"}]}]}}`))
	})
	mux.HandleFunc("/artists/a1", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"name":"Band"}`)) })
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("q"); q != `artist:"Band"` {
			t.Errorf("searched for %q", q)
		}
		if r.URL.Query().Get("offset") == "10" {
			w.Write([]byte(`{"tracks":{"next":null,"items":[{"name":"Namesake","artists":[{"id":"a3","name":"Band"}]}]}}`))
			return
		}
		w.Write([]byte(`{"tracks":{"next":"more","items":[
			{"name":"Song","artists":[{"id":"a1","name":"Band"}]},
			{"name":"Duet","artists":[{"id":"a2","name":"Other"},{"id":"a1","name":"Band"}]},
			{"name":"Unrelated","artists":[{"id":"a4","name":"Band"}]}]}}`))
	})
	// Three pages of a playlist and two of an album. A failing page must not
	// pass for a short list.
	mux.HandleFunc("/playlists/long", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":{"next":"more","items":[{"item":{"name":"1"}},{"item":null}]}}`))
	})
	mux.HandleFunc("/playlists/long/items", func(w http.ResponseWriter, r *http.Request) {
		switch offset := r.URL.Query().Get("offset"); offset {
		case "2":
			w.Write([]byte(`{"next":"more","items":[{"item":{"name":"3"}}]}`))
		case "3":
			w.Write([]byte(`{"next":null,"items":[{"item":{"name":"4"}}]}`))
		default:
			t.Errorf("unexpected offset %q", offset)
		}
	})
	mux.HandleFunc("/playlists/cut", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":{"next":"more","items":[{"item":{"name":"1"}}]}}`))
	})
	mux.HandleFunc("/albums/long", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"LP","tracks":{"next":"more","items":[{"name":"1"}]}}`))
	})
	mux.HandleFunc("/albums/long/tracks", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"next":null,"items":[{"name":"2"}]}`))
	})
	server := httptest.NewServer(mux)

	oldToken, oldAPI := tokenURL, apiURL
	tokenURL, apiURL, token = server.URL+"/token", server.URL, ""
	t.Cleanup(func() {
		server.Close()
		tokenURL, apiURL, token = oldToken, oldAPI, ""
	})
	t.Setenv("CLIENT_ID", "id")
	t.Setenv("CLIENT_SECRET", "secret")
}

func TestGetPlaylistTracks(t *testing.T) {
	fakeSpotify(t, http.StatusOK)
	list, err := GetPlaylist("ok")
	if tracks := list.Tracks; err != nil || len(tracks) != 1 || tracks[0].Query != "Song - Band" {
		t.Errorf("got %+v, %v", list, err)
	}
	for _, id := range []string{"empty", "missing"} {
		if _, err := GetPlaylist(id); err == nil {
			t.Errorf("%s: expected an error", id)
		}
	}
}

func TestReadsEveryPage(t *testing.T) {
	fakeSpotify(t, http.StatusOK)
	list, err := GetPlaylist("long")
	if tracks := list.Tracks; err != nil || len(tracks) != 3 || tracks[2].Title != "4" {
		t.Errorf("playlist: got %+v, %v", list, err)
	}
	list, err = GetAlbum("long")
	if tracks := list.Tracks; err != nil || list.Name != "LP" || len(tracks) != 2 || tracks[1].Title != "2" || tracks[1].Album != "LP" {
		t.Errorf("album: got %+v, %v", list, err)
	}
	if list, err := GetPlaylist("cut"); err == nil {
		t.Errorf("a missing page went unnoticed: %+v", list)
	}
}

func TestGetArtist(t *testing.T) {
	fakeSpotify(t, http.StatusOK)
	list, err := GetArtist("a1")
	if tracks := list.Tracks; err != nil || list.Name != "Band" || len(tracks) != 2 || tracks[0].Title != "Song" || tracks[1].Title != "Duet" {
		t.Errorf("got %+v, %v", list, err)
	}
}

func TestGetArtistWithSharedName(t *testing.T) {
	fakeSpotify(t, http.StatusOK)
	list, err := GetArtist("a3")
	if tracks := list.Tracks; err != nil || len(tracks) != 2 || tracks[0].Title != "Namesake" || tracks[1].Title != "Deep Cut" || tracks[1].Album != "LP" {
		t.Errorf("got %+v, %v", list, err)
	}
}

func TestRejectedCredentials(t *testing.T) {
	fakeSpotify(t, http.StatusUnauthorized)
	if _, err := GetTrack("x"); err == nil {
		t.Error("expected an error")
	}
}
