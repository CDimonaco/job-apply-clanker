// Package workspace owns the workspace layout and every write to it: writes
// happen under an exclusive flock on .clanker/lock and replace files atomically.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

const (
	stateDir        = ".clanker"
	jobsDir         = "jobs"
	applicationsDir = "applications"
)

var (
	ErrNotWorkspace = errors.New("not a clanker workspace")
	ErrJobExists    = errors.New("job already exists")
	ErrJobNotFound  = errors.New("job not found")
	ErrInvalidID    = errors.New("invalid job id")
)

type Workspace struct {
	Dir string
}

// Open returns the workspace at dir, which must contain .clanker/.
func Open(dir string) (*Workspace, error) {
	info, err := os.Stat(filepath.Join(dir, stateDir))
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%w: %s has no %s/ (run \"clanker init\" there first)", ErrNotWorkspace, dir, stateDir)
	}
	return &Workspace{Dir: dir}, nil
}

func (w *Workspace) jobPath(id string) (string, error) {
	if !job.ValidID(id) {
		return "", fmt.Errorf("%w: %q", ErrInvalidID, id)
	}
	return filepath.Join(w.Dir, jobsDir, id+".md"), nil
}

// JobsPath is the folder holding the job files.
func (w *Workspace) JobsPath() string { return filepath.Join(w.Dir, jobsDir) }

// ApplicationsPath is the folder holding one subfolder of application files per job.
func (w *Workspace) ApplicationsPath() string { return filepath.Join(w.Dir, applicationsDir) }

// RelJobPath is the path of a job file relative to the workspace.
func RelJobPath(id string) string { return filepath.Join(jobsDir, id+".md") }

// Lock takes the workspace's exclusive lock; call the returned func to release it.
func (w *Workspace) Lock() (func(), error) {
	f, err := os.OpenFile(filepath.Join(w.Dir, stateDir, "lock"), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() { _ = f.Close() }, nil
}

// WriteFileAtomic replaces path with data so readers see the old or the new
// file, never a partial one, also across a crash.
func WriteFileAtomic(path string, data []byte) error {
	return writeFileAtomicMode(path, data, 0o644)
}

func writeFileAtomicMode(path string, data []byte, mode os.FileMode) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
	return d.Sync()
}

// ReadJob parses jobs/<id>.md.
func (w *Workspace) ReadJob(id string) (job.Job, string, error) {
	path, err := w.jobPath(id)
	if err != nil {
		return job.Job{}, "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return job.Job{}, "", fmt.Errorf("%w: %s", ErrJobNotFound, id)
	}
	if err != nil {
		return job.Job{}, "", err
	}
	j, body, err := job.Parse(data)
	if err != nil {
		return job.Job{}, "", fmt.Errorf("%s: %w", RelJobPath(id), err)
	}
	return j, body, nil
}

// JobIDs lists the ids of the files in jobs/, sorted. Files whose name is not
// a valid id are returned too, so validate can report them.
func (w *Workspace) JobIDs() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(w.Dir, jobsDir))
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".md") {
			continue
		}
		ids = append(ids, strings.TrimSuffix(name, ".md"))
	}
	sort.Strings(ids)
	return ids, nil
}

// HasJob reports whether jobs/<id>.md exists.
func (w *Workspace) HasJob(id string) bool {
	path, err := w.jobPath(id)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// CreateJob writes a new job file; it fails with ErrJobExists if the id is taken.
func (w *Workspace) CreateJob(j job.Job, body string) error {
	path, err := w.jobPath(j.ID)
	if err != nil {
		return err
	}
	data, err := job.Encode(j, body)
	if err != nil {
		return err
	}
	unlock, err := w.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%w: %s", ErrJobExists, j.ID)
	}
	return WriteFileAtomic(path, data)
}

// UpdateJob reads a job under the lock, applies fn and writes the result.
// Nothing is written when fn returns an error.
func (w *Workspace) UpdateJob(id string, fn func(*job.Job) error) (job.Job, error) {
	return w.UpdateJobEmit(id, func(j *job.Job) (*Event, error) { return nil, fn(j) })
}

// UpdateJobBody is UpdateJob with access to the body of the file.
func (w *Workspace) UpdateJobBody(id string, fn func(*job.Job, *string) error) (job.Job, error) {
	return w.updateJob(id, func(j *job.Job, body *string) (*Event, error) { return nil, fn(j, body) })
}

// UpdateJobEmit is UpdateJob with an event: when fn returns one, it is
// appended under the same lock once the job is written. Nothing is written
// when fn returns an error, and no event when the job write fails.
func (w *Workspace) UpdateJobEmit(id string, fn func(*job.Job) (*Event, error)) (job.Job, error) {
	return w.updateJob(id, func(j *job.Job, _ *string) (*Event, error) { return fn(j) })
}

func (w *Workspace) updateJob(id string, fn func(*job.Job, *string) (*Event, error)) (job.Job, error) {
	path, err := w.jobPath(id)
	if err != nil {
		return job.Job{}, err
	}
	unlock, err := w.Lock()
	if err != nil {
		return job.Job{}, err
	}
	defer unlock()
	j, body, err := w.ReadJob(id)
	if err != nil {
		return job.Job{}, err
	}
	ev, err := fn(&j, &body)
	if err != nil {
		return job.Job{}, err
	}
	data, err := job.Encode(j, body)
	if err != nil {
		return job.Job{}, err
	}
	if err := WriteFileAtomic(path, data); err != nil {
		return job.Job{}, err
	}
	if ev != nil {
		if _, err := w.appendEventLocked(*ev); err != nil {
			return job.Job{}, err
		}
	}
	return j, nil
}
