package importer

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

var (
	amountRE   = regexp.MustCompile(`(?i)(\$|€|£|USD|EUR|GBP|CHF)?\s*(\d[\d.,]*)\s*(k)?`)
	currencies = map[string]string{"$": "USD", "€": "EUR", "£": "GBP", "USD": "USD", "EUR": "EUR", "GBP": "GBP", "CHF": "CHF"}
	rangeSep   = regexp.MustCompile(`\s*(?:–|—|-|to)\s*`)
)

// parseComp reads a published range such as "$181,500 – $340,000" or
// "€134K – €177.1K". When it cannot make sense of the text, only Raw is set.
func parseComp(raw string) job.Comp {
	c := job.Comp{Period: "year", Raw: raw}
	parts := rangeSep.Split(strings.TrimSpace(raw), -1)
	if raw == "" || len(parts) > 2 {
		return c
	}
	var (
		values   []int64
		currency string
	)
	for _, p := range parts {
		m := amountRE.FindStringSubmatch(p)
		if m == nil || strings.TrimSpace(amountRE.ReplaceAllString(p, "")) != "" {
			return c
		}
		cur := currencies[strings.ToUpper(m[1])]
		switch {
		case cur == "":
		case currency == "":
			currency = cur
		case cur != currency:
			return c
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", ""), 64)
		if err != nil {
			return c
		}
		if m[3] != "" {
			v *= 1000
		}
		values = append(values, int64(math.Round(v)))
	}
	if currency == "" {
		return c
	}
	lo, hi := values[0], values[len(values)-1]
	if hi < lo {
		return c
	}
	c.Min, c.Max, c.Currency = &lo, &hi, &currency
	return c
}
