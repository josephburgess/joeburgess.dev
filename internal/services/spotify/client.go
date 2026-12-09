// Package spotify fetches the last played track for the status bar.
package spotify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/josephburgess/joeburgess.dev/internal/models"
)

const (
	tokenURL          = "https://accounts.spotify.com/api/token"
	recentlyPlayedURL = "https://api.spotify.com/v1/me/player/recently-played?limit=1"
)

type Client struct {
	clientID     string
	clientSecret string
	refreshToken string
	httpClient   *http.Client
}

func NewClient(clientID, clientSecret, refreshToken string) *Client {
	return &Client{
		clientID:     clientID,
		clientSecret: clientSecret,
		refreshToken: refreshToken,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchLastPlayed returns nil without an error when spotify is not configured.
func (c *Client) FetchLastPlayed() (*models.Track, error) {
	if c.clientID == "" || c.clientSecret == "" || c.refreshToken == "" {
		return nil, nil
	}

	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {c.refreshToken}}
	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.clientID, c.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spotify token endpoint returned status: %s", resp.Status)
	}

	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, err
	}

	req, err = http.NewRequest("GET", recentlyPlayedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err = c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spotify recently played returned status: %s", resp.Status)
	}

	var recent struct {
		Items []struct {
			Track struct {
				Name    string `json:"name"`
				Artists []struct {
					Name string `json:"name"`
				} `json:"artists"`
				ExternalURLs struct {
					Spotify string `json:"spotify"`
				} `json:"external_urls"`
			} `json:"track"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&recent); err != nil {
		return nil, err
	}

	if len(recent.Items) == 0 {
		return nil, nil
	}

	track := recent.Items[0].Track
	// drop suffixes like " - 2011 Remaster" so the status bar has room
	name, _, _ := strings.Cut(track.Name, " - ")
	lastPlayed := &models.Track{Name: name, URL: track.ExternalURLs.Spotify}
	if len(track.Artists) > 0 {
		lastPlayed.Artist = track.Artists[0].Name
	}
	return lastPlayed, nil
}
