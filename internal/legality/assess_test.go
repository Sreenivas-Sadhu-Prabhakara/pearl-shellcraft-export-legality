package legality

import (
	"strings"
	"testing"
)

// ---- numbers (trap 25: commas, rounding) ----

func TestParseScaledGroupingsAndRefusals(t *testing.T) {
	ok := map[string]int64{"80": 800, "80.0": 800, "79.9": 799, ".5": 5, "1,000": 10000, "1,00,000": 1000000, "100,000": 1000000, "1,000.5": 10005}
	for in, want := range ok {
		got, err := ParseScaled(in, 1)
		if err != nil || got != want {
			t.Errorf("ParseScaled(%q,1) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"1,5", "80,50", "1,00,00", "10,00", "", "-3", "79.95", "1.2.3", "8O", "1 000"} {
		if got, err := ParseScaled(bad, 1); err == nil {
			t.Errorf("ParseScaled(%q,1) = %d, want a refusal", bad, got)
		}
	}
	if _, err := ParseScaled("79.95", 1); err == nil || !strings.Contains(err.Error(), "does not round") {
		t.Errorf("too many decimals must be refused with a message saying it is not rounded, got %v", err)
	}
	if got, _ := ParseScaled("12.34", 2); got != 1234 || FormatScaled(got, 2) != "12.34" {
		t.Errorf("cents round trip failed: %d", got)
	}
}

// ---- names (trap 20, and an unknown name never reads as fine) ----

func TestResolveTypedTwoWays(t *testing.T) {
	for _, typed := range []string{"Kapis", "  capiz ", "CAPIZ-SHELL", "Windowpane Oyster", "placuna placenta"} {
		if m := Resolve(typed); m.Key != "placuna-placenta" {
			t.Errorf("%q resolved to %q, want placuna-placenta", typed, m.Key)
		}
	}
	stops := map[string]string{"carved coral bead": "coral", "Black Coral": "coral", "Triton's trumpet": "charonia",
		"small triton": "charonia", "Cassis cornuta": "cassis", "helmet pendant": "cassis", "taklobo": "tridacna-gigas", "Tridacna squamosa": "tridacnidae"}
	for typed, want := range stops {
		if m := Resolve(typed); m.Key != want {
			t.Errorf("%q resolved to %q, want %q", typed, m.Key, want)
		}
	}
	if m := Resolve("Cypraecassis rufa"); m.Key != "" {
		t.Errorf("Cypraecassis is not genus Cassis but resolved to %q", m.Key)
	}
	if m := Resolve("mother-of-pearl"); m.Key != "" || len(m.Candidates) < 2 {
		t.Errorf("mother-of-pearl must be ambiguous, got %+v", m)
	}
	if m := Resolve("capis"); m.Key != "" || !contains(m.Lookalikes, "placuna-placenta") {
		t.Errorf("a misspelling must be offered as a look-alike, not applied: %+v", m)
	}
}

func cites(recs ...CITESRecord) func(string) (CITESRecord, bool) {
	return func(k string) (CITESRecord, bool) {
		for _, r := range recs {
			if r.Key == k {
				return r, true
			}
		}
		return CITESRecord{}, false
	}
}

func notListed(key string) CITESRecord {
	return CITESRecord{Key: key, Appendix: "not-listed", ListValidFrom: "2026-03-05", CheckedOn: "2026-12-20"}
}

func hasLevel(a Assessment, level, contains string) bool {
	for _, f := range a.Findings {
		if f.Level == level && strings.Contains(f.Text, contains) {
			return true
		}
	}
	return false
}

func TestUnknownSpeciesIsNeverClear(t *testing.T) {
	m := Material{Name: "Abalone", Part: "shell", Source: "wild"}
	a := Assess(m, cites(notListed("name:abalone")))
	if a.Level != LevelOpen || !hasLevel(a, LevelOpen, "not in this tool's data") {
		t.Fatalf("an unknown species must stay open with 'not in this tool's data', got %s %+v", a.Level, a.Findings)
	}
	m.BFARRef, m.BFARDate = "BFAR letter 2026-114", "2026-12-01"
	a = Assess(m, nil)
	if a.Level != LevelOpen || !hasLevel(a, LevelOpen, "No CITES check") {
		t.Fatalf("BFAR's answer does not stand in for a CITES check, got %s", a.Level)
	}
	a = Assess(m, cites(notListed("name:abalone")))
	if a.Level != LevelConditions {
		t.Fatalf("with BFAR's answer and a CITES check recorded the best level is conditions, got %s", a.Level)
	}
	for _, f := range a.Findings {
		if strings.Contains(strings.ToLower(f.Text), "is allowed") || strings.Contains(strings.ToLower(f.Text), "is legal") {
			t.Errorf("a finding claims legality: %q", f.Text)
		}
	}
}

// ---- size (minimums, basis, boundary) ----

func TestCapizSizeBoundaryAndMissing(t *testing.T) {
	c := cites(notListed("placuna-placenta"))
	base := Material{SpeciesKey: "placuna-placenta", Part: "shell", Source: "wild", SizeEvidence: "measured"}
	at := base
	at.Sizes = map[string]int64{"diameter": 800}
	if a := Assess(at, c); a.Level != LevelConditions || !hasLevel(a, LevelOK, "80.0 mm") {
		t.Errorf("80.0 mm is not below 80 mm: got %s %+v", a.Level, a.Findings)
	}
	under := base
	under.Sizes = map[string]int64{"diameter": 799}
	if a := Assess(under, c); a.Level != LevelStop || !a.SizeBelow {
		t.Errorf("79.9 mm must stop, got %s", a.Level)
	}
	none := base
	if a := Assess(none, c); a.Level != LevelOpen || !hasLevel(a, LevelOpen, "No size is recorded") {
		t.Errorf("a missing size must be open, got %s", a.Level)
	}
	noEvidence := at
	noEvidence.SizeEvidence = ""
	if a := Assess(noEvidence, c); a.Level != LevelOpen {
		t.Errorf("a size with no word on how it is known must be open, got %s", a.Level)
	}
}

func TestSizeBasisCannotBeMixed(t *testing.T) {
	c := cites(notListed("pinctada-maxima"))
	// 150 mm passes the 140 mm INSIDE minimum but fails the 190 mm OUTSIDE one.
	m := Material{SpeciesKey: "pinctada-maxima", Part: "shell", Source: "wild", SizeEvidence: "measured", Sizes: map[string]int64{"outside": 1500}}
	if a := Assess(m, c); a.Level != LevelStop {
		t.Errorf("150 mm outside is below 19 cm outside, got %s", a.Level)
	}
	m.Sizes = map[string]int64{"inside": 1500}
	if a := Assess(m, c); a.Level != LevelConditions {
		t.Errorf("150 mm inside is not below 14 cm inside, got %s", a.Level)
	}
	m.Sizes = map[string]int64{"diameter": 2000}
	if err := m.Validate(); err == nil {
		t.Error("a capiz-style diameter left over on a gold-lip shell must be refused")
	}
	pearl := Material{SpeciesKey: "pinctada-maxima", Part: "pearl", Source: "cultured"}
	a := Assess(pearl, c)
	if a.Level != LevelConditions || !contains(a.Needs, "pearl-special-permit") {
		t.Errorf("a cultured pearl has no shell size but needs the FAO 93 permit: %s %v", a.Level, a.Needs)
	}
}

func TestTrochusMisprintAsksBFAR(t *testing.T) {
	m := Material{SpeciesKey: "trochus-niloticus", Part: "shell", Source: "wild", Sizes: nil}
	if a := Assess(m, cites(notListed("trochus-niloticus"))); a.Level != LevelOpen {
		t.Errorf("the misprinted trochus minimum must send the maker to BFAR, got %s", a.Level)
	}
}

// ---- hard stops, whatever the paperwork ----

func TestHardStopsHoldWhateverTheSource(t *testing.T) {
	everythingRecorded := func(key string) Material {
		return Material{SpeciesKey: key, Part: "shell", Source: "cultured", BFARRef: "letter", BFARDate: "2026-12-01"}
	}
	for _, key := range []string{"coral", "charonia", "cassis", "tridacna-crocea"} {
		if a := Assess(everythingRecorded(key), cites(notListed(key))); a.Level != LevelStop {
			t.Errorf("%s must stop even when cultured and with a BFAR reference, got %s", key, a.Level)
		}
	}
	for _, src := range []string{"wild", "unknown"} {
		m := Material{SpeciesKey: "tridacna-gigas", Part: "shell", Source: src}
		if a := Assess(m, nil); a.Level != LevelStop {
			t.Errorf("a giant clam recorded as %s must stop, got %s", src, a.Level)
		}
	}
	cultured := Material{SpeciesKey: "tridacnidae", Part: "shell", Source: "cultured"}
	if a := Assess(cultured, cites(notListed("tridacnidae"))); a.Level != LevelOpen {
		t.Errorf("a cultured giant clam waits on BFAR's written word, got %s", a.Level)
	}
	typed := Material{Name: "carved coral bead", Part: "shell", Source: "wild"}
	if a := Assess(typed, nil); a.Level != LevelStop || !hasLevel(a, LevelNote, `the word "coral"`) {
		t.Errorf("a typed name with 'coral' in it must stop and say why, got %s", a.Level)
	}
}

// ---- CITES: held by the operator, dated, and never stale ----

func TestCITESRecordRules(t *testing.T) {
	m := Material{SpeciesKey: "placuna-placenta", Part: "shell", Source: "wild", SizeEvidence: "measured", Sizes: map[string]int64{"diameter": 900}}
	if a := Assess(m, nil); a.Level != LevelOpen {
		t.Errorf("no CITES record must be open, got %s", a.Level)
	}
	old := notListed("placuna-placenta")
	old.ListValidFrom = "2025-02-07"
	if a := Assess(m, cites(old)); a.Level != LevelOpen || !hasLevel(a, LevelOpen, "check again") {
		t.Errorf("a check against a pre-CoP20 list must be open, got %s", a.Level)
	}
	app1 := notListed("placuna-placenta")
	app1.Appendix = "I"
	if a := Assess(m, cites(app1)); a.Level != LevelStop {
		t.Errorf("Appendix I must stop, got %s", a.Level)
	}
	app2 := notListed("placuna-placenta")
	app2.Appendix = "II"
	if a := Assess(m, cites(app2)); a.Level != LevelStop {
		t.Errorf("a wild Appendix II mollusc must stop, got %s", a.Level)
	}
	m.Source = "cultured"
	if a := Assess(m, cites(app2)); a.Level != LevelConditions || !contains(a.Needs, "cites-permit") {
		t.Errorf("a cultured Appendix II mollusc needs a CITES permit: %s %v", a.Level, a.Needs)
	}
	future := notListed("x")
	future.CheckedOn = "2027-01-05"
	if err := future.Validate("2026-12-29"); err == nil {
		t.Error("a CITES check dated in the future must be refused")
	}
	backwards := notListed("x")
	backwards.ListValidFrom, backwards.CheckedOn = "2026-12-01", "2026-11-01"
	if err := backwards.Validate("2026-12-29"); err == nil {
		t.Error("a check made before the list it used existed must be refused")
	}
}

func TestEveryFindingSourceExists(t *testing.T) {
	for _, s := range SpeciesTable {
		for _, k := range s.Sources {
			if _, ok := Sources[k]; !ok {
				t.Errorf("%s cites unknown source %q", s.Key, k)
			}
		}
		for _, sz := range s.Sizes {
			if sz.MinTenthsMM <= 0 || sz.Printed == "" {
				t.Errorf("%s has a size minimum without its printed figure", s.Key)
			}
		}
	}
	for _, d := range append(append([]DocItem{}, baseDocs...), values(materialDocs)...) {
		for _, k := range d.Sources {
			if _, ok := Sources[k]; !ok {
				t.Errorf("document %s cites unknown source %q", d.Key, k)
			}
		}
	}
	for w, k := range stopWords {
		if sp, ok := SpeciesByKey(k); !ok || (sp.Kind != KindStop && sp.Kind != KindStopIfWild) {
			t.Errorf("stop word %q points at %q, which is not a stop", w, k)
		}
	}
}

func values(m map[string]DocItem) []DocItem {
	var out []DocItem
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// Review, 29 Dec 2026: a name that matches several species but is none of them
// ("freshwater pearl", the Akoya oyster Pinctada fucata) must not force the
// maker to pick a wrong species. BFAR's written answer clears it, as it does an
// unknown name; without that answer it stays open.
func TestAmbiguousNameThatIsNoneOfTheCandidates(t *testing.T) {
	for _, typed := range []string{"freshwater pearl", "Pinctada fucata"} {
		key := "name:" + Normalise(typed)
		m := Material{Name: typed, Part: "pearl", Source: "cultured"}
		a := Assess(m, cites(notListed(key)))
		if a.Level != LevelOpen || !hasLevel(a, LevelOpen, "none of these") {
			t.Errorf("%q without BFAR's answer: level %s %+v", typed, a.Level, a.Findings)
		}
		m.BFARRef, m.BFARDate = "BFAR letter 2026-881", "2026-12-01"
		a = Assess(m, cites(notListed(key)))
		if a.Level != LevelConditions || a.Species != nil {
			t.Errorf("%q with BFAR's answer: level %s species %v", typed, a.Level, a.Species)
		}
	}
	// A real gold-lip shell typed as "mother of pearl" still cannot pass its size check by being left ambiguous.
	if a := Assess(Material{Name: "mother of pearl", Part: "shell", Source: "wild"}, nil); a.Level != LevelOpen {
		t.Errorf("ambiguous shell with no BFAR answer: %s", a.Level)
	}
}

// Review, 29 Dec 2026: a first-time user who has not chosen a source yet was told
// `source "" is not wild, cultured or unknown`. Say what to do instead.
func TestEmptySourceSaysWhatToChoose(t *testing.T) {
	err := Material{Name: "capiz", Part: "shell"}.Validate()
	if err == nil || !strings.Contains(err.Error(), "choose where it came from") {
		t.Errorf("empty source: %v", err)
	}
	if err := (Material{Name: "capiz", Part: "shell", Source: "farmed"}).Validate(); err == nil || !strings.Contains(err.Error(), `"farmed"`) {
		t.Errorf("unknown source: %v", err)
	}
}
