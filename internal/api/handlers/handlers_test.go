package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNotFoundTruncatesLongPath(t *testing.T) {
	t.Chdir("../../..")

	req := httptest.NewRequest("GET", "/"+strings.Repeat("a", 100), nil)
	rr := httptest.NewRecorder()
	NotFound(rr, req)

	if !strings.Contains(rr.Body.String(), "cd /"+strings.Repeat("a", 59)+"…") {
		t.Errorf("body does not show the truncated path: %s", rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), strings.Repeat("a", 60)) {
		t.Error("body shows the full path")
	}
}

func TestNotFound(t *testing.T) {
	t.Chdir("../../..")

	req, err := http.NewRequest("GET", "/nonexistent/<b>", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	NotFound(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNotFound)
	}
	if !strings.Contains(rr.Body.String(), "bash: cd: /nonexistent/&lt;b&gt;: No such file or directory") {
		t.Errorf("body does not show the escaped request path: %s", rr.Body.String())
	}
}
