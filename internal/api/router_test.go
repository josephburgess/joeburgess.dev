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

func TestStaticDirectoryIsNotListed(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	handler := Setup(nil, nil, nil, nil, "").Handler

	for _, path := range []string{"/static/", "/static/css/"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))

		if rr.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want %d", path, rr.Code, http.StatusNotFound)
		}
		if strings.Contains(rr.Body.String(), "<pre>") {
			t.Errorf("%s: body lists files", path)
		}
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest("GET", "/static/css/main.css", nil))
	if rr.Code != http.StatusOK {
		t.Errorf("main.css: got status %d, want %d", rr.Code, http.StatusOK)
	}
}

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
	Setup(nil, nil, blog, nil, "").Handler.ServeHTTP(rr, httptest.NewRequest("GET", "/blog/nope", nil))

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusNotFound)
	}
	if !strings.Contains(rr.Body.String(), "bash: cd: /blog/nope: No such file or directory") {
		t.Errorf("body is not the site 404: %s", rr.Body.String())
	}
}
