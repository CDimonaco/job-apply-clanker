package job

import (
	"errors"
	"strings"
)

// SetDescription replaces the text between the "## Description" heading and
// the next level-2 heading outside a code fence. Everything else in body stays
// byte-identical.
func SetDescription(body, markdown string) (string, error) {
	lines := strings.SplitAfter(body, "\n")
	start, end := -1, len(lines)
	fenced := false
	for i, l := range lines {
		trimmed := strings.TrimRight(l, "\r\n")
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced = !fenced
		}
		switch {
		case fenced:
		case start < 0 && trimmed == "## Description":
			start = i
		case start >= 0 && strings.HasPrefix(trimmed, "## "):
			end = i
		}
		if end != len(lines) {
			break
		}
	}
	if start < 0 {
		return "", errors.New(`the body has no "## Description" heading`)
	}
	head := strings.Join(lines[:start+1], "")
	if !strings.HasSuffix(head, "\n") {
		head += "\n"
	}
	rest := strings.Join(lines[end:], "")
	text := strings.TrimSpace(markdown)
	switch {
	case text == "" && rest == "":
		return head, nil
	case text == "":
		return head + "\n" + rest, nil
	case rest == "":
		return head + "\n" + text + "\n", nil
	}
	return head + "\n" + text + "\n\n" + rest, nil
}
