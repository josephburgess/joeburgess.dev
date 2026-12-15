package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/josephburgess/joeburgess.dev/internal/logging"
	"github.com/josephburgess/joeburgess.dev/internal/traitors"
)

func TestTraitorsRegisterOpensPlayerPage(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game).Handler

	req := httptest.NewRequest("POST", "/traitors/", strings.NewReader(url.Values{"name": {"  Elise "}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusSeeOther)
	}
	page := rr.Header().Get("Location")
	if !strings.HasPrefix(page, "/traitors/") {
		t.Fatalf("redirect to %q, want a player page", page)
	}
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || "/traitors/"+cookies[0].Value != page {
		t.Errorf("cookie does not hold the player token: %v", cookies)
	}

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest("GET", page, nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusOK)
	}
	if !strings.Contains(rr.Body.String(), "<h1>Elise</h1>") {
		t.Errorf("page does not greet the player: %s", rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `value="in"
              onchange="this.form.submit()"
              checked`) {
		t.Errorf("player is not opted in by default: %s", rr.Body.String())
	}

	req = httptest.NewRequest("GET", "/traitors/", nil)
	req.AddCookie(cookies[0])
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != page {
		t.Errorf("join page with cookie: got %d to %q, want %d to %q", rr.Code, rr.Header().Get("Location"), http.StatusSeeOther, page)
	}
}

func TestTraitorsRegisterRefusesTakenOrEmptyName(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := game.Register("Joe B"); err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game).Handler

	for name, want := range map[string]int{"joe b": http.StatusConflict, "   ": http.StatusBadRequest} {
		req := httptest.NewRequest("POST", "/traitors/", strings.NewReader(url.Values{"name": {name}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != want {
			t.Errorf("%q: got status %d, want %d", name, rr.Code, want)
		}
	}
}

func TestTraitorsChoiceIsSaved(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	path := filepath.Join(t.TempDir(), "traitors.json")
	game, err := traitors.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	maria, err := game.Register("Maria")
	if err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game).Handler

	req := httptest.NewRequest("POST", "/traitors/"+maria.Token, strings.NewReader("choice=out"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/traitors/"+maria.Token+"?saved" {
		t.Errorf("got %d to %q, want %d back to the player page", rr.Code, rr.Header().Get("Location"), http.StatusSeeOther)
	}

	reopened, err := traitors.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := reopened.Player(maria.Token); !p.OptedOut {
		t.Error("opt-out was not written to the file")
	}
}

func TestTraitorsUnknownPlayerIsNotFound(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game).Handler

	for _, method := range []string{"GET", "POST"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(method, "/traitors/nope", nil))

		if rr.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want %d", method, rr.Code, http.StatusNotFound)
		}
	}
}
