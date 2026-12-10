package server

import "strings"

type diffLine struct {
	Op   rune // ' ' same, '+' only in the tailored CV, '-' only in the base CV
	Text string
}

func (d diffLine) Class() string {
	switch d.Op {
	case '+':
		return "add"
	case '-':
		return "del"
	}
	return "same"
}

func (d diffLine) Sign() string {
	if d.Op == ' ' {
		return ""
	}
	return string(d.Op)
}

func splitLines(s string) []string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// diffText compares two texts line by line, base first.
func diffText(base, tailored string) []diffLine {
	return lineDiff(splitLines(base), splitLines(tailored))
}

// lineDiff compares lines after trimming trailing whitespace; the text kept
// for each line is the trimmed one.
// ponytail: LCS table is O(n*m) in time and memory, fine for CVs of a few hundred lines; Myers diff if inputs ever grow.
func lineDiff(a, b []string) []diffLine {
	trim := func(in []string) []string {
		out := make([]string, len(in))
		for i, s := range in {
			out[i] = strings.TrimRight(s, " \t\r")
		}
		return out
	}
	a, b = trim(a), trim(b)
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []diffLine
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, diffLine{' ', a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, diffLine{'-', a[i]})
			i++
		default:
			out = append(out, diffLine{'+', b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, diffLine{'-', a[i]})
	}
	for ; j < m; j++ {
		out = append(out, diffLine{'+', b[j]})
	}
	return out
}
