package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const boardsFile = "boards.txt"

// BoardLinks returns the board links in boards.txt, without blank lines and
// comments. A workspace without the file has none.
func (w *Workspace) BoardLinks() ([]string, error) {
	data, err := os.ReadFile(filepath.Join(w.Dir, boardsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var links []string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			links = append(links, line)
		}
	}
	return links, nil
}

// AddBoardLink appends link to boards.txt under the lock, unless a link
// already there is the same board according to same. It reports whether it
// wrote.
func (w *Workspace) AddBoardLink(link string, same func(existing string) bool) (bool, error) {
	unlock, err := w.Lock()
	if err != nil {
		return false, err
	}
	defer unlock()
	existing, err := w.BoardLinks()
	if err != nil {
		return false, err
	}
	for _, e := range existing {
		if same(e) {
			return false, nil
		}
	}
	path := filepath.Join(w.Dir, boardsFile)
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}
	return true, WriteFileAtomic(path, append(data, link+"\n"...))
}
