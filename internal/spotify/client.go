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
