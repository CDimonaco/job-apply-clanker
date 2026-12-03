// Package ats reads postings from the public Ashby, Greenhouse and Lever APIs.
package ats

import (
	"net/url"
	"slices"
	"strings"
)

// Detect reads the ATS, the board name and the posting id on it from the
// posting link. The ATS is "other" when the link is not recognised, and
// org is empty where the link does not carry the board name.
func Detect(link string) (ats, org, ref string) {
	u, err := url.Parse(link)
	if err != nil {
		return "other", "", ""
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
		return "ashby", segs[0], segs[1]
	case host == "job-boards.greenhouse.io" || host == "boards.greenhouse.io":
		org := ""
		if len(segs) > 0 && segs[0] != "embed" {
			org = segs[0]
		} else if u.Query().Get("for") != "" {
			org = u.Query().Get("for")
		}
		if i := slices.Index(segs, "jobs"); i >= 0 && i+1 < len(segs) {
			return "greenhouse", org, segs[i+1]
		}
		if id := u.Query().Get("gh_jid"); id != "" {
			return "greenhouse", org, id
		}
	case host == "jobs.lever.co" && len(segs) >= 2:
		return "lever", segs[0], segs[1]
	case strings.HasSuffix(host, ".myworkdayjobs.com") && last() != "":
		return "workday", "", last()
	}
	return "other", "", ""
}
