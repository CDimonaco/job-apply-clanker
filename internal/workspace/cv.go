package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// BaseCVKinds are the formats of cv/base.<kind>.
var BaseCVKinds = []string{"md", "docx", "pdf"}

// SaveBaseCV replaces cv/base.<kind> with data. The file it replaces moves to
// cv/previous/base-<YYYYMMDD-HHMMSS>.<kind> first, so no upload deletes a CV.
func (w *Workspace) SaveBaseCV(kind string, data []byte, now time.Time) (Event, error) {
	if !slices.Contains(BaseCVKinds, kind) {
		return Event{}, fmt.Errorf("unknown CV kind %q", kind)
	}
	unlock, err := w.Lock()
	if err != nil {
		return Event{}, err
	}
	defer unlock()
	dir := filepath.Join(w.Dir, "cv")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Event{}, err
	}
	base := filepath.Join(dir, "base."+kind)
	if _, err := os.Lstat(base); err == nil {
		prev := filepath.Join(dir, "previous")
		if err := os.MkdirAll(prev, 0o755); err != nil {
			return Event{}, err
		}
		stamp := now.Format("20060102-150405")
		dest := filepath.Join(prev, "base-"+stamp+"."+kind)
		for n := 2; ; n++ {
			if _, err := os.Lstat(dest); os.IsNotExist(err) {
				break
			}
			dest = filepath.Join(prev, fmt.Sprintf("base-%s-%d.%s", stamp, n, kind))
		}
		if err := os.Rename(base, dest); err != nil {
			return Event{}, err
		}
	}
	if err := WriteFileAtomic(base, data); err != nil {
		return Event{}, err
	}
	return w.appendEventLocked(Event{Type: CVBaseUpdated, Kind: kind})
}
