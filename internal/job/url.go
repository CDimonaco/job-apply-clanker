package job

import (
	"net/url"
	"strings"
)

var trackingParams = map[string]bool{"gh_src": true, "ref": true, "source": true, "trk": true}

// NormalizeURL reduces a posting link to what identifies the posting: no
// fragment, no tracking parameters, no final slash, lowercase scheme and host.
// A link it cannot parse comes back trimmed.
func NormalizeURL(link string) string {
	link = strings.TrimSpace(link)
	u, err := url.Parse(link)
	if err != nil {
		return link
	}
	u.Scheme, u.Host = strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	u.Fragment, u.RawFragment = "", ""
	q := u.Query()
	for k := range q {
		if lk := strings.ToLower(k); strings.HasPrefix(lk, "utm_") || trackingParams[lk] {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), ""
	return u.String()
}
