package place

import (
	"fmt"
	"regexp"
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
