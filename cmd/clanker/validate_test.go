package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	dir := seeded(t)
	if r := clanker(t, dir, "validate"); r.code != exitOK || !strings.Contains(r.stdout, "15 files checked, 0 problems") {
		t.Fatalf("clean workspace: %+v", r)
	}
	jobs := filepath.Join(dir, "jobs")
	edit := func(name, old, repl string) {
		data, _ := os.ReadFile(filepath.Join(jobs, name))
		if err := os.WriteFile(filepath.Join(jobs, name), []byte(strings.Replace(string(data), old, repl, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit("kestrel-backend-engineer.md", "status: DECLINED", "status: DONE")
	edit("lumen-product-engineer.md", "## Description", "## About")
	edit("pinecrest-product-engineer.md", "closed: false", "closed: false\nsalary: 1")
	if err := os.Rename(filepath.Join(jobs, "sable-software-engineer.md"), filepath.Join(jobs, "sable-engineer.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jobs, "Bad Name.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	r := clanker(t, dir, "validate", "--json")
	if r.code != exitFail {
		t.Fatalf("exit %d", r.code)
	}
	if r.stderr != "" {
		t.Errorf("stderr not empty: %q", r.stderr)
	}
	var out struct {
		Checked  int
		Problems []struct{ File, Field, Message string }
	}
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatalf("%v: %q", err, r.stdout)
	}
	got := []string{}
	for _, p := range out.Problems {
		got = append(got, p.File+":"+p.Field)
	}
	want := []string{
		"jobs/Bad Name.md:id",
		"jobs/kestrel-backend-engineer.md:status",
		"jobs/kestrel-backend-engineer.md:status",
		"jobs/lumen-product-engineer.md:body",
		"jobs/pinecrest-product-engineer.md:frontmatter",
		"jobs/sable-engineer.md:id",
	}
	if out.Checked != 16 || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("checked %d, problems %v", out.Checked, got)
	}

	if r := clanker(t, dir, "validate"); r.code != exitFail || !strings.Contains(r.stdout, "16 files checked, 6 problems") {
		t.Errorf("human output: %+v", r)
	}
}
