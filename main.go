package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/josephburgess/glogger"
	"github.com/josephburgess/joeburgess.dev/internal/api"
	"github.com/josephburgess/joeburgess.dev/internal/api/handlers"
	"github.com/josephburgess/joeburgess.dev/internal/config"
	"github.com/josephburgess/joeburgess.dev/internal/logging"
	"github.com/josephburgess/joeburgess.dev/internal/services/github"
	"github.com/josephburgess/joeburgess.dev/internal/services/spotify"
	"github.com/josephburgess/joeburgess.dev/internal/services/weather"
	"github.com/josephburgess/joeburgess.dev/internal/templates"
	"github.com/josephburgess/joeburgess.dev/internal/traitors"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or error loading it. Using environment variables directly.")
	}

	logger := logging.NewLogger()
	defer logger.Sync()

	cfg := config.Load()
	logging.Info("Configuration loaded")

	githubService := github.NewClient(cfg.GithubUsername)
	weatherService := weather.NewClient(cfg.WeatherAPIKey)
	spotifyService := spotify.NewClient(cfg.SpotifyClientID, cfg.SpotifyClientSecret, cfg.SpotifyRefreshToken)

	blog, err := glogger.New(glogger.Config{
		ContentDir:  "content/posts",
		URLPrefix:   "/blog",
		Theme:       glogger.ThemeRosePine,
		Title:       "joeburgess.blog",
		Description: "Joe Burgess personal blog",
		BaseURL:     "https://joeburgess.dev",
		NotFound:    http.HandlerFunc(handlers.NotFound),
	})
	if err != nil {
		logging.Error("Failed to create blog", err)
	}

	game, err := traitors.Open(cfg.TraitorsFile)
	if err != nil {
		logging.Error("Failed to open traitors game", err)
	}

	tmplRenderer := templates.NewRenderer()
	dataUpdater := templates.NewDataUpdater(
		githubService,
		weatherService,
		spotifyService,
		blog,
		cfg.WeatherLocation,
		cfg.ProfileImage,
		cfg.GithubURL,
		cfg.LinkedInURL,
		cfg.BreezeURL,
		cfg.Email,
	)

	dataUpdater.Update()
	go func() {
		for range time.Tick(time.Hour) {
			dataUpdater.Update()
		}
	}()

	r := api.Setup(tmplRenderer, dataUpdater, blog, game, cfg.TraitorsAdminKey)

	logging.Info("Server starting on %s", cfg.ServerAddress)
	if err := r.ListenAndServe(); err != nil {
		logging.Error("Failed to start server", err)
		os.Exit(1)
	}
}
