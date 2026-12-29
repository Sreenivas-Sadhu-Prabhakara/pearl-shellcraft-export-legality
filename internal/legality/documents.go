package legality

import (
	"sort"
	"strings"
)

// This file is the one place the document set and the buyer declaration are
// laid out. The document list follows the "Requirements Submitted" boxes of
// BFAR's ECC application form (FN-FCS-016, issue 02, effective 23 October
// 2024) and the regular-ECC requirements of FAO No. 233-1 (2011), plus the
// per-material papers the shell orders call for. The declaration is THIS
// TOOL'S OWN working layout: no prescribed form for it was found.

// DocItem is one paper the shipment needs.
type DocItem struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Why         string   `json:"why"`
	Sources     []string `json:"sources,omitempty"`
	Conditional bool     `json:"conditional"` // may be marked "not needed", with a reason
	NeedsSource bool     `json:"needsSource"` // a proof of legal sourcing: supplier and origin required
	ForMaterial string   `json:"forMaterial,omitempty"`
}

var baseDocs = []DocItem{
	{Key: "ecc", Title: "Export Commodity Clearance (ECC) from BFAR",
		Why:     "The export permit for aquatic wildlife. Apply through BFAR's online Export Commodity Clearance Application System (ECCAS), launched 4 December 2026; BFAR's paper form is FN-FCS-016. Record the application or clearance number.",
		Sources: []string{"fao233-1", "eccas", "ecc-form"}},
	{Key: "proforma-invoice", Title: "Proforma invoice", Why: "Listed in section F of the ECC application form and in FAO No. 233-1.", Sources: []string{"ecc-form", "fao233-1"}},
	{Key: "packing-list", Title: "Packing list", Why: "Listed in section F of the ECC application form.", Sources: []string{"ecc-form"}},
	{Key: "export-declaration", Title: "Export declaration", Why: "Listed in section F of the ECC application form and in FAO No. 233-1.", Sources: []string{"ecc-form", "fao233-1"}},
	{Key: "aux-invoice", Title: "Local transport permit or Auxiliary Invoice",
		Why:     "Listed in section F of the ECC application form. FAO No. 145 requires an Auxiliary Invoice from BFAR before any shell is transported, stating its kind, quantity, value and origin.",
		Sources: []string{"ecc-form", "fao145"}},
	{Key: "pre-shipment-inspection", Title: "Pre-shipment inspection report", Conditional: true,
		Why:     "Listed in section F of the ECC application form; ECCAS handles pre-shipment inspection. Mark it not needed only if BFAR told you no inspection is required for this shipment.",
		Sources: []string{"ecc-form", "eccas"}},
	{Key: "health-certificate", Title: "Health certificate", Conditional: true,
		Why:     "Listed in section F of the ECC application form and for regular ECC in FAO No. 233-1. Whether a worked, non-food shell product needs one is BFAR's to say: ask, and record their answer as the reason if not needed.",
		Sources: []string{"ecc-form", "fao233-1"}},
	{Key: "authorization-letter", Title: "Authorization letter", Conditional: true,
		Why:     "Listed in section F of the ECC application form, for a broker or representative filing on your behalf. Not needed if you file yourself.",
		Sources: []string{"ecc-form"}},
}

