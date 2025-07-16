package spotify

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func GetTrack(id string) (map[string]interface{}, error) {
	token, err := AccessToken()
	if err != nil {
		return nil, err
	}

	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/tracks/%s", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func GetAlbum(id string) (map[string]interface{}, error) {
	token, _ := AccessToken()
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/albums/%s", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result, nil
}

func GetArtist(id string) (map[string]interface{}, error) {
	token, _ := AccessToken()
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/artists/%s", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result, nil
}

func GetPlaylistTracks(id string) ([]map[string]interface{}, error) {
	token, _ := AccessToken()
	req, _ := http.NewRequest("GET", fmt.Sprintf("https://api.spotify.com/v1/playlists/%s/tracks", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()

	var result struct {
		Items []struct {
			Track map[string]interface{} `json:"track"`
		} `json:"items"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	var tracks []map[string]interface{}
	for _, item := range result.Items {
		tracks = append(tracks, item.Track)
	}

	return tracks, nil
}
