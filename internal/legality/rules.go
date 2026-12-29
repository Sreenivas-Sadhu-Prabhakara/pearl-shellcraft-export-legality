package legality

// This file is the tool's whole rule book: every species it knows, every
// size minimum, every hard stop and every source. Nothing else in the tool
// states a rule. Change a rule here, cite where it came from, and the tests in
// rules_test.go will tell you what that changes.
//
// What is NOT here, on purpose:
//   - CITES appendix status. The CITES lists changed on 5 March 2026 (CoP20)
//     and could not be read line by line when this was built. The operator
//     records, per species, what the current list says and the date that list
//     is valid from. See CITESListFloor.
//   - The FAO 208 list of rare, threatened and endangered species. This tool
//     does not hold it; every verdict says so.

// RulesAsOf is the date this rule book was last checked against its sources.
const RulesAsOf = "2026-12-29"

// CITESListFloor is the earliest "valid from" date of a CITES appendices
// edition this tool accepts: the CoP20 lists entered into force on 5 March
// 2026, so any check made against an older edition is out of date.
const CITESListFloor = "2026-03-05"

// Source is where a rule came from, printed beside every finding that uses it.
type Source struct {
	Ref     string `json:"ref"`     // the instrument, as it is cited
	Title   string `json:"title"`   // its subject, as printed
	Date    string `json:"date"`    // its date or effectivity, as printed in the source
	URL     string `json:"url"`     // the page this tool read
	Checked string `json:"checked"` // how sure this tool is of it
}

const (
	bfarSummaryURL = "https://www.bfar.da.gov.ph/wp-content/uploads/2021/06/Summary-of-Export-Regulations.pdf"
	ra10654URL     = "https://lawphil.net/statutes/repacts/ra2015/ra_10654_2015.html"
	viaSummary     = "Read from BFAR's 'Summary of Export Regulations' (uploaded June 2021); later amendments may be missing. "
	secondChecked  = "Checked by a second agent on 22 Dec 2026."
	notSecond      = "Read by this tool's builder on 29 Dec 2026; not second-checked."
)

