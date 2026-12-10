package workspace

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	eventsFile = "events.jsonl"
	cursorFile = "cursor"

	// StatusChanged is the type of the event a status change appends.
	StatusChanged = "status.changed"

	ApplyApproved         = "apply.approved"
	ApplyChangesRequested = "apply.changes_requested"
	CVBaseUpdated         = "cv.base_updated"
	ApplyRequested        = "apply.requested"
	ApplyWithdrawn        = "apply.withdrawn"
)

// Event is one line of .clanker/events.jsonl.
type Event struct {
	Seq  int64  `json:"seq"`
	At   string `json:"at"`
	Type string `json:"type"`
	Job  string `json:"job"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	Note string `json:"note,omitempty"`
	// Feedback is the person's comment on apply.changes_requested.
	Feedback string `json:"feedback,omitempty"`
	// Kind is md, docx or pdf on cv.base_updated.
	Kind string `json:"kind,omitempty"`
}

func (w *Workspace) eventsPath() string { return filepath.Join(w.Dir, stateDir, eventsFile) }
func (w *Workspace) cursorPath() string { return filepath.Join(w.Dir, stateDir, cursorFile) }

// parseEvents returns the valid events of data and how many non-empty lines
// were not valid events.
func parseEvents(data []byte) (events []Event, invalid int) {
	for _, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var e Event
		if err := json.Unmarshal(line, &e); err != nil || e.Seq < 1 {
			invalid++
			continue
		}
		events = append(events, e)
	}
	return events, invalid
}

// AppendEvent adds e to the log under the workspace lock and returns it with
// its seq (and at, when empty) filled in.
func (w *Workspace) AppendEvent(e Event) (Event, error) {
	unlock, err := w.Lock()
	if err != nil {
		return Event{}, err
	}
	defer unlock()
	return w.appendEventLocked(e)
}

func (w *Workspace) appendEventLocked(e Event) (Event, error) {
	path := w.eventsPath()
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Event{}, err
	}
	var last int64
	events, _ := parseEvents(data)
	for _, old := range events {
		last = max(last, old.Seq)
	}
	e.Seq = last + 1
	if e.At == "" {
		e.At = time.Now().UTC().Format(time.RFC3339)
	}
	line, err := json.Marshal(e)
	if err != nil {
		return Event{}, err
	}
	line = append(line, '\n')
	if len(data) > 0 && data[len(data)-1] != '\n' {
		line = append([]byte{'\n'}, line...)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return Event{}, err
	}
	if _, err := f.Write(line); err != nil {
		_ = f.Close()
		return Event{}, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return Event{}, err
	}
	return e, f.Close()
}

func (w *Workspace) readCursor() int64 {
	data, err := os.ReadFile(w.cursorPath())
	if err != nil {
		return 0
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// ReadEvents returns the events after the cursor and the number of invalid
// lines skipped. With advance it moves the cursor to the last returned seq;
// the lock makes concurrent readers deliver each event once.
func (w *Workspace) ReadEvents(advance bool) ([]Event, int, error) {
	unlock, err := w.Lock()
	if err != nil {
		return nil, 0, err
	}
	defer unlock()
	data, err := os.ReadFile(w.eventsPath())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, 0, err
	}
	all, invalid := parseEvents(data)
	cursor := w.readCursor()
	var unread []Event
	for _, e := range all {
		if e.Seq > cursor {
			unread = append(unread, e)
		}
	}
	if advance && len(unread) > 0 {
		next := cursor
		for _, e := range unread {
			next = max(next, e.Seq)
		}
		if err := WriteFileAtomic(w.cursorPath(), []byte(strconv.FormatInt(next, 10)+"\n")); err != nil {
			return nil, 0, err
		}
	}
	return unread, invalid, nil
}
