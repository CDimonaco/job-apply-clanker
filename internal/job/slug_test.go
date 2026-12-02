package job

import "testing"

func TestID(t *testing.T) {
	tests := []struct{ company, title, want string }{
		{"Cobalt Data", "Senior Software Engineer - Go SDK - Client Libraries", "cobalt-data-senior-software-engineer-go-sdk-client-libraries"},
		{"Elmworks", "Full-Stack Engineer (Backend Focus)", "elmworks-full-stack-engineer-backend-focus"},
		{"Smith & Co", "Dev/Ops  Engineer", "smith-co-dev-ops-engineer"},
		{"Società Œuvre", "Développeur Straße", "societa-oeuvre-developpeur-strasse"},
		{"Acme", "  --C++ / Rust--  ", "acme-c-rust"},
		{"", "Engineer", "engineer"},
	}
	for _, tt := range tests {
		got := ID(tt.company, tt.title)
		if got != tt.want {
			t.Errorf("ID(%q, %q) = %q, want %q", tt.company, tt.title, got, tt.want)
		}
		if !ValidID(got) {
			t.Errorf("ID(%q, %q) = %q is not a valid id", tt.company, tt.title, got)
		}
	}
}

func TestValidID(t *testing.T) {
	for _, id := range []string{"a", "a-1", "cobalt-data-go-sdk-2"} {
		if !ValidID(id) {
			t.Errorf("%q should be valid", id)
		}
	}
	for _, id := range []string{"", "A", "a--b", "-a", "a-", "../etc", "a/b", "a.md", "à"} {
		if ValidID(id) {
			t.Errorf("%q should be invalid", id)
		}
	}
}