// Sources, keyed by the short name findings use.
var Sources = map[string]Source{
	"ra10654-s96": {Ref: "RA 8550 as amended by RA 10654, Sec. 96", Title: "Ban on Coral Exploitation and Exportation",
		Date: "2015", URL: ra10654URL, Checked: secondChecked},
	"ra10654-s102": {Ref: "RA 8550 as amended by RA 10654, Sec. 102", Title: "Fishing or Taking of Rare, Threatened or Endangered Species (CITES Appendix I, II and III)",
		Date: "2015", URL: ra10654URL, Checked: notSecond},
	"ra10654-s105": {Ref: "RA 8550 as amended by RA 10654, Sec. 105", Title: "Importation or Exportation of Fish or Fishery Species",
		Date: "2015", URL: ra10654URL, Checked: notSecond},
	"ra10654-s110": {Ref: "RA 8550 as amended by RA 10654, Sec. 110", Title: "Gathering and Marketing of Shell Fishes or Other Aquatic Species (below the minimum size)",
		Date: "2015", URL: ra10654URL, Checked: notSecond},
	"fao11": {Ref: "FAO No. 11", Title: "Rules and Regulation for the Protection of Marine Mollusca",
		Date: "3 November 1935", URL: bfarSummaryURL, Checked: viaSummary + "Gold-lip and black-lip sizes: " + secondChecked + " Trochus and Turbo sizes: " + notSecond},
	"fao93": {Ref: "FAO No. 93", Title: "Regulations Governing the Exportation of Pearls",
		Date: "30 September 1970", URL: bfarSummaryURL, Checked: viaSummary + notSecond},
	"fao145": {Ref: "FAO No. 145", Title: "Fees and other charges for shells and other aquatic products (Auxiliary Invoice before transporting any shell)",
		Date: "10 January 1984", URL: bfarSummaryURL, Checked: viaSummary + notSecond},
	"fao157": {Ref: "FAO No. 157", Title: "Gathering, taking, removing or collecting of kapis (Placuna placenta)",
		Date: "17 September 1986", URL: bfarSummaryURL, Checked: viaSummary + secondChecked},
	"fao158": {Ref: "FAO No. 158", Title: "Prohibition on gathering, taking, selling, transporting or possessing for sale molluscs of the genus Triton (Charonia) and Cassis",
		Date: "17 September (year printed as 1886; read as 1986)", URL: bfarSummaryURL, Checked: viaSummary + secondChecked},
	"fao168": {Ref: "FAO No. 168", Title: "Gathering, culture and exportation of shelled molluscs",
		Date: "22 May 1990", URL: bfarSummaryURL, Checked: viaSummary + secondChecked},
	"fao168-2": {Ref: "FAO No. 168-2", Title: "Suspension of FAO No. 168-1 (which had allowed export of Tridacna crocea)",
		Date: "4 April 1996", URL: bfarSummaryURL, Checked: viaSummary + secondChecked},
	"fao208": {Ref: "FAO No. 208", Title: "Conservation of rare, threatened and endangered fishery species",
		Date: "16 June 2001", URL: bfarSummaryURL, Checked: viaSummary + "This tool does not hold the species list in this order."},
	"fao233-1": {Ref: "FAO No. 233-1", Title: "Export Commodity Clearance (ECC): class and requirements for aquatic wildlife",
		Date: "7 October 2011", URL: bfarSummaryURL, Checked: viaSummary + notSecond},
	"ecc-form": {Ref: "BFAR form FN-FCS-016, issue 02", Title: "Application Form for Export Commodity Clearance (section F, requirements submitted)",
		Date: "effective 23 October 2024", URL: "https://www.bfar.da.gov.ph/wp-content/uploads/2024/10/FN-FCS-016-ECC-Application-Form-issue02.pdf", Checked: notSecond},
	"eccas": {Ref: "BFAR Export Commodity Clearance Application System (ECCAS)", Title: "Online ECC application and pre-shipment inspection",
		Date: "launched 4 December 2026", URL: "https://www.gmanetwork.com/news/money/economy/1012133/bfar-launches-digital-export-clearance-system/story/", Checked: secondChecked + " No public portal address was found: ask BFAR for the way in."},
	"cites-cop20": {Ref: "CITES Appendices I, II and III after CoP20", Title: "New appendices in force",
		Date: "5 March 2026", URL: "https://ittcnet.org/insights/cites-cop20-amendments-permit-requirements-2026/", Checked: secondChecked + " The CITES site itself could not be read by this tool's builder; the appendix for each species is yours to record."},
}

// Kind says what a species entry does to a material.
type Kind string

const (
	// KindStop: the material cannot be exported, whatever paperwork exists.
	KindStop Kind = "stop"
	// KindStopIfWild: cannot be exported from the wild; cultured stock needs
	// a CITES record and BFAR's word.
	KindStopIfWild Kind = "stop-if-wild"
	// KindSize: a minimum size applies to the shell.
	KindSize Kind = "size"
	// KindAskBFAR: the source is unclear enough that only BFAR can say.
	KindAskBFAR Kind = "ask-bfar"
)

// SizeMin is one minimum, on one way of measuring.
type SizeMin struct {
	Basis       string `json:"basis"`       // "diameter", "outside", "inside", "as measured"
	MinTenthsMM int64  `json:"minTenthsMM"` // in tenths of a millimetre
	Printed     string `json:"printed"`     // the figure as the source prints it
}

// Species is one entry of the rule book.
type Species struct {
	Key        string    `json:"key"`
	Scientific string    `json:"scientific"`
	Common     string    `json:"common"`
	Aliases    []string  `json:"aliases"` // other names a maker might type; matched without case, spaces or punctuation
	Mollusc    bool      `json:"mollusc"`
	Kind       Kind      `json:"kind"`
	Sizes      []SizeMin `json:"sizes,omitempty"`
	Rule       string    `json:"rule"`    // the rule, in one plain sentence
	Sources    []string  `json:"sources"` // keys into Sources
	Note       string    `json:"note,omitempty"`
}

