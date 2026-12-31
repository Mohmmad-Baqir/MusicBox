package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "settings.json")
	defaults := Settings{ClientID: "env-id", ClientSecret: "env-secret"}
	s, err := Open(path, defaults)
	if err != nil || s.Get() != defaults {
		t.Fatalf("without a file: %+v, %v", s.Get(), err)
	}
	if err := s.Update(func(v *Settings) { v.ClientID = "saved" }); err != nil {
		t.Fatal(err)
	}
	// After a restart, saved values win and the rest still comes from the environment.
	s, err = Open(path, Settings{ClientID: "env-id", ClientSecret: "new-env-secret"})
	if want := (Settings{ClientID: "saved", ClientSecret: "new-env-secret"}); err != nil || s.Get() != want {
		t.Errorf("got %+v, %v", s.Get(), err)
	}
	os.WriteFile(path, []byte("{broken"), 0600)
	if _, err := Open(path, defaults); err == nil {
		t.Error("a damaged file should be reported, not replaced")
	}
}
