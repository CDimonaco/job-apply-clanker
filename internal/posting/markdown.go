// Package posting turns the text of a posting into markdown and finds the
// sentences addressed to AI agents. Posting text is untrusted data: nothing
// here follows or executes it.
package posting

import (
	"encoding/xml"
	"html"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	bareLT    = regexp.MustCompile(`<([^A-Za-z/!?])`)
	tagRE     = regexp.MustCompile(`<[^>]*>`)
	hrefFixer = strings.NewReplacer("(", "%28", ")", "%29", " ", "%20", "<", "%3C", ">", "%3E")
	textFixer = strings.NewReplacer("[", `\[`, "]", `\]`)
)

// Markdown converts the HTML of a posting. When the HTML cannot be parsed it
// returns the text with the tags removed and fallback set.
func Markdown(src string) (md string, fallback bool) {
	src = clean(src)
	d := xml.NewDecoder(strings.NewReader("<root>" + bareLT.ReplaceAllString(src, "&lt;$1") + "</root>"))
	d.Strict = false
	d.AutoClose = xml.HTMLAutoClose
	d.Entity = xml.HTMLEntity
	c := &converter{}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			text := html.UnescapeString(tagRE.ReplaceAllString(src, " "))
			return escapeLine(strings.Join(strings.Fields(text), " ")), true
		}
		switch t := tok.(type) {
		case xml.StartElement:
			c.start(strings.ToLower(t.Name.Local), t.Attr)
		case xml.EndElement:
			c.end(strings.ToLower(t.Name.Local))
		case xml.CharData:
			c.text(string(t))
		}
	}
	c.flush()
	return c.String(), false
}

// clean drops what the XML reader refuses: invalid UTF-8 and control characters.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))
}

type block struct {
	text string
	item bool
}

type mark struct {
	tag, href string
	pos       int
}

type listState struct {
	ordered bool
	n       int
}

type converter struct {
	blocks []block
	cur    string
	marks  []mark
	lists  []listState
	// item is the marker of the list item being written, head the one of the heading.
	item, head string
	skipTag    string
	skipDepth  int
}

func (c *converter) start(name string, attrs []xml.Attr) {
	if c.skipTag != "" {
		if name == c.skipTag {
			c.skipDepth++
		}
		return
	}
	switch name {
	case "script", "style":
		c.skipTag, c.skipDepth = name, 1
	case "p", "div", "section", "article", "header", "footer", "table", "tr", "td", "th", "blockquote", "pre", "br", "hr":
		c.flush()
	case "h1", "h2", "h3", "h4", "h5", "h6":
		c.flush()
		level, _ := strconv.Atoi(name[1:])
		c.head = strings.Repeat("#", min(level+2, 6)) + " "
	case "ul", "ol":
		c.flush()
		c.lists = append(c.lists, listState{ordered: name == "ol"})
	case "li":
		c.flush()
		if len(c.lists) == 0 {
			c.lists = append(c.lists, listState{})
		}
		l := &c.lists[len(c.lists)-1]
		l.n++
		marker := "- "
		if l.ordered {
			marker = strconv.Itoa(l.n) + ". "
		}
		c.item = strings.Repeat("  ", len(c.lists)-1) + marker
	case "strong", "b", "em", "i", "code":
		c.marks = append(c.marks, mark{tag: name, pos: len(c.cur)})
	case "a":
		href := ""
		for _, a := range attrs {
			if strings.EqualFold(a.Name.Local, "href") {
				href = a.Value
			}
		}
		c.marks = append(c.marks, mark{tag: "a", href: href, pos: len(c.cur)})
	}
}

func (c *converter) end(name string) {
	if c.skipTag != "" {
		if name == c.skipTag {
			if c.skipDepth--; c.skipDepth == 0 {
				c.skipTag = ""
			}
		}
		return
	}
	switch name {
	case "p", "div", "section", "article", "header", "footer", "table", "tr", "td", "th", "blockquote", "pre", "li":
		c.flush()
	case "h1", "h2", "h3", "h4", "h5", "h6":
		c.flush()
		c.head = ""
	case "ul", "ol":
		c.flush()
		if len(c.lists) > 0 {
			c.lists = c.lists[:len(c.lists)-1]
		}
	case "strong", "b", "em", "i", "code", "a":
		c.closeMark(name)
	}
}

func (c *converter) text(s string) {
	if c.skipTag == "" {
		c.cur += s
	}
}

func (c *converter) closeMark(tag string) {
	i := len(c.marks) - 1
	for i >= 0 && c.marks[i].tag != tag {
		i--
	}
	if i < 0 {
		return
	}
	m := c.marks[i]
	c.marks = c.marks[:i]
	inner := c.cur[m.pos:]
	core := strings.TrimSpace(inner)
	if core == "" {
		return
	}
	lead := inner[:strings.Index(inner, core)]
	trail := inner[len(lead)+len(core):]
	var wrapped string
	switch tag {
	case "strong", "b":
		wrapped = "**" + core + "**"
	case "em", "i":
		wrapped = "*" + core + "*"
	case "code":
		wrapped = core
		if !strings.Contains(core, "`") {
			wrapped = "`" + core + "`"
		}
	case "a":
		wrapped = core
		if allowedLink(m.href) {
			wrapped = "[" + textFixer.Replace(core) + "](" + hrefFixer.Replace(strings.TrimSpace(m.href)) + ")"
		}
	}
	c.cur = c.cur[:m.pos] + lead + wrapped + trail
}

func allowedLink(href string) bool {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.Host != ""
	case "mailto":
		return u.Opaque != ""
	}
	return false
}

// flush ends the current line of text and starts a new block.
func (c *converter) flush() {
	text := strings.Join(strings.Fields(c.cur), " ")
	c.cur = ""
	for i := range c.marks {
		c.marks[i].pos = 0
	}
	if text == "" {
		c.item = ""
		return
	}
	text = escapeLine(text)
	b := block{text: text}
	switch {
	case c.item != "":
		b.text, b.item = c.item+text, true
		c.item = ""
	case c.head != "":
		b.text = c.head + text
	case len(c.lists) > 0:
		b.text = strings.Repeat("  ", len(c.lists)) + text
	}
	c.blocks = append(c.blocks, b)
}

func (c *converter) String() string {
	var sb strings.Builder
	for i, b := range c.blocks {
		if i > 0 {
			sb.WriteString("\n")
			if !b.item || !c.blocks[i-1].item {
				sb.WriteString("\n")
			}
		}
		sb.WriteString(b.text)
	}
	return sb.String()
}

// escapeLine keeps a line of posting text from turning into a heading, a
// rule or a code fence, so it can never end the description section.
func escapeLine(s string) string {
	if strings.HasPrefix(s, "#") || strings.HasPrefix(s, "---") || strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
		return `\` + s
	}
	return s
}

// PlainText makes text that an agent copied from a page safe to write as the
// description: control characters are dropped and no line can turn into a
// heading, a rule or a code fence.
func PlainText(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(clean(s))
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = strings.TrimRight(l, " \t")
		if t := strings.TrimLeft(l, " \t"); escapeLine(t) != t {
			l = escapeLine(t)
		}
		lines[i] = l
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
