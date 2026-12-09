// Package handlers provides HTTP request handlers for the application.
package handlers

import (
	"html/template"
	"net/http"
	"runtime"
	"sync"

	"github.com/josephburgess/joeburgess.dev/internal/logging"
	"github.com/josephburgess/joeburgess.dev/internal/templates"
)

type HomeHandler struct {
	renderer    *templates.Renderer
	dataUpdater *templates.DataUpdater
}

func NewHomeHandler(renderer *templates.Renderer, dataUpdater *templates.DataUpdater) *HomeHandler {
	return &HomeHandler{
		renderer:    renderer,
		dataUpdater: dataUpdater,
	}
}

func (h *HomeHandler) HandleHome(w http.ResponseWriter, r *http.Request) {
	data := h.dataUpdater.GetData()
	cookie, err := r.Cookie("theme")
	if err == nil {
		data.IsDarkMode = (cookie.Value == "dark")
	}

	html, err := h.renderer.RenderTemplate(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func (h *HomeHandler) HandleUpdateData(w http.ResponseWriter, r *http.Request) {
	go h.dataUpdater.Update()

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Data update triggered"))
}

var notFoundTemplate = sync.OnceValues(func() (*template.Template, error) {
	return template.New("404.html").Funcs(template.FuncMap{"goVersion": runtime.Version}).ParseFiles("templates/404.html")
})

func NotFound(w http.ResponseWriter, r *http.Request) {
	tmpl, err := notFoundTemplate()
	if err != nil {
		logging.Error("Failed to parse 404 template", err)
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	// the path is echoed back, so keep crafted urls from filling the page
	path := r.URL.Path
	if runes := []rune(path); len(runes) > 60 {
		path = string(runes[:60]) + "…"
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if err := tmpl.Execute(w, path); err != nil {
		logging.Error("Failed to render 404 template", err)
	}
}
