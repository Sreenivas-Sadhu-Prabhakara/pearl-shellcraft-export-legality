package legality

import (
	"sort"
	"strings"
	"unicode"
)

// Normalise folds a typed name to the form names are compared in: lower case,
// with every space, hyphen, apostrophe and other punctuation removed, so
// "Kapis", "kapis " and "KA-PIS" are one name.
func Normalise(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func words(name string) []string {
	return strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Match is what a typed name resolved to.
type Match struct {
	Typed      string   `json:"typed"`
	Key        string   `json:"key,omitempty"`        // the species entry, when one was found
	By         string   `json:"by,omitempty"`         // how: "name", "alias \"kapis\"", "the word \"coral\""
	Candidates []string `json:"candidates,omitempty"` // an ambiguous name: the species it could mean
	Lookalikes []string `json:"lookalikes,omitempty"` // close spellings of known names, never applied on their own
}

// Resolve matches a typed material name against the rule book.
//
// Order matters and is the point of the design: an exact name wins; then a
// hard-stop word anywhere in the name (so "carved coral bead" cannot read as
// unknown and therefore merely "ask"); then an ambiguous name; and otherwise
// the name is not in this tool's data, with look-alike spellings offered but
// not applied — a guess that "capis" means capiz is the maker's to make.
func Resolve(typed string) Match {
	m := Match{Typed: typed}
	n := Normalise(typed)
	if n == "" {
		return m
	}
	for _, s := range SpeciesTable {
		if Normalise(s.Key) == n || Normalise(s.Scientific) == n {
			m.Key, m.By = s.Key, "name"
			return m
		}
		for _, a := range s.Aliases {
			if Normalise(a) == n {
				m.Key, m.By = s.Key, `alias "`+a+`"`
				return m
			}
		}
	}
	for _, w := range words(typed) {
		if key, ok := stopWords[w]; ok {
			m.Key, m.By = key, `the word "`+w+`"`
			return m
		}
	}
	if c, ok := Ambiguous[n]; ok {
		m.Candidates = append([]string(nil), c...)
		return m
	}
	// A name that merely contains an ambiguous word ("mother of pearl inlay")
	// is ambiguous too.
	for term, c := range Ambiguous {
		if len(term) >= 4 && strings.Contains(n, term) {
			m.Candidates = append(m.Candidates, c...)
		}
	}
	if len(m.Candidates) > 0 {
		m.Candidates = dedupe(m.Candidates)
		return m
	}
	m.Lookalikes = lookalikes(n)
	return m
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// lookalikes lists species whose name or alias is within a small edit
// distance of the typed one.
func lookalikes(n string) []string {
	var out []string
	for _, s := range SpeciesTable {
		names := append([]string{s.Scientific}, s.Aliases...)
		for _, a := range names {
			an := Normalise(a)
			limit := 2
			if len(an) <= 5 {
				limit = 1
			}
			if editDistance(n, an) <= limit || (len(n) >= 5 && strings.Contains(an, n)) || (len(an) >= 5 && strings.Contains(n, an)) {
				out = append(out, s.Key)
				break
			}
		}
	}
	return dedupe(out)
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
