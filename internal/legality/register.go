package legality

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// Settings are the exporter's own details, printed on the declaration.
type Settings struct {
	ExporterName string `json:"exporterName"`
	Company      string `json:"company"`
	Address      string `json:"address"`
}

// Product is one thing the maker sells, and the shell and pearl in it.
type Product struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Materials []Material `json:"materials"`
	UpdatedAt string     `json:"updatedAt"`
}

// Line is one product in a shipment. Weight is in grams and value in US
// cents, the units the ECC application form asks for (kg/pcs, FOB US$).
type Line struct {
	ProductID string `json:"productId"`
	Pieces    int64  `json:"pieces"`
	NetGrams  int64  `json:"netGrams"`
	FOBCents  int64  `json:"fobCents"`
}

// Evidence is what was recorded against one paper in the document set.
type Evidence struct {
	Status     string `json:"status"` // "provided" or "not-needed"
	Reference  string `json:"reference,omitempty"`
	Supplier   string `json:"supplier,omitempty"`
	Origin     string `json:"origin,omitempty"`
	Date       string `json:"date,omitempty"`
	Reason     string `json:"reason,omitempty"`
	RecordedAt string `json:"recordedAt"`
}

// Shipment is a draft: editable until it is sealed, and still editable
// afterwards — but the sealed record does not change; only a correction,
// sealed as a new entry, does.
type Shipment struct {
	ID              string              `json:"id"`
	Ref             string              `json:"ref"`
	Buyer           string              `json:"buyer"`
	Destination     string              `json:"destination"` // country
	PortOfLoading   string              `json:"portOfLoading"`
	PortOfDischarge string              `json:"portOfDischarge"`
	LoadingDate     string              `json:"loadingDate"` // as the exporter states it; not the recording time
	Lines           []Line              `json:"lines"`
	Evidence        map[string]Evidence `json:"evidence"`
	UpdatedAt       string              `json:"updatedAt"`
}

// Register is everything the tool keeps.
type Register struct {
	Format    string        `json:"format"`
	Settings  Settings      `json:"settings"`
	Products  []Product     `json:"products"`
	CITES     []CITESRecord `json:"cites"`
	Shipments []Shipment    `json:"shipments"`
	Log       []Entry       `json:"log"`
}

// RegisterFormat tags the data file.
const RegisterFormat = "pscl-register-v1"

// New is an empty register.
func New() *Register { r := &Register{}; r.Normalise(); return r }

