package answers

import (
	"reflect"
	"strings"
	"testing"
)

const sample = `- id: q1
  question: Are you legally authorized to work in Germany?
  kind: choice
  options: [Yes, No]
  required: true
  answer: Yes
  by: profile
- id: q2
  question: Tell us about a client library you made faster.
  kind: textarea
  required: true
  answer: ""
  by: ""
- id: q3
  question: Which regions can you work from?
  kind: multichoice
  options: [EU, UK, US]
  required: false
  answer: [EU, UK]
  by: agent
`

func TestRoundTripKeepsOrder(t *testing.T) {
	qs, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != 3 || qs[0].ID != "q1" || qs[1].ID != "q2" || qs[2].ID != "q3" {
		t.Fatalf("%+v", qs)
	}
	if got := qs[2].Answer.([]string); len(got) != 2 || got[1] != "UK" {
		t.Errorf("list answer %v", qs[2].Answer)
	}
	out, err := Encode(qs)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(out)
	if err != nil || !reflect.DeepEqual(again, qs) {
		t.Fatalf("%v\n%+v\n%+v", err, again, qs)
	}
	if !strings.Contains(string(out), "options: [EU, UK, US]") {
		t.Errorf("options not in flow style:\n%s", out)
	}
	if next, _ := Encode(again); string(next) != string(out) {
		t.Errorf("encoding is not stable")
	}
}

func TestParseNormalizesAnswers(t *testing.T) {
	qs, err := Parse([]byte(`- {id: a, question: 'Remote?', kind: boolean, required: true, answer: true, by: cv}
- {id: b, question: 'Sponsor?', kind: boolean, required: true, answer: false, by: cv}
- {id: c, question: Notes, kind: text, required: false, answer: null, by: ""}
- {id: d, question: Years, kind: text, required: false, answer: 7, by: person}
- {id: e, question: Pick, kind: choice, required: false, options: [Yes, No], answer: Yes, by: person}
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []any{"Yes", "No", "", "7", "Yes"}
	for i, q := range qs {
		if q.Answer != want[i] {
			t.Errorf("%s: answer %#v, want %#v", q.ID, q.Answer, want[i])
		}
	}
}

func TestParseRefuses(t *testing.T) {
	tests := map[string]string{
		"unknown key":  "- {id: a, question: Q, kind: text, required: false, answer: x, by: '', colour: red}\n",
		"not a list":   "id: a\n",
		"duplicate id": "- {id: a, question: Q, kind: text, required: false, answer: x, by: ''}\n- {id: a, question: R, kind: text, required: false, answer: x, by: ''}\n",
		"empty id":     "- {id: '', question: Q, kind: text, required: false, answer: x, by: ''}\n",
		"unknown kind": "- {id: a, question: Q, kind: slider, required: false, answer: x, by: ''}\n",
		"map answer":   "- {id: a, question: Q, kind: text, required: false, answer: {x: 1}, by: ''}\n",
		"bad yaml":     "- {id: a\n",
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
	if qs, err := Parse(nil); err != nil || len(qs) != 0 {
		t.Errorf("empty file: %v %v", qs, err)
	}
}

func TestProblem(t *testing.T) {
	yesNo := []string{"Yes", "No"}
	tests := []struct {
		name string
		q    Question
		want string
	}{
		{"valid choice", Question{Kind: "choice", Options: yesNo, Required: true, Answer: "Yes"}, ""},
		{"required empty string", Question{Kind: "text", Required: true, Answer: ""}, "required answer missing"},
		{"required blank string", Question{Kind: "text", Required: true, Answer: "  "}, "required answer missing"},
		{"required empty list", Question{Kind: "multichoice", Options: yesNo, Required: true, Answer: []string{}}, "required answer missing"},
		{"optional empty", Question{Kind: "text", Answer: ""}, ""},
		{"optional empty choice", Question{Kind: "choice", Options: yesNo, Answer: ""}, ""},
		{"choice outside options", Question{Kind: "choice", Options: yesNo, Answer: "Maybe"}, "answer is not one of the options"},
		{"boolean outside options", Question{Kind: "boolean", Options: yesNo, Answer: "Maybe"}, "answer is not one of the options"},
		{"boolean without options", Question{Kind: "boolean", Answer: "Maybe"}, ""},
		{"list for a choice", Question{Kind: "choice", Options: yesNo, Answer: []string{"Yes"}}, "a list is not a valid answer to a single choice"},
		{"list for text", Question{Kind: "text", Answer: []string{"x"}}, "a list is not a valid answer to a single choice"},
		{"multichoice valid", Question{Kind: "multichoice", Options: []string{"EU", "UK"}, Answer: []string{"EU", "UK"}}, ""},
		{"multichoice element outside", Question{Kind: "multichoice", Options: []string{"EU", "UK"}, Answer: []string{"EU", "US"}}, "answer is not one of the options"},
		{"file never a problem", Question{Kind: "file", Required: true, Answer: ""}, ""},
		{"text ignores options", Question{Kind: "text", Options: yesNo, Answer: "anything"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.q.Problem(); got != tt.want {
				t.Errorf("%q, want %q", got, tt.want)
			}
		})
	}
}

func TestVersionChangesWithAnyByte(t *testing.T) {
	a := Version([]byte(sample))
	if len(a) != 64 || a != Version([]byte(sample)) {
		t.Fatalf("version %q is not stable sha256 hex", a)
	}
	if a == Version([]byte(strings.Replace(sample, "Yes", "Yeo", 1))) || a == Version([]byte(sample+"\n")) {
		t.Error("version did not change")
	}
}
