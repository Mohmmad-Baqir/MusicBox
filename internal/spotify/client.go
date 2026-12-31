package spotify

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	tokenURL = "https://accounts.spotify.com/api/token"
	apiURL   = "https://api.spotify.com/v1"

	httpClient = &http.Client{Timeout: 15 * time.Second}

	tokenMu                sync.Mutex
	clientID, clientSecret string
	token                  string
	expiresAt              time.Time
)

// ErrRejected means that Spotify does not accept the credentials.
var ErrRejected = errors.New("spotify does not accept the client ID and secret")

// SetCredentials changes the Spotify app used from the next request on.
func SetCredentials(id, secret string) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	clientID, clientSecret, token = id, secret, ""
}

// CheckCredentials asks Spotify for a token without keeping it.
func CheckCredentials(id, secret string) error {
	_, _, err := requestToken(id, secret)
	return err
}

func accessToken() (string, error) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	if token != "" && time.Now().Before(expiresAt) {
		return token, nil
	}

	if clientID == "" || clientSecret == "" {
		return "", errors.New("the Spotify client ID and secret are not set")
	}
	var err error
	token, expiresAt, err = requestToken(clientID, clientSecret)
	return token, err
}

func requestToken(id, secret string) (string, time.Time, error) {
	data := url.Values{"grant_type": {"client_credentials"}}
	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", time.Time{}, err
	}
	req.SetBasicAuth(id, secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := doJSON(req, &body); err != nil {
		var status statusError
		if errors.As(err, &status) && (status == http.StatusBadRequest || status == http.StatusUnauthorized) {
			return "", time.Time{}, ErrRejected
		}
		return "", time.Time{}, fmt.Errorf("spotify token: %w", err)
	}
	return body.AccessToken, time.Now().Add(time.Duration(body.ExpiresIn-30) * time.Second), nil
}

type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("unexpected status %d %s", int(e), http.StatusText(int(e)))
}

func doJSON(req *http.Request, out any) error {
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return statusError(resp.StatusCode)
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

// page is one part of a long list.
type page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"` // empty on the last page
}

// allItems returns the items of first and of every page after it. path is the
// list's own endpoint and limit the most items it returns at once.
func allItems[T any](first page[T], path string, limit int) ([]T, error) {
	items := first.Items
	for p := first; p.Next != "" && len(p.Items) > 0; {
		p = page[T]{}
		if err := get(fmt.Sprintf("%s?limit=%d&offset=%d", path, limit, len(items)), &p); err != nil {
			return nil, err
		}
		items = append(items, p.Items...)
	}
	return items, nil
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
	ID          string      `json:"id"`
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

func GetAlbum(id string) (TrackList, error) {
	album, tracks, err := albumTracks(id)
	if err != nil {
		return TrackList{}, err
	}
	name := album.Name
	if len(album.Artists) > 0 {
		name = album.Artists[0].Name + " - " + name
	}
	return trackList(name, tracks)
}

func albumTracks(id string) (apiAlbum, []apiTrack, error) {
	var result struct {
		apiAlbum
		Tracks page[apiTrack] `json:"tracks"`
	}
	if err := get("/albums/"+id, &result); err != nil {
		return apiAlbum{}, nil, err
	}
	tracks, err := allItems(result.Tracks, "/albums/"+id+"/tracks", 50)
	if err != nil {
		return apiAlbum{}, nil, err
	}
	// Tracks inside an album do not repeat its details.
	for i := range tracks {
		tracks[i].Album = result.apiAlbum
	}
	return result.apiAlbum, tracks, nil
}

const (
	artistSongs  = 10 // as many as Spotify's top tracks used to have
	searchPages  = 5
	artistAlbums = 5
)

// GetArtist returns some of the artist's songs. Spotify removed its top tracks
// endpoint in February 2026, so this searches by name and keeps exact matches.
// Songs by a more popular artist of the same name can crowd out the results, in
// which case the rest comes from the artist's albums.
func GetArtist(id string) (TrackList, error) {
	var artist struct {
		Name string `json:"name"`
	}
	if err := get("/artists/"+id, &artist); err != nil {
		return TrackList{}, err
	}
	if artist.Name == "" {
		return TrackList{}, errors.New("spotify returned an artist without a name")
	}

	var tracks []apiTrack
	seen := make(map[string]bool)
	add := func(found []apiTrack) {
		for _, t := range found {
			// The same song is often on a single and an album.
			title := strings.ToLower(t.Name)
			byArtist := slices.ContainsFunc(t.Artists, func(a apiArtist) bool { return a.ID == id })
			if byArtist && !seen[title] && len(tracks) < artistSongs {
				seen[title] = true
				tracks = append(tracks, t)
			}
		}
	}

	offset := 0
	for n := 0; n < searchPages && len(tracks) < artistSongs; n++ {
		query := url.Values{
			"type":   {"track"},
			"market": {"US"},
			"limit":  {"10"}, // the most Spotify allows
			"offset": {strconv.Itoa(offset)},
			"q":      {`artist:"` + strings.ReplaceAll(artist.Name, `"`, "") + `"`},
		}
		var result struct {
			Tracks page[apiTrack] `json:"tracks"`
		}
		if err := get("/search?"+query.Encode(), &result); err != nil {
			return TrackList{}, err
		}
		add(result.Tracks.Items)
		if result.Tracks.Next == "" {
			break
		}
		offset += 10
	}

	if len(tracks) < artistSongs {
		var albums page[apiTrack] // only the IDs are needed
		if err := get(fmt.Sprintf("/artists/%s/albums?include_groups=album,single&market=US&limit=%d", id, artistAlbums), &albums); err != nil {
			return TrackList{}, err
		}
		for _, album := range albums.Items {
			if len(tracks) >= artistSongs {
				break
			}
			_, found, err := albumTracks(album.ID)
			if err != nil {
				return TrackList{}, err
			}
			add(found)
		}
	}
	return trackList(artist.Name, tracks)
}

func GetPlaylist(id string) (TrackList, error) {
	type entry struct {
		Item apiTrack `json:"item"`
	}
	var result struct {
		Name  string      `json:"name"`
		Items page[entry] `json:"items"`
	}
	if err := get("/playlists/"+id, &result); err != nil {
		return TrackList{}, err
	}
	entries, err := allItems(result.Items, "/playlists/"+id+"/items", 100)
	if err != nil {
		return TrackList{}, err
	}
	var tracks []apiTrack
	for _, e := range entries {
		tracks = append(tracks, e.Item)
	}
	return trackList(result.Name, tracks)
}

// trackList skips nameless entries (removed or unavailable tracks), which would
// otherwise search YouTube for " - " and download something unrelated.
func trackList(name string, tracks []apiTrack) (TrackList, error) {
	var infos []TrackInfo
	for _, t := range tracks {
		if t.Name != "" {
			infos = append(infos, t.info())
		}
	}
	if len(infos) == 0 {
		return TrackList{}, errors.New("spotify returned no tracks")
	}
	return TrackList{Name: name, Tracks: infos}, nil
}
