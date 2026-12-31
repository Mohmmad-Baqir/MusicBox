// Package settings keeps what can be changed on the settings page.
package settings

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

type Settings struct {
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
	SessionKey   string `json:"session_key,omitempty"`
	// Host is the address phones use to reach this computer.
	Host string `json:"host,omitempty"`
}

type Store struct {
	path     string
	defaults Settings

	mu    sync.Mutex
	saved Settings
}

// Open reads the file at path, which does not have to exist yet. Values missing
// from it come from defaults.
func Open(path string, defaults Settings) (*Store, error) {
	s := &Store{path: path, defaults: defaults}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(data, &s.saved)
}

func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saved.or(s.defaults)
}

func (s Settings) or(d Settings) Settings {
	return Settings{
		ClientID:     first(s.ClientID, d.ClientID),
		ClientSecret: first(s.ClientSecret, d.ClientSecret),
		SessionKey:   first(s.SessionKey, d.SessionKey),
		Host:         first(s.Host, d.Host),
	}
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Update changes the saved values. If they can't be written, nothing changes.
func (s *Store) Update(change func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.saved
	change(&next)
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	// Written next to the old file first, so a crash can't leave half a file.
	temp := s.path + ".new"
	if err := os.WriteFile(temp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(temp, s.path); err != nil {
		return err
	}
	s.saved = next
	return nil
}

func NewKey() string {
	key := make([]byte, 32)
	rand.Read(key) // never fails since Go 1.24
	return hex.EncodeToString(key)
}
