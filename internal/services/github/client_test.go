package github

import (
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	username := "testuser"
	client := NewClient(username)

	assert.Equal(t, username, client.username)
	assert.NotNil(t, client.httpClient)
	assert.Equal(t, 10*time.Second, client.httpClient.Timeout)
}

func TestFetchRepositories(t *testing.T) {
	originalExcludes := ReposToExclude
	ReposToExclude = []string{"homebrew-formulae"}
	defer func() { ReposToExclude = originalExcludes }()

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	username := "testuser"
	url := "https://api.github.com/users/testuser/repos?sort=pushed&per_page=100"

	httpmock.RegisterResponder("GET", url,
		httpmock.NewStringResponder(http.StatusOK, `[
			{"name": "homebrew-formulae", "description": "Homebrew Formulae", "pushed_at": "2023-01-03T00:00:00Z"},
			{"name": "forked", "description": "A fork", "pushed_at": "2023-01-04T00:00:00Z", "fork": true},
			{"name": "repo1", "description": "Test Repo 1", "pushed_at": "2023-01-01T00:00:00Z"},
			{"name": "repo2", "description": "Test Repo 2", "pushed_at": "2023-01-02T00:00:00Z"}
		]`))

	client := NewClient(username)
	repos, err := client.FetchRepositories()

	callCount := httpmock.GetCallCountInfo()
	assert.Equal(t, 1, callCount["GET "+url])

	assert.NoError(t, err)
	assert.NotNil(t, repos)
	assert.Len(t, repos, 2)

	assert.Equal(t, "repo2", repos[0].Name)
	assert.Equal(t, "repo1", repos[1].Name)
}

func TestFetchRepositoriesKeepsMostStarred(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := "https://api.github.com/users/testuser/repos?sort=pushed&per_page=100"

	httpmock.RegisterResponder("GET", url,
		httpmock.NewStringResponder(http.StatusOK, `[
			{"name": "r1", "pushed_at": "2023-01-07T00:00:00Z"},
			{"name": "r2", "pushed_at": "2023-01-06T00:00:00Z"},
			{"name": "r3", "pushed_at": "2023-01-05T00:00:00Z"},
			{"name": "r4", "pushed_at": "2023-01-04T00:00:00Z"},
			{"name": "r5", "pushed_at": "2023-01-03T00:00:00Z"},
			{"name": "r6", "pushed_at": "2023-01-02T00:00:00Z"},
			{"name": "starred", "pushed_at": "2022-01-01T00:00:00Z", "stargazers_count": 71}
		]`))

	repos, err := NewClient("testuser").FetchRepositories()

	assert.NoError(t, err)
	assert.Len(t, repos, 6)
	assert.Equal(t, "r5", repos[4].Name)
	assert.Equal(t, "starred", repos[5].Name)
}

func TestFetchRepositoriesError(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	username := "testuser"
	url := "https://api.github.com/users/testuser/repos?sort=pushed&per_page=100"

	httpmock.RegisterResponder("GET", url,
		httpmock.NewStringResponder(http.StatusUnauthorized, `{"message": "Bad credentials"}`))

	client := NewClient(username)
	repos, err := client.FetchRepositories()

	callCount := httpmock.GetCallCountInfo()
	assert.Equal(t, 1, callCount["GET "+url])

	assert.Error(t, err)
	assert.Nil(t, repos)
}

func TestFetchActivity(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	username := "testuser"
	url := "https://api.github.com/users/testuser/events?per_page=100"

	httpmock.RegisterResponder("GET", url,
		httpmock.NewStringResponder(http.StatusOK, `[
			{"type": "PushEvent", "repo": {"name": "testuser/repo1"}, "created_at": "2023-01-01T00:00:00Z", "payload": {"ref": "refs/heads/main"}},
			{"type": "PullRequestEvent", "repo": {"name": "testuser/repo2"}, "created_at": "2023-01-03T00:00:00Z", "payload": {"action": "merged", "number": 8}},
			{"type": "CreateEvent", "repo": {"name": "testuser/repo1"}, "created_at": "2023-01-02T00:00:00Z", "payload": {"ref_type": "branch", "ref": "feature"}},
			{"type": "CreateEvent", "repo": {"name": "testuser/repo3"}, "created_at": "2022-12-31T00:00:00Z", "payload": {"ref_type": "repository", "ref": null}}
		]`))

	client := NewClient(username)
	activities, err := client.FetchActivity()

	callCount := httpmock.GetCallCountInfo()
	assert.Equal(t, 1, callCount["GET "+url])

	assert.NoError(t, err)
	assert.Len(t, activities, 4)
	assert.Equal(t, "merged #8", activities[0].Action)
	assert.Equal(t, "new branch feature", activities[1].Action)
	assert.Equal(t, "push to main", activities[2].Action)
	assert.Equal(t, "created", activities[3].Action)
}

func TestFetchActivityError(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	username := "josephburgess"
	url := "https://api.github.com/users/josephburgess/events?per_page=100"

	httpmock.RegisterResponder("GET", url,
		httpmock.NewStringResponder(http.StatusUnauthorized, `{"message": "Bad credentials"}`))

	client := NewClient(username)
	activities, err := client.FetchActivity()

	callCount := httpmock.GetCallCountInfo()
	assert.Equal(t, 1, callCount["GET "+url])

	assert.Error(t, err)
	assert.Nil(t, activities)
}

func TestFetchMostActiveRepo(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterRegexpResponder("GET", regexp.MustCompile(`^https://api\.github\.com/search/commits\?q=author:testuser\+author-date:>`),
		httpmock.NewStringResponder(http.StatusOK, `{"items": [
			{"repository": {"full_name": "testuser/backstage"}},
			{"repository": {"full_name": "testuser/site"}},
			{"repository": {"full_name": "testuser/site"}},
			{"repository": {"full_name": "testuser/backstage"}},
			{"repository": {"full_name": "testuser/site"}}
		]}`))

	repo, err := NewClient("testuser").FetchMostActiveRepo()

	assert.NoError(t, err)
	assert.Equal(t, "testuser/site", repo)
}

func TestFetchMostActiveRepoTieGoesToLatestCommit(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterRegexpResponder("GET", regexp.MustCompile(`^https://api\.github\.com/search/commits`),
		httpmock.NewStringResponder(http.StatusOK, `{"items": [
			{"repository": {"full_name": "testuser/breeze"}},
			{"repository": {"full_name": "testuser/backstage"}}
		]}`))

	repo, err := NewClient("testuser").FetchMostActiveRepo()

	assert.NoError(t, err)
	assert.Equal(t, "testuser/breeze", repo)
}

func TestFetchMostActiveRepoError(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	httpmock.RegisterRegexpResponder("GET", regexp.MustCompile(`^https://api\.github\.com/search/commits`),
		httpmock.NewStringResponder(http.StatusForbidden, `{"message": "rate limited"}`))

	repo, err := NewClient("testuser").FetchMostActiveRepo()

	assert.Error(t, err)
	assert.Empty(t, repo)
}
