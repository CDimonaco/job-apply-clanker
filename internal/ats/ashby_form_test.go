package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const ashbyFormAnswer = `{"data":{"jobPosting":{"id":"job-1","applicationForm":{"sections":[
 {"title":"Basics","descriptionHtml":null,"fieldEntries":[
  {"id":"e1","descriptionHtml":null,"isRequired":true,"field":{"path":"_systemfield_name","title":"Name","type":"String","isDeactivated":false,"selectableValues":[]}},
  {"id":"e2","descriptionHtml":null,"isRequired":true,"field":{"path":"_systemfield_resume","title":"Resume","type":"File","isDeactivated":false}},
  {"id":"e3","descriptionHtml":"<p>Be brief &amp; honest.</p>","isRequired":false,"field":{"path":"q_why","title":"Why Cobalt Data?","type":"LongText","isDeactivated":false}},
  {"id":"e4","descriptionHtml":null,"isRequired":false,"field":{"path":"q_old","title":"Retired question","type":"String","isDeactivated":true}},
  {"id":"e5","descriptionHtml":null,"isRequired":false,"field":{"path":"q_wire","title":"Wiring","type":"Hologram","isDeactivated":false}}
 ]},
 {"title":"Extras","descriptionHtml":"<p>Optional.</p>","fieldEntries":[
  {},
  {"id":"e6","descriptionHtml":null,"isRequired":true,"field":{"path":"q_visa","title":"Do you need a visa?","type":"Boolean","isDeactivated":false}},
  {"id":"e7","descriptionHtml":null,"isRequired":true,"field":{"path":"q_team","title":"Preferred team","type":"ValueSelect","isDeactivated":false,"selectableValues":[{"label":"Platform","value":"p"},{"label":"Data","value":"d"}]}},
  {"id":"e8","descriptionHtml":null,"isRequired":false,"field":{"path":"q_tools","title":"Tools","type":"MultiValueSelect","isDeactivated":false,"selectableValues":[{"label":"Go","value":"g"}]}},
  {"id":"e9","descriptionHtml":null,"isRequired":false,"field":{"path":"q_start","title":"Start date","type":"Date","isDeactivated":false}}
 ]}
]}}}}`

type ashbyCall struct {
	query     string
	variables map[string]string
	op        string
	method    string
}

func ashbyStub(answer string, status int, calls *[]ashbyCall) *stub {
	return &stub{extra: func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != "/api/non-user-graphql" {
			return false
		}
		b, _ := io.ReadAll(r.Body)
		var in struct {
			Query     string            `json:"query"`
			Variables map[string]string `json:"variables"`
		}
		_ = json.Unmarshal(b, &in)
		*calls = append(*calls, ashbyCall{in.Query, in.Variables, r.URL.Query().Get("op"), r.Method})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
		return true
	}}
}

func TestAshbyForm(t *testing.T) {
	var calls []ashbyCall
	c := newClient(t, ashbyStub(ashbyFormAnswer, 200, &calls))
	f, err := c.Form(context.Background(), "ashby", "cobalt", "job-1")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, q := range f.Questions {
		got = append(got, fmt.Sprintf("%s|%s|%s|%s|%v|%v|%s", q.ID, q.Section, q.Kind, q.Text, q.Required, q.Options, q.Help))
	}
	want := []string{
		"_systemfield_name|Basics|text|Name|true|[]|",
		"_systemfield_resume|Basics|file|Resume|true|[]|",
		"q_why|Basics|textarea|Why Cobalt Data?|false|[]|Be brief & honest.",
		"q_wire|Basics|text|Wiring|false|[]|",
		"q_visa|Extras|boolean|Do you need a visa?|true|[]|",
		"q_team|Extras|choice|Preferred team|true|[Platform Data]|",
		"q_tools|Extras|multichoice|Tools|false|[Go]|",
		"q_start|Extras|text|Start date|false|[]|",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("questions\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(f.Warnings) != 1 || !strings.Contains(f.Warnings[0], `"Hologram"`) {
		t.Errorf("warnings %v", f.Warnings)
	}
	if !slices.Contains(f.Texts, "<p>Optional.</p>") || !slices.Contains(f.Texts, "Platform") {
		t.Errorf("texts %q", f.Texts)
	}
	b, _ := json.Marshal(f.Questions[0])
	if !strings.Contains(string(b), `"fields":[]`) || !strings.Contains(string(b), `"options":[]`) {
		t.Errorf("lists must not be null: %s", b)
	}
	if len(calls) != 1 || calls[0].method != "POST" || calls[0].op != "ApiJobPosting" {
		t.Errorf("calls %+v", calls)
	}
}

func TestAshbyFormOrgAndRefTravelAsVariables(t *testing.T) {
	var calls []ashbyCall
	c := newClient(t, ashbyStub(ashbyFormAnswer, 200, &calls))
	if _, err := c.Form(context.Background(), "ashby", "Cobalt-Data.1", "0f9e-aa"); err != nil {
		t.Fatal(err)
	}
	k := calls[0]
	if k.variables["organizationHostedJobsPageName"] != "Cobalt-Data.1" || k.variables["jobPostingId"] != "0f9e-aa" || len(k.variables) != 2 {
		t.Errorf("variables %v", k.variables)
	}
	if strings.Contains(k.query, "Cobalt-Data.1") || strings.Contains(k.query, "0f9e-aa") {
		t.Errorf("org or ref in the query text: %s", k.query)
	}
}

func TestAshbyFormInvalidPartsAreNeverRequested(t *testing.T) {
	var calls []ashbyCall
	c := newClient(t, ashbyStub(ashbyFormAnswer, 200, &calls))
	for _, bad := range []string{"", "..", "a\" }) { x", "a b", "a/b", "a\nb", "{a}", "a$b"} {
		if _, err := c.Form(context.Background(), "ashby", bad, "ref"); err == nil {
			t.Errorf("org %q accepted", bad)
		}
		if _, err := c.Form(context.Background(), "ashby", "org", bad); err == nil {
			t.Errorf("ref %q accepted", bad)
		}
	}
	if len(calls) != 0 {
		t.Errorf("requests made: %v", calls)
	}
}

func TestAshbyFormFailures(t *testing.T) {
	for name, tt := range map[string]struct {
		answer string
		status int
	}{
		"errors array": {`{"errors":[{"message":"boom"}],"data":{"jobPosting":null}}`, 200},
		"no data":      {`{}`, 200},
		"not json":     {`<html>`, 200},
		"status 500":   {`{"data":{"jobPosting":null}}`, 500},
		"status 404":   {`{"data":{"jobPosting":null}}`, 404},
	} {
		var calls []ashbyCall
		c := newClient(t, ashbyStub(tt.answer, tt.status, &calls))
		if _, err := c.Form(context.Background(), "ashby", "cobalt", "job-1"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestAshbyFormWithoutForm(t *testing.T) {
	var calls []ashbyCall
	c := newClient(t, ashbyStub(`{"data":{"jobPosting":null}}`, 200, &calls))
	f, err := c.Form(context.Background(), "ashby", "cobalt", "job-1")
	if err != nil || len(f.Questions) != 0 || len(f.Warnings) != 1 {
		t.Errorf("%+v %v", f, err)
	}
}

func TestPostRefusesRedirect(t *testing.T) {
	var calls []ashbyCall
	s := ashbyStub("", 302, &calls)
	c := newClient(t, s)
	if _, err := c.Form(context.Background(), "ashby", "cobalt", "job-1"); err == nil || err.Error() != "ashby answered 302" {
		t.Errorf("err %v", err)
	}
}
