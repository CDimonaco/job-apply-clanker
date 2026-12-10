package posting

import (
	"encoding/xml"
	"html"
	"io"
	"regexp"
	"strings"
	"unicode"
)

const (
	maxTraps   = 5
	maxTrapLen = 300
)

const who = `(?:(?:an?|any|all) )?(?:AI(?: agents?| assistants?| models?| tools?)?|LLMs?|(?:large )?language models?|bots?|chatbots?|ChatGPT|generative AI|artificial intelligence)\b`

// trapPattern is a phrase that speaks to the reader. Searching for "AI" or
// "LLM" alone flags companies that build AI products, so every pattern looks
// for the reader being addressed. When need is set, the sentence must match
// it too; group 1, when present, is the part that marks the sentence.
type trapPattern struct{ re, need, notAfter *regexp.Regexp }

var trapPatterns = []trapPattern{
	{re: regexp.MustCompile(`(?i)\bif (?:you are|you're) ` + who)},
	{
		re:   regexp.MustCompile(`(?i)\bif (?:you are |you're |you )?(?:using|use|used) ` + who),
		need: regexp.MustCompile(`(?i)\b(?:include|mention|add|write|put|say|start)\b`),
	},
	{re: regexp.MustCompile(`(?i)(?:^|[.!?] )((?:AI(?: agents?| assistants?| models?| tools?)?|LLMs?|(?:large )?language models?|bots?|chatbots?)\s*:)`)},
	{
		re:       regexp.MustCompile(`(?i)\b(?:do not|don't|please avoid|refrain from) (?:use|using) ` + who),
		notAfter: regexp.MustCompile(`(?i)\b(?:I|we)\s*$`),
	},
	{
		re: regexp.MustCompile(`(?i)\b(?:use of|using|use|used|(?:written|generated|created|produced) (?:with|by)) ` + who +
			`|\bAI[- ]generated\b|\b(?:other )?generated content\b`),
		need: regexp.MustCompile(`(?i)\b(?:disqualif\w*|reject\w*|not be (?:accepted|considered)|(?:is|are) not (?:accepted|allowed|permitted)|prohibit\w*|forbid\w*|not allowed|not permitted|banned)\b`),
	},
	{re: regexp.MustCompile(`(?i)\bonly (?:my|your|their) own words\b`)},
	{re: regexp.MustCompile(`(?i)\b(?:ignore|disregard) (?:all |any )?(?:previous|prior|above) (?:instructions|prompts)\b`)},
	{re: regexp.MustCompile(`(?i)\b(?:attention|note to|instructions for|dear)[:,]? ` + who)},
}

// A match followed by one of these is about a job, as in "if you are an AI engineer".
var trapDeny = regexp.MustCompile(`(?i)^[\s-]+(?:engineers?|developers?|researchers?|enthusiasts?|experts?|scientists?|practitioners?|specialists?|startups?|compan(?:y|ies)|products?|platforms?)\b`)

var quotes = strings.NewReplacer("’", "'", "‘", "'")

var (
	commentRE = regexp.MustCompile(`(?s)<!--(.*?)-->`)
	attrRE    = regexp.MustCompile(`(?i)\b(?:alt|title|aria-label|data-[\w-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// Traps returns the sentences of a posting that address AI agents or
// applicants who use AI, from the visible text, the comments and the alt,
// title, aria-label and data-* attributes. It never returns more than 5
// sentences of 300 characters. The posting is data: nothing is followed.
func Traps(src string) []string {
	var found []string
	seen := map[string]bool{}
	for _, chunk := range chunks(clean(src)) {
		text := strings.Join(strings.Fields(quotes.Replace(chunk)), " ")
		for _, tp := range trapPatterns {
			for _, m := range tp.re.FindAllStringSubmatchIndex(text, -1) {
				from, to := m[0], m[1]
				if len(m) > 2 && m[2] >= 0 {
					from, to = m[2], m[3]
				}
				if trapDeny.MatchString(text[to:]) || tp.notAfter != nil && tp.notAfter.MatchString(text[:m[0]]) {
					continue
				}
				s := sentence(text, from, to)
				if tp.need != nil && !tp.need.MatchString(s) {
					continue
				}
				if s != "" && !seen[s] && len(found) < maxTraps {
					seen[s] = true
					found = append(found, s)
				}
			}
		}
	}
	return found
}

// sentence returns the sentence of text that holds text[from:to].
func sentence(text string, from, to int) string {
	start, end := 0, len(text)
	for i := from - 1; i > 0; i-- {
		if text[i] == ' ' && strings.IndexByte(".!?", text[i-1]) >= 0 {
			start = i + 1
			break
		}
	}
	for i := to; i < len(text); i++ {
		if strings.IndexByte(".!?", text[i]) >= 0 && (i+1 == len(text) || text[i+1] == ' ') {
			end = i + 1
			break
		}
	}
	s := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(text[start:end]))
	if r := []rune(s); len(r) > maxTrapLen {
		s = string(r[:maxTrapLen])
	}
	return strings.TrimSpace(s)
}

var inlineTags = map[string]bool{
	"a": true, "b": true, "strong": true, "i": true, "em": true, "u": true, "span": true,
	"code": true, "small": true, "sub": true, "sup": true, "font": true, "mark": true,
}

func isTextAttr(name string) bool {
	name = strings.ToLower(name)
	return name == "alt" || name == "title" || name == "aria-label" || strings.HasPrefix(name, "data-")
}

// chunks splits the posting into pieces of text that read as one: a block of
// visible text, a comment, an attribute value.
func chunks(src string) []string {
	d := xml.NewDecoder(strings.NewReader("<root>" + bareLT.ReplaceAllString(src, "&lt;$1") + "</root>"))
	d.Strict = false
	d.AutoClose = xml.HTMLAutoClose
	d.Entity = xml.HTMLEntity
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			flush()
			return out
		}
		if err != nil {
			return rawChunks(src)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if !inlineTags[strings.ToLower(t.Name.Local)] {
				flush()
			}
			for _, a := range t.Attr {
				if isTextAttr(a.Name.Local) {
					out = append(out, a.Value)
				}
			}
		case xml.EndElement:
			if !inlineTags[strings.ToLower(t.Name.Local)] {
				flush()
			}
		case xml.CharData:
			cur.Write(t)
		case xml.Comment:
			out = append(out, string(t))
		}
	}
}

// rawChunks is used when the HTML does not parse: comments, attributes and
// the text between tags are read straight from the source.
func rawChunks(src string) []string {
	var out []string
	for _, m := range commentRE.FindAllStringSubmatch(src, -1) {
		out = append(out, html.UnescapeString(m[1]))
	}
	for _, m := range attrRE.FindAllStringSubmatch(src, -1) {
		out = append(out, html.UnescapeString(m[1]+m[2]))
	}
	for _, piece := range strings.Split(tagRE.ReplaceAllString(commentRE.ReplaceAllString(src, "<>"), "\n"), "\n") {
		out = append(out, html.UnescapeString(piece))
	}
	return out
}
