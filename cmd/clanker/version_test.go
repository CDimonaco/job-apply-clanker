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
		{"release values win", "v1.0.0", "def456", "2026-12-02", bi, versionInfo{"v1.0.0", "def456", "2026-12-02"}},
		{"go install falls back to build info", "", "", "", bi, versionInfo{"v0.2.0", "abc123", "2026-12-01T10:00:00Z"}},
		{"nothing known", "", "", "", nil, versionInfo{"unknown", "unknown", "unknown"}},
		{"empty build info", "", "", "", &debug.BuildInfo{}, versionInfo{"unknown", "unknown", "unknown"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.version, tt.commit, tt.date, tt.bi); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
