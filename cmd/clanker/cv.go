package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/cvhtml"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const maxCVSize = 1 << 20

var langRE = regexp.MustCompile(`^[A-Za-z]+(?:-[A-Za-z]+)*$`)

func newCVCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cv",
		Short: "Prepare a CV file",
		RunE: func(cmd *cobra.Command, argv []string) error {
			if len(argv) > 0 {
				return usageError{fmt.Errorf("unknown command %q for \"clanker cv\"", argv[0])}
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newCVHTMLCmd(a))
	return cmd
}

type cvHTMLOutput struct {
	File string `json:"file"`
}

func newCVHTMLCmd(a *app) *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use:   "html <file.md>",
		Short: "Render a markdown CV as one printable HTML file next to it",
		Long: "Writes <file>.html next to <file>.md, with its styles inline, no script and no external resource, " +
			"replacing an older one. Open it in a browser and save it as PDF. " +
			"A relative path is read from the workspace folder; the file must be inside it.",
		Args: args(1),
		RunE: func(_ *cobra.Command, argv []string) error {
			if !strings.HasSuffix(argv[0], ".md") {
				return usageError{fmt.Errorf("%q is not a markdown file (.md)", argv[0])}
			}
			if !langRE.MatchString(lang) {
				return usageError{fmt.Errorf("--lang %q is not a language tag of letters and hyphens", lang)}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			src, resolved, root, err := readCV(ws.Dir, argv[0])
			if err != nil {
				return err
			}
			page, err := cvhtml.Render(src, lang, strings.TrimSuffix(filepath.Base(resolved), ".md"))
			if err != nil {
				return err
			}
			out := strings.TrimSuffix(resolved, ".md") + ".html"
			unlock, err := ws.Lock()
			if err != nil {
				return err
			}
			defer unlock()
			if err := workspace.WriteFileAtomic(out, page); err != nil {
				return err
			}
			rel, err := filepath.Rel(root, out)
			if err != nil {
				return err
			}
			res := cvHTMLOutput{File: rel}
			return a.print(res, func(w io.Writer) error {
				_, err := fmt.Fprintln(w, res.File)
				return err
			})
		},
	}
	cmd.Flags().StringVar(&lang, "lang", "en", "language of the CV, as an HTML lang tag")
	return cmd
}

// readCV reads a markdown file that lies inside the workspace once symlinks
// are followed, and returns it with its resolved path and the resolved
// workspace folder.
func readCV(dir, path string) (data []byte, resolved, root string, err error) {
	if root, err = filepath.EvalSymlinks(dir); err != nil {
		return nil, "", "", err
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	if resolved, err = filepath.EvalSymlinks(path); err != nil {
		return nil, "", "", err
	}
	if rel, err := filepath.Rel(root, resolved); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, "", "", fmt.Errorf("%s is outside the workspace", path)
	}
	if !strings.HasSuffix(resolved, ".md") {
		return nil, "", "", fmt.Errorf("%s is a link to something that is not a markdown file", path)
	}
	st, err := os.Stat(resolved)
	if err != nil {
		return nil, "", "", err
	}
	if !st.Mode().IsRegular() {
		return nil, "", "", fmt.Errorf("%s is not a regular file", path)
	}
	if st.Size() > maxCVSize {
		return nil, "", "", fmt.Errorf("%s is larger than 1 MiB", path)
	}
	f, err := os.Open(resolved)
	if err != nil {
		return nil, "", "", err
	}
	defer func() { _ = f.Close() }()
	if data, err = io.ReadAll(io.LimitReader(f, maxCVSize+1)); err != nil {
		return nil, "", "", err
	}
	if len(data) > maxCVSize {
		return nil, "", "", errors.New(path + " is larger than 1 MiB")
	}
	return data, resolved, root, nil
}
