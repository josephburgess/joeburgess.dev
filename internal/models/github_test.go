package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var now = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func TestMostActiveRepo(t *testing.T) {
	activities := []Activity{
		{Type: "PushEvent", RepoName: "me/backstage", CreatedAt: now.Add(-1 * time.Hour)},
		{Type: "CreateEvent", RepoName: "me/breeze", CreatedAt: now.Add(-2 * time.Hour)},
		{Type: "CreateEvent", RepoName: "me/breeze", CreatedAt: now.Add(-3 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/breeze", CreatedAt: now.Add(-24 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/backstage", CreatedAt: now.Add(-48 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/gust", CreatedAt: now.Add(-8 * 24 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/gust", CreatedAt: now.Add(-9 * 24 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/gust", CreatedAt: now.Add(-10 * 24 * time.Hour)},
	}

	assert.Equal(t, "me/backstage", MostActiveRepo(activities, now))
}

func TestMostActiveRepoTieGoesToLatestPush(t *testing.T) {
	activities := []Activity{
		{Type: "PushEvent", RepoName: "me/breeze", CreatedAt: now.Add(-1 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/backstage", CreatedAt: now.Add(-2 * time.Hour)},
	}

	assert.Equal(t, "me/breeze", MostActiveRepo(activities, now))
}

func TestMostActiveRepoNoPushesThisWeek(t *testing.T) {
	activities := []Activity{
		{Type: "WatchEvent", RepoName: "me/breeze", CreatedAt: now.Add(-1 * time.Hour)},
		{Type: "PushEvent", RepoName: "me/gust", CreatedAt: now.Add(-8 * 24 * time.Hour)},
	}

	assert.Empty(t, MostActiveRepo(activities, now))
}
