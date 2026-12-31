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
		w.Write([]byte(`{"tracks":{"items":[{"track":{"name":"Song","artists":[{"name":"Band"}]}},{"track":null}]}}`))
	})
	mux.HandleFunc("/playlists/empty", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) })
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

func TestRejectedCredentials(t *testing.T) {
	fakeSpotify(t, http.StatusUnauthorized)
	if _, err := GetTrack("x"); err == nil {
		t.Error("expected an error")
	}
}
