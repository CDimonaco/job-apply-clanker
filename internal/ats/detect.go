// Package ats reads postings from the public Ashby, Greenhouse and Lever APIs.
package ats

import (
	"net/url"
	"slices"
	"strings"
)

// Detect reads the ATS, the board name and the posting id on it from the
// posting link. The ATS is "other" when the link is not recognised, and
// org is empty where the link does not carry the board name. A link to a
// board without a posting gives an empty ref.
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
	case host == "jobs.ashbyhq.com" && len(segs) == 1:
		return "ashby", segs[0], ""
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
		if org != "" {
			return "greenhouse", org, ""
		}
	case host == "jobs.lever.co" && len(segs) == 1:
		return "lever", segs[0], ""
	case host == "jobs.lever.co" && len(segs) >= 2:
		return "lever", segs[0], segs[1]
	case strings.HasSuffix(host, ".myworkdayjobs.com") && last() != "":
		return "workday", "", last()
	}
	return "other", "", ""
}

// BoardID is the id of the board a link points to, "<ats>:<org>" with the org
// in lowercase, since the APIs accept any case. ok is false when the link is
// not an http(s) link to a board or posting of a supported ATS, when it has
// characters that would run in a shell, or when the board name cannot go in a
// request.
func BoardID(link string) (id string, ok bool) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || strings.ContainsAny(link, "\"'`$\\ \t") {
		return "", false
	}
	kind, org, _ := Detect(link)
	if !Supported(kind) || !partRE.MatchString(org) || strings.Contains(org, "..") {
		return "", false
	}
	return kind + ":" + strings.ToLower(org), true
}

// BoardLink is the link to the board of an org, as boards.txt keeps it.
func BoardLink(name, org string) string {
	host := map[string]string{"ashby": "jobs.ashbyhq.com", "greenhouse": "job-boards.greenhouse.io", "lever": "jobs.lever.co"}[name]
	return "https://" + host + "/" + org
}
