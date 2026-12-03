package job

import "testing"

func TestSetDescription(t *testing.T) {
	tests := []struct {
		name, body, md, want string
	}{
		{"empty body", "\n## Description\n", "Text.", "\n## Description\n\nText.\n"},
		{"replaces old text", "\n## Description\n\nold\ntext\n", "New.", "\n## Description\n\nNew.\n"},
		{
			"other headings untouched",
			"\n## Description\n\nold\n\n## Notes for tailoring\n\n- keep\n\n### Sub\n\nx\n",
			"New.\n\nMore.",
			"\n## Description\n\nNew.\n\nMore.\n\n## Notes for tailoring\n\n- keep\n\n### Sub\n\nx\n",
		},
		{
			"heading inside a code fence does not end it",
			"\n## Description\n\n```\n## not a heading\n```\n\n## Notes\n\nkeep\n",
			"New.",
			"\n## Description\n\nNew.\n\n## Notes\n\nkeep\n",
		},
		{
			"heading inside a fence of the next section is kept",
			"\n## Description\n\nold\n\n## Notes\n\n```\n## inner\n```\n",
			"New.",
			"\n## Description\n\nNew.\n\n## Notes\n\n```\n## inner\n```\n",
		},
		{"no next heading", "\n## Description\nold", "New.", "\n## Description\n\nNew.\n"},
		{"empty markdown", "\n## Description\n\nold\n\n## Notes\n\nkeep\n", "", "\n## Description\n\n## Notes\n\nkeep\n"},
		{"empty markdown, nothing after", "\n## Description\n\nold\n", "  \n", "\n## Description\n"},
		{"text before the heading", "intro\n\n## Description\n\nold\n", "New.", "intro\n\n## Description\n\nNew.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SetDescription(tt.body, tt.md)
			if err != nil || got != tt.want {
				t.Errorf("got %q (%v), want %q", got, err, tt.want)
			}
			again, err := SetDescription(got, tt.md)
			if err != nil || again != got {
				t.Errorf("not idempotent: %q (%v)", again, err)
			}
		})
	}
}

func TestSetDescriptionMissingHeading(t *testing.T) {
	for _, body := range []string{"", "\n## Descr\n", "\n```\n## Description\n```\n"} {
		if _, err := SetDescription(body, "x"); err == nil {
			t.Errorf("%q: want an error", body)
		}
	}
}
