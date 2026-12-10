package ats

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/place"
)

const maxBody = 20 << 20

// ErrUnsupported is returned for an ATS clanker cannot read postings from.
var ErrUnsupported = errors.New("not supported")

var partRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Hosts are the base URLs of the public APIs. AshbyJobs is the host of the
// Ashby job pages, which serves the application forms.
type Hosts struct{ Ashby, AshbyJobs, Greenhouse, Lever string }

func DefaultHosts() Hosts {
	return Hosts{
		Ashby:      "https://api.ashbyhq.com",
		AshbyJobs:  "https://jobs.ashbyhq.com",
		Greenhouse: "https://boards-api.greenhouse.io",
		Lever:      "https://api.lever.co",
	}
}

// NewHTTPClient returns a client without cookies that refuses redirects.
func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Supported reports whether postings of this ATS can be fetched.
func Supported(name string) bool {
	return slices.Contains([]string{"ashby", "greenhouse", "lever"}, name)
}

// Posting is what the ATS says about one posting. The text is untrusted.
type Posting struct {
	Title   string
	Company string
	// HTML is the posting text as the ATS serves it.
	HTML string
	// Form holds the text of the application form questions where the API
	// gives them. It is searched for instructions to AI, never written to the job.
	Form []string
	// Locations are location codes, empty when no name could be mapped.
	Locations    []string
	LocationsRaw string
	// Unknown are the location names that could not be mapped.
	Unknown []string
	// Remote is one of job.RemoteValues, or empty when the ATS does not say.
	Remote string
	// Comp is the published pay, nil when there is none.
	Comp *job.Comp
	// Closed is set when the board answers and the posting is not on it.
	Closed bool
}

// Client reads postings. It keeps the Ashby boards it has read, so a run
// over many jobs asks each board once.
type Client struct {
	http    *http.Client
	hosts   Hosts
	maxBody int64
	ashby   map[string]boardAnswer
}

func New(c *http.Client, hosts Hosts) *Client {
	return &Client{http: c, hosts: hosts, maxBody: maxBody, ashby: map[string]boardAnswer{}}
}

// Fetch reads one posting. org and ref come from Detect; they are checked and
// escaped, because they end up in the path of the request.
func (c *Client) Fetch(ctx context.Context, name, org, ref string) (Posting, error) {
	if !Supported(name) {
		return Posting{}, fmt.Errorf("%s: %w", name, ErrUnsupported)
	}
	if err := checkParts(name, org, ref); err != nil {
		return Posting{}, err
	}
	switch name {
	case "ashby":
		return c.fetchAshby(ctx, org, ref)
	case "greenhouse":
		return c.fetchGreenhouse(ctx, org, ref)
	}
	return c.fetchLever(ctx, org, ref)
}

func checkParts(name, org, ref string) error {
	for _, p := range []string{org, ref} {
		if !partRE.MatchString(p) || strings.Contains(p, "..") {
			return fmt.Errorf("%s: %q cannot be part of a request", name, p)
		}
	}
	return nil
}

// get returns the status and body of a GET to one of the fixed hosts. Only
// 200 and 404 are answers; anything else is an error naming the status.
func (c *Client) get(ctx context.Context, name, base, path string) (status int, body []byte, err error) {
	return c.do(ctx, http.MethodGet, name, base, path, nil)
}

// post is get with a JSON body.
func (c *Client) post(ctx context.Context, name, base, path string, payload []byte) (status int, body []byte, err error) {
	return c.do(ctx, http.MethodPost, name, base, path, payload)
}

func (c *Client) do(ctx context.Context, method, name, base, path string, payload []byte) (status int, body []byte, err error) {
	var rd io.Reader
	if payload != nil {
		rd = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, rd)
	if err != nil {
		return 0, nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "clanker")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return 0, nil, fmt.Errorf("%s request failed: %w", name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return 0, nil, fmt.Errorf("%s answered %d", name, resp.StatusCode)
	}
	body, err = io.ReadAll(io.LimitReader(resp.Body, c.maxBody+1))
	if err != nil {
		return 0, nil, fmt.Errorf("%s response: %w", name, err)
	}
	if int64(len(body)) > c.maxBody {
		return 0, nil, fmt.Errorf("%s response is larger than %d MB", name, c.maxBody>>20)
	}
	return resp.StatusCode, body, nil
}

func esc(s string) string { return url.PathEscape(s) }

// locEntry is one location of a posting: its text and, when the ATS gives
// it, its country.
type locEntry struct{ text, country string }

// locate maps the locations of a posting. The name of an entry wins over its
// country: the country is used only when the name maps to nothing, because an
// address is often the company's office, not where the job is. Names that do
// not map are returned; the caller decides what to do when no code comes out.
func locate(entries []locEntry) (codes []string, raw string, unknown []string) {
	codes = []string{}
	var texts []string
	for _, e := range entries {
		cs, unk := place.Parse(e.text)
		if len(cs) == 0 {
			if cc, ok := place.Lookup(e.country); ok && e.country != "" {
				cs, unk = cc, nil
			}
		}
		for _, c := range cs {
			if !slices.Contains(codes, c) {
				codes = append(codes, c)
			}
		}
		for _, u := range unk {
			if !slices.Contains(unknown, u) {
				unknown = append(unknown, u)
			}
		}
		if t := strings.TrimSpace(e.text); t != "" && !slices.Contains(texts, t) {
			texts = append(texts, t)
		}
	}
	return codes, strings.Join(texts, "; "), unknown
}

var currencyRE = regexp.MustCompile(`^[A-Z]{3}$`)

// payRange builds the pay of a posting from numbers. It returns nil when the
// numbers or the currency are not usable.
func payRange(currency string, lo, hi int64, period string) *job.Comp {
	currency = strings.ToUpper(currency)
	if !currencyRE.MatchString(currency) || lo <= 0 && hi <= 0 || hi < lo {
		return nil
	}
	return &job.Comp{Min: &lo, Max: &hi, Currency: &currency, Period: period, Raw: fmt.Sprintf("%s %d - %d", currency, lo, hi)}
}
