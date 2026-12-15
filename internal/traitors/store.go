// Package traitors keeps the players and the draw for a game of Traitors
package traitors

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const (
	maxNameLength = 30
	traitorCount  = 2
)

// easy to remember and mostly random/tough to guess (no need to be secure)
var (
	slugAdjectives = []string{
		"amber", "bold", "brave", "calm", "clever", "crafty", "dusky", "eager",
		"fancy", "gentle", "gloomy", "grand", "hidden", "jolly", "keen", "lucky",
		"mellow", "misty", "noble", "odd", "proud", "quiet", "rapid", "rusty",
		"shady", "sly", "smug", "stormy", "sunny", "swift", "tidy", "wily",
	}
	slugNouns = []string{
		"badger", "crow", "falcon", "ferret", "fox", "hare", "heron", "lynx",
		"magpie", "marten", "mole", "moth", "newt", "otter", "owl", "panther",
		"pike", "raven", "robin", "rook", "seal", "shrew", "snake", "stag",
		"stoat", "swan", "toad", "viper", "vole", "weasel", "wolf", "wren",
	}
)

var (
	ErrNoName    = errors.New("name is empty")
	ErrNameTaken = errors.New("name is taken")
	ErrNoPlayer  = errors.New("player does not exist")
	ErrDrawn     = errors.New("roles are drawn")
	ErrNotEnough = errors.New("not enough volunteers")
)

type Player struct {
	Token    string `json:"token"`
	Name     string `json:"name"`
	OptedOut bool   `json:"opted_out"`
}

// Role is what one player may see after the draw
type Role struct {
	Drawn   bool
	Traitor bool
	Partner string
}

type state struct {
	Players  []Player `json:"players"`
	Traitors []string `json:"traitors,omitempty"`
}

// Store keeps the game in memory and writes changes to a JSON file.
type Store struct {
	mu    sync.Mutex
	path  string
	state state
}

func Open(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.state); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Register(name string) (Player, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Player{}, ErrNoName
	}
	if runes := []rune(name); len(runes) > maxNameLength {
		name = string(runes[:maxNameLength])
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.drawn() {
		return Player{}, ErrDrawn
	}
	for _, p := range s.state.Players {
		if strings.EqualFold(p.Name, name) {
			return Player{}, ErrNameTaken
		}
	}

	p := Player{Token: s.newToken(), Name: name}
	s.state.Players = append(s.state.Players, p)
	return p, s.save()
}

func (s *Store) Player(token string) (Player, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(token)
	if i < 0 {
		return Player{}, false
	}
	return s.state.Players[i], true
}

func (s *Store) SetOptedOut(token string, optedOut bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(token)
	if i < 0 {
		return ErrNoPlayer
	}
	if s.drawn() {
		return ErrDrawn
	}
	s.state.Players[i].OptedOut = optedOut
	return s.save()
}

func (s *Store) Role(token string) Role {
	s.mu.Lock()
	defer s.mu.Unlock()

	role := Role{Drawn: s.drawn()}
	if !slices.Contains(s.state.Traitors, token) {
		return role
	}
	role.Traitor = true
	for _, t := range s.state.Traitors {
		if t != token {
			role.Partner = s.state.Players[s.index(t)].Name
		}
	}
	return role
}

func (s *Store) Names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	names := make([]string, len(s.state.Players))
	for i, p := range s.state.Players {
		names[i] = p.Name
	}
	return names
}

func (s *Store) Drawn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.drawn()
}

// Draw picks the traitors at random from the players who did not opt out.
func (s *Store) Draw() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.drawn() {
		return ErrDrawn
	}
	var volunteers []string
	for _, p := range s.state.Players {
		if !p.OptedOut {
			volunteers = append(volunteers, p.Token)
		}
	}
	if len(volunteers) < traitorCount {
		return ErrNotEnough
	}
	rand.Shuffle(len(volunteers), func(i, j int) {
		volunteers[i], volunteers[j] = volunteers[j], volunteers[i]
	})
	s.state.Traitors = volunteers[:traitorCount]
	return s.save()
}

// ResetDraw clears the roles and keeps the players and their choices.
func (s *Store) ResetDraw() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state.Traitors = nil
	return s.save()
}

// FullReset removes all players, so everyone must register again.
func (s *Store) FullReset() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = state{}
	return s.save()
}

func (s *Store) Remove(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.drawn() {
		return ErrDrawn
	}
	s.state.Players = slices.DeleteFunc(s.state.Players, func(p Player) bool {
		return p.Name == name
	})
	return s.save()
}

func (s *Store) index(token string) int {
	for i, p := range s.state.Players {
		if p.Token == token {
			return i
		}
	}
	return -1
}

func (s *Store) newToken() string {
	for {
		token := slugAdjectives[rand.N(len(slugAdjectives))] + "-" + slugNouns[rand.N(len(slugNouns))]
		if s.index(token) < 0 {
			return token
		}
	}
}

func (s *Store) drawn() bool {
	return len(s.state.Traitors) > 0
}

// save writes to a temp file first
func (s *Store) save() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
