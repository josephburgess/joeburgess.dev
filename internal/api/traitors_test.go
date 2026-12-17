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
	handler := Setup(nil, nil, nil, game, "").Handler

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
	handler := Setup(nil, nil, nil, game, "").Handler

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
	handler := Setup(nil, nil, nil, game, "").Handler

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
	handler := Setup(nil, nil, nil, game, "").Handler

	for _, method := range []string{"GET", "POST"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(method, "/traitors/nope", nil))

		if rr.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want %d", method, rr.Code, http.StatusNotFound)
		}
	}
}

func TestTraitorsDrawPicksTwoVolunteers(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	elise, _ := game.Register("Elise")
	joe, _ := game.Register("Joe B")
	maria, _ := game.Register("Maria")
	sam, _ := game.Register("Sam")
	if err := game.SetOptedOut(maria.Token, true); err != nil {
		t.Fatal(err)
	}
	if err := game.SetOptedOut(sam.Token, true); err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game, "secret").Handler

	req := httptest.NewRequest("POST", "/traitors/admin/secret", strings.NewReader("action=draw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("draw: got status %d, want %d", rr.Code, http.StatusSeeOther)
	}

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest("GET", "/traitors/"+elise.Token, nil))
	if !strings.Contains(rr.Body.String(), "You are a TRAITOR") || !strings.Contains(rr.Body.String(), `<span class="partner">Joe B</span>`) {
		t.Errorf("Elise does not see Joe B as the other traitor: %s", rr.Body.String())
	}

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest("GET", "/traitors/"+joe.Token, nil))
	if !strings.Contains(rr.Body.String(), `<span class="partner">Elise</span>`) {
		t.Errorf("Joe B does not see Elise as the other traitor: %s", rr.Body.String())
	}

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest("GET", "/traitors/"+maria.Token, nil))
	body := rr.Body.String()
	if !strings.Contains(body, "You are FAITHFUL") || !strings.Contains(body, "As requested.") {
		t.Errorf("Maria is not faithful as requested: %s", body)
	}
	if strings.Contains(body, "Elise") || strings.Contains(body, "Joe B") || strings.Contains(body, `name="choice"`) {
		t.Errorf("faithful page shows a traitor or the choice control: %s", body)
	}

	req = httptest.NewRequest("POST", "/traitors/"+maria.Token, strings.NewReader("choice=in"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if p, _ := game.Player(maria.Token); !p.OptedOut {
		t.Error("choice changed after the draw")
	}

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest("GET", "/traitors/admin/secret", nil))
	if strings.Contains(rr.Body.String(), "TRAITOR") || strings.Contains(rr.Body.String(), "FAITHFUL") {
		t.Errorf("admin page shows roles: %s", rr.Body.String())
	}
}

func TestTraitorsDrawNeedsTwoVolunteers(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := game.Register("Paul"); err != nil {
		t.Fatal(err)
	}
	emilia, _ := game.Register("Emilia")
	if err := game.SetOptedOut(emilia.Token, true); err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game, "secret").Handler

	req := httptest.NewRequest("POST", "/traitors/admin/secret", strings.NewReader("action=draw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("got status %d, want %d", rr.Code, http.StatusConflict)
	}
	if game.Drawn() {
		t.Error("roles were drawn")
	}
}

func TestTraitorsResets(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}
	james, _ := game.Register("James")
	if _, err := game.Register("Imogen"); err != nil {
		t.Fatal(err)
	}
	if _, err := game.Register("Joe D"); err != nil {
		t.Fatal(err)
	}
	if err := game.SetOptedOut(james.Token, true); err != nil {
		t.Fatal(err)
	}
	if err := game.Draw(); err != nil {
		t.Fatal(err)
	}
	handler := Setup(nil, nil, nil, game, "secret").Handler

	req := httptest.NewRequest("POST", "/traitors/admin/secret", strings.NewReader("action=reset-draw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if game.Drawn() {
		t.Error("reset draw left the roles")
	}
	if p, _ := game.Player(james.Token); !p.OptedOut {
		t.Error("reset draw cleared a choice")
	}

	req = httptest.NewRequest("POST", "/traitors/admin/secret", strings.NewReader("action=remove&name=Joe+D"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if got := game.Players(); len(got) != 2 || got[0].Name != "James" || got[1].Name != "Imogen" {
		t.Errorf("after remove: got %v, want [James Imogen]", got)
	}

	req = httptest.NewRequest("POST", "/traitors/admin/secret", strings.NewReader("action=reset"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if got := game.Players(); len(got) != 0 {
		t.Errorf("after full reset: got %v, want no players", got)
	}
}

func TestTraitorsAdminNeedsKey(t *testing.T) {
	t.Chdir("../..")
	logging.NewLogger()
	game, err := traitors.Open(filepath.Join(t.TempDir(), "traitors.json"))
	if err != nil {
		t.Fatal(err)
	}

	for key, path := range map[string]string{"secret": "/traitors/admin/wrong", "": "/traitors/admin/"} {
		for _, method := range []string{"GET", "POST"} {
			rr := httptest.NewRecorder()
			Setup(nil, nil, nil, game, key).Handler.ServeHTTP(rr, httptest.NewRequest(method, path, strings.NewReader("action=reset")))

			if rr.Code != http.StatusNotFound {
				t.Errorf("key %q, %s %s: got status %d, want %d", key, method, path, rr.Code, http.StatusNotFound)
			}
		}
	}
}
