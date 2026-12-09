package job

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Limits of agent_trap: a few quoted sentences, not the posting.
const (
	MaxTraps   = 5
	MaxTrapLen = 300
)

// Problem is one violation of the job file contract.
type Problem struct {
	File    string `json:"file"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

var (
	countryRE  = regexp.MustCompile(`^[A-Z]{2}$`)
	currencyRE = regexp.MustCompile(`^[A-Z]{3}$`)
)

// Validate checks a parsed job file against the rules of data-model.md.
// id is the file name without ".md". It reports every problem it finds.
func Validate(file, id string, j Job, body string) []Problem {
	var ps []Problem
	add := func(field, format string, a ...any) {
		ps = append(ps, Problem{File: file, Field: field, Message: fmt.Sprintf(format, a...)})
	}
	oneOf := func(field, v string, allowed []string) {
		if !slices.Contains(allowed, v) {
			add(field, "%q is not one of %s", v, strings.Join(allowed, ", "))
		}
	}

	switch {
	case !ValidID(j.ID):
		add("id", "%q is not a valid id (lowercase letters, digits and single dashes)", j.ID)
	case j.ID != id:
		add("id", "%q does not match the file name %q", j.ID, id+".md")
	}
	if strings.TrimSpace(j.Company) == "" {
		add("company", "is empty")
	}
	if strings.TrimSpace(j.Title) == "" {
		add("title", "is empty")
	}
	if u, err := url.Parse(j.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		add("url", "%q is not an absolute http(s) URL", j.URL)
	}
	// Agents put the link in shell commands, where these would run even in quotes.
	if strings.ContainsAny(j.URL, "\"'`$\\") {
		add("url", "has a quote, backtick, dollar or backslash: percent-encode it")
	}
	oneOf("ats", j.ATS, ATSValues)
	if j.ATSRef == "" && j.ATS != "other" {
		add("ats_ref", "is empty for ats %q", j.ATS)
	}
	oneOf("source", j.Source, SourceValues)
	if j.Locations == nil {
		add("locations", "is missing")
	}
	for _, l := range j.Locations {
		if !ValidLocation(l) {
			add("locations", "%q is not an ISO 3166 alpha-2 code nor one of %s", l, strings.Join(RegionCodes, ", "))
		}
	}
	oneOf("remote", j.Remote, RemoteValues)

	c := j.Comp
	if c.Min != nil && *c.Min < 0 {
		add("comp.min", "is negative")
	}
	if c.Min != nil && c.Max != nil && *c.Max < *c.Min {
		add("comp.max", "%d is less than min %d", *c.Max, *c.Min)
	}
	switch {
	case c.Currency == nil && (c.Min != nil || c.Max != nil):
		add("comp.currency", "is required when min or max is set")
	case c.Currency != nil && !currencyRE.MatchString(*c.Currency):
		add("comp.currency", "%q is not an ISO 4217 code", *c.Currency)
	}
	oneOf("comp.period", c.Period, PeriodValues)

	if !j.Status.Valid() {
		add("status", "%q is not one of %s", j.Status, StatusNames())
	}
	if j.Apply != nil {
		oneOf("apply.state", j.Apply.State, ApplyStates)
	}

	if len(j.History) == 0 {
		add("history", "is empty")
	}
	for i, h := range j.History {
		field := fmt.Sprintf("history[%d]", i)
		if !h.At.Valid() {
			add(field+".at", "%q is not a YYYY-MM-DD date", h.At)
		} else if i > 0 && j.History[i-1].At.Valid() && h.At < j.History[i-1].At {
			add(field+".at", "%s is before the previous entry (%s)", h.At, j.History[i-1].At)
		}
		if !h.Status.Valid() {
			add(field+".status", "%q is not one of %s", h.Status, StatusNames())
		}
	}
	if n := len(j.History); n > 0 && j.History[n-1].Status != j.Status {
		add("status", "%s differs from the last history entry (%s)", j.Status, j.History[n-1].Status)
	}

	if !j.FirstSeen.Valid() {
		add("first_seen", "%q is not a YYYY-MM-DD date", j.FirstSeen)
	}
	if !j.LastSeen.Valid() {
		add("last_seen", "%q is not a YYYY-MM-DD date", j.LastSeen)
	} else if j.FirstSeen.Valid() && j.LastSeen < j.FirstSeen {
		add("last_seen", "%s is before first_seen %s", j.LastSeen, j.FirstSeen)
	}

	if len(j.AgentTrap) > MaxTraps {
		add("agent_trap", "has %d entries, the limit is %d", len(j.AgentTrap), MaxTraps)
	}
	for i, t := range j.AgentTrap {
		if strings.TrimSpace(t) == "" || utf8.RuneCountInString(t) > MaxTrapLen {
			add(fmt.Sprintf("agent_trap[%d]", i), "must be 1 to %d characters", MaxTrapLen)
		}
	}

	if !slices.Contains(strings.Split(body, "\n"), "## Description") {
		add("body", "has no \"## Description\" heading")
	}
	return ps
}

// ValidLocation reports whether code is an ISO 3166 alpha-2 code or a region code.
func ValidLocation(code string) bool {
	return countryRE.MatchString(code) || slices.Contains(RegionCodes, code)
}

// StatusNames lists the allowed statuses for messages.
func StatusNames() string {
	s := make([]string, len(Statuses))
	for i, st := range Statuses {
		s[i] = string(st)
	}
	return strings.Join(s, ", ")
}
