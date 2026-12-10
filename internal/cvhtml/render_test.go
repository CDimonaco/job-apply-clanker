package cvhtml

import (
	"regexp"
	"strings"
	"testing"
)

var dangerousHref = regexp.MustCompile(`(?i)href="[^"]*(?:javascript|vbscript|data):`)

const cv = "# Jane Doe\n\nBerlin | jane@cobalt.example | https://janedoe.example\n\n## Experience\n\n- Built **SDKs** at Cobalt Data\n"

func render(t *testing.T, src, lang, title string) string {
	t.Helper()
	out, err := Render([]byte(src), lang, title)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestRender(t *testing.T) {
	out := render(t, cv, "it", "cv")
	for _, want := range []string{
		"<!DOCTYPE html>", `<html lang="it">`, `<meta charset="utf-8">`, "<title>Jane Doe</title>",
		`content="default-src 'none'; style-src 'unsafe-inline'"`, "<style>", "@page", "<h1>Jane Doe</h1>", "<h2>Experience</h2>",
		"<strong>SDKs</strong>", `<a href="https://janedoe.example">https://janedoe.example</a>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(strings.ToLower(out), "<script") {
		t.Error("script tag")
	}
	if strings.Contains(out, "src=") || strings.Contains(out, "<link") || strings.Contains(out, "@import") || strings.Contains(out, "url(") {
		t.Error("external resource")
	}
}

func TestRenderTitleFallback(t *testing.T) {
	if out := render(t, "## No top heading\n", "en", "Cobalt CV"); !strings.Contains(out, "<title>Cobalt CV</title>") {
		t.Errorf("fallback title:\n%s", out)
	}
	if out := render(t, "# A <b> & \"q\"\n", "en", "x"); !strings.Contains(out, "<title>A &lt;b&gt; &amp; &#34;q&#34;</title>") {
		t.Errorf("title not escaped:\n%s", out)
	}
}

func TestRenderOmitsRawHTML(t *testing.T) {
	out := render(t, "# Jane\n\n<script>alert(1)</script>\n\nText <img src=x onerror=alert(1)> more <b onclick=x>b</b>\n\n<iframe src=\"https://evil.example\"></iframe>\n", "en", "x")
	for _, bad := range []string{"<script", "alert(1)", "<img", "onerror", "onclick", "<iframe", "evil.example"} {
		if strings.Contains(out, bad) {
			t.Errorf("raw html leaked %q:\n%s", bad, out)
		}
	}
}

func TestRenderDropsDangerousLinks(t *testing.T) {
	out := render(t, "[a](javascript:alert(1)) [b](JaVaScRiPt:alert(2)) [c](vbscript:x) [d](data:text/html;base64,AAAA) <javascript:alert(3)>\n", "en", "x")
	if m := dangerousHref.FindString(out); m != "" || strings.Count(out, `href=""`) != 5 {
		t.Errorf("a dangerous link was kept (%q):\n%s", m, out)
	}
}

func TestRenderEscapesLang(t *testing.T) {
	if out := render(t, cv, `en"><script>`, "x"); strings.Contains(out, "<script") {
		t.Errorf("lang not escaped:\n%s", out)
	}
}
