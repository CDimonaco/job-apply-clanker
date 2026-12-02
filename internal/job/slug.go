package job

import (
	"regexp"
	"strings"
)

var idRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidID reports whether id has the format of data-model.md Job.id. Every
// id from outside is checked with it before it becomes a path.
func ValidID(id string) bool { return idRE.MatchString(id) }

// ponytail: fixed table for Latin accents, golang.org/x/text normalization if non-Latin names show up.
var fold = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "æ", "ae",
	"ç", "c", "č", "c", "ć", "c",
	"è", "e", "é", "e", "ê", "e", "ë", "e", "ę", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i",
	"ñ", "n", "ń", "n",
	"ò", "o", "ó", "o", "ô", "o", "ö", "o", "õ", "o", "ø", "o", "œ", "oe",
	"ù", "u", "ú", "u", "û", "u", "ü", "u",
	"š", "s", "ś", "s", "ß", "ss", "ž", "z", "ź", "z", "ż", "z", "ł", "l", "ý", "y",
)

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Slug lowercases s, folds accents and joins the remaining words with dashes.
func Slug(s string) string {
	s = fold.Replace(strings.ToLower(s))
	return strings.Trim(nonAlnum.ReplaceAllString(s, "-"), "-")
}

// ID builds the id of a job from its company and title.
func ID(company, title string) string {
	return strings.Trim(Slug(company)+"-"+Slug(title), "-")
}
