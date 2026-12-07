package models

import (
	"fmt"
	"strings"
	"time"
)

type Repository struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	URL         string    `json:"html_url"`
	Language    string    `json:"language"`
	Stars       int       `json:"stargazers_count"`
	Forks       int       `json:"forks_count"`
	PushedAt    time.Time `json:"pushed_at"`
	Fork        bool      `json:"fork"`
}

type Activity struct {
	Type      string    `json:"type"`
	RepoName  string    `json:"repo"`
	CreatedAt time.Time `json:"created_at"`
	Action    string    `json:"action"`
	URL       string    `json:"url"`
}

type EventPayload struct {
	Action  string `json:"action"`
	Number  int    `json:"number"`
	Ref     string `json:"ref"`
	RefType string `json:"ref_type"`
}

type GitHubEventResponse []struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	CreatedAt time.Time    `json:"created_at"`
	Payload   EventPayload `json:"payload"`
}

func MapActivityAction(eventType string, p EventPayload) string {
	switch eventType {
	case "PushEvent":
		return "push to " + strings.TrimPrefix(p.Ref, "refs/heads/")
	case "PullRequestEvent":
		return fmt.Sprintf("%s #%d", p.Action, p.Number)
	case "CreateEvent":
		if p.RefType == "repository" {
			return "created"
		}
		return fmt.Sprintf("new %s %s", p.RefType, p.Ref)
	case "DeleteEvent":
		return fmt.Sprintf("deleted %s %s", p.RefType, p.Ref)
	case "IssuesEvent":
		return fmt.Sprintf("%s issue #%d", p.Action, p.Number)
	case "IssueCommentEvent":
		return "commented on an issue"
	case "WatchEvent":
		return "starred"
	case "ForkEvent":
		return "forked"
	default:
		return "worked on"
	}
}

// MostActiveRepo gives the repo with the most pushes in the last 7 days
func MostActiveRepo(activities []Activity, now time.Time) string {
	pushes := map[string]int{}
	for _, a := range activities {
		if a.Type == "PushEvent" && now.Sub(a.CreatedAt) <= 7*24*time.Hour {
			pushes[a.RepoName]++
		}
	}

	best := ""
	for _, a := range activities {
		if pushes[a.RepoName] > pushes[best] {
			best = a.RepoName
		}
	}
	return best
}
