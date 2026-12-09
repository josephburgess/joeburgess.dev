package spotify

import (
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
)

func TestFetchLastPlayedNotConfigured(t *testing.T) {
	track, err := NewClient("id", "secret", "").FetchLastPlayed()

	assert.NoError(t, err)
	assert.Nil(t, track)
}

func TestFetchLastPlayed(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterResponder("POST", tokenURL,
		httpmock.NewStringResponder(http.StatusOK, `{"access_token": "access", "token_type": "Bearer"}`))
	httpmock.RegisterResponder("GET", recentlyPlayedURL,
		httpmock.NewStringResponder(http.StatusOK, `{"items": [{"track": {
			"name": "Accordion - 2004 Remaster",
			"artists": [{"name": "Madvillain"}, {"name": "MF DOOM"}],
			"external_urls": {"spotify": "https://open.spotify.com/track/abc"}
		}}]}`))

	track, err := NewClient("id", "secret", "refresh").FetchLastPlayed()

	assert.NoError(t, err)
	assert.Equal(t, "Accordion", track.Name)
	assert.Equal(t, "Madvillain", track.Artist)
	assert.Equal(t, "https://open.spotify.com/track/abc", track.URL)
	assert.Equal(t, 1, httpmock.GetCallCountInfo()["GET "+recentlyPlayedURL])
}

func TestFetchLastPlayedNothingPlayed(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterResponder("POST", tokenURL,
		httpmock.NewStringResponder(http.StatusOK, `{"access_token": "access"}`))
	httpmock.RegisterResponder("GET", recentlyPlayedURL,
		httpmock.NewStringResponder(http.StatusOK, `{"items": []}`))

	track, err := NewClient("id", "secret", "refresh").FetchLastPlayed()

	assert.NoError(t, err)
	assert.Nil(t, track)
}

func TestFetchLastPlayedTokenError(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterResponder("POST", tokenURL,
		httpmock.NewStringResponder(http.StatusBadRequest, `{"error": "invalid_grant"}`))

	track, err := NewClient("id", "secret", "revoked").FetchLastPlayed()

	assert.Error(t, err)
	assert.Nil(t, track)
	assert.Equal(t, 0, httpmock.GetCallCountInfo()["GET "+recentlyPlayedURL])
}
