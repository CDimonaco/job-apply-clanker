package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	bi := &debug.BuildInfo{
		Main: debug.Module{Version: "v0.2.0"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abc123"},
			{Key: "vcs.time", Value: "2026-12-01T10:00:00Z"},
		},
	}
	tests := []struct {
		name                  string
		version, commit, date string
		bi                    *debug.BuildInfo
		want                  versionInfo
	}{
		{"release values win", "v1.0.0", "def456", "2026-12-02", bi, versionInfo{"v1.0.0", "def456", "2026-12-02", false}},
		{"go install falls back to build info", "", "", "", bi, versionInfo{"v0.2.0", "abc123", "2026-12-01T10:00:00Z", true}},
		{"go install of an untagged commit", "", "", "", &debug.BuildInfo{Main: debug.Module{Version: "v0.0.0-20261215093130-c6b58dee1faf"}}, versionInfo{"v0.0.0-20261215093130-c6b58dee1faf", "c6b58dee1faf", "2026-12-15T09:31:30Z", true}},
		{"go install of a commit after a tag", "", "", "", &debug.BuildInfo{Main: debug.Module{Version: "v0.1.1-0.20261215093130-c6b58dee1faf"}}, versionInfo{"v0.1.1-0.20261215093130-c6b58dee1faf", "c6b58dee1faf", "2026-12-15T09:31:30Z", true}},
		{"go install of a tag", "", "", "", &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}, versionInfo{"v0.1.0", "unknown", "unknown", false}},
		{"nothing known", "", "", "", nil, versionInfo{"unknown", "unknown", "unknown", false}},
		{"empty build info", "", "", "", &debug.BuildInfo{}, versionInfo{"unknown", "unknown", "unknown", false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.version, tt.commit, tt.date, tt.bi); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestVersionText(t *testing.T) {
	tests := []struct {
		name string
		v    versionInfo
		want string
	}{
		{"release", versionInfo{"v1.0.0", "def456", "2026-12-02", false}, "clanker v1.0.0 (commit def456, built 2026-12-02)\n"},
		{"commit and date unknown", versionInfo{"v0.1.0", "unknown", "unknown", false}, "clanker v0.1.0\n"},
		{"build info", versionInfo{"v0.2.0", "abc123", "2026-12-01T10:00:00Z", true}, "clanker v0.2.0 (commit abc123, committed 2026-12-01T10:00:00Z)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionText(tt.v); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
