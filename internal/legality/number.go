package legality

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Grouped thousands are accepted in either of the two ways people here write
// them: Indian (1,00,000) and international (100,000). Any other comma — a
// decimal comma, a misplaced group — is refused, never stripped: stripping
// turned "1,5" into 15 and "80,50" into 8050 in earlier tools.
var (
	indianGroups = regexp.MustCompile(`^\d{1,2}(,\d{2})*,\d{3}$`)
	intlGroups   = regexp.MustCompile(`^\d{1,3}(,\d{3})+$`)
	plainDigits  = regexp.MustCompile(`^\d+$`)
)

// ParseScaled reads a non-negative decimal typed by a person and returns it
// as an integer count of 1/10^places of the unit: ParseScaled("80.5", 1) is
// 805 tenths. It refuses rather than rounds when more decimals are typed than
// the unit holds, so 79.95 mm can never become 80.0 mm and pass a minimum.
func ParseScaled(raw string, places int) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("no number was typed")
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("%q is negative: type the size, weight or value itself", raw)
	}
	whole, frac, hasPoint := strings.Cut(s, ".")
	if hasPoint && strings.Contains(frac, ".") {
		return 0, fmt.Errorf("%q has more than one decimal point", raw)
	}
	if whole == "" {
		whole = "0"
	}
	if strings.Contains(whole, ",") {
		if !indianGroups.MatchString(whole) && !intlGroups.MatchString(whole) {
			return 0, fmt.Errorf("%q is not a number this tool reads: a comma is only accepted between groups of thousands (1,00,000 or 100,000); for decimals use a point, as in 1.5", raw)
		}
		whole = strings.ReplaceAll(whole, ",", "")
	}
	if !plainDigits.MatchString(whole) || (hasPoint && frac != "" && !plainDigits.MatchString(frac)) {
		return 0, fmt.Errorf("%q is not a number", raw)
	}
	if len(frac) > places {
		if places == 0 {
			return 0, fmt.Errorf("%q must be a whole number", raw)
		}
		return 0, fmt.Errorf("%q has more than %d decimal place(s); type it to %d place(s) — this tool does not round it for you", raw, places, places)
	}
	if len(whole)+places > 15 {
		return 0, fmt.Errorf("%q is too large", raw)
	}
	var n int64
	for _, c := range whole + frac + strings.Repeat("0", places-len(frac)) {
		n = n*10 + int64(c-'0')
	}
	return n, nil
}

// FormatScaled writes n/10^places with exactly that many decimals.
func FormatScaled(n int64, places int) string {
	if places == 0 {
		return fmt.Sprintf("%d", n)
	}
	div := int64(1)
	for i := 0; i < places; i++ {
		div *= 10
	}
	return fmt.Sprintf("%d.%0*d", n/div, places, n%div)
}

// DateLayout is the only date shape stored or accepted.
const DateLayout = "2006-01-02"

// ParseDate reads YYYY-MM-DD; an empty string is an error, because every date
// this tool asks for matters.
func ParseDate(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, fmt.Errorf("no date was given")
	}
	d, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is not a date in the form YYYY-MM-DD", raw)
	}
	return d, nil
}

// Today is the local calendar date, taken at the moment it is asked for.
func Today() string { return time.Now().Format(DateLayout) }
