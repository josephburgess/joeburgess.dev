// Package api sets up the http server and routes
package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/josephburgess/glogger"
	"github.com/josephburgess/joeburgess.dev/internal/api/handlers"
	"github.com/josephburgess/joeburgess.dev/internal/logging"
	"github.com/josephburgess/joeburgess.dev/internal/templates"
	"github.com/josephburgess/joeburgess.dev/internal/traitors"
)

func Setup(tmplRenderer *templates.Renderer, dataUpdater *templates.DataUpdater, blog *glogger.Blog, game *traitors.Store, traitorsAdminKey string) *http.Server {
	mux := http.NewServeMux()

	homeHandler := handlers.NewHomeHandler(tmplRenderer, dataUpdater)
	githubHandler := handlers.NewGithubHandler(dataUpdater)

	mux.HandleFunc("GET /{$}", homeHandler.HandleHome)
	mux.HandleFunc("POST /update-data", homeHandler.HandleUpdateData)
	mux.HandleFunc("GET /api/github-data", githubHandler.HandleGithubData)
	mux.HandleFunc("GET /shuck/privacy", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/shuck-privacy.html")
	})
	mux.HandleFunc("/", handlers.NotFound)

	if game != nil {
		traitorsHandler := handlers.NewTraitorsHandler(game, traitorsAdminKey)
		mux.HandleFunc("GET /traitors/{$}", traitorsHandler.HandleRegisterPage)
		mux.HandleFunc("POST /traitors/{$}", traitorsHandler.HandleRegister)
		mux.HandleFunc("GET /traitors/{token}", traitorsHandler.HandlePlayer)
		mux.HandleFunc("POST /traitors/{token}", traitorsHandler.HandleChoice)
		mux.HandleFunc("GET /traitors/admin/{key}", traitorsHandler.HandleAdmin)
		mux.HandleFunc("POST /traitors/admin/{key}", traitorsHandler.HandleAdminAction)
	}

	if blog != nil {
		blog.Mount(mux)
	}

	static := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	mux.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		// no directory listings
		if strings.HasSuffix(r.URL.Path, "/") {
			handlers.NotFound(w, r)
			return
		}
		static.ServeHTTP(w, r)
	})

	handler := logging.Middleware(mux)

	return &http.Server{
		Addr:         ":8081",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}
