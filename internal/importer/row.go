package importer

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

const importNote = "imported from tracker"

// mapRow builds a job from a tracker row. The id is not set here: it depends
// on the other rows and on the workspace.
func mapRow(r Row, today job.Date) (job.Job, []string, error) {
	var warnings []string
	source, ok := map[string]string{"ett": "ett", "extra": "extra"}[strings.ToLower(r.cell("Fonte"))]
	if !ok {
		return job.Job{}, nil, fmt.Errorf("unknown Fonte %q (want ETT or Extra)", r.cell("Fonte"))
	}
	ats, ref := detectATS(r.cell("Link"))
	locations, w := mapLocations(r.cell("Dove"), r.cell("IT"))
	warnings = append(warnings, w...)
	status, w2 := mapStatus(r.cell("STATUS"))
	warnings = append(warnings, w2...)

	j := job.Job{
		Company:      r.cell("Azienda"),
		Title:        r.cell("Ruolo"),
		URL:          r.cell("Link"),
		ATS:          ats,
		ATSRef:       ref,
		Source:       source,
		Locations:    locations,
		LocationsRaw: r.cell("Dove"),
		Remote:       "remote",
		Italy:        slices.Contains(locations, "IT"),
		Comp:         parseComp(r.cell("Range")),
		Status:       status,
		History:      noteHistory(r.cell("Note"), status, today),
		FirstSeen:    today,
		LastSeen:     today,
	}
	note := importNote
	if s := strings.TrimSpace(r.cell("STATUS")); s != "" && len(w2) > 0 {
		note += fmt.Sprintf(" (tracker STATUS was %q)", s)
	}
	j.Append(today, status, note)
	return j, warnings, nil
}

// detectATS reads the ATS and the posting id on it from the posting link.
func detectATS(link string) (ats, ref string) {
	u, err := url.Parse(link)
	if err != nil {
		return "other", ""
	}
	segs := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	last := func() string {
		if len(segs) == 0 {
			return ""
		}
		return segs[len(segs)-1]
	}
	host := strings.ToLower(u.Host)
	switch {
	case host == "jobs.ashbyhq.com" && len(segs) >= 2:
		return "ashby", segs[1]
	case host == "job-boards.greenhouse.io" || host == "boards.greenhouse.io":
		if i := slices.Index(segs, "jobs"); i >= 0 && i+1 < len(segs) {
			return "greenhouse", segs[i+1]
		}
		if id := u.Query().Get("gh_jid"); id != "" {
			return "greenhouse", id
		}
	case host == "jobs.lever.co" && len(segs) >= 2:
		return "lever", segs[1]
	case strings.HasSuffix(host, ".myworkdayjobs.com") && last() != "":
		return "workday", last()
	}
	return "other", ""
}

func mapStatus(s string) (job.Status, []string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return job.NotApplied, nil
	}
	st := job.Status(strings.ReplaceAll(strings.ToUpper(s), " ", "_"))
	if !st.Valid() {
		return job.NotApplied, []string{fmt.Sprintf("unknown STATUS %q, imported as %s", s, job.NotApplied)}
	}
	return st, nil
}

var datedNote = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}):\s*(.*)$`)

// noteHistory turns the Note log ("YYYY-MM-DD: text; ...") into history
// entries sorted by date. Text without a date is dated today.
func noteHistory(note string, status job.Status, today job.Date) []job.HistoryEntry {
	var entries []job.HistoryEntry
	for seg := range strings.SplitSeq(note, ";") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		at, text := today, seg
		if m := datedNote.FindStringSubmatch(seg); m != nil && job.Date(m[1]).Valid() && job.Date(m[1]) <= today {
			at, text = job.Date(m[1]), m[2]
		}
		entries = append(entries, job.HistoryEntry{At: at, Status: status, Note: text})
	}
	sort.SliceStable(entries, func(a, b int) bool { return entries[a].At < entries[b].At })
	return entries
}
