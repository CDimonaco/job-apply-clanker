package importer

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/place"
)

var (
	truncated = regexp.MustCompile(`\s+e altri \d+$`)
	joiners   = regexp.MustCompile(`\s+(?:or|and)\s+`)
)

// mapLocations turns the tracker's Dove text into location codes. It
// returns a warning for every part it cannot map, and for truncated lists.
func mapLocations(dove, it string) (codes []string, warnings []string) {
	add := func(cs ...string) {
		for _, c := range cs {
			if !slices.Contains(codes, c) {
				codes = append(codes, c)
			}
		}
	}
	for part := range strings.SplitSeq(dove, ",") {
		part = strings.TrimSpace(part)
		if m := truncated.FindString(part); m != "" {
			warnings = append(warnings, fmt.Sprintf("locations truncated in the tracker (%q)", strings.TrimSpace(m)))
			part = strings.TrimSuffix(part, m)
		}
		for _, tok := range joiners.Split(part, -1) {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			cs, ok := place.Lookup(tok)
			if !ok {
				warnings = append(warnings, fmt.Sprintf("unknown location %q", tok))
				continue
			}
			add(cs...)
		}
	}
	if isYes(it) {
		add("IT")
	}
	if codes == nil {
		codes = []string{}
	}
	return codes, warnings
}

func isYes(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "sì" || s == "si" || s == "yes"
}
