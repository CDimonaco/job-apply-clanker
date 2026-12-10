// Package place maps country, region and city names to the location codes of
// the job file: ISO 3166 alpha-2 codes plus EU, EMEA, AMER and GLOBAL.
package place

import (
	"regexp"
	"slices"
	"strings"
)

// ponytail: cities are only the ones seen so far; unknown names are reported, extend the table when they are.
var names = buildNames()

var isoCodes = map[string]bool{}

func buildNames() map[string][]string {
	m := map[string][]string{}
	for line := range strings.SplitSeq(iso, "\n") {
		code, name, _ := strings.Cut(line, " ")
		m[strings.ToLower(name)] = []string{code}
		isoCodes[code] = true
	}
	aliases := map[string][]string{
		"bosnia": {"BA"}, "kosovo": {"XK"}, "czechia": {"CZ"}, "the netherlands": {"NL"}, "holland": {"NL"},
		"uk": {"GB"}, "great britain": {"GB"}, "england": {"GB"}, "scotland": {"GB"}, "wales": {"GB"},
		"northern ireland": {"GB"}, "republic of ireland": {"IE"},
		"us": {"US"}, "usa": {"US"}, "u.s.": {"US"}, "u.s.a.": {"US"}, "united states of america": {"US"}, "america": {"US"}, "americas": {"AMER"}, "amer": {"AMER"},
		"uae": {"AE"}, "russian federation": {"RU"}, "turkiye": {"TR"}, "türkiye": {"TR"}, "viet nam": {"VN"},
		"korea": {"KR"}, "republic of korea": {"KR"},
		"north america": {"US", "CA"}, "namer": {"US", "CA"},
		"europe": {"EU"}, "eu": {"EU"}, "european union": {"EU"}, "emea": {"EMEA"},
		"global": {"GLOBAL"}, "remote": {"GLOBAL"}, "worldwide": {"GLOBAL"},
		"london": {"GB"}, "dublin": {"IE"}, "sofia": {"BG"}, "madrid": {"ES"}, "barcelona": {"ES"},
		"amsterdam": {"NL"}, "berlin": {"DE"}, "munich": {"DE"}, "lisbon": {"PT"}, "paris": {"FR"},
		"warsaw": {"PL"}, "milan": {"IT"}, "rome": {"IT"},
	}
	for k, v := range aliases {
		m[k] = v
	}
	return m
}

// Lookup returns the codes for one name, ignoring case. An ISO alpha-2 code
// written in capitals maps to itself.
func Lookup(name string) ([]string, bool) {
	name = strings.TrimSpace(name)
	if codes, ok := names[strings.ToLower(name)]; ok {
		return codes, true
	}
	if isoCodes[name] {
		return []string{name}, true
	}
	return nil, false
}

// KnownCode tells whether code is an ISO alpha-2 code, XK, or EU, EMEA, AMER or GLOBAL.
func KnownCode(code string) bool {
	return isoCodes[code] || code == "XK" || code == "GLOBAL" || regions[code] != nil
}

var (
	partSep  = regexp.MustCompile(`,|\(|\)|\s+[-–—]\s+`)
	joiners  = regexp.MustCompile(`(?i)\s+(?:or|and)\s+`)
	remoteRE = regexp.MustCompile(`(?i)\b(?:remote|home[- ]based)\b`)
)

// Parse reads free location text such as "Remote, Poland; Remote, United
// Kingdom" or "Germany (Remote)". Names that do not map are returned in
// unknown, unless another name of the same ";" group maps. Text that only
// says "Remote" or "Global" gives GLOBAL.
func Parse(text string) (codes, unknown []string) {
	codes = []string{}
	global, everywhere := false, false
	for group := range strings.SplitSeq(text, ";") {
		var found bool
		var missing []string
		for _, part := range partSep.Split(group, -1) {
			if remoteRE.MatchString(part) {
				global = true
				part = remoteRE.ReplaceAllString(part, "")
			}
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			toks := []string{part}
			if _, ok := Lookup(part); !ok {
				toks = joiners.Split(part, -1)
			}
			for _, tok := range toks {
				tok = strings.TrimSpace(tok)
				cs, ok := Lookup(tok)
				switch {
				case tok == "":
				case !ok:
					missing = append(missing, tok)
				case slices.Equal(cs, []string{"GLOBAL"}):
					everywhere, found = true, true
				default:
					found = true
					for _, c := range cs {
						if !slices.Contains(codes, c) {
							codes = append(codes, c)
						}
					}
				}
			}
		}
		if !found {
			for _, m := range missing {
				if !slices.Contains(unknown, m) {
					unknown = append(unknown, m)
				}
			}
		}
	}
	if len(codes) == 0 && (everywhere || global && len(unknown) == 0) {
		codes = []string{"GLOBAL"}
	}
	return codes, unknown
}

// Country is an ISO 3166 alpha-2 code with its English name.
type Country struct{ Code, Name string }

// Countries lists every country of the iso table, sorted by name.
func Countries() []Country {
	var out []Country
	for line := range strings.SplitSeq(iso, "\n") {
		code, name, _ := strings.Cut(line, " ")
		out = append(out, Country{Code: code, Name: name})
	}
	slices.SortFunc(out, func(a, b Country) int { return strings.Compare(a.Name, b.Name) })
	return out
}
