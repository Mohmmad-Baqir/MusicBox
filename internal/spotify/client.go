package spotify

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	tokenURL = "https://accounts.spotify.com/api/token"
	apiURL   = "https://api.spotify.com/v1"

	httpClient = &http.Client{Timeout: 15 * time.Second}

	tokenMu   sync.Mutex
	token     string
	expiresAt time.Time
)

func accessToken() (string, error) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	if token != "" && time.Now().Before(expiresAt) {
		return token, nil
	}

	clientID, clientSecret := os.Getenv("CLIENT_ID"), os.Getenv("CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return "", errors.New("CLIENT_ID and CLIENT_SECRET must be set")
	}

	data := url.Values{"grant_type": {"client_credentials"}}
	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(clientID, clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := doJSON(req, &body); err != nil {
		return "", fmt.Errorf("spotify token: %w", err)
	}
	token = body.AccessToken
	expiresAt = time.Now().Add(time.Duration(body.ExpiresIn-30) * time.Second)
	return token, nil
}

func doJSON(req *http.Request, out any) error {
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func get(path string, out any) error {
	token, err := accessToken()
	if err != nil {
		return err
	}
	req, err := http.NewRequest("GET", apiURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if err := doJSON(req, out); err != nil {
		return fmt.Errorf("spotify %s: %w", path, err)
	}
	return nil
}

type apiTrack struct {
	Name    string `json:"name"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
}

func (t apiTrack) artist() string {
	if len(t.Artists) == 0 {
		return ""
	}
	return t.Artists[0].Name
}

func (t apiTrack) info() TrackInfo {
	return TrackInfo{
		Title:  t.Name,
		Artist: t.artist(),
		Query:  fmt.Sprintf("%s - %s", t.Name, t.artist()),
	}
}

func GetTrack(id string) (TrackInfo, error) {
	var track apiTrack
	if err := get("/tracks/"+id, &track); err != nil {
		return TrackInfo{}, err
	}
	if track.Name == "" {
		return TrackInfo{}, errors.New("spotify returned a track without a name")
	}
	return track.info(), nil
}

func GetAlbum(id string) ([]TrackInfo, error) {
	var result struct {
		Tracks struct {
			Items []apiTrack `json:"items"`
		} `json:"tracks"`
	}
	if err := get("/albums/"+id, &result); err != nil {
		return nil, err
	}
	return trackInfos(result.Tracks.Items)
}

func GetArtist(id string) ([]TrackInfo, error) {
	var result struct {
		Tracks []apiTrack `json:"tracks"`
	}
	if err := get("/artists/"+id+"/top-tracks?market=US", &result); err != nil {
		return nil, err
	}
	return trackInfos(result.Tracks)
}

func GetPlaylistTracks(id string) ([]TrackInfo, error) {
	var result struct {
		Tracks struct {
			Items []struct {
				Track apiTrack `json:"track"`
			} `json:"items"`
		} `json:"tracks"`
	}
	if err := get("/playlists/"+id, &result); err != nil {
		return nil, err
	}
	var tracks []apiTrack
	for _, item := range result.Tracks.Items {
		tracks = append(tracks, item.Track)
	}
	return trackInfos(tracks)
}

// trackInfos skips nameless entries (removed or unavailable tracks), which would
// otherwise search YouTube for " - " and download something unrelated.
func trackInfos(tracks []apiTrack) ([]TrackInfo, error) {
	var infos []TrackInfo
	for _, t := range tracks {
		if t.Name != "" {
			infos = append(infos, t.info())
		}
	}
	if len(infos) == 0 {
		return nil, errors.New("spotify returned no tracks")
	}
	return infos, nil
}
