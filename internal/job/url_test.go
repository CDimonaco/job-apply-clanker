package job

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := []struct{ in, want string }{
		{"https://x.example/jobs/1", "https://x.example/jobs/1"},
		{" HTTPS://X.Example/jobs/1/ ", "https://x.example/jobs/1"},
		{"https://x.example/jobs/1#apply", "https://x.example/jobs/1"},
		{"https://x.example/jobs/1?utm_source=a&UTM_medium=b&gh_src=c&ref=d&source=e&trk=f", "https://x.example/jobs/1"},
		{"https://x.example/jobs?id=2&utm_campaign=x&lang=en", "https://x.example/jobs?id=2&lang=en"},
		{"https://x.example/jobs?lang=en&id=2", "https://x.example/jobs?id=2&lang=en"},
		{"https://x.example/", "https://x.example"},
		{"https://x.example/jobs/1?id=2", "https://x.example/jobs/1?id=2"},
		{"not a url%", "not a url%"},
	}
	for _, tt := range tests {
		if got := NormalizeURL(tt.in); got != tt.want {
			t.Errorf("NormalizeURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
