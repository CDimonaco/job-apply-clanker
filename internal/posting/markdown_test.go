package posting

import (
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"paragraphs", "<p>One.</p><p>Two  lines\nhere.</p>", "One.\n\nTwo lines here."},
		{"div and br", "<div>One<br>Two<br/>Three</div>", "One\n\nTwo\n\nThree"},
		{"headings are shifted", "<h1>Big</h1><h2>Mid</h2><h4>Small</h4><h6>Tiny</h6>", "### Big\n\n#### Mid\n\n###### Small\n\n###### Tiny"},
		{"inline", "<p>A <strong>bold</strong>, <em>soft</em>, <b> padded </b> and <code>x := 1</code>.</p>", "A **bold**, *soft*, **padded** and `x := 1`."},
		{"empty inline", "<p>A<strong> </strong>B</p>", "A B"},
		{"list", "<ul><li>One</li><li>Two <b>b</b></li></ul><p>After</p>", "- One\n- Two **b**\n\nAfter"},
		{"ordered list", "<ol><li>First</li><li>Second</li></ol>", "1. First\n2. Second"},
		{"nested list", "<ul><li>Parent<ul><li>Child</li></ul></li><li>Next</li></ul>", "- Parent\n  - Child\n- Next"},
		{"li without list", "<li>Loose</li>", "- Loose"},
		{"entities", "<p>R&amp;D &lt;b&gt; caf&eacute; &nbsp;x &copy;</p>", "R&D <b> café x ©"},
		{"unknown tags keep their text", "<section><span>A</span><custom-tag>B</custom-tag></section>", "AB"},
		{"upper case tags", "<P>One</P><UL><LI>Two</LI></UL>", "One\n\n- Two"},
		{"script and style dropped", "<p>A</p><script>alert('## x')</script><style>p{}</style><p>B</p>", "A\n\nB"},
		{"nested script", "<script><script>x</script>y</script>z", "z"},
		{"link", `<p><a href="https://elmwood.example/careers?a=1&amp;b=(2)">Careers page</a></p>`, "[Careers page](https://elmwood.example/careers?a=1&b=%282%29)"},
		{"mailto", `<a href="mailto:jobs@elmwood.example">Write</a>`, "[Write](mailto:jobs@elmwood.example)"},
		{"javascript link is text", `<a href="javascript:alert(1)">Click</a>`, "Click"},
		{"entity-hidden javascript link", `<a href="jav&#x61;script:alert(1)">Click</a>`, "Click"},
		{"data and relative links are text", `<a href="data:text/html,x">A</a> <a href="/jobs/1">B</a> <a href=" JAVASCRIPT:x">C</a>`, "A B C"},
		{"empty link", `<a href="https://elmwood.example"> </a>x`, "x"},
		{"link text brackets", `<a href="https://elmwood.example">[x]</a>`, `[\[x\]](https://elmwood.example)`},
		{"heading lookalike", "<p>## Description</p><p>#hashtag</p>", `\## Description` + "\n\n" + `\#hashtag`},
		{"rule lookalike", "<p>---</p><p>----- x</p>", `\---` + "\n\n" + `\----- x`},
		{"fence lookalike", "<p>```</p><p>~~~go</p>", "\\```\n\n\\~~~go"},
		{"heading text keeps its prefix", "<h2>## odd</h2>", "#### \\## odd"},
		{"unclosed tags", "<p>One <b>bold<p>Two <ul><li>x", "One bold\n\nTwo\n\n- x"},
		{"bare less-than and ampersand", "<p>1 < 2 & 3 > 2</p>", "1 < 2 & 3 > 2"},
		{"control characters", "<p>a\x00b\x1bc</p>", "abc"},
		{"empty", "", ""},
		{"only whitespace", " <p> </p> ", ""},
		{"comment dropped", "<p>A<!-- ## x --></p>", "A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, fallback := Markdown(tt.in)
			if got != tt.want || fallback {
				t.Errorf("Markdown(%q) = %q (fallback %t), want %q", tt.in, got, fallback, tt.want)
			}
		})
	}
}

// The description must never contain a line that ends it or breaks the file.
func TestMarkdownNeverMakesAHeadingOrRule(t *testing.T) {
	inputs := []string{
		"<p>## Description</p><div>---</div><h1>x</h1>",
		"<ul><li>## Description</li></ul>",
		"<pre>\n## Notes\n---\n```\n</pre>",
		"## Notes\n--- <br> ## More",
		"<p>a</p>\n## b\n<p>c</p>",
	}
	for _, in := range inputs {
		got, _ := Markdown(in)
		for _, l := range strings.Split(got, "\n") {
			if strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "---") || strings.HasPrefix(l, "```") {
				t.Errorf("Markdown(%q) has the line %q:\n%s", in, l, got)
			}
		}
	}
}

func TestPlainText(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "One.\n\nTwo.", "One.\n\nTwo."},
		{"headings", "## Description\n# x\n   ### y", "\\## Description\n\\# x\n\\### y"},
		{"rules and fences", "---\n----- x\n```\n~~~go", "\\---\n\\----- x\n\\```\n\\~~~go"},
		{"list indentation stays", "- a\n  - b", "- a\n  - b"},
		{"control characters and line endings", "a\x00b\x1b\r\nc\rd", "ab\nc\nd"},
		{"trailing spaces and edges", "\n\n x  \n", "x"},
	}
	for _, tt := range tests {
		if got := PlainText(tt.in); got != tt.want {
			t.Errorf("%s: PlainText(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestMarkdownFallback(t *testing.T) {
	for _, in := range []string{"<p>One</p <p>Two <b", "<a href=\"x>text", "One</div></p> two"} {
		got, fallback := Markdown(in)
		if strings.Contains(got, "<") && !fallback {
			t.Errorf("Markdown(%q) = %q", in, got)
		}
		if strings.HasPrefix(got, "#") {
			t.Errorf("fallback not escaped: %q", got)
		}
	}
}