// Normalise fills nil collections so the JSON never carries null lists.
func (r *Register) Normalise() {
	if r.Format == "" {
		r.Format = RegisterFormat
	}
	if r.Products == nil {
		r.Products = []Product{}
	}
	if r.CITES == nil {
		r.CITES = []CITESRecord{}
	}
	if r.Shipments == nil {
		r.Shipments = []Shipment{}
	}
	if r.Log == nil {
		r.Log = []Entry{}
	}
	for i := range r.Products {
		if r.Products[i].Materials == nil {
			r.Products[i].Materials = []Material{}
		}
	}
	for i := range r.Shipments {
		if r.Shipments[i].Lines == nil {
			r.Shipments[i].Lines = []Line{}
		}
		if r.Shipments[i].Evidence == nil {
			r.Shipments[i].Evidence = map[string]Evidence{}
		}
	}
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func stamp(now time.Time) string { return now.UTC().Format(time.RFC3339) }

// CITESLookup finds the operator's CITES record for a key.
func (r *Register) CITESLookup(key string) (CITESRecord, bool) {
	for _, c := range r.CITES {
		if c.Key == key {
			return c, true
		}
	}
	return CITESRecord{}, false
}

// PutCITES records or replaces the CITES check for one species. The record a
// sealed shipment relied on is kept inside that shipment's sealed entry, so
// replacing it here does not rewrite history.
func (r *Register) PutCITES(c CITESRecord, today string) (CITESRecord, error) {
	c.Key = strings.TrimSpace(c.Key)
	if err := c.Validate(today); err != nil {
		return c, err
	}
	for i := range r.CITES {
		if r.CITES[i].Key == c.Key {
			r.CITES[i] = c
			return c, nil
		}
	}
	r.CITES = append(r.CITES, c)
	return c, nil
}

// Product finds a product by id.
func (r *Register) Product(id string) (Product, bool) {
	for _, p := range r.Products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

// PutProduct creates (empty id) or replaces a product. It returns the
// references of sealed shipments that recorded this product, whose sealed
// record keeps the old materials: a correction there is the operator's call.
func (r *Register) PutProduct(p Product, now time.Time) (Product, []string, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return p, nil, fmt.Errorf("name the product")
	}
	if len(p.Materials) == 0 {
		return p, nil, fmt.Errorf("add at least one shell or pearl material to %q", p.Name)
	}
	for i := range p.Materials {
		p.Materials[i].Name = strings.TrimSpace(p.Materials[i].Name)
		p.Materials[i].BFARRef = strings.TrimSpace(p.Materials[i].BFARRef)
		if p.Materials[i].BFARRef == "" {
			p.Materials[i].BFARDate = ""
		}
		if err := p.Materials[i].Validate(); err != nil {
			return p, nil, fmt.Errorf("material %d: %w", i+1, err)
		}
		if d, today := p.Materials[i].BFARDate, now.Format(DateLayout); p.Materials[i].BFARRef != "" && d > today {
			return p, nil, fmt.Errorf("material %d: BFAR's answer is dated %s, after today (%s)", i+1, d, today)
		}
	}
	for _, q := range r.Products {
		if q.ID != p.ID && Normalise(q.Name) == Normalise(p.Name) {
			return p, nil, fmt.Errorf("a product called %q is already on the list", q.Name)
		}
	}
	p.UpdatedAt = stamp(now)
	if p.ID == "" {
		p.ID = newID()
		r.Products = append(r.Products, p)
		return p, nil, nil
	}
	for i := range r.Products {
		if r.Products[i].ID == p.ID {
			r.Products[i] = p
			return p, r.sealedUsing(p.ID), nil
		}
	}
	return p, nil, fmt.Errorf("no product with id %q", p.ID)
}

// DeleteProduct removes a product no draft shipment uses.
func (r *Register) DeleteProduct(id string) error {
	for _, s := range r.Shipments {
		for _, l := range s.Lines {
			if l.ProductID == id {
				return fmt.Errorf("shipment %q still lists this product: take it off that shipment first", s.Ref)
			}
		}
	}
	for i, p := range r.Products {
		if p.ID == id {
			r.Products = append(r.Products[:i], r.Products[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no product with id %q", id)
}

// PutShipment creates or replaces a draft's header and lines. Evidence is
// kept: it is changed only through PutEvidence.
func (r *Register) PutShipment(s Shipment, now time.Time) (Shipment, error) {
	s.Ref = strings.TrimSpace(s.Ref)
	if s.Ref == "" {
		return s, fmt.Errorf("give the shipment a reference (your own, for example the invoice number)")
	}
	for _, q := range r.Shipments {
		if q.ID != s.ID && Normalise(q.Ref) == Normalise(s.Ref) {
			return s, fmt.Errorf("shipment %q already exists; references are compared without case, spaces or punctuation", q.Ref)
		}
	}
	if s.LoadingDate != "" {
		if _, err := ParseDate(s.LoadingDate); err != nil {
			return s, fmt.Errorf("loading date: %w", err)
		}
	}
	seen := map[string]bool{}
	for i, l := range s.Lines {
		if _, ok := r.Product(l.ProductID); !ok {
			return s, fmt.Errorf("line %d: choose a product from your list", i+1)
		}
		if seen[l.ProductID] {
			return s, fmt.Errorf("line %d: that product is already on this shipment; change its quantity instead", i+1)
		}
		seen[l.ProductID] = true
		if l.Pieces <= 0 {
			return s, fmt.Errorf("line %d: give the number of pieces", i+1)
		}
		if l.NetGrams < 0 || l.FOBCents < 0 {
			return s, fmt.Errorf("line %d: weight and value cannot be negative", i+1)
		}
	}
	for _, f := range []*string{&s.Buyer, &s.Destination, &s.PortOfLoading, &s.PortOfDischarge} {
		*f = strings.TrimSpace(*f)
	}
	s.UpdatedAt = stamp(now)
	if s.Lines == nil {
		s.Lines = []Line{}
	}
	if s.ID == "" {
		s.ID = newID()
		s.Evidence = map[string]Evidence{}
		r.Shipments = append(r.Shipments, s)
		return s, nil
	}
	for i := range r.Shipments {
		if r.Shipments[i].ID == s.ID {
			s.Evidence = r.Shipments[i].Evidence
			r.Shipments[i] = s
			return s, nil
		}
	}
	return s, fmt.Errorf("no shipment with id %q", s.ID)
}

// DeleteShipment removes a draft. Its sealed entries, if any, stay in the log.
func (r *Register) DeleteShipment(id string) error {
	for i, s := range r.Shipments {
		if s.ID == id {
			r.Shipments = append(r.Shipments[:i], r.Shipments[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no shipment with id %q", id)
}

// Shipment finds a draft.
func (r *Register) Shipment(id string) (Shipment, bool) {
	for _, s := range r.Shipments {
		if s.ID == id {
			return s, true
		}
	}
	return Shipment{}, false
}

// PutEvidence records (or clears, with an empty status) what is held for one
// paper of a shipment's document set. A paper cannot be ticked with nothing
// behind it: "provided" needs a reference, a proof of source needs the
// supplier and origin too, and only a conditional paper may be "not needed",
// and only with a reason.
func (r *Register) PutEvidence(shipmentID, key string, e Evidence, today string, now time.Time) error {
	idx := -1
	for i := range r.Shipments {
		if r.Shipments[i].ID == shipmentID {
			idx = i
		}
	}
	if idx < 0 {
		return fmt.Errorf("no shipment with id %q", shipmentID)
	}
	ev := r.Evaluate(r.Shipments[idx], today)
	var item *DocItem
	for i := range ev.Documents {
		if ev.Documents[i].Item.Key == key {
			item = &ev.Documents[i].Item
		}
	}
	if item == nil {
		return fmt.Errorf("%q is not in this shipment's document set", key)
	}
	for _, f := range []*string{&e.Reference, &e.Supplier, &e.Origin, &e.Reason, &e.Date} {
		*f = strings.TrimSpace(*f)
	}
	switch e.Status {
	case "":
		delete(r.Shipments[idx].Evidence, key)
		return nil
	case "provided":
		if e.Reference == "" {
			return fmt.Errorf("%s: give the document's number or where it is filed — a tick with nothing behind it proves nothing", item.Title)
		}
		if item.NeedsSource && (e.Supplier == "" || e.Origin == "") {
			return fmt.Errorf("%s: name the supplier and where the material was gathered or farmed", item.Title)
		}
		if _, err := ParseDate(e.Date); err != nil {
			return fmt.Errorf("%s: the document's date: %w", item.Title, err)
		}
		if e.Date > today {
			return fmt.Errorf("%s: the document is dated %s, after today (%s)", item.Title, e.Date, today)
		}
		e.Reason = ""
	case "not-needed":
		if !item.Conditional {
			return fmt.Errorf("%s is always needed for this shipment; it cannot be marked not needed", item.Title)
		}
		if e.Reason == "" {
			return fmt.Errorf("%s: say why it is not needed (for example, who at BFAR told you so)", item.Title)
		}
		e.Reference, e.Supplier, e.Origin, e.Date = "", "", "", ""
	default:
		return fmt.Errorf("status %q is not provided or not-needed", e.Status)
	}
	e.RecordedAt = stamp(now)
	r.Shipments[idx].Evidence[key] = e
	return nil
}

// LineView is one line with its product as it stands and its assessments.
type LineView struct {
	Line        Line         `json:"line"`
	ProductName string       `json:"productName"`
	Assessments []Assessment `json:"assessments"`
}

// DocView is one paper of the set and what is held against it.
type DocView struct {
	Item     DocItem   `json:"item"`
	Evidence *Evidence `json:"evidence,omitempty"`
	Done     bool      `json:"done"`
}

// Totals are summed from the lines, never stored.
type Totals struct {
	Pieces   int64 `json:"pieces"`
	NetGrams int64 `json:"netGrams"`
	FOBCents int64 `json:"fobCents"`
}

// Evaluation is everything said about a shipment: per-material verdicts, the
// document set, and why it is not yet ready. It is also the body of a sealed
// entry, so it carries the declaration wording it was sealed with.
type Evaluation struct {
	Shipment         Shipment   `json:"shipment"`
	Exporter         Settings   `json:"exporter"`
	Lines            []LineView `json:"lines"`
	Documents        []DocView  `json:"documents"`
	Totals           Totals     `json:"totals"`
	Stops            []string   `json:"stops"`
	Blockers         []string   `json:"blockers"`
	Ready            bool       `json:"ready"`
	Today            string     `json:"today"`
	RulesAsOf        string     `json:"rulesAsOf"`
	CITESListFloor   string     `json:"citesListFloor"`
	DeclarationTitle string     `json:"declarationTitle"`
	LayoutNote       string     `json:"layoutNote"`
	Statement        string     `json:"statement"`
}

// Evaluate judges a shipment as it stands today.
func (r *Register) Evaluate(s Shipment, today string) Evaluation {
	ev := Evaluation{Shipment: s, Exporter: r.Settings, Lines: []LineView{}, Documents: []DocView{}, Stops: []string{}, Blockers: []string{},
		Today: today, RulesAsOf: RulesAsOf, CITESListFloor: CITESListFloor,
		DeclarationTitle: DeclarationTitle, LayoutNote: DeclarationLayoutNote, Statement: DeclarationStatement}
	block := func(format string, args ...any) { ev.Blockers = append(ev.Blockers, fmt.Sprintf(format, args...)) }

	if strings.TrimSpace(r.Settings.ExporterName) == "" {
		block("The exporter's name is not set (Rules & data tab).")
	}
	if s.Buyer == "" {
		block("Name the buyer.")
	}
	if s.Destination == "" {
		block("Give the country of destination.")
	}
	if s.LoadingDate == "" {
		block("Give the approximate date of loading.")
	}
	if len(s.Lines) == 0 {
		block("Add at least one product to the shipment.")
	}
	var all []Assessment
	for _, l := range s.Lines {
		lv := LineView{Line: l, Assessments: []Assessment{}}
		p, ok := r.Product(l.ProductID)
		if !ok {
			lv.ProductName = "(product removed)"
			block("A line refers to a product that is no longer on your list.")
		} else {
			lv.ProductName = p.Name
			for _, m := range p.Materials {
				a := Assess(m, r.CITESLookup)
				lv.Assessments = append(lv.Assessments, a)
				all = append(all, a)
				for _, f := range a.Findings {
					switch f.Level {
					case LevelStop:
						ev.Stops = append(ev.Stops, p.Name+" — "+a.Label+": "+f.Text)
					case LevelOpen:
						block("%s — %s: %s", p.Name, a.Label, f.Text)
					}
				}
			}
		}
		ev.Totals.Pieces += l.Pieces
		ev.Totals.NetGrams += l.NetGrams
		ev.Totals.FOBCents += l.FOBCents
		ev.Lines = append(ev.Lines, lv)
	}
	for _, d := range BuildDocuments(all, s.Destination) {
		dv := DocView{Item: d}
		if e, ok := s.Evidence[d.Key]; ok {
			e := e
			dv.Evidence = &e
			dv.Done = (e.Status == "provided" && e.Reference != "" && (!d.NeedsSource || (e.Supplier != "" && e.Origin != ""))) ||
				(e.Status == "not-needed" && d.Conditional && e.Reason != "")
		}
		if !dv.Done {
			block("Missing paper: %s.", d.Title)
		}
		ev.Documents = append(ev.Documents, dv)
	}
	ev.Ready = len(ev.Stops) == 0 && len(ev.Blockers) == 0
	return ev
}
