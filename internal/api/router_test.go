package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/josephburgess/glogger"
	"github.com/josephburgess/joeburgess.dev/internal/api/handlers"
	"github.com/josephburgess/joeburgess.dev/internal/logging"
)

func TestUnknownBlogPostShowsSite404(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	blog, err := glogger.New(glogger.Config{
		ContentDir: "content/posts",
		URLPrefix:  "/blog",
		NotFound:   http.HandlerFunc(handlers.NotFound),
	})
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	Setup(nil, nil, blog).Handler.ServeHTTP(rr, httptest.NewRequest("GET", "/blog/nope", nil))

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNotFound)
	}
	if !strings.Contains(rr.Body.String(), "bash: cd: /blog/nope: No such file or directory") {
		t.Errorf("body is not the site 404: %s", rr.Body.String())
	}
}
