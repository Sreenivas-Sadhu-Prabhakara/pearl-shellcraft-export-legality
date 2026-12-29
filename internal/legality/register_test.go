package legality

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)

const today = "2026-12-29"

// readyRegister builds a capiz-lamp shipment with every paper recorded.
func readyRegister(t *testing.T) (*Register, Shipment, Product) {
	t.Helper()
	r := New()
	r.Settings = Settings{ExporterName: "Test Exporter", Company: "Test Co.", Address: "Somewhere"}
	p, _, err := r.PutProduct(Product{Name: "Capiz lamp", Materials: []Material{{SpeciesKey: "placuna-placenta", Part: "shell", Source: "wild",
		SizeEvidence: "supplier-declared", Sizes: map[string]int64{"diameter": 850}}}}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.PutCITES(notListed("placuna-placenta"), today); err != nil {
		t.Fatal(err)
	}
	s, err := r.PutShipment(Shipment{Ref: "INV-1", Buyer: "B", Destination: "Japan", LoadingDate: "2027-01-10",
		Lines: []Line{{ProductID: p.ID, Pieces: 40, NetGrams: 12500, FOBCents: 120000}}}, t0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range r.Evaluate(s, today).Documents {
		e := Evidence{Status: "provided", Reference: "REF-" + d.Item.Key, Date: "2026-12-20"}
		if d.Item.NeedsSource {
			e.Supplier, e.Origin = "Supplier", "Roxas City"
		}
		if d.Item.Conditional {
			e = Evidence{Status: "not-needed", Reason: "BFAR regional office said so on 2026-12-20"}
		}
		if err := r.PutEvidence(s.ID, d.Item.Key, e, today, t0); err != nil {
			t.Fatalf("%s: %v", d.Item.Key, err)
		}
	}
	s, _ = r.Shipment(s.ID)
	return r, s, p
}

func TestEvidenceCannotBeEmptyTicks(t *testing.T) {
	r, s, _ := readyRegister(t)
	if err := r.PutEvidence(s.ID, "ecc", Evidence{Status: "provided", Date: "2026-12-20"}, today, t0); err == nil {
		t.Error("a paper ticked with no reference was accepted")
	}
	if err := r.PutEvidence(s.ID, "ecc", Evidence{Status: "not-needed", Reason: "busy"}, today, t0); err == nil {
		t.Error("the ECC was marked not needed")
	}
	if err := r.PutEvidence(s.ID, "health-certificate", Evidence{Status: "not-needed"}, today, t0); err == nil {
		t.Error("a conditional paper was marked not needed with no reason")
	}
	if err := r.PutEvidence(s.ID, "source:placuna-placenta", Evidence{Status: "provided", Reference: "OR 551", Date: "2026-12-20"}, today, t0); err == nil {
		t.Error("a proof of source with no supplier or origin was accepted")
	}
	if err := r.PutEvidence(s.ID, "ecc", Evidence{Status: "provided", Reference: "x", Date: "2027-02-01"}, today, t0); err == nil {
		t.Error("a document dated after today was accepted")
	}
	if err := r.PutEvidence(s.ID, "cites-permit", Evidence{Status: "provided", Reference: "x", Date: today}, today, t0); err == nil {
		t.Error("evidence for a paper outside this shipment's set was accepted")
	}
}

func TestReadyOnlyWhenEverythingIsHeld(t *testing.T) {
	r, s, _ := readyRegister(t)
	ev := r.Evaluate(s, today)
	if !ev.Ready {
		t.Fatalf("a fully recorded shipment is not ready: stops %v blockers %v", ev.Stops, ev.Blockers)
	}
	if ev.Totals.Pieces != 40 || ev.Totals.NetGrams != 12500 || ev.Totals.FOBCents != 120000 {
		t.Errorf("totals %+v", ev.Totals)
	}
	// Removing one paper must make it not ready again, naming the paper.
	if err := r.PutEvidence(s.ID, "packing-list", Evidence{}, today, t0); err != nil {
		t.Fatal(err)
	}
	s, _ = r.Shipment(s.ID)
	ev = r.Evaluate(s, today)
	if ev.Ready || !strings.Contains(strings.Join(ev.Blockers, "|"), "Packing list") {
		t.Errorf("a missing packing list did not block: %v", ev.Blockers)
	}
	if _, err := r.Seal(s.ID, "", today, t0); err == nil {
		t.Error("a shipment with an open item was sealed")
	}
}

func TestStoppedMaterialBlocksSealing(t *testing.T) {
	r, s, p := readyRegister(t)
	p.Materials = append(p.Materials, Material{Name: "coral inlay", Part: "shell", Source: "wild"})
	if _, _, err := r.PutProduct(p, t0); err != nil {
		t.Fatal(err)
	}
	ev := r.Evaluate(s, today)
	if ev.Ready || len(ev.Stops) == 0 {
		t.Fatalf("coral in a product did not stop the shipment")
	}
	if _, err := r.Seal(s.ID, "", today, t0); err == nil {
		t.Error("a shipment with coral was sealed")
	}
}

func TestEUDestinationAddsCatchCertificate(t *testing.T) {
	r, s, _ := readyRegister(t)
	s.Destination = " germany "
	s, _ = r.PutShipment(s, t0)
	ev := r.Evaluate(s, today)
	found := false
	for _, d := range ev.Documents {
		found = found || (d.Item.Key == "catch-certificate" && d.Item.Conditional && !d.Done)
	}
	if !found || ev.Ready {
		t.Error("an EU destination with wild material must add an open catch-certificate line")
	}
}

func TestSealSnapshotsAndProductEditsAreNamed(t *testing.T) {
	r, s, p := readyRegister(t)
	e, err := r.Seal(s.ID, "", today, t0)
	if err != nil {
		t.Fatal(err)
	}
	before := string(e.Body)
	// Relax the size afterwards: the sealed record must not move, and the
	// edit must name the shipment that recorded the old value.
	p.Materials[0].Sizes = map[string]int64{"diameter": 990}
	_, affected, err := r.PutProduct(p, t0)
	if err != nil {
		t.Fatal(err)
	}
	if len(affected) != 1 || !strings.Contains(affected[0], "INV-1") {
		t.Errorf("editing a sealed product did not name the sealed shipment: %v", affected)
	}
	if string(r.Log[0].Body) != before || !strings.Contains(before, `"sizesTenthsMM":{"diameter":850}`) {
		t.Error("the sealed body changed or did not hold the size it was sealed with")
	}
	// CITES re-recorded later must not alter the snapshot either.
	c := notListed("placuna-placenta")
	c.Appendix = "II"
	if _, err := r.PutCITES(c, today); err != nil {
		t.Fatal(err)
	}
	if string(r.Log[0].Body) != before {
		t.Error("a later CITES record rewrote a sealed entry")
	}
}

func TestCorrectionSupersedesAndNeedsReason(t *testing.T) {
	r, s, _ := readyRegister(t)
	if _, err := r.Seal(s.ID, "", today, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Seal(s.ID, "", today, t0); err == nil {
		t.Error("a second seal with no reason was accepted")
	}
	e2, err := r.Seal(s.ID, "pieces corrected", today, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if e2.Supersedes != 1 || r.Current()["inv1"].Seq != 2 || r.SupersededBy()[1] != 2 {
		t.Errorf("correction did not supersede: %+v", e2)
	}
	if len(r.Log) != 2 {
		t.Error("the original entry was not kept")
	}
}

func TestCurrentDoesNotDependOnReadOrder(t *testing.T) {
	r, s, p := readyRegister(t)
	if _, err := r.Seal(s.ID, "", today, t0); err != nil {
		t.Fatal(err)
	}
	s2, _ := r.PutShipment(Shipment{Ref: "INV-2", Buyer: "B", Destination: "Japan", LoadingDate: "2027-01-12",
		Lines: []Line{{ProductID: p.ID, Pieces: 5}}}, t0)
	for k, e := range s.Evidence {
		if err := r.PutEvidence(s2.ID, k, e, today, t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Seal(s2.ID, "", today, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Seal(s.ID, "buyer name corrected late", today, t0); err != nil { // correction of #1 recorded after #2
		t.Fatal(err)
	}
	want := r.Current()
	reversed := &Register{Log: []Entry{r.Log[2], r.Log[1], r.Log[0]}}
	got := reversed.Current()
	if len(got) != 2 || got["inv1"].Seq != want["inv1"].Seq || got["inv2"].Seq != want["inv2"].Seq || want["inv1"].Seq != 3 {
		t.Errorf("current records depend on order: in order %v, reversed %v", seqs(want), seqs(got))
	}
}

func seqs(m map[string]Entry) map[string]int {
	out := map[string]int{}
	for k, e := range m {
		out[k] = e.Seq
	}
	return out
}

func TestChainBreaksAtTheChangedEntry(t *testing.T) {
	r, s, _ := readyRegister(t)
	for _, reason := range []string{"", "fix 1", "fix 2"} {
		if _, err := r.Seal(s.ID, reason, today, t0); err != nil {
			t.Fatal(err)
		}
	}
	if v := r.Verify(); !v.OK || v.Entries != 3 {
		t.Fatalf("a fresh chain does not verify: %+v", v)
	}
	// Survive the file round trip, indented as the store writes it.
	raw, _ := json.MarshalIndent(r, "", "  ")
	loaded := New()
	if err := json.Unmarshal(raw, loaded); err != nil {
		t.Fatal(err)
	}
	if v := loaded.Verify(); !v.OK {
		t.Fatalf("the chain broke on a save and reload: %+v", v)
	}
	// Change one size inside entry 2's serialised body.
	tampered := strings.Replace(string(raw), `"diameter": 850`, `"diameter": 990`, -1)
	bad := New()
	if err := json.Unmarshal([]byte(tampered), bad); err != nil {
		t.Fatal(err)
	}
	// Restore entry 1, so the first changed entry is 2.
	bad.Log[0] = loaded.Log[0]
	v := bad.Verify()
	if v.OK || v.BadSeq != 2 {
		t.Fatalf("tampering with entry 2 was reported as %+v", v)
	}
	if _, err := bad.Seal(s.ID, "more", today, t0); err == nil {
		t.Error("sealing onto a broken chain was allowed")
	}
	unknown := New()
	_ = json.Unmarshal(raw, unknown)
	unknown.Log[0].Version = "pscl-entry-v9"
	if v := unknown.Verify(); v.OK || v.BadSeq != 1 {
		t.Errorf("an unknown entry version verified: %+v", v)
	}
	dropped := New()
	_ = json.Unmarshal(raw, dropped)
	dropped.Log = append(dropped.Log[:1], dropped.Log[2:]...)
	if v := dropped.Verify(); v.OK || v.BadSeq != 2 {
		t.Errorf("a removed entry was reported as %+v", v)
	}
}

func TestShipmentAndProductValidation(t *testing.T) {
	r, s, p := readyRegister(t)
	if _, err := r.PutShipment(Shipment{Ref: "inv 1"}, t0); err == nil {
		t.Error("'inv 1' duplicates 'INV-1' once spaces and punctuation are ignored")
	}
	if _, err := r.PutShipment(Shipment{Ref: "X", Lines: []Line{{ProductID: p.ID, Pieces: 0}}}, t0); err == nil {
		t.Error("a line with no pieces was accepted")
	}
	if _, _, err := r.PutProduct(Product{Name: "capiz LAMP", Materials: p.Materials}, t0); err == nil {
		t.Error("a product name typed two ways became two products")
	}
	if err := r.DeleteProduct(p.ID); err == nil {
		t.Error("a product on a draft shipment was deleted")
	}
	_ = s
}

// Review, 29 Dec 2026: every other date in the tool is refused when it is after
// today; BFAR's answer was not.
func TestBFARAnswerCannotBeDatedAfterToday(t *testing.T) {
	r := New()
	m := Material{Name: "abalone", Part: "shell", Source: "wild", BFARRef: "BFAR-1", BFARDate: "2031-01-01"}
	if _, _, err := r.PutProduct(Product{Name: "Abalone pendant", Materials: []Material{m}}, t0); err == nil || !strings.Contains(err.Error(), "after today") {
		t.Fatalf("a BFAR answer dated 2031 was accepted: %v", err)
	}
	m.BFARDate = today
	if _, _, err := r.PutProduct(Product{Name: "Abalone pendant", Materials: []Material{m}}, t0); err != nil {
		t.Fatalf("a BFAR answer dated today was refused: %v", err)
	}
}