var materialDocs = map[string]DocItem{
	"batch-traceability": {Key: "batch-traceability", Title: "Certificate of batch traceability from BFAR fish inspectors",
		Why: "FAO No. 233-1 lists it for the regular ECC for captured (wild-gathered) aquatic wildlife.", Sources: []string{"fao233-1"}},
	"lgu-registration": {Key: "lgu-registration", Title: "LGU certificate of registration (culture operation)",
		Why: "FAO No. 233-1 lists it for the regular ECC for captive-bred, cultured or propagated aquatic wildlife.", Sources: []string{"fao233-1"}},
	"bfar-regional-cert": {Key: "bfar-regional-cert", Title: "BFAR regional office certificate (cultured stock)",
		Why: "FAO No. 233-1 lists it for the regular ECC for captive-bred, cultured or propagated aquatic wildlife.", Sources: []string{"fao233-1"}},
	"pearl-special-permit": {Key: "pearl-special-permit", Title: "Special permit to export farmed pearls",
		Why: "FAO No. 93: a special permit is secured before pearls produced in pearl farms or areas under concession are allowed for export.", Sources: []string{"fao93"}},
	"cites-permit": {Key: "cites-permit", Title: "CITES export permit",
		Why: "Needed for a species you recorded as listed in CITES Appendix II or III. BFAR issues CITES permits for aquatic species; its listed steps include an application with the Auxiliary Invoice and bill of lading or airway bill.", Sources: []string{"ra10654-s102", "fao208"}},
	"catch-certificate": {Key: "catch-certificate", Title: "Catch certificate (EU destination)", Conditional: true,
		Why: "FAO No. 233-1 lists a catch certificate for EU member countries for captured aquatic wildlife. Whether it applies to worked shell is for BFAR or the buyer's importer to confirm: record their answer as the reason if not needed.", Sources: []string{"fao233-1"}},
}

// EU is the European Union's member states, for the catch-certificate line.
// shortcut: a fixed list of the 27 members as of 2026, update if membership changes.
var EU = []string{"Austria", "Belgium", "Bulgaria", "Croatia", "Cyprus", "Czechia", "Czech Republic", "Denmark", "Estonia", "Finland", "France",
	"Germany", "Greece", "Hungary", "Ireland", "Italy", "Latvia", "Lithuania", "Luxembourg", "Malta", "Netherlands", "Poland",
	"Portugal", "Romania", "Slovakia", "Slovenia", "Spain", "Sweden"}

// InEU reports whether a typed country is an EU member, ignoring case and punctuation.
func InEU(country string) bool {
	n := Normalise(country)
	for _, c := range EU {
		if Normalise(c) == n {
			return true
		}
	}
	return false
}

// BuildDocuments returns the document set for a shipment: the base list, then
// what its materials add, then one proof of legal sourcing per species.
func BuildDocuments(assessments []Assessment, destination string) []DocItem {
	out := append([]DocItem(nil), baseDocs...)
	need := map[string]bool{}
	labels := map[string]string{}
	anyWild := false
	for _, a := range assessments {
		for _, k := range a.Needs {
			need[k] = true
			if strings.HasPrefix(k, "source:") {
				labels[k] = a.Label
			}
		}
		anyWild = anyWild || a.Material.Source != "cultured"
	}
	if anyWild && InEU(destination) {
		need["catch-certificate"] = true
	}
	var keys []string
	for k := range need {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if d, ok := materialDocs[k]; ok {
			out = append(out, d)
		}
	}
	for _, k := range keys {
		if !strings.HasPrefix(k, "source:") {
			continue
		}
		label := labels[k]
		why := "Who you bought it from, where it was gathered or farmed, and the paper that shows it: the supplier's receipt, their gathering permit, the Auxiliary Invoice that moved it, or the farm's registration."
		var src []string
		if k == "source:placuna-placenta" {
			why += " Kapis may be gathered only under a permit from the BFAR Director (FAO No. 157): record the supplier's permit."
			src = []string{"fao157"}
		}
		out = append(out, DocItem{Key: k, Title: "Proof of legal source: " + label, Why: why, Sources: src, NeedsSource: true, ForMaterial: label})
	}
	return out
}

// DeclarationTitle and DeclarationLayoutNote are printed on every declaration.
const (
	DeclarationTitle      = "Exporter's declaration of legal sourcing — shell and pearl materials"
	DeclarationLayoutNote = "This declaration is in this tool's own working layout. It is not a form prescribed by BFAR, CITES or any authority, it is not a permit, and it does not replace the Export Commodity Clearance or any CITES permit. Check what your buyer and BFAR require before relying on it."
	DeclarationStatement  = "I declare that, to the best of my knowledge, the shell and pearl materials listed below were obtained from the sources stated, that the size, origin and CITES details recorded for each are true, and that the documents referenced are held by me and are available for inspection. I have checked them against the Philippine Fisheries Code (RA 8550 as amended by RA 10654) and the BFAR orders cited, as summarised in this record."
)
