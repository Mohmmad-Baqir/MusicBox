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

type apiArtist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type apiAlbum struct {
	Name        string      `json:"name"`
	Artists     []apiArtist `json:"artists"`
	ReleaseDate string      `json:"release_date"`
	Images      []struct {
		URL string `json:"url"`
	} `json:"images"` // largest first
}

type apiTrack struct {
	Name        string      `json:"name"`
	Artists     []apiArtist `json:"artists"`
	Album       apiAlbum    `json:"album"`
	DurationMS  int         `json:"duration_ms"`
	TrackNumber int         `json:"track_number"`
	DiscNumber  int         `json:"disc_number"`
}

func (t apiTrack) artist() string {
	if len(t.Artists) == 0 {
		return ""
	}
	return t.Artists[0].Name
}

func (t apiTrack) info() TrackInfo {
	info := TrackInfo{
		Title:       t.Name,
		Artist:      t.artist(),
		Query:       fmt.Sprintf("%s - %s", t.Name, t.artist()),
		Duration:    time.Duration(t.DurationMS) * time.Millisecond,
		Album:       t.Album.Name,
		ReleaseDate: t.Album.ReleaseDate,
		TrackNumber: t.TrackNumber,
		DiscNumber:  t.DiscNumber,
	}
	for _, a := range t.Artists {
		info.Artists = append(info.Artists, a.Name)
	}
	if len(t.Album.Artists) > 0 {
		info.AlbumArtist = t.Album.Artists[0].Name
	}
	if len(t.Album.Images) > 0 {
		info.CoverURL = t.Album.Images[0].URL
	}
	return info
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
		apiAlbum
		Tracks struct {
			Items []apiTrack `json:"items"`
		} `json:"tracks"`
	}
	if err := get("/albums/"+id, &result); err != nil {
		return nil, err
	}
	// Tracks inside an album do not repeat its details.
	for i := range result.Tracks.Items {
		result.Tracks.Items[i].Album = result.apiAlbum
	}
	return trackInfos(result.Tracks.Items)
}

// GetArtist returns some of the artist's songs. Spotify removed its top tracks
// endpoint in February 2026, so this searches by name and keeps exact matches.
func GetArtist(id string) ([]TrackInfo, error) {
	var artist struct {
		Name string `json:"name"`
	}
	if err := get("/artists/"+id, &artist); err != nil {
		return nil, err
	}
	if artist.Name == "" {
		return nil, errors.New("spotify returned an artist without a name")
	}

	query := url.Values{
		"type":   {"track"},
		"market": {"US"},
		"limit":  {"10"}, // the most Spotify allows
		"q":      {`artist:"` + strings.ReplaceAll(artist.Name, `"`, "") + `"`},
	}
	var result struct {
		Tracks struct {
			Items []apiTrack `json:"items"`
		} `json:"tracks"`
	}
	if err := get("/search?"+query.Encode(), &result); err != nil {
		return nil, err
	}
	var tracks []apiTrack
	for _, t := range result.Tracks.Items {
		// Other artists can share the name.
		for _, a := range t.Artists {
			if a.ID == id {
				tracks = append(tracks, t)
				break
			}
		}
	}
	return trackInfos(tracks)
}

func GetPlaylistTracks(id string) ([]TrackInfo, error) {
	var result struct {
		Items struct {
			Items []struct {
				Item apiTrack `json:"item"`
			} `json:"items"`
		} `json:"items"`
	}
	if err := get("/playlists/"+id, &result); err != nil {
		return nil, err
	}
	var tracks []apiTrack
	for _, item := range result.Items.Items {
		tracks = append(tracks, item.Item)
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
