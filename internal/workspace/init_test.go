package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ws")
	created, err := Init(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cv/", "jobs/", "applications/", ".clanker/", "profile.md"}
	if fmt.Sprint(created) != fmt.Sprint(want) {
		t.Errorf("created %v, want %v", created, want)
	}
	profile, _ := os.ReadFile(filepath.Join(dir, "profile.md"))
	for _, field := range []string{"Full name", "Right to work", "Driving licence", "Licences, certificates", "portfolio", "Notice period", "Pay expectation", "Languages", "Kinds of work or companies to skip"} {
		if !strings.Contains(string(profile), field) {
			t.Errorf("profile.md has no %q", field)
		}
	}
	if _, err := Open(dir); err != nil {
		t.Errorf("open after init: %v", err)
	}
}

func TestInitKeepsExistingFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "profile.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "cv"), 0o755); err != nil {
		t.Fatal(err)
	}
	created, err := Init(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(created) != fmt.Sprint([]string{"jobs/", "applications/", ".clanker/"}) {
		t.Errorf("created %v", created)
	}
	profile, _ := os.ReadFile(filepath.Join(dir, "profile.md"))
	if string(profile) != "mine" {
		t.Errorf("profile.md overwritten: %q", profile)
	}
	again, err := Init(dir)
	if err != nil || len(again) != 0 {
		t.Errorf("second init created %v, err %v", again, err)
	}
}

func TestApplicationsPath(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir); err != nil {
		t.Fatal(err)
	}
	ws, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(ws.ApplicationsPath()); err != nil || !info.IsDir() {
		t.Errorf("%s is not the folder init creates: %v", ws.ApplicationsPath(), err)
	}
}
