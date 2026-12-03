package importer

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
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
	kind, _, ref := ats.Detect(r.cell("Link"))
	locations, w := mapLocations(r.cell("Dove"), r.cell("IT"))
	warnings = append(warnings, w...)
	status, w2 := mapStatus(r.cell("STATUS"))
	warnings = append(warnings, w2...)

	j := job.Job{
		Company:      r.cell("Azienda"),
		Title:        r.cell("Ruolo"),
		URL:          r.cell("Link"),
		ATS:          kind,
		ATSRef:       ref,
		Source:       source,
		Locations:    locations,
		LocationsRaw: r.cell("Dove"),
		Remote:       "remote",
		Italy:        slices.Contains(locations, "IT"),
		Comp:         job.ParseComp(r.cell("Range")),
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
