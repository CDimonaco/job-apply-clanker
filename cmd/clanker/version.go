package main

import (
	"fmt"
	"io"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// Set by goreleaser through -ldflags -X.
var (
	version string
	commit  string
	date    string
)

type versionInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
	// DateIsCommit is set when Date is the commit time from the build info,
	// not the build time goreleaser sets.
	DateIsCommit bool `json:"-"`
}

// resolveVersion prefers the release values and falls back to what the Go
// toolchain records in the binary, which is all a go install build has.
func resolveVersion(version, commit, date string, bi *debug.BuildInfo) versionInfo {
	v := versionInfo{Version: version, Commit: commit, Date: date}
	if bi != nil {
		dirty, fromBuildInfo := false, false
		if v.Version == "" && bi.Main.Version != "" {
			v.Version = bi.Main.Version
		}
		for _, s := range bi.Settings {
			switch {
			case s.Key == "vcs.revision" && v.Commit == "":
				v.Commit = s.Value
				fromBuildInfo = true
			case s.Key == "vcs.time" && v.Date == "":
				v.Date = s.Value
				v.DateIsCommit = true
			case s.Key == "vcs.modified":
				dirty = s.Value == "true"
			}
		}
		if fromBuildInfo && dirty {
			v.Commit += "-dirty"
		}
	}
	for _, f := range []*string{&v.Version, &v.Commit, &v.Date} {
		if *f == "" {
			*f = "unknown"
		}
	}
	return v
}

func versionText(v versionInfo) string {
	when := "built"
	if v.DateIsCommit {
		when = "committed"
	}
	return fmt.Sprintf("clanker %s (commit %s, %s %s)\n", v.Version, v.Commit, when, v.Date)
}

func newVersionCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version, commit and build date",
		Args:  args(0),
		RunE: func(*cobra.Command, []string) error {
			bi, _ := debug.ReadBuildInfo()
			v := resolveVersion(version, commit, date, bi)
			return a.print(v, func(w io.Writer) error {
				_, err := io.WriteString(w, versionText(v))
				return err
			})
		},
	}
}
