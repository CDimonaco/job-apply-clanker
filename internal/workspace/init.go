package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

const profileTemplate = `# Profile

Answers that application forms ask again and again. The agent fills forms from
this file and leaves a question empty when the answer is not here.

- Full name:
- Email:
- Phone:
- City, country:
- LinkedIn:
- GitHub / portfolio:
- Work authorization (EU citizen? needs visa for UK/US?):
- Notice period:
- Salary expectation (gross yearly, currency):
- Preferred work setup (remote only / hybrid ok):
- Willing to relocate:
- Languages:
- How they heard about the role (default):
- Demographic / diversity questions: answer or "prefer not to say"
- Roles, stacks or companies to skip:
`

// Init creates the workspace layout in dir and returns what it created,
// relative to dir. Existing files and folders are left untouched.
func Init(dir string) ([]string, error) {
	var created []string
	for _, d := range []string{"cv", jobsDir, "applications", stateDir} {
		path := filepath.Join(dir, d)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.MkdirAll(path, 0o755); err != nil {
			return created, err
		}
		created = append(created, d+"/")
	}
	profile := filepath.Join(dir, "profile.md")
	f, err := os.OpenFile(profile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return created, nil
	}
	if err != nil {
		return created, err
	}
	if _, err := f.WriteString(profileTemplate); err != nil {
		_ = f.Close()
		return created, err
	}
	if err := f.Close(); err != nil {
		return created, err
	}
	return append(created, "profile.md"), nil
}
