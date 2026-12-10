package server

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxUpload     = 10 << 20
	multipartOver = 64 << 10
	cvTimeLayout  = "2006-01-02 15:04"
)

var uploadNotices = map[string]string{
	"md":   "base.md was updated. The previous file is kept in cv/previous.",
	"docx": "base.docx was stored. The agent will propose a markdown version.",
	"pdf":  "base.pdf was stored. The agent will propose a markdown version.",
}

type cvFileView struct {
	Name     string
	Modified string
}

type cvView struct {
	Files    []cvFileView
	BaseText string
	HasText  bool
	Warning  string
	Notice   string
	Error    string
}

func (s *Server) newCVView(uploaded string) cvView {
	v := cvView{Notice: uploadNotices[uploaded]}
	mods := map[string]time.Time{}
	for _, kind := range []string{"md", "docx", "pdf"} {
		info, err := os.Lstat(filepath.Join(s.ws.Dir, "cv", "base."+kind))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		mods[kind] = info.ModTime()
		v.Files = append(v.Files, cvFileView{"base." + kind, info.ModTime().Local().Format(cvTimeLayout)})
	}
	if text, err := readRegular(filepath.Join(s.ws.Dir, "cv", "base.md"), maxTextFile); err == nil {
		v.BaseText, v.HasText = string(text), true
	}
	const ask = "Ask the agent to convert the new file into cv/base.md."
	md, hasMD := mods["md"]
	switch {
	case len(v.Files) == 0:
		v.Warning = "No base CV yet. Upload one below."
	case !hasMD:
		v.Warning = "cv/base.md is missing. " + ask
	default:
		for _, kind := range []string{"docx", "pdf"} {
			if mod, ok := mods[kind]; ok && mod.After(md) {
				v.Warning = "cv/base.md is older than cv/base." + kind + ". " + ask
				break
			}
		}
	}
	return v
}

func (s *Server) handleCV(w http.ResponseWriter, r *http.Request) {
	v := s.newCVView(r.URL.Query().Get("uploaded"))
	s.writeHTML(w, "layout", pageData{CV: &v})
}

func (s *Server) cvError(w http.ResponseWriter, code int, msg string) {
	v := s.newCVView("")
	v.Error = msg
	s.writeHTMLStatus(w, code, "layout", pageData{CV: &v})
}

func checkCVContent(kind string, data []byte) string {
	switch kind {
	case "md":
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return "A .md file must be UTF-8 text."
		}
	case "docx":
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err == nil {
			for _, f := range zr.File {
				if f.Name == "word/document.xml" {
					return ""
				}
			}
		}
		return "A .docx file must be a Word document (a zip holding word/document.xml)."
	case "pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return "A .pdf file must start with the PDF signature."
		}
	}
	return ""
}

func (s *Server) handleCVUpload(w http.ResponseWriter, r *http.Request) {
	const tooBig = "The file is larger than 10 MiB."
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+multipartOver)
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		var over *http.MaxBytesError
		if errors.As(err, &over) {
			s.cvError(w, http.StatusRequestEntityTooLarge, tooBig)
			return
		}
		s.cvError(w, http.StatusBadRequest, "Choose a file to upload.")
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, header, err := r.FormFile("file")
	if err != nil {
		s.cvError(w, http.StatusBadRequest, "Choose a file to upload.")
		return
	}
	defer func() { _ = f.Close() }()
	kind := strings.TrimPrefix(strings.ToLower(filepath.Ext(header.Filename)), ".")
	if kind != "md" && kind != "docx" && kind != "pdf" {
		s.cvError(w, http.StatusBadRequest, "Only .md, .docx or .pdf files can be uploaded.")
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, maxUpload+1))
	switch {
	case err != nil:
		s.cvError(w, http.StatusBadRequest, "The file could not be read.")
		return
	case len(data) > maxUpload:
		s.cvError(w, http.StatusRequestEntityTooLarge, tooBig)
		return
	case len(data) == 0:
		s.cvError(w, http.StatusBadRequest, "The file is empty.")
		return
	}
	if msg := checkCVContent(kind, data); msg != "" {
		s.cvError(w, http.StatusBadRequest, msg)
		return
	}
	if _, err := s.ws.SaveBaseCV(kind, data, s.now()); err != nil {
		s.log.Error("base CV upload failed", "kind", kind, "error", err)
		s.cvError(w, http.StatusInternalServerError, "The file could not be saved.")
		return
	}
	http.Redirect(w, r, "/cv?uploaded="+kind, http.StatusSeeOther)
}
