package templates

import (
	"sync"
	"time"

	"github.com/josephburgess/glogger"
	"github.com/josephburgess/joeburgess.dev/internal/logging"
	"github.com/josephburgess/joeburgess.dev/internal/models"
	"github.com/josephburgess/joeburgess.dev/internal/services/github"
	"github.com/josephburgess/joeburgess.dev/internal/services/spotify"
	"github.com/josephburgess/joeburgess.dev/internal/services/weather"
)

type DataUpdater struct {
	mu              sync.RWMutex
	data            *PageData
	githubService   *github.Client
	weatherService  *weather.Client
	spotifyService  *spotify.Client
	blog            *glogger.Blog
	weatherLocation string
}

func NewDataUpdater(
	githubService *github.Client,
	weatherService *weather.Client,
	spotifyService *spotify.Client,
	blog *glogger.Blog,
	weatherLocation string,
	profileImage string,
	githubURL string,
	linkedInURL string,
	breezeURL string,
	email string,
) *DataUpdater {
	return &DataUpdater{
		data: &PageData{
			ProfileImage: profileImage,
			GithubURL:    githubURL,
			LinkedInURL:  linkedInURL,
			BreezeURL:    breezeURL,
			Email:        email,
		},
		githubService:   githubService,
		weatherService:  weatherService,
		spotifyService:  spotifyService,
		blog:            blog,
		weatherLocation: weatherLocation,
	}
}

func (du *DataUpdater) GetData() PageData {
	du.mu.RLock()
	defer du.mu.RUnlock()
	return du.copyData()
}

func (du *DataUpdater) Update() {
	var (
		wg          sync.WaitGroup
		repos       []models.Repository
		activities  []models.Activity
		weatherData *models.WeatherData
		lastPlayed  *models.Track
		activeRepo  string
	)

	wg.Add(5)

	go func() {
		defer wg.Done()
		r, err := du.githubService.FetchRepositories()
		if err != nil {
			logging.Error("Failed to fetch repositories", err)
			return
		}
		repos = r
	}()

	go func() {
		defer wg.Done()
		a, err := du.githubService.FetchActivity()
		if err != nil {
			logging.Error("Failed to fetch GitHub activity", err)
			return
		}
		activities = a
	}()

	go func() {
		defer wg.Done()
		r, err := du.githubService.FetchMostActiveRepo()
		if err != nil {
			logging.Error("Failed to fetch most active GitHub repo", err)
			return
		}
		activeRepo = r
	}()

	go func() {
		defer wg.Done()
		if du.weatherLocation == "" {
			return
		}
		w, err := du.weatherService.FetchWeather(du.weatherLocation)
		if err != nil {
			logging.Error("Failed to fetch weather", err)
			return
		}
		weatherData = w
	}()

	go func() {
		defer wg.Done()
		t, err := du.spotifyService.FetchLastPlayed()
		if err != nil {
			logging.Error("Failed to fetch spotify last played", err)
			return
		}
		lastPlayed = t
	}()

	wg.Wait()

	// posts are already sorted newest first by glogger
	var posts []glogger.Post
	if du.blog != nil {
		posts = du.blog.GetPosts()
		if len(posts) > 5 {
			posts = posts[:5]
		}
	}

	du.mu.Lock()
	defer du.mu.Unlock()

	if repos != nil {
		du.data.GithubRepos = repos
	}
	if activities != nil {
		if len(activities) > 6 {
			activities = activities[:6]
		}
		du.data.GitHubActivities = activities
	}
	if activeRepo != "" {
		du.data.MostActiveRepo = activeRepo
	}
	if weatherData != nil {
		du.data.Weather = weatherData
	}
	if lastPlayed != nil {
		du.data.LastPlayed = lastPlayed
	}
	du.data.BlogPosts = posts

	du.data.LastUpdated = time.Now().Format("Jan 02 2006 15:04:05")
}

func (du *DataUpdater) copyData() PageData {
	d := PageData{
		ProfileImage:     du.data.ProfileImage,
		GithubURL:        du.data.GithubURL,
		LinkedInURL:      du.data.LinkedInURL,
		BreezeURL:        du.data.BreezeURL,
		Email:            du.data.Email,
		IsDarkMode:       du.data.IsDarkMode,
		LastUpdated:      du.data.LastUpdated,
		GithubRepos:      du.data.GithubRepos,
		GitHubActivities: du.data.GitHubActivities,
		BlogPosts:        du.data.BlogPosts,
		MostActiveRepo:   du.data.MostActiveRepo,
	}
	if du.data.Weather != nil {
		weatherCopy := *du.data.Weather
		d.Weather = &weatherCopy
	}
	if du.data.LastPlayed != nil {
		lastPlayedCopy := *du.data.LastPlayed
		d.LastPlayed = &lastPlayedCopy
	}
	return d
}
