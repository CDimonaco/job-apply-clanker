package importer

import (
	"fmt"
	"testing"
)

func TestMapLocations(t *testing.T) {
	tests := []struct {
		dove, it  string
		want      []string
		nWarnings int
	}{
		{"UK", "", []string{"GB"}, 0},
		{"UK, London, England", "", []string{"GB"}, 0},
		{"Czechia, Czech Republic, The Netherlands, Netherlands", "", []string{"CZ", "NL"}, 0},
		{"Dublin, Sofia, Madrid, Amsterdam", "", []string{"IE", "BG", "ES", "NL"}, 0},
		{"Europe, EMEA, Global, Remote", "", []string{"EU", "EMEA", "GLOBAL"}, 0},
		{"Europe or US", "", []string{"EU", "US"}, 0},
		{"EU and UK", "", []string{"EU", "GB"}, 0},
		{"UK and Canada", "", []string{"GB", "CA"}, 0},
		{"Italy", "sì", []string{"IT"}, 0},
		{"Portugal e altri 6", "", []string{"PT"}, 1},
		{"UK, Dublin, Sofia e altri 10", "sì", []string{"GB", "IE", "BG", "IT"}, 1},
		{"regione non specificata", "", []string{}, 1},
		{"Atlantis, Spain", "", []string{"ES"}, 1},
		{"", "", []string{}, 0},
	}
	for _, tt := range tests {
		got, warnings := mapLocations(tt.dove, tt.it)
		if fmt.Sprint(got) != fmt.Sprint(tt.want) || len(warnings) != tt.nWarnings {
			t.Errorf("mapLocations(%q, %q) = %v %q, want %v with %d warnings", tt.dove, tt.it, got, warnings, tt.want, tt.nWarnings)
		}
		if got == nil {
			t.Errorf("mapLocations(%q) returned nil, want empty slice", tt.dove)
		}
	}
}
