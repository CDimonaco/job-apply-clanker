package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func countries(n int) string {
	var vs []string
	for i := range n {
		vs = append(vs, fmt.Sprintf(`{"label":"Country %d","value":%d}`, i, i))
	}
	return strings.Join(vs, ",")
}

func greenhouseForm() string {
	return `{"title":"Backend Engineer","content":"",
 "questions":[
  {"label":"First Name","required":true,"description":null,"fields":[{"name":"first_name","type":"input_text","values":[]}]},
  {"label":"Resume/CV","required":true,"description":null,"fields":[{"name":"resume","type":"input_file","values":[]},{"name":"resume_text","type":"textarea","values":[]}]},
  {"label":"Why Tidewater? &amp; more","required":false,"description":"&lt;p&gt;Two  paragraphs,\n at most.&lt;/p&gt;","fields":[{"name":"question_1","type":"textarea","values":[]}]},
  {"label":"Willing to travel?","required":true,"description":null,"fields":[{"name":"question_2","type":"multi_value_single_select","values":[{"label":"Yes","value":1},{"label":"No","value":0}]}]},
  {"label":"Tools you use","required":false,"description":null,"fields":[{"name":"question_3","type":"multi_value_multi_select","values":[{"label":"Go","value":1},{"label":"Rust","value":2}]}]},
  {"label":"Citizenship","required":true,"description":null,"fields":[{"name":"question_4","type":"multi_value_single_select","values":[` + countries(250) + `]}]},
  {"label":"Start date","required":false,"description":null,"fields":[{"name":"question_5","type":"input_date","values":[]}]},
  {"label":"Tracking","required":false,"description":null,"fields":[{"name":"tracker","type":"input_hidden","values":[]}]},
  {"label":"","required":false,"description":null,"fields":[{"name":"question_6","type":"input_file","values":[]}]}
 ],
 "compliance":[{"type":"eeoc","description":"&lt;p&gt;We are an equal opportunity employer.&lt;/p&gt;","questions":[
  {"label":"Gender","required":false,"description":null,"fields":[{"name":"gender","type":"multi_value_single_select","values":[{"label":"Female","value":1},{"label":"Decline to self-identify","value":3}]}]}
 ]}],
 "demographic_questions":{"header":"Equality survey","description":"&lt;p&gt;Optional.&lt;/p&gt;","questions":[
  {"id":77,"label":"Age range","required":false,"type":"multi_value_single_select","answer_options":[{"id":1,"label":"18-24"},{"id":2,"label":"Prefer not to say"}]}
 ]}}`
}

func TestGreenhouseForm(t *testing.T) {
	s := &stub{routes: map[string]string{"/v1/boards/tidewater/jobs/123": greenhouseForm()}}
	c := newClient(t, s)
	f, err := c.Form(context.Background(), "greenhouse", "tidewater", "123")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, q := range f.Questions {
		got = append(got, fmt.Sprintf("%s|%s|%s|%s|%v|%d|%v", q.ID, q.Section, q.Kind, q.ATSKind, q.Required, len(q.Options), q.Fields))
	}
	want := []string{
		"first_name||text|input_text|true|0|[first_name]",
		"resume||file|input_file|true|0|[resume resume_text]",
		"question_1||textarea|textarea|false|0|[question_1]",
		"question_2||choice|multi_value_single_select|true|2|[question_2]",
		"question_3||multichoice|multi_value_multi_select|false|2|[question_3]",
		"question_4||choice|multi_value_single_select|true|250|[question_4]",
		"question_5||text|input_date|false|0|[question_5]",
		"question_6||file|input_file|false|0|[question_6]",
		"gender|compliance|choice|multi_value_single_select|false|2|[gender]",
		"demographic_77|demographic|choice|multi_value_single_select|false|2|[demographic_77]",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("questions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if q := f.Questions[2]; q.Text != "Why Tidewater? & more" || q.Help != "Two paragraphs, at most." {
		t.Errorf("text %q help %q", q.Text, q.Help)
	}
	if q := f.Questions[7]; q.Text != "question_6" {
		t.Errorf("a question without text takes its id: %q", q.Text)
	}
	if f.Questions[5].Options[249] != "Country 249" || f.Questions[3].Options[0] != "Yes" {
		t.Errorf("options %v", f.Questions[3].Options)
	}
	if len(f.Warnings) != 1 || !strings.Contains(f.Warnings[0], `"input_date"`) {
		t.Errorf("warnings %v", f.Warnings)
	}
	for _, w := range []string{"Why Tidewater? & more", "Prefer not to say", "Decline to self-identify", "We are an equal opportunity employer.", "Equality survey"} {
		if !slices.ContainsFunc(f.Texts, func(t string) bool { return strings.Contains(t, w) }) {
			t.Errorf("texts miss %q", w)
		}
	}
	if !slices.Contains(f.Texts, "<p>Two  paragraphs,\n at most.</p>") {
		t.Errorf("the help text must be searched as served: %q", f.Texts)
	}
	if s.hits[0] != "/v1/boards/tidewater/jobs/123?pay_transparency=true&questions=true" {
		t.Errorf("request %v", s.hits)
	}
	b, _ := json.Marshal(f.Questions[0])
	if !strings.Contains(string(b), `"options":[]`) {
		t.Errorf("options must not be null: %s", b)
	}
}

func TestGreenhouseFormEmptyAndMissing(t *testing.T) {
	s := &stub{routes: map[string]string{"/v1/boards/tidewater/jobs/1": `{"title":"T","questions":[],"compliance":null,"demographic_questions":null}`}}
	c := newClient(t, s)
	f, err := c.Form(context.Background(), "greenhouse", "tidewater", "1")
	if err != nil || len(f.Questions) != 0 || len(f.Warnings) != 1 {
		t.Errorf("empty form: %+v %v", f, err)
	}
	if _, err := c.Form(context.Background(), "greenhouse", "tidewater", "2"); err == nil {
		t.Error("a missing posting is an error")
	}
}

func TestFormUnsupportedAndInvalidParts(t *testing.T) {
	s := &stub{}
	c := newClient(t, s)
	for _, name := range []string{"lever", "workday", ""} {
		if _, err := c.Form(context.Background(), name, "org", "ref"); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, bad := range []string{"", "..", "a/b", "a?b=c", "a b"} {
		if _, err := c.Form(context.Background(), "greenhouse", bad, "ref"); err == nil {
			t.Errorf("org %q accepted", bad)
		}
		if _, err := c.Form(context.Background(), "greenhouse", "org", bad); err == nil {
			t.Errorf("ref %q accepted", bad)
		}
	}
	if len(s.hits) != 0 {
		t.Errorf("requests made: %v", s.hits)
	}
}
