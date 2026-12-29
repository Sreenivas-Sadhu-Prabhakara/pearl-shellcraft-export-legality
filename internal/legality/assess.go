package legality

import (
	"fmt"
	"sort"
	"strings"
)

// Material is one shell or pearl material inside a product, as the maker
// describes it. Sizes are in tenths of a millimetre, keyed by how the shell
// was measured, and are the size of the SMALLEST whole shell used.
type Material struct {
	SpeciesKey   string           `json:"speciesKey"`              // chosen from the rule book; empty when typed
	Name         string           `json:"name"`                    // the name as typed, when no key was chosen
	Part         string           `json:"part"`                    // "shell" (incl. mother-of-pearl, capiz panels) or "pearl"
	Source       string           `json:"source"`                  // "wild", "cultured" or "unknown"
	Sizes        map[string]int64 `json:"sizesTenthsMM,omitempty"` // basis -> tenths of a mm
	SizeEvidence string           `json:"sizeEvidence,omitempty"`  // "measured" or "supplier-declared"
	BFARRef      string           `json:"bfarRef,omitempty"`       // BFAR's written answer, for an "ask BFAR" case
	BFARDate     string           `json:"bfarDate,omitempty"`
}

// Parts, sources and size evidence the tool accepts.
var (
	Parts         = []string{"shell", "pearl"}
	MaterialSrc   = []string{"wild", "cultured", "unknown"}
	SizeEvidences = []string{"measured", "supplier-declared"}
	Appendices    = []string{"I", "II", "III", "not-listed"}
)

func oneOf(v string, set []string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

// CITESRecord is what the operator found when they looked a species up in the
// CITES appendices. The tool holds no CITES status of its own.
type CITESRecord struct {
	Key           string `json:"key"`
	Label         string `json:"label"`
	Appendix      string `json:"appendix"`      // I, II, III or not-listed
	ListValidFrom string `json:"listValidFrom"` // the date the edition they read is valid from
	CheckedOn     string `json:"checkedOn"`
	Note          string `json:"note,omitempty"`
}

// Validate refuses a record that cannot be true or is out of date on its face.
func (c CITESRecord) Validate(today string) error {
	if c.Key == "" {
		return fmt.Errorf("say which species this CITES check is for")
	}
	if !oneOf(c.Appendix, Appendices) {
		return fmt.Errorf("appendix %q is not I, II, III or not-listed", c.Appendix)
	}
	if _, err := ParseDate(c.ListValidFrom); err != nil {
		return fmt.Errorf("the date the CITES list you read is valid from: %w", err)
	}
	if _, err := ParseDate(c.CheckedOn); err != nil {
		return fmt.Errorf("the date you checked: %w", err)
	}
	if c.CheckedOn > today {
		return fmt.Errorf("you checked on %s, which is after today (%s)", c.CheckedOn, today)
	}
	if c.ListValidFrom > c.CheckedOn {
		return fmt.Errorf("the list is valid from %s, after the day you say you checked it (%s)", c.ListValidFrom, c.CheckedOn)
	}
	return nil
}

// Validate refuses a material the tool cannot reason about. It does not judge
// legality; Assess does.
func (m Material) Validate() error {
	if m.SpeciesKey != "" {
		if _, ok := SpeciesByKey(m.SpeciesKey); !ok {
			return fmt.Errorf("species %q is not in this tool's list", m.SpeciesKey)
		}
	} else if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("name the shell or pearl material, or choose its species")
	}
	if !oneOf(m.Part, Parts) {
		return fmt.Errorf("part %q is not shell or pearl", m.Part)
	}
	if m.Source == "" {
		return fmt.Errorf("choose where it came from: gathered from the wild, cultured or farmed, or not known")
	}
	if !oneOf(m.Source, MaterialSrc) {
		return fmt.Errorf("source %q is not wild, cultured or unknown", m.Source)
	}
	if m.SizeEvidence != "" && !oneOf(m.SizeEvidence, SizeEvidences) {
		return fmt.Errorf("size evidence %q is not measured or supplier-declared", m.SizeEvidence)
	}
	for basis, v := range m.Sizes {
		if v <= 0 {
			return fmt.Errorf("the %s size must be more than zero", basis)
		}
	}
	key := m.SpeciesKey
	if key == "" {
		key = Resolve(m.Name).Key
	}
	if sp, ok := SpeciesByKey(key); ok && len(m.Sizes) > 0 {
		for basis := range m.Sizes {
			found := false
			for _, s := range sp.Sizes {
				found = found || s.Basis == basis
			}
			if !found {
				return fmt.Errorf("%s has no minimum measured as %q; it uses %s", sp.Scientific, basis, basesOf(sp))
			}
		}
	}
	if m.BFARRef != "" {
		if _, err := ParseDate(m.BFARDate); err != nil {
			return fmt.Errorf("the date of BFAR's answer: %w", err)
		}
	}
	return nil
}

