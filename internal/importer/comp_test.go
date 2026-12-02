package importer

import "testing"

func TestParseComp(t *testing.T) {
	tests := []struct {
		raw      string
		min, max int64
		currency string
	}{
		{"$181,500 – $340,000", 181500, 340000, "USD"},
		{"€134K – €177.1K", 134000, 177100, "EUR"},
		{"£144K – £204.6K", 144000, 204600, "GBP"},
		{"$190.5K", 190500, 190500, "USD"},
		{"$230K", 230000, 230000, "USD"},
		{"EUR 90K - 120K", 90000, 120000, "EUR"},
		{"CHF 120,000 to 150,000", 120000, 150000, "CHF"},
	}
	for _, tt := range tests {
		c := parseComp(tt.raw)
		if c.Min == nil || c.Max == nil || c.Currency == nil {
			t.Errorf("parseComp(%q) left fields empty: %+v", tt.raw, c)
			continue
		}
		if *c.Min != tt.min || *c.Max != tt.max || *c.Currency != tt.currency || c.Raw != tt.raw || c.Period != "year" {
			t.Errorf("parseComp(%q) = %d %d %s %q", tt.raw, *c.Min, *c.Max, *c.Currency, c.Raw)
		}
	}
}

func TestParseCompUnparsed(t *testing.T) {
	for _, raw := range []string{"", "Competitive", "$100K – €120K", "100K – 120K", "$200K – $100K", "$1 – $2 – $3", "up to $200K"} {
		c := parseComp(raw)
		if c.Min != nil || c.Max != nil || c.Currency != nil || c.Raw != raw || c.Period != "year" {
			t.Errorf("parseComp(%q) = %+v, want only raw", raw, c)
		}
	}
}
