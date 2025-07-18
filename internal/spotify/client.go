package spotify

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var Token string
var ExpiresAt time.Time

func AccessToken() (string, error) {
	if Token != "" && time.Now().Before(ExpiresAt) {
		return Token, nil
	}
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	fmt.Println(clientID, clientSecret)
	authHeader := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))

	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	req, _ := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	req.Header.Set("Authorization", "Basic "+authHeader)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	Token = body.AccessToken
	fmt.Println(body)
	ExpiresAt = time.Now().Add(time.Duration(body.ExpiresIn-30) * time.Second)
	return Token, nil

}

func Access(w http.ResponseWriter, r *http.Request) {
	token, err := AccessToken()

	if err != nil {
		fmt.Printf("Error with access token: %s", err)
	}
	fmt.Println(token)
	w.Write([]byte(token))

}

func GetTrack(id string) (TrackInfo, error) {
	token, err := AccessToken()
	if err != nil {
		return TrackInfo{}, err
	}

	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/tracks/%s", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TrackInfo{}, err
	}
	defer resp.Body.Close()

	var data struct {
		Name    string `json:"name"`
		Artists []struct {
			Name string `json:"name"`
		} `json:"artists"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return TrackInfo{}, err
	}

	artist := ""
	if len(data.Artists) > 0 {
		artist = data.Artists[0].Name
	}

	return TrackInfo{
		Title:  data.Name,
		Artist: artist,
		Query:  fmt.Sprintf("%s - %s", data.Name, artist),
	}, nil
}

func GetAlbum(id string) ([]TrackInfo, string, error) {
	token, _ := AccessToken()
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/albums/%s", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	var result struct {
		Name   string `json:"name"`
		Tracks struct {
			Items []struct {
				Name    string `json:"name"`
				Artists []struct {
					Name string `json:"name"`
				} `json:"artists"`
			} `json:"items"`
		} `json:"tracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, "", err
	}

	var tracks []TrackInfo
	for _, item := range result.Tracks.Items {
		artist := ""
		if len(item.Artists) > 0 {
			artist = item.Artists[0].Name
		}
		tracks = append(tracks, TrackInfo{
			Title:  item.Name,
			Artist: artist,
			Query:  fmt.Sprintf("%s - %s", item.Name, artist),
		})
	}

	return tracks, result.Name, nil
}

func GetArtist(id string) ([]TrackInfo, string, error) {
	token, _ := AccessToken()
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/artists/%s/top-tracks?market=US", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	var result struct {
		Tracks []struct {
			Name    string `json:"name"`
			Artists []struct {
				Name string `json:"name"`
			} `json:"artists"`
		} `json:"tracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, "", err
	}

	var tracks []TrackInfo
	for _, item := range result.Tracks {
		artist := ""
		if len(item.Artists) > 0 {
			artist = item.Artists[0].Name
		}
		tracks = append(tracks, TrackInfo{
			Title:  item.Name,
			Artist: artist,
			Query:  fmt.Sprintf("%s - %s", item.Name, artist),
		})
	}

	artistName := ""
	if len(result.Tracks) > 0 && len(result.Tracks[0].Artists) > 0 {
		artistName = result.Tracks[0].Artists[0].Name
	}
	return tracks, artistName, nil
}

func GetPlaylistTracks(id string) ([]TrackInfo, string, error) {
	token, _ := AccessToken()
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/playlists/%s", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	var result struct {
		Name   string `json:"name"`
		Tracks struct {
			Items []struct {
				Track struct {
					Name    string `json:"name"`
					Artists []struct {
						Name string `json:"name"`
					} `json:"artists"`
				} `json:"track"`
			} `json:"items"`
		} `json:"tracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, "", err
	}

	var tracks []TrackInfo
	for _, item := range result.Tracks.Items {
		artist := ""
		if len(item.Track.Artists) > 0 {
			artist = item.Track.Artists[0].Name
		}
		tracks = append(tracks, TrackInfo{
			Title:  item.Track.Name,
			Artist: artist,
			Query:  fmt.Sprintf("%s - %s", item.Track.Name, artist),
		})
	}

	return tracks, result.Name, nil
}
