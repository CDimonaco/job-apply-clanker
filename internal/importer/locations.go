package importer

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ponytail: only the names the tracker uses plus the rest of Europe; unknown names warn, extend the map when they do.
var places = map[string][]string{
	"albania": {"AL"}, "andorra": {"AD"}, "austria": {"AT"}, "belgium": {"BE"}, "bosnia": {"BA"},
	"bosnia and herzegovina": {"BA"}, "bulgaria": {"BG"}, "croatia": {"HR"}, "cyprus": {"CY"},
	"czech republic": {"CZ"}, "czechia": {"CZ"}, "denmark": {"DK"}, "estonia": {"EE"}, "finland": {"FI"},
	"france": {"FR"}, "germany": {"DE"}, "greece": {"GR"}, "hungary": {"HU"}, "iceland": {"IS"},
	"ireland": {"IE"}, "italy": {"IT"}, "latvia": {"LV"}, "liechtenstein": {"LI"}, "lithuania": {"LT"},
	"luxembourg": {"LU"}, "malta": {"MT"}, "moldova": {"MD"}, "monaco": {"MC"}, "montenegro": {"ME"},
	"netherlands": {"NL"}, "the netherlands": {"NL"}, "north macedonia": {"MK"}, "norway": {"NO"},
	"poland": {"PL"}, "portugal": {"PT"}, "romania": {"RO"}, "serbia": {"RS"}, "slovakia": {"SK"},
	"slovenia": {"SI"}, "spain": {"ES"}, "sweden": {"SE"}, "switzerland": {"CH"}, "ukraine": {"UA"},
	"uk": {"GB"}, "united kingdom": {"GB"}, "england": {"GB"}, "scotland": {"GB"}, "wales": {"GB"},
	"us": {"US"}, "usa": {"US"}, "united states": {"US"}, "canada": {"CA"}, "north america": {"US", "CA"},
	"london": {"GB"}, "dublin": {"IE"}, "sofia": {"BG"}, "madrid": {"ES"}, "barcelona": {"ES"},
	"amsterdam": {"NL"}, "berlin": {"DE"}, "munich": {"DE"}, "lisbon": {"PT"}, "paris": {"FR"},
	"warsaw": {"PL"}, "milan": {"IT"}, "rome": {"IT"},
	"europe": {"EU"}, "eu": {"EU"}, "emea": {"EMEA"}, "global": {"GLOBAL"}, "remote": {"GLOBAL"},
	"worldwide": {"GLOBAL"},
}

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
			cs, ok := places[strings.ToLower(tok)]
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
