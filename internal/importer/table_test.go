package importer

import (
	"strings"
	"testing"
)

const header = "| Azienda | Fonte | Ruolo | Dove | IT | Range | Link | STATUS | Note |\n|---|---|---|---|---|---|---|---|---|\n"

func TestParseTable(t *testing.T) {
	in := "# Tracker\n\n| Other | table |\n|---|---|\n| a | b |\n\n" + header +
		"| Acme | ETT | Engineer | UK |  | $1K | https://x | APPLIED | 2026-12-01: sent |\n" +
		"| Beta | Extra | Dev | Italy | sì |  | https://y |  |  |\n" +
		"\nAfter the table.\n"
	rows, err := ParseTable([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows", len(rows))
	}
	if rows[0].Line != 9 || rows[0].cell("Azienda") != "Acme" || rows[0].cell("Note") != "2026-12-01: sent" {
		t.Errorf("row 0: %+v", rows[0])
	}
	if rows[1].cell("IT") != "sì" || rows[1].cell("STATUS") != "" {
		t.Errorf("row 1: %+v", rows[1])
	}
}

func TestParseTableErrors(t *testing.T) {
	tests := map[string]struct{ in, want string }{
		"no table":       {"# nothing\n", "no table with columns"},
		"missing column": {"| Azienda | Fonte |\n|---|---|\n", "no table with columns"},
		"short row":      {header + "| Acme | ETT | Engineer | UK |  | | https://x | |\n", "line 3: row has 8 cells"},
		"no separator":   {strings.SplitAfter(header, "\n")[0] + "| a |\n", "line 2: expected the separator"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ParseTable([]byte(tt.in))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want %q", err, tt.want)
			}
		})
	}
}
