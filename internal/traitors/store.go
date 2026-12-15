// Package traitors keeps the players and the draw for a game of Traitors
package traitors

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const maxNameLength = 30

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
)

type Player struct {
	Token    string `json:"token"`
	Name     string `json:"name"`
	OptedOut bool   `json:"opted_out"`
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