func basesOf(sp Species) string {
	var b []string
	for _, s := range sp.Sizes {
		b = append(b, s.Basis)
	}
	if len(b) == 0 {
		return "no size"
	}
	return strings.Join(b, " or ")
}

// Levels of a finding and of a whole assessment.
const (
	LevelStop       = "stop"       // cannot be exported
	LevelOpen       = "open"       // something must be found out or recorded first
	LevelConditions = "conditions" // no stop found in this tool's rules; the conditions listed apply
	LevelOK         = "ok"         // one check passed
	LevelNote       = "note"       // context, never a pass
)

// Finding is one line of an assessment, with the rule it came from.
type Finding struct {
	Level   string   `json:"level"`
	Text    string   `json:"text"`
	Sources []string `json:"sources,omitempty"`
}

// Assessment is the verdict on one material. Its best possible level is
// "conditions" — this tool never says a material is allowed or legal.
type Assessment struct {
	Material  Material     `json:"material"`
	Match     Match        `json:"match"`
	Species   *Species     `json:"species,omitempty"`
	Label     string       `json:"label"`
	CITESKey  string       `json:"citesKey"`
	CITES     *CITESRecord `json:"cites,omitempty"`
	Level     string       `json:"level"`
	Findings  []Finding    `json:"findings"`
	Needs     []string     `json:"needs"` // document item keys this material adds
	SizeBelow bool         `json:"sizeBelow,omitempty"`
}

// CITESKeyFor is the key a CITES record is filed under for a material: the
// species entry, or the normalised typed name when there is none.
func CITESKeyFor(m Material) string {
	if m.SpeciesKey != "" {
		return m.SpeciesKey
	}
	if k := Resolve(m.Name).Key; k != "" {
		return k
	}
	return "name:" + Normalise(m.Name)
}

func mm(tenths int64) string { return FormatScaled(tenths, 1) + " mm" }