// SpeciesTable is every species this tool knows. A name that matches none of
// these is "not in this tool's data", never "allowed".
var SpeciesTable = []Species{
	{Key: "placuna-placenta", Scientific: "Placuna placenta", Common: "Capiz (kapis, windowpane oyster)",
		Aliases: []string{"capiz", "kapis", "capiz shell", "kapis shell", "windowpane oyster", "window pane oyster", "windowpane shell", "placuna"},
		Mollusc: true, Kind: KindSize,
		Sizes:   []SizeMin{{Basis: "diameter", MinTenthsMM: 800, Printed: "80mm diameter"}},
		Rule:    "Gathering kapis below 80 mm diameter is prohibited, and a permit from the BFAR Director is needed to gather it. The size is that of the whole shell before it was cut.",
		Sources: []string{"fao157", "ra10654-s110"}},
	{Key: "pinctada-maxima", Scientific: "Pinctada maxima", Common: "Gold-lip mother-of-pearl (gold-lip pearl oyster)",
		Aliases: []string{"gold lip", "goldlip", "gold lip mother of pearl", "gold lip mop", "gold lip pearl oyster", "golden lip", "south sea pearl oyster", "mop gold lip"},
		Mollusc: true, Kind: KindSize,
		Sizes:   []SizeMin{{Basis: "outside", MinTenthsMM: 1900, Printed: "19 cm outside measurement"}, {Basis: "inside", MinTenthsMM: 1400, Printed: "14 cm inside measurement"}},
		Rule:    "Gold-lip mother-of-pearl shell may not be taken below 19 cm outside or 14 cm inside measurement. A loose pearl is not a shell: the size applies to shell and mother-of-pearl, not to the pearl.",
		Sources: []string{"fao11", "ra10654-s110"}},
	{Key: "pinctada-margaritifera", Scientific: "Pinctada margaritifera", Common: "Black-lip mother-of-pearl (black-lip pearl oyster)",
		Aliases: []string{"black lip", "blacklip", "black lip mother of pearl", "black lip mop", "black lip pearl oyster", "mop black lip"},
		Mollusc: true, Kind: KindSize,
		Sizes:   []SizeMin{{Basis: "outside", MinTenthsMM: 1100, Printed: "11cm outside"}, {Basis: "inside", MinTenthsMM: 900, Printed: "9cm inside"}},
		Rule:    "Black-lip mother-of-pearl shell may not be taken below 11 cm outside or 9 cm inside measurement. The size applies to shell and mother-of-pearl, not to a loose pearl.",
		Sources: []string{"fao11", "ra10654-s110"}},
	{Key: "trochus-niloticus", Scientific: "Trochus niloticus (also Rochia nilotica)", Common: "Smooth top shell (trochus)",
		Aliases: []string{"trochus niloticus", "rochia nilotica", "smooth top shell", "smooth topshell"},
		Mollusc: true, Kind: KindAskBFAR,
		Rule:    "FAO No. 11 sets a minimum size, which BFAR's summary prints as 80 cm. No top shell is that large, so the figure is almost certainly misprinted. This tool will not guess the right one: get the minimum from BFAR and record their reference.",
		Sources: []string{"fao11", "ra10654-s110"}},
	{Key: "trochus-maximus", Scientific: "Trochus maximus (also Tectus maximus)", Common: "Rough top shell",
		Aliases: []string{"trochus maximus", "tectus maximus", "rough top shell", "rough topshell"},
		Mollusc: true, Kind: KindSize,
		Sizes:   []SizeMin{{Basis: "diameter", MinTenthsMM: 750, Printed: "7 1/2 cm diameter"}},
		Rule:    "Rough top shell may not be taken below 7.5 cm diameter.",
		Sources: []string{"fao11", "ra10654-s110"}},
	{Key: "trochus-noduliferus", Scientific: "Trochus noduliferus", Common: "Hirose top shell",
		Aliases: []string{"trochus noduliferus", "hirose"},
		Mollusc: true, Kind: KindSize,
		Sizes:   []SizeMin{{Basis: "as measured", MinTenthsMM: 500, Printed: "5cm"}},
		Rule:    "Hirose top shell may not be taken below 5 cm. The summary does not say which dimension: record the largest dimension and confirm the method with BFAR.",
		Sources: []string{"fao11", "ra10654-s110"}},
	{Key: "turbo-marmoratus", Scientific: "Turbo marmoratus", Common: "Green snail (green turban shell)",
		Aliases: []string{"turbo marmoratus", "green snail", "green snail shell", "green turban", "green turban shell"},
		Mollusc: true, Kind: KindSize,
		Sizes:   []SizeMin{{Basis: "as measured", MinTenthsMM: 900, Printed: "9cm"}},
		Rule:    "Green snail shell may not be taken below 9 cm. The summary does not say which dimension: record the largest dimension and confirm the method with BFAR.",
		Sources: []string{"fao11", "ra10654-s110"}},
	{Key: "charonia", Scientific: "Charonia spp. (genus Triton / Charonia)", Common: "Triton shell (triton's trumpet)",
		Aliases: []string{"charonia tritonis", "charonia", "triton", "tritons trumpet", "triton trumpet", "triton shell", "giant triton"},
		Mollusc: true, Kind: KindStop,
		Rule:    "Molluscs of the genus Triton (Charonia) may not be gathered, traded, transported or possessed for sale, except under a special permit for research or education.",
		Sources: []string{"fao158"}},
	{Key: "cassis", Scientific: "Cassis spp.", Common: "Helmet shell",
		Aliases: []string{"cassis cornuta", "cassis", "helmet shell", "horned helmet", "helmet"},
		Mollusc: true, Kind: KindStop,
		Rule:    "Molluscs of the genus Cassis may not be gathered, traded, transported or possessed for sale, except under a special permit for research or education.",
		Sources: []string{"fao158"},
		Note:    "FAO No. 158 names the genus Cassis. A shell of another genus sold as a 'helmet' (for example Cypraecassis) is a different species: type its scientific name."},
	{Key: "tridacna-gigas", Scientific: "Tridacna gigas", Common: "Giant clam (taklobo)",
		Aliases: []string{"tridacna gigas", "taklobo", "true giant clam"},
		Mollusc: true, Kind: KindStopIfWild,
		Rule:    "Wild Tridacna gigas may not be exported. Molluscs listed in CITES may be exported only if cultured.",
		Sources: []string{"fao168", "ra10654-s102"}},
	{Key: "tridacna-derasa", Scientific: "Tridacna derasa", Common: "Smooth giant clam",
		Aliases: []string{"tridacna derasa", "smooth giant clam"},
		Mollusc: true, Kind: KindStopIfWild,
		Rule:    "Wild Tridacna derasa may not be exported. Molluscs listed in CITES may be exported only if cultured.",
		Sources: []string{"fao168", "ra10654-s102"}},
	{Key: "hippopus-porcellanus", Scientific: "Hippopus porcellanus", Common: "China clam",
		Aliases: []string{"hippopus porcellanus", "china clam"},
		Mollusc: true, Kind: KindStopIfWild,
		Rule:    "Wild Hippopus porcellanus may not be exported. Molluscs listed in CITES may be exported only if cultured.",
		Sources: []string{"fao168", "ra10654-s102"}},
	{Key: "tridacna-crocea", Scientific: "Tridacna crocea", Common: "Crocus (boring) giant clam",
		Aliases: []string{"tridacna crocea", "crocus clam", "boring clam", "crocea"},
		Mollusc: true, Kind: KindStop,
		Rule:    "FAO No. 168-1 had allowed export of Tridacna crocea and its derivatives; FAO No. 168-2 suspended it in 1996. Treat it as not exportable unless BFAR tells you otherwise in writing.",
		Sources: []string{"fao168-2", "fao168"}},
	{Key: "tridacnidae", Scientific: "Tridacnidae (other giant clams: Tridacna squamosa, Tridacna maxima, Hippopus hippopus and others)", Common: "Giant clam, other species",
		Aliases: []string{"giant clam", "giant clams", "tridacna", "tridacnidae", "tridacna squamosa", "tridacna maxima", "hippopus hippopus", "hippopus", "fluted giant clam", "small giant clam", "horse hoof clam", "bear paw clam"},
		Mollusc: true, Kind: KindStopIfWild,
		Rule:    "Wild giant clams may not be exported. FAO No. 168 lets a CITES-listed mollusc be exported only if it has been cultured.",
		Sources: []string{"fao168", "ra10654-s102"}},
	{Key: "coral", Scientific: "Corals: ordinary, semi-precious and precious (including black, red and pink coral)", Common: "Coral, raw or worked",
		Aliases: []string{"coral", "corals", "black coral", "red coral", "pink coral", "precious coral", "semi precious coral", "coral stone", "dead coral", "coral rubble", "antipatharia", "scleractinia", "corallium", "sea fan", "gorgonian"},
		Kind:    KindStop,
		Rule:    "It is unlawful to gather, possess, commercially transport, sell or export corals, raw or processed, except for scientific or research purposes. The administrative fine is 8 times the value of the corals or PHP 500,000 to PHP 10,000,000, whichever is higher.",
		Sources: []string{"ra10654-s96"},
		Note:    "Sea fans and other gorgonians are included here as corals. If your material is something else, type its scientific name."},
}

