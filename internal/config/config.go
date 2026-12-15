package config

import (
	"os"
)

type Config struct {
	ServerAddress       string
	GithubUsername      string
	WeatherLocation     string
	WeatherAPIKey       string
	SpotifyClientID     string
	SpotifyClientSecret string
	SpotifyRefreshToken string
	ProfileImage        string
	GithubURL           string
	LinkedInURL         string
	BreezeURL           string
	Email               string
	TraitorsFile        string
	TraitorsAdminKey    string
}

func Load() *Config {
	return &Config{
		ServerAddress:       getEnv("SERVER_ADDRESS", ":8081"),
		GithubUsername:      getEnv("GITHUB_USERNAME", "josephburgess"),
		WeatherLocation:     getEnv("WEATHER_LOCATION", "London, GB"),
		WeatherAPIKey:       os.Getenv("BREEZE_API_KEY"),
		SpotifyClientID:     os.Getenv("SPOTIFY_CLIENT_ID"),
		SpotifyClientSecret: os.Getenv("SPOTIFY_CLIENT_SECRET"),
		SpotifyRefreshToken: os.Getenv("SPOTIFY_REFRESH_TOKEN"),
		ProfileImage:        "/static/images/profile.png",
		GithubURL:           "https://github.com/josephburgess",
		LinkedInURL:         "https://linkedin.com/in/josephburgessmba",
		BreezeURL:           "https://github.com/josephburgess/breeze",
		Email:               "joe@joeburgess.dev",
		TraitorsFile:        getEnv("TRAITORS_FILE", "data/traitors.json"),
		TraitorsAdminKey:    os.Getenv("TRAITORS_ADMIN_KEY"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