// Assess judges one material. cites looks up the operator's CITES record by
// key; today is the date the question is asked.
func Assess(m Material, cites func(key string) (CITESRecord, bool)) Assessment {
	a := Assessment{Material: m, Needs: []string{}}
	add := func(level, text string, src ...string) {
		a.Findings = append(a.Findings, Finding{Level: level, Text: text, Sources: src})
	}
	if m.SpeciesKey != "" {
		a.Match = Match{Typed: m.Name, Key: m.SpeciesKey, By: "chosen from the list"}
	} else {
		a.Match = Resolve(m.Name)
	}
	a.CITESKey = CITESKeyFor(m)
	a.Label = strings.TrimSpace(m.Name)

	wildOrUnknown := m.Source != "cultured"
	bfar := strings.TrimSpace(m.BFARRef) != ""
	bfarLine := func() string {
		return fmt.Sprintf("BFAR's written answer is recorded: %s (%s).", m.BFARRef, m.BFARDate)
	}

	sp, known := SpeciesByKey(a.Match.Key)
	switch {
	case known:
		a.Species = &sp
		a.Label = sp.Common + " — " + sp.Scientific
		if a.Match.By != "name" && a.Match.By != "chosen from the list" {
			add(LevelNote, fmt.Sprintf("%q was read as %s, by %s. If that is not your material, type its scientific name.", m.Name, sp.Scientific, a.Match.By))
		}
	case len(a.Match.Candidates) > 0:
		var names []string
		for _, k := range a.Match.Candidates {
			c, _ := SpeciesByKey(k)
			names = append(names, c.Scientific)
		}
		// None of the candidates may be right ("freshwater pearl", "Pinctada fucata"): BFAR's answer is the way out, as for an unknown name,
		// so a maker is never pushed into choosing a wrong species that then prints on the declaration.
		text := fmt.Sprintf("%q covers more than one species, and their rules differ: %s. Choose the species. If it is none of these (a freshwater or Akoya pearl, for example), it is not in this tool's data: ask BFAR and record their written answer.", m.Name, strings.Join(names, "; "))
		if bfar {
			add(LevelNote, text)
			add(LevelOK, bfarLine())
		} else {
			add(LevelOpen, text)
		}
	default:
		if a.Label == "" {
			a.Label = "(no name)"
		}
		text := fmt.Sprintf("%q is not in this tool's data. That is not a clearance: ask BFAR whether it may be gathered and exported, and check the current CITES list (valid from %s or later).", m.Name, CITESListFloor)
		if len(a.Match.Lookalikes) > 0 {
			var names []string
			for _, k := range a.Match.Lookalikes {
				c, _ := SpeciesByKey(k)
				names = append(names, c.Common+" ("+c.Scientific+")")
			}
			text += " Did you mean: " + strings.Join(names, "; ") + "? Choose it from the list if so."
		}
		if bfar {
			add(LevelNote, text)
			add(LevelOK, bfarLine())
		} else {
			add(LevelOpen, text, "fao208")
		}
	}

	if m.Source == "unknown" {
		add(LevelOpen, "Where this material came from is not known. A declaration of legal sourcing needs it: record whether it was gathered from the wild or cultured. Until then it is treated as wild.")
	}

	if known {
		switch sp.Kind {
		case KindStop:
			add(LevelStop, sp.Rule, sp.Sources...)
		case KindStopIfWild:
			if wildOrUnknown {
				add(LevelStop, sp.Rule+" This material is recorded as "+m.Source+".", sp.Sources...)
			} else if bfar {
				add(LevelConditions, sp.Rule+" Recorded as cultured. "+bfarLine(), sp.Sources...)
			} else {
				add(LevelOpen, sp.Rule+" Recorded as cultured: get BFAR's written confirmation that this cultured stock may be exported, and record it.", sp.Sources...)
			}
		case KindAskBFAR:
			if bfar {
				add(LevelOK, sp.Rule+" "+bfarLine(), sp.Sources...)
			} else {
				add(LevelOpen, sp.Rule, sp.Sources...)
			}
		case KindSize:
			if m.Part == "pearl" {
				add(LevelNote, "The minimum size in "+Sources[sp.Sources[0]].Ref+" is for the shell. It is not applied to a loose pearl.", sp.Sources...)
			} else {
				a.sizeCheck(sp, add)
			}
		}
		if sp.Note != "" {
			add(LevelNote, sp.Note)
		}
	}

	if m.Part == "pearl" {
		if m.Source == "cultured" {
			a.Needs = append(a.Needs, "pearl-special-permit")
		} else if bfar {
			add(LevelOK, "Natural pearl. "+bfarLine())
		} else {
			add(LevelOpen, "A pearl recorded as not farmed: FAO No. 93 provides for the export of pearls from pearl farms or areas under concession. Ask BFAR how a natural pearl may be exported and record their answer.", "fao93")
		}
	}

	stopped := false
	for _, f := range a.Findings {
		stopped = stopped || f.Level == LevelStop
	}
	if !stopped {
		a.citesCheck(cites, wildOrUnknown, add)
	}

	if m.Source == "cultured" {
		a.Needs = append(a.Needs, "lgu-registration", "bfar-regional-cert")
	} else {
		a.Needs = append(a.Needs, "batch-traceability")
	}
	a.Needs = append(a.Needs, "source:"+a.CITESKey)

	add(LevelNote, "This tool does not hold BFAR's list of rare, threatened and endangered species (FAO No. 208). Exporting in breach of the Code is itself an offence.", "fao208", "ra10654-s105")

	a.Level = LevelConditions
	for _, f := range a.Findings {
		if f.Level == LevelStop {
			a.Level = LevelStop
			break
		}
		if f.Level == LevelOpen {
			a.Level = LevelOpen
		}
	}
	sort.Strings(a.Needs)
	return a
}

