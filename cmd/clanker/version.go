package main

import (
	"fmt"
	"io"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Set by goreleaser and make build through -ldflags -X.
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

// pseudoVersion matches the commit time and hash that end a Go pseudo-version.
var pseudoVersion = regexp.MustCompile(`[-.](\d{14})-([0-9a-f]{12})(?:\+.*)?$`)

// resolveVersion prefers the release values and falls back to what the Go
// toolchain records in the binary. A go install build has no vcs settings: an
// untagged one still names its commit in the pseudo-version, a tagged one does not.
func resolveVersion(version, commit, date string, bi *debug.BuildInfo) versionInfo {
	v := versionInfo{Version: version, Commit: commit, Date: date}
	if bi != nil {
		if v.Version == "" && bi.Main.Version != "" {
			v.Version = bi.Main.Version
		}
		for _, s := range bi.Settings {
			switch {
			case s.Key == "vcs.revision" && v.Commit == "":
				v.Commit = s.Value
			case s.Key == "vcs.time" && v.Date == "":
				v.Date = s.Value
				v.DateIsCommit = true
			}
		}
		if m := pseudoVersion.FindStringSubmatch(bi.Main.Version); m != nil && v.Commit == "" && v.Date == "" {
			v.Commit = m[2]
			if at, err := time.Parse("20060102150405", m[1]); err == nil {
				v.Date, v.DateIsCommit = at.Format(time.RFC3339), true
			}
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
	var known []string
	if v.Commit != "unknown" {
		known = append(known, "commit "+v.Commit)
	}
	if v.Date != "unknown" {
		when := "built"
		if v.DateIsCommit {
			when = "committed"
		}
		known = append(known, when+" "+v.Date)
	}
	if len(known) == 0 {
		return fmt.Sprintf("clanker %s\n", v.Version)
	}
	return fmt.Sprintf("clanker %s (%s)\n", v.Version, strings.Join(known, ", "))
}

func newVersionCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version, commit and date",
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
