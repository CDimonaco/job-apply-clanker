package place

import (
	"maps"
	"slices"
	"strings"
)

var regions = map[string]map[string]bool{
	"EU": set(`AT BE BG HR CY CZ DK EE FI FR DE GR HU IE IT LV LT LU MT NL PL PT RO SK SI ES SE`),
	"EMEA": set(`AT BE BG HR CY CZ DK EE FI FR DE GR HU IE IT LV LT LU MT NL PL PT RO SK SI ES SE
		AX AL AD BY BA CH FO GB GG GI IM IS JE LI MC MD ME MK NO RU SJ SM RS UA VA XK TR
		AM AZ BH GE IL IQ IR JO KW LB OM PS QA SA SY AE YE
		DZ AO BJ BW BF BI CV CM CF TD KM CG CD CI DJ EG GQ ER SZ ET GA GM GH GN GW KE LS LR LY MG MW ML MR MU YT MA MZ NA NE NG RE RW SH ST SN SC SL SO ZA SS SD TZ TG TN UG EH ZM ZW`),
	"AMER": set(`US CA MX GL BM PM BZ CR SV GT HN NI PA
		AG BS BB CU DM DO GD HT JM KN LC VC TT AI AW BQ VG KY CW GP MQ MS PR BL MF SX TC VI
		AR BO BR CL CO EC FK GF GY PY PE SR UY VE GS`),
}

func set(codes string) map[string]bool {
	m := map[string]bool{}
	for _, c := range strings.Fields(codes) {
		m[c] = true
	}
	return m
}

// Covers tells whether a job located at location is open to country. A
// country is covered by itself, by the region that lists it and by GLOBAL.
// When country is a region code itself, only that region and GLOBAL cover it.
func Covers(location, country string) bool {
	return location == country || location == "GLOBAL" || regions[location][country]
}

// Expand returns every code the locations cover: each location itself plus the
// members of each region, deduplicated and sorted. A country is covered by a
// job when it is in Expand(locations) or GLOBAL is.
func Expand(locations []string) []string {
	seen := map[string]bool{}
	for _, l := range locations {
		seen[l] = true
		for c := range regions[l] {
			seen[c] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}
