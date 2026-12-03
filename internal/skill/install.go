// Package skill installs the embedded agent skill into an agent's skills folder.
package skill

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const markerFile = ".clanker-skill.json"

const (
	ActionInstalled = "installed"
	ActionUpdated   = "updated"
	ActionUpToDate  = "up_to_date"
)

// Result says where the skill is and what Install did.
type Result struct {
	Path    string `json:"path"`
	Action  string `json:"action"`
	Version string `json:"version"`
}

// EditedError reports a skill folder that no clanker version wrote as it is.
type EditedError struct{ Dir string }

func (e EditedError) Error() string {
	return fmt.Sprintf("the skill in %s was edited or was not installed by clanker; --force overwrites it", e.Dir)
}

type marker struct {
	Version string   `json:"version"`
	Files   []string `json:"files"`
	SHA256  string   `json:"sha256"`
}

// Install writes the files of src into dir. It leaves a folder that matches
// src alone, replaces one that an earlier install wrote and has not been
// touched since, and refuses any other unless force is set. Files in dir that
// are not part of src are never read or changed.
func Install(src fs.FS, dir, version string, force bool) (Result, error) {
	files, err := listFiles(src)
	if err != nil {
		return Result{}, err
	}
	want, err := hashFS(src, files)
	if err != nil {
		return Result{}, err
	}
	res := Result{Path: dir, Version: version}
	writeMarker := func() error {
		data, err := json.Marshal(marker{Version: version, Files: files, SHA256: want})
		if err != nil {
			return err
		}
		return workspace.WriteFileAtomic(filepath.Join(dir, markerFile), append(data, '\n'))
	}

	m := readMarker(dir)
	switch {
	case matches(dir, files, want):
		res.Action = ActionUpToDate
		if m == nil || m.SHA256 != want {
			return res, writeMarker()
		}
		return res, nil
	case !slices.ContainsFunc(files, func(f string) bool { return exists(dir, f) }):
		res.Action = ActionInstalled
	case force || untouched(dir, m, files):
		res.Action = ActionUpdated
	default:
		return Result{}, EditedError{dir}
	}

	for _, f := range files {
		data, err := fs.ReadFile(src, f)
		if err != nil {
			return Result{}, err
		}
		path := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return Result{}, err
		}
		if err := workspace.WriteFileAtomic(path, data); err != nil {
			return Result{}, err
		}
	}
	// Written last: an interrupted install has no matching marker and reads as edited.
	if err := writeMarker(); err != nil {
		return Result{}, err
	}
	return res, nil
}

func exists(dir, file string) bool {
	_, err := os.Lstat(filepath.Join(dir, file))
	return err == nil
}

func matches(dir string, files []string, sum string) bool {
	have, err := hashFS(os.DirFS(dir), files)
	return err == nil && have == sum
}

// untouched reports whether dir still holds what the install recorded in m
// wrote, and nothing of the person's where a file new in this version goes.
func untouched(dir string, m *marker, files []string) bool {
	if m == nil || !matches(dir, m.Files, m.SHA256) {
		return false
	}
	return !slices.ContainsFunc(files, func(f string) bool {
		return !slices.Contains(m.Files, f) && exists(dir, f)
	})
}

func listFiles(src fs.FS) ([]string, error) {
	var files []string
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("the skill has no files")
	}
	slices.Sort(files)
	return files, nil
}

func hashFS(fsys fs.FS, files []string) (string, error) {
	h := sha256.New()
	for _, f := range files {
		data, err := fs.ReadFile(fsys, f)
		if err != nil {
			return "", err
		}
		h.Write([]byte(f))
		h.Write([]byte{0})
		h.Write(data)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func readMarker(dir string) *marker {
	data, err := os.ReadFile(filepath.Join(dir, markerFile))
	if err != nil {
		return nil
	}
	var m marker
	if json.Unmarshal(data, &m) != nil || m.SHA256 == "" {
		return nil
	}
	return &m
}
