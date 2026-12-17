package handlers

import (
	"crypto/subtle"
	"errors"
	"html/template"
	"net/http"
	"sync"

	"github.com/josephburgess/joeburgess.dev/internal/logging"
	"github.com/josephburgess/joeburgess.dev/internal/traitors"
)

const traitorsCookie = "traitors"

type TraitorsHandler struct {
	game     *traitors.Store
	adminKey string
}

func NewTraitorsHandler(game *traitors.Store, adminKey string) *TraitorsHandler {
	return &TraitorsHandler{game: game, adminKey: adminKey}
}

type registerPage struct {
	Name  string
	Error string
	Drawn bool
}

type playerPage struct {
	Player traitors.Player
	Role   traitors.Role
	Saved  bool
}

type adminPage struct {
	Players []traitors.Player
	Drawn   bool
	Error   string
}

var traitorsTemplate = sync.OnceValues(func() (*template.Template, error) {
	return template.ParseFiles("templates/traitors.html")
})

func (h *TraitorsHandler) HandleRegisterPage(w http.ResponseWriter, r *http.Request) {
	// cookie should send a player who already registered on their browser back to their page
	if c, err := r.Cookie(traitorsCookie); err == nil {
		if _, ok := h.game.Player(c.Value); ok {
			http.Redirect(w, r, "/traitors/"+c.Value, http.StatusSeeOther)
			return
		}
	}
	renderTraitors(w, http.StatusOK, "register", registerPage{Drawn: h.game.Drawn()})
}

func (h *TraitorsHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	p, err := h.game.Register(name)
	switch {
	case errors.Is(err, traitors.ErrNoName):
		renderTraitors(w, http.StatusBadRequest, "register", registerPage{Error: "Enter your name."})
		return
	case errors.Is(err, traitors.ErrNameTaken):
		renderTraitors(w, http.StatusConflict, "register", registerPage{Name: name, Error: "A player with that name already joined."})
		return
	case errors.Is(err, traitors.ErrDrawn):
		renderTraitors(w, http.StatusConflict, "register", registerPage{Name: name, Error: "The roles are assigned. Ask the hosts to reset the game.", Drawn: true})
		return
	case err != nil:
		logging.Error("Failed to register traitors player", err)
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     traitorsCookie,
		Value:    p.Token,
		Path:     "/traitors",
		MaxAge:   30 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/traitors/"+p.Token, http.StatusSeeOther)
}

func (h *TraitorsHandler) HandlePlayer(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	p, ok := h.game.Player(token)
	if !ok {
		NotFound(w, r)
		return
	}
	renderTraitors(w, http.StatusOK, "player", playerPage{
		Player: p,
		Role:   h.game.Role(token),
		Saved:  r.URL.Query().Has("saved"),
	})
}

func (h *TraitorsHandler) HandleChoice(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	err := h.game.SetOptedOut(token, r.FormValue("choice") == "out")
	switch {
	case errors.Is(err, traitors.ErrNoPlayer):
		NotFound(w, r)
		return
	case errors.Is(err, traitors.ErrDrawn):
		// once the choicese are locked in the page shows the role
		http.Redirect(w, r, "/traitors/"+token, http.StatusSeeOther)
		return
	case err != nil:
		logging.Error("Failed to save traitors choice", err)
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/traitors/"+token+"?saved", http.StatusSeeOther)
}

func (h *TraitorsHandler) HandleAdmin(w http.ResponseWriter, r *http.Request) {
	if !h.isAdmin(r) {
		NotFound(w, r)
		return
	}
	renderTraitors(w, http.StatusOK, "admin", adminPage{Players: h.game.Players(), Drawn: h.game.Drawn()})
}

func (h *TraitorsHandler) HandleAdminAction(w http.ResponseWriter, r *http.Request) {
	if !h.isAdmin(r) {
		NotFound(w, r)
		return
	}

	var err error
	switch r.FormValue("action") {
	case "draw":
		err = h.game.Draw()
	case "reset-draw":
		err = h.game.ResetDraw()
	case "reset":
		err = h.game.FullReset()
	case "remove":
		err = h.game.Remove(r.FormValue("name"))
	default:
		http.Error(w, "unknown action", http.StatusBadRequest)
		return
	}

	var msg string
	switch {
	case err == nil:
		http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
		return
	case errors.Is(err, traitors.ErrNotEnough):
		msg = "At least 2 players must be happy to be a traitor."
	case errors.Is(err, traitors.ErrDrawn):
		msg = "The roles are already assigned. Reset the draw first."
	default:
		logging.Error("Failed to save traitors admin action", err)
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	renderTraitors(w, http.StatusConflict, "admin", adminPage{Players: h.game.Players(), Drawn: h.game.Drawn(), Error: msg})
}

// disable admin page if key is empty
func (h *TraitorsHandler) isAdmin(r *http.Request) bool {
	key := []byte(r.PathValue("key"))
	return h.adminKey != "" && subtle.ConstantTimeCompare(key, []byte(h.adminKey)) == 1
}

func renderTraitors(w http.ResponseWriter, status int, name string, data any) {
	tmpl, err := traitorsTemplate()
	if err != nil {
		logging.Error("Failed to parse traitors template", err)
		http.Error(w, "could not render", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// avoid caching here since roles can change (but url wont)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		logging.Error("Failed to render traitors template", err)
	}
}
