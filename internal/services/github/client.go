package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/josephburgess/joeburgess.dev/internal/models"
)

var ReposToExclude = []string{
	"homebrew-formulae",
}

func shouldIncludeRepo(repoName string) bool {
	return !slices.Contains(ReposToExclude, repoName)
}

type Client struct {
	username   string
	httpClient *http.Client
}

func NewClient(username string) *Client {
	return &Client{
		username: username,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) FetchRepositories() ([]models.Repository, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/repos?sort=pushed&per_page=100", c.username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %s", resp.Status)
	}

	var repos []models.Repository
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}

	filteredRepos := make([]models.Repository, 0)
	var mostStarred models.Repository
	for _, repo := range repos {
		if repo.Fork || !shouldIncludeRepo(repo.Name) {
			continue
		}
		filteredRepos = append(filteredRepos, repo)
		if repo.Stars > mostStarred.Stars {
			mostStarred = repo
		}
	}

	sort.Slice(filteredRepos, func(i, j int) bool {
		return filteredRepos[i].PushedAt.After(filteredRepos[j].PushedAt)
	})

	if len(filteredRepos) > 6 {
		filteredRepos = filteredRepos[:6]
		// keep the most starred repo visible
		if !slices.ContainsFunc(filteredRepos, func(r models.Repository) bool { return r.Name == mostStarred.Name }) {
			filteredRepos[5] = mostStarred
		}
	}

	return filteredRepos, nil
}

func (c *Client) FetchActivity() ([]models.Activity, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/events?per_page=100", c.username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status: %s", resp.Status)
	}

	var events models.GitHubEventResponse
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, err
	}

	activities := make([]models.Activity, 0)

	for _, event := range events {
		activity := models.Activity{
			Type:      event.Type,
			RepoName:  event.Repo.Name,
			CreatedAt: event.CreatedAt,
			URL:       fmt.Sprintf("https://github.com/%s", event.Repo.Name),
			Action:    models.MapActivityAction(event.Type, event.Payload),
		}

		activities = append(activities, activity)
	}

	// events api is not strictly in time order
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].CreatedAt.After(activities[j].CreatedAt)
	})

	return activities, nil
}

// FetchMostActiveRepo gives the repo with the most commits in the last 7 days.
// The events feed misses some pushes, so this counts commits from search.
func (c *Client) FetchMostActiveRepo() (string, error) {
	since := time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	url := fmt.Sprintf("https://api.github.com/search/commits?q=author:%s+author-date:>%s&sort=author-date&per_page=100", c.username, since)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status: %s", resp.Status)
	}

	var result struct {
		Items []struct {
			Repository struct {
				FullName string `json:"full_name"`
			} `json:"repository"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	// newest first, so a tie goes to the repo with the latest commit
	commits := map[string]int{}
	best := ""
	for _, item := range result.Items {
		commits[item.Repository.FullName]++
	}
	for _, item := range result.Items {
		if commits[item.Repository.FullName] > commits[best] {
			best = item.Repository.FullName
		}
	}
	return best, nil
}
