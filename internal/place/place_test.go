package place

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		text    string
		want    string
		unknown string
	}{
		{"Remote, Poland; Remote, United Kingdom", "[PL GB]", "[]"},
		{"Germany (Remote)", "[DE]", "[]"},
		{"United Kingdom - Remote", "[GB]", "[]"},
		{"Remote UK", "[GB]", "[]"},
		{"Remote", "[GLOBAL]", "[]"},
		{"Global", "[GLOBAL]", "[]"},
		{"Remote - Global", "[GLOBAL]", "[]"},
		{"Home based - Worldwide", "[GLOBAL]", "[]"},
		{"Home based - EMEA", "[EMEA]", "[]"},
		{"Home Based - Americas; Home based - EMEA", "[AMER EMEA]", "[]"},
		{"Home-based, Spain", "[ES]", "[]"},
		{"Remote, Poland; Global", "[PL]", "[]"},
		{"Bangalore, India", "[IN]", "[]"},
		{"Bangalore; Spain", "[ES]", "[Bangalore]"},
		{"Atlantis", "[]", "[Atlantis]"},
		{"Remote, Atlantis", "[]", "[Atlantis]"},
		{"Republic of Ireland or USA", "[IE US]", "[]"},
		{"European Union", "[EU]", "[]"},
		{"NAMER", "[US CA]", "[]"},
		{"Trinidad and Tobago", "[TT]", "[]"},
		{"Bosnia and Herzegovina", "[BA]", "[]"},
		{"Spain and Portugal", "[ES PT]", "[]"},
		{"Czechia, Czech Republic, The Netherlands", "[CZ NL]", "[]"},
		{"Côte d'Ivoire", "[CI]", "[]"},
		{"Berlin, DE", "[DE]", "[]"},
		{"de", "[]", "[de]"},
		{"", "[]", "[]"},
	}
	for _, tt := range tests {
		codes, unknown := Parse(tt.text)
		if fmt.Sprint(codes) != tt.want || fmt.Sprint(unknown) != tt.unknown {
			t.Errorf("Parse(%q) = %v %v, want %s %s", tt.text, codes, unknown, tt.want, tt.unknown)
		}
		if codes == nil {
			t.Errorf("Parse(%q) returned nil codes", tt.text)
		}
	}
}

func TestISOTable(t *testing.T) {
	re := regexp.MustCompile(`^[A-Z]{2} \S`)
	lines := strings.Split(iso, "\n")
	if len(lines) != 249 {
		t.Errorf("%d countries, want 249", len(lines))
	}
	seen := map[string]bool{}
	for _, l := range lines {
		if !re.MatchString(l) || seen[l[:2]] {
			t.Errorf("bad or repeated line %q", l)
		}
		seen[l[:2]] = true
	}
}

func TestCovers(t *testing.T) {
	tests := []struct {
		location, country string
		want              bool
	}{
		{"IT", "IT", true},
		{"IT", "DE", false},
		{"EMEA", "IT", true},
		{"EU", "IT", true},
		{"GLOBAL", "IT", true},
		{"AMER", "IT", false},
		{"EMEA", "US", false},
		{"EU", "US", false},
		{"AMER", "US", true},
		{"AMER", "BR", true},
		{"GLOBAL", "US", true},
		{"EMEA", "CH", true},
		{"EU", "CH", false},
		{"EMEA", "GB", true},
		{"EMEA", "ZA", true},
		{"EMEA", "AE", true},
		{"EMEA", "JP", false},
		{"EMEA", "EMEA", true},
		{"GLOBAL", "EMEA", true},
		{"EU", "EMEA", false},
		{"EMEA", "EU", false},
		{"AMER", "AMER", true},
	}
	for _, tt := range tests {
		if got := Covers(tt.location, tt.country); got != tt.want {
			t.Errorf("Covers(%q, %q) = %v, want %v", tt.location, tt.country, got, tt.want)
		}
	}
}

func TestRegionMembersAreISO(t *testing.T) {
	if len(regions["EU"]) != 27 {
		t.Errorf("%d EU members, want 27", len(regions["EU"]))
	}
	for r, members := range regions {
		for c := range members {
			if !isoCodes[c] && c != "XK" {
				t.Errorf("%s lists %q, not in the ISO table", r, c)
			}
		}
	}
	for c := range regions["EU"] {
		if !regions["EMEA"][c] {
			t.Errorf("EU member %s is not in EMEA", c)
		}
	}
}

func TestKnownCode(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"IT", true}, {"GB", true}, {"XK", true}, {"EU", true}, {"EMEA", true}, {"AMER", true}, {"GLOBAL", true},
		{"UK", false}, {"XX", false}, {"it", false}, {"", false}, {"Italy", false},
	}
	for _, tt := range tests {
		if got := KnownCode(tt.code); got != tt.want {
			t.Errorf("KnownCode(%q) = %v, want %v", tt.code, got, tt.want)
		}
	}
}

func TestExpandMatchesCovers(t *testing.T) {
	values := []string{"EU", "EMEA", "AMER", "GLOBAL", "XK"}
	for c := range isoCodes {
		values = append(values, c)
	}
	for _, l := range values {
		got := Expand([]string{l})
		for _, v := range values {
			has := slices.Contains(got, v) || slices.Contains(got, "GLOBAL")
			if has != Covers(l, v) {
				t.Errorf("location %s filter %s: Expand says %v, Covers says %v", l, v, has, Covers(l, v))
			}
		}
	}
}

func TestExpand(t *testing.T) {
	if got := Expand(nil); len(got) != 0 {
		t.Errorf("Expand(nil) = %v", got)
	}
	got := Expand([]string{"DE", "EU", "IT"})
	if len(got) != 28 || !slices.IsSorted(got) || !slices.Contains(got, "EU") || !slices.Contains(got, "FR") {
		t.Errorf("Expand = %v", got)
	}
	if got := Expand([]string{"GLOBAL"}); !slices.Equal(got, []string{"GLOBAL"}) {
		t.Errorf("Expand(GLOBAL) = %v", got)
	}
}

func TestCountries(t *testing.T) {
	cs := Countries()
	if len(cs) != 249 {
		t.Errorf("%d countries, want 249", len(cs))
	}
	if !slices.Contains(cs, Country{Code: "DE", Name: "Germany"}) {
		t.Error("Germany missing")
	}
	if !slices.IsSortedFunc(cs, func(a, b Country) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("not sorted by name")
	}
}
