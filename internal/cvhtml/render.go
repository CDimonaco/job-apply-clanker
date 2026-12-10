// Package cvhtml turns the markdown of a CV into one printable HTML page.
package cvhtml

import (
	"bytes"
	"html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

const style = `@page{size:A4;margin:15mm}
body{font-family:-apple-system,"Segoe UI",Helvetica,Arial,sans-serif;font-size:10.5pt;line-height:1.4;color:#111;max-width:180mm;margin:0 auto;padding:10mm 0}
h1{font-size:20pt;margin:0 0 4pt}
h2{font-size:12.5pt;margin:14pt 0 4pt;border-bottom:1px solid #999;padding-bottom:2pt}
h3{font-size:11pt;margin:8pt 0 2pt}
h1,h2,h3{break-after:avoid;page-break-after:avoid}
p{margin:3pt 0}
ul{margin:3pt 0;padding-left:16pt}
li{margin:1pt 0;break-inside:avoid}
a{color:inherit;text-decoration:none}
@media print{body{max-width:none;padding:0}}`

var (
	md      = goldmark.New(goldmark.WithExtensions(extension.Linkify))
	titleRE = regexp.MustCompile(`(?m)^# +(.+?)(?: +#+)? *$`)
)

// Render returns the page for a CV written in markdown. The page has its
// styles inline, no script and a policy that forbids loading anything.
// Raw HTML in the markdown is left out. The title is the first level-one
// heading, or fallbackTitle when there is none.
func Render(src []byte, lang, fallbackTitle string) ([]byte, error) {
	var body bytes.Buffer
	if err := md.Convert(src, &body); err != nil {
		return nil, err
	}
	title := fallbackTitle
	if m := titleRE.FindSubmatch(src); m != nil {
		title = strings.TrimSpace(string(m[1]))
	}
	var out bytes.Buffer
	out.WriteString("<!DOCTYPE html>\n<html lang=\"" + html.EscapeString(lang) + "\">\n<head>\n<meta charset=\"utf-8\">\n")
	out.WriteString("<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; style-src 'unsafe-inline'\">\n")
	out.WriteString("<title>" + html.EscapeString(title) + "</title>\n<style>" + style + "</style>\n</head>\n<body>\n")
	out.Write(body.Bytes())
	out.WriteString("</body>\n</html>\n")
	return out.Bytes(), nil
}
