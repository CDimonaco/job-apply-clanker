package server

import (
	"archive/zip"
	"bytes"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func fakeDocx(t *testing.T, entries ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("<w:document>Jane Doe</w:document>"))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func multipartBody(t *testing.T, field, filename string, content []byte) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if field != "" {
		w, err := mw.CreateFormFile(field, filename)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(content)
	} else {
		_ = mw.WriteField("note", "no file here")
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String(), mw.FormDataContentType()
}

func upload(t *testing.T, s *Server, filename string, content []byte) (code int, location, body string) {
	t.Helper()
	b, ct := multipartBody(t, "file", filename, content)
	rec := s.do(t, req{method: http.MethodPost, path: "/cv", body: b, contentType: ct})
	return rec.Code, rec.Header().Get("Location"), rec.Body.String()
}

func baseFiles(t *testing.T, ws *workspace.Workspace) []string {
	t.Helper()
	var names []string
	err := filepath.WalkDir(filepath.Join(ws.Dir, "cv"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(ws.Dir, path)
			names = append(names, rel)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestCVPageListsBaseFiles(t *testing.T) {
	ws := seeded(t)
	md := time.Date(2026, 12, 1, 9, 5, 0, 0, time.Local)
	docx := time.Date(2026, 12, 3, 14, 30, 0, 0, time.Local)
	for name, mod := range map[string]time.Time{"base.md": md, "base.docx": docx} {
		path := filepath.Join(ws.Dir, "cv", name)
		if err := os.WriteFile(path, []byte("# Jane Doe <script>alert(1)</script>\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	rec := newServer(t, ws).do(t, req{path: "/cv"})
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("%d", rec.Code)
	}
	for _, want := range []string{"base.md", "base.docx", "2026-12-01 09:05", "2026-12-03 14:30", "Ask the agent to convert the new file into cv/base.md"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(body, "<script>alert") || !strings.Contains(body, "&lt;script&gt;alert") {
		t.Error("base.md is not shown escaped")
	}
	if strings.Contains(body, "base.pdf") {
		t.Error("lists a file that does not exist")
	}
	for _, want := range []string{`enctype="multipart/form-data"`, `name="file"`, `action="/cv"`} {
		if !strings.Contains(body, want) {
			t.Errorf("upload form lacks %q", want)
		}
	}
}

func TestCVPageWarnings(t *testing.T) {
	const warning = "Ask the agent to convert the new file into cv/base.md"
	write := func(ws *workspace.Workspace, name string, mod time.Time) {
		path := filepath.Join(ws.Dir, "cv", name)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	old, recent := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local), time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)

	ws := seeded(t)
	write(ws, "base.md", recent)
	write(ws, "base.pdf", old)
	if body := newServer(t, ws).do(t, req{path: "/cv"}).Body.String(); strings.Contains(body, warning) {
		t.Error("warning shown while base.md is newer")
	}

	ws = seeded(t)
	write(ws, "base.md", old)
	write(ws, "base.pdf", recent)
	if body := newServer(t, ws).do(t, req{path: "/cv"}).Body.String(); !strings.Contains(body, warning) {
		t.Error("no warning with base.md older than base.pdf")
	}

	ws = seeded(t)
	write(ws, "base.docx", recent)
	if body := newServer(t, ws).do(t, req{path: "/cv"}).Body.String(); !strings.Contains(body, "cv/base.md is missing") || !strings.Contains(body, warning) {
		t.Error("no warning with base.md missing")
	}

	ws = seeded(t)
	body := newServer(t, ws).do(t, req{path: "/cv"}).Body.String()
	if !strings.Contains(body, "No base CV yet") || strings.Contains(body, warning) {
		t.Errorf("empty workspace:\n%s", body)
	}
}

func TestCVPageNotice(t *testing.T) {
	s := newServer(t, seeded(t))
	for kind, want := range map[string]string{"md": "base.md was updated", "docx": "will propose a markdown version", "pdf": "will propose a markdown version"} {
		if body := s.do(t, req{path: "/cv?uploaded=" + kind}).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s: no notice %q", kind, want)
		}
	}
	for _, kind := range []string{"txt", "<script>alert(1)</script>", ""} {
		body := s.do(t, req{path: "/cv?uploaded=" + kind}).Body.String()
		if strings.Contains(body, `role="status"`) && strings.Contains(body, "was updated") || strings.Contains(body, "<script>alert") {
			t.Errorf("%q gave a notice", kind)
		}
	}
	if rec := s.do(t, req{path: "/cv", noCookie: true}); rec.Code != http.StatusUnauthorized {
		t.Errorf("no session: %d", rec.Code)
	}
}

func TestCVUploadAcceptsEachKind(t *testing.T) {
	for kind, content := range map[string][]byte{
		"md":   []byte("# Jane Doe\n\nBackend engineer.\n"),
		"docx": fakeDocx(t, "[Content_Types].xml", "word/document.xml"),
		"pdf":  []byte("%PDF-1.7\n%fake\n"),
	} {
		t.Run(kind, func(t *testing.T) {
			ws := seeded(t)
			s := newServer(t, ws)
			code, loc, body := upload(t, s, "Jane Doe CV."+strings.ToUpper(kind), content)
			if code != http.StatusSeeOther || loc != "/cv?uploaded="+kind {
				t.Fatalf("%d %q %s", code, loc, body)
			}
			got, err := os.ReadFile(filepath.Join(ws.Dir, "cv", "base."+kind))
			if err != nil || !bytes.Equal(got, content) {
				t.Errorf("file not written: %v", err)
			}
			evs := events(t, ws)
			if len(evs) != 1 || evs[0].Type != "cv.base_updated" || evs[0].Kind != kind || evs[0].Job != "" {
				t.Errorf("events %+v", evs)
			}
		})
	}
}

func TestCVUploadKeepsThePreviousFile(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	upload(t, s, "a.md", []byte("first\n"))
	upload(t, s, "b.md", []byte("second\n"))
	got, _ := os.ReadFile(filepath.Join(ws.Dir, "cv", "base.md"))
	prev, _ := os.ReadFile(filepath.Join(ws.Dir, "cv", "previous", "base-20261202-100000.md"))
	if string(got) != "second\n" || string(prev) != "first\n" {
		t.Errorf("base %q previous %q (files %v)", got, prev, baseFiles(t, ws))
	}
}

func TestCVUploadRefusals(t *testing.T) {
	big := append([]byte("%PDF-1.7\n"), make([]byte, 10<<20)...)
	tests := []struct {
		name     string
		filename string
		content  []byte
		noField  bool
		want     int
		message  string
	}{
		{"no file", "", nil, true, 400, "Choose a file"},
		{"wrong extension", "cv.txt", []byte("hello"), false, 400, ".md, .docx or .pdf"},
		{"no extension", "cv", []byte("hello"), false, 400, ".md, .docx or .pdf"},
		{"extension only in the middle", "cv.md.exe", []byte("hello"), false, 400, ".md, .docx or .pdf"},
		{"empty file", "cv.md", nil, false, 400, "empty"},
		{"markdown with invalid UTF-8", "cv.md", []byte("caf\xe9\n"), false, 400, "UTF-8"},
		{"markdown with a NUL", "cv.md", []byte("a\x00b"), false, 400, "UTF-8"},
		{"docx that is not a zip", "cv.docx", []byte("not a zip"), false, 400, "Word"},
		{"docx without word/document.xml", "cv.docx", fakeDocx(t, "[Content_Types].xml", "word/styles.xml"), false, 400, "Word"},
		{"pdf without the signature", "cv.pdf", []byte("GIF89a"), false, 400, "PDF"},
		{"pdf that only mentions the signature later", "cv.pdf", []byte(" %PDF-1.7"), false, 400, "PDF"},
		{"file over 10 MiB", "cv.pdf", big, false, 413, "10 MiB"},
		{"body far over 10 MiB", "cv.pdf", append(big, make([]byte, 1<<20)...), false, 413, "10 MiB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := seeded(t)
			s := newServer(t, ws)
			var body, ct string
			if tt.noField {
				body, ct = multipartBody(t, "", "", nil)
			} else {
				body, ct = multipartBody(t, "file", tt.filename, tt.content)
			}
			rec := s.do(t, req{method: http.MethodPost, path: "/cv", body: body, contentType: ct})
			if rec.Code != tt.want || !strings.Contains(rec.Body.String(), tt.message) {
				t.Errorf("%d, want %d containing %q:\n%s", rec.Code, tt.want, tt.message, rec.Body.String())
			}
			if files := baseFiles(t, ws); len(files) != 0 {
				t.Errorf("files written: %v", files)
			}
			if evs := events(t, ws); len(evs) != 0 {
				t.Errorf("events %+v", evs)
			}
		})
	}
}

func TestCVUploadRefusedLeavesTheBaseAlone(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	upload(t, s, "cv.md", []byte("keep me\n"))
	if code, _, _ := upload(t, s, "cv.md", []byte("bad \xff")); code != http.StatusBadRequest {
		t.Fatal(code)
	}
	if got, _ := os.ReadFile(filepath.Join(ws.Dir, "cv", "base.md")); string(got) != "keep me\n" {
		t.Errorf("base.md %q", got)
	}
	if files := baseFiles(t, ws); len(files) != 1 {
		t.Errorf("files %v", files)
	}
}

func TestCVUploadNeverUsesTheFileName(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	parent := filepath.Dir(ws.Dir)
	for _, name := range []string{"../../x.md", "..\\..\\x.md", "/etc/passwd.md", "a/b/c.md", "x.md\x00.exe"} {
		upload(t, s, name, []byte("# Jane\n"))
	}
	if _, err := os.Stat(filepath.Join(parent, "x.md")); err == nil {
		t.Error("a file escaped the workspace")
	}
	for _, f := range baseFiles(t, ws) {
		if f != filepath.Join("cv", "base.md") && !strings.HasPrefix(f, filepath.Join("cv", "previous")+string(filepath.Separator)+"base-") {
			t.Errorf("unexpected file %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(ws.Dir, "cv", "base.md")); err != nil {
		t.Error("base.md not written")
	}
}

func TestCVUploadGuards(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	body, ct := multipartBody(t, "file", "cv.md", []byte("# Jane\n"))
	for name, r := range map[string]req{
		"no origin":      {method: http.MethodPost, path: "/cv", body: body, contentType: ct, noOrigin: true},
		"foreign origin": {method: http.MethodPost, path: "/cv", body: body, contentType: ct, origin: "http://evil.test"},
		"null origin":    {method: http.MethodPost, path: "/cv", body: body, contentType: ct, origin: "null"},
		"no session":     {method: http.MethodPost, path: "/cv", body: body, contentType: ct, noCookie: true},
	} {
		if rec := s.do(t, r); rec.Code != http.StatusForbidden && rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	if files := baseFiles(t, ws); len(files) != 0 {
		t.Errorf("files written: %v", files)
	}
	if evs := events(t, ws); len(evs) != 0 {
		t.Errorf("events %+v", evs)
	}
}

func TestCVLinks(t *testing.T) {
	s := newServer(t, seeded(t))
	for _, path := range []string{"/", "/jobs/" + reviewJob} {
		if body := s.do(t, req{path: path}).Body.String(); !strings.Contains(body, `href="/cv"`) {
			t.Errorf("%s has no link to the CV page", path)
		}
	}
}