// stopWords are single words that, wherever they appear in a typed name,
// send it to a hard-stop entry even if the rest of the name is unknown:
// "carved coral bead", "small triton", "helmet pendant".
var stopWords = map[string]string{
	"coral": "coral", "corals": "coral", "corallium": "coral", "antipatharia": "coral", "scleractinia": "coral",
	"triton": "charonia", "tritons": "charonia", "charonia": "charonia",
	"cassis": "cassis", "helmet": "cassis",
	"taklobo": "tridacna-gigas", "tridacna": "tridacnidae", "hippopus": "tridacnidae", "tridacnidae": "tridacnidae",
}

// Ambiguous names cover more than one species with different rules. They
// never resolve on their own: the maker has to choose.
var Ambiguous = map[string][]string{
	"motherofpearl": {"pinctada-maxima", "pinctada-margaritifera", "trochus-niloticus", "turbo-marmoratus"},
	"mop":           {"pinctada-maxima", "pinctada-margaritifera"},
	"pearl":         {"pinctada-maxima", "pinctada-margaritifera"},
	"pearls":        {"pinctada-maxima", "pinctada-margaritifera"},
	"pearloyster":   {"pinctada-maxima", "pinctada-margaritifera"},
	"pearlshell":    {"pinctada-maxima", "pinctada-margaritifera"},
	"pinctada":      {"pinctada-maxima", "pinctada-margaritifera"},
	"topshell":      {"trochus-niloticus", "trochus-maximus", "trochus-noduliferus"},
	"trochus":       {"trochus-niloticus", "trochus-maximus", "trochus-noduliferus"},
	"clam":          {"tridacna-gigas", "tridacna-derasa", "hippopus-porcellanus", "tridacna-crocea", "tridacnidae"},
	"turbo":         {"turbo-marmoratus"},
	"oyster":        {"placuna-placenta", "pinctada-maxima", "pinctada-margaritifera"},
}

// SpeciesByKey finds an entry.
func SpeciesByKey(key string) (Species, bool) {
	for _, s := range SpeciesTable {
		if s.Key == key {
			return s, true
		}
	}
	return Species{}, false
}
