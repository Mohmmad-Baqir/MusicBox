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
	mux.HandleFunc("/artists/a1", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"name":"Band"}`)) })
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("q"); q != `artist:"Band"` {
			t.Errorf("searched for %q", q)
		}
		w.Write([]byte(`{"tracks":{"items":[
			{"name":"Song","artists":[{"id":"a1","name":"Band"}]},
			{"name":"Duet","artists":[{"id":"a2","name":"Other"},{"id":"a1","name":"Band"}]},
			{"name":"Namesake","artists":[{"id":"a3","name":"Band"}]}]}}`))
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
	tracks, err := GetPlaylistTracks("ok")
	if err != nil || len(tracks) != 1 || tracks[0].Query != "Song - Band" {
		t.Errorf("got %+v, %v", tracks, err)
	}
	for _, id := range []string{"empty", "missing"} {
		if _, err := GetPlaylistTracks(id); err == nil {
			t.Errorf("%s: expected an error", id)
		}
	}
}

func TestGetArtist(t *testing.T) {
	fakeSpotify(t, http.StatusOK)
	tracks, err := GetArtist("a1")
	if err != nil || len(tracks) != 2 || tracks[0].Title != "Song" || tracks[1].Title != "Duet" {
		t.Errorf("got %+v, %v", tracks, err)
	}
}

func TestRejectedCredentials(t *testing.T) {
	fakeSpotify(t, http.StatusUnauthorized)
	if _, err := GetTrack("x"); err == nil {
		t.Error("expected an error")
	}
}
