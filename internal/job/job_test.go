package job

import (
	"os"
	"strings"
	"testing"
)

func TestCodecGolden(t *testing.T) {
	tests := []struct{ in, want string }{
		{"testdata/canonical.md", "testdata/canonical.md"},
		{"testdata/trap.md", "testdata/trap.md"},
		{"testdata/handwritten.md", "testdata/handwritten.golden.md"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			in, want := read(t, tt.in), read(t, tt.want)
			j, body, err := Parse(in)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Encode(j, body)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Errorf("encode mismatch\n--- got\n%s\n--- want\n%s", got, want)
			}
		})
	}
}

func TestAppendKeepsEarlierLines(t *testing.T) {
	in := read(t, "testdata/canonical.md")
	j, body, err := Parse(in)
	if err != nil {
		t.Fatal(err)
	}
	j.Append("2026-12-03", Rejected, "no: role filled")
	out, err := Encode(j, body)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(string(in), "\n") {
		if strings.HasPrefix(line, "status:") {
			continue
		}
		if !strings.Contains(string(out), line) {
			t.Errorf("line changed or lost: %q", line)
		}
	}
	if !strings.Contains(string(out), "  - {at: 2026-12-03, status: REJECTED, note: 'no: role filled'}\n") {
		t.Errorf("new entry not appended:\n%s", out)
	}
}

func TestParseClosingAtEOF(t *testing.T) {
	j, body, err := Parse([]byte("---\nid: x\n---"))
	if err != nil || j.ID != "x" || body != "" {
		t.Errorf("got %+v %q %v", j, body, err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := map[string]string{
		"no frontmatter": "## Description\n",
		"not closed":     "---\nid: x\n",
		"unknown key":    "---\nid: x\nsalary: 10\n---\n",
		"bad yaml":       "---\nid: [x\n---\n",
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Parse([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