func (a *Assessment) sizeCheck(sp Species, add func(string, string, ...string)) {
	m := a.Material
	if len(m.Sizes) == 0 {
		var want []string
		for _, s := range sp.Sizes {
			want = append(want, fmt.Sprintf("%s (minimum %s)", s.Basis, mm(s.MinTenthsMM)))
		}
		add(LevelOpen, sp.Rule+" No size is recorded: measure the SMALLEST whole shell used, "+strings.Join(want, " or ")+".", sp.Sources...)
		return
	}
	for _, s := range sp.Sizes {
		got, ok := m.Sizes[s.Basis]
		if !ok {
			continue
		}
		if got < s.MinTenthsMM {
			a.SizeBelow = true
			add(LevelStop, fmt.Sprintf("The smallest shell is %s (%s), below the minimum of %s (printed in the source as %q). %s", mm(got), s.Basis, mm(s.MinTenthsMM), s.Printed, sp.Rule), sp.Sources...)
		} else {
			add(LevelOK, fmt.Sprintf("The smallest shell is %s (%s), not below the minimum of %s.", mm(got), s.Basis, mm(s.MinTenthsMM)), sp.Sources...)
		}
	}
	if m.SizeEvidence == "" {
		add(LevelOpen, "Say how the size is known: measured by you, or declared by the supplier.")
	} else if m.SizeEvidence == "supplier-declared" {
		add(LevelNote, "The size is the supplier's declaration, not your own measurement. Keep their written statement with the shipment's proof.")
	}
}

func (a *Assessment) citesCheck(cites func(string) (CITESRecord, bool), wildOrUnknown bool, add func(string, string, ...string)) {
	rec, ok := CITESRecord{}, false
	if cites != nil {
		rec, ok = cites(a.CITESKey)
	}
	if !ok {
		add(LevelOpen, fmt.Sprintf("No CITES check is recorded for this species. Look it up in the CITES appendices valid from %s or later and record the result — this tool holds no CITES status of its own.", CITESListFloor), "cites-cop20")
		return
	}
	a.CITES = &rec
	seen := fmt.Sprintf("the CITES list valid from %s, checked on %s", rec.ListValidFrom, rec.CheckedOn)
	if rec.ListValidFrom < CITESListFloor {
		add(LevelOpen, fmt.Sprintf("Your CITES check used a list valid from %s. The appendices changed on %s: check again against the current list.", rec.ListValidFrom, CITESListFloor), "cites-cop20")
		return
	}
	switch rec.Appendix {
	case "I":
		add(LevelStop, "Recorded as CITES Appendix I ("+seen+"). Exporting an aquatic species in Appendix I is unlawful.", "ra10654-s102")
	case "II", "III":
		if wildOrUnknown {
			add(LevelStop, "Recorded as CITES Appendix "+rec.Appendix+" ("+seen+") and not as cultured. FAO No. 168 lets a CITES-listed mollusc be exported only if it has been cultured. If this material is not a mollusc, ask BFAR; this tool stops it.", "fao168", "ra10654-s102")
		} else {
			add(LevelConditions, "Recorded as CITES Appendix "+rec.Appendix+" ("+seen+"). A CITES export permit is needed.", "ra10654-s102")
			a.Needs = append(a.Needs, "cites-permit")
		}
	default:
		add(LevelOK, "Recorded as not listed in "+seen+".", "cites-cop20")
	}
}
