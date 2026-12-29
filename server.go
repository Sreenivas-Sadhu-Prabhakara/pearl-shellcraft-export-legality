package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sreenivas-sadhu-prabhakara/pearl-shellcraft-export-legality/internal/legality"
)

// maxBodyBytes caps every request body; the interface never sends anything large.
const maxBodyBytes = 1 << 20

// Server wires the local web interface and the JSON API over one Store. The
// interface is served from the binary and talks to /api on the same loopback
// address; nothing goes anywhere else.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
	now   func() time.Time
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux(), now: time.Now}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("POST /api/check", s.handleCheck)
	s.mux.HandleFunc("GET /api/evaluate", s.handleEvaluate)
	s.mux.HandleFunc("GET /api/entry", s.handleEntry)
	s.mux.HandleFunc("GET /api/verify", s.handleVerify)
	s.mux.HandleFunc("PUT /api/settings", s.handleSettings)
	s.mux.HandleFunc("PUT /api/product", s.handlePutProduct)
	s.mux.HandleFunc("DELETE /api/product", s.handleDeleteProduct)
	s.mux.HandleFunc("PUT /api/cites", s.handlePutCITES)
	s.mux.HandleFunc("PUT /api/shipment", s.handlePutShipment)
	s.mux.HandleFunc("DELETE /api/shipment", s.handleDeleteShipment)
	s.mux.HandleFunc("PUT /api/evidence", s.handlePutEvidence)
	s.mux.HandleFunc("POST /api/seal", s.handleSeal)
}

func (s *Server) today() string { return s.now().Format(legality.DateLayout) }

// ---------- inputs: numbers arrive as the text the person typed ----------

type materialInput struct {
	SpeciesKey   string            `json:"speciesKey"`
	Name         string            `json:"name"`
	Part         string            `json:"part"`
	Source       string            `json:"source"`
	Sizes        map[string]string `json:"sizes"` // basis -> millimetres as typed
	SizeEvidence string            `json:"sizeEvidence"`
	BFARRef      string            `json:"bfarRef"`
	BFARDate     string            `json:"bfarDate"`
}

func (in materialInput) material() (legality.Material, error) {
	m := legality.Material{SpeciesKey: strings.TrimSpace(in.SpeciesKey), Name: in.Name, Part: in.Part, Source: in.Source,
		SizeEvidence: in.SizeEvidence, BFARRef: in.BFARRef, BFARDate: in.BFARDate}
	for basis, raw := range in.Sizes {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		v, err := legality.ParseScaled(raw, 1)
		if err != nil {
			return m, fmt.Errorf("the %s size: %w", basis, err)
		}
		if m.Sizes == nil {
			m.Sizes = map[string]int64{}
		}
		m.Sizes[basis] = v
	}
	return m, nil
}

type lineInput struct {
	ProductID string `json:"productId"`
	Pieces    string `json:"pieces"`
	NetKg     string `json:"netKg"`
	FOBUSD    string `json:"fobUSD"`
}

func optional(raw string, places int, what string) (int64, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	v, err := legality.ParseScaled(raw, places)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", what, err)
	}
	return v, nil
}

// ---------- reads ----------

type shipmentSummary struct {
	Shipment         legality.Shipment `json:"shipment"`
	Ready            bool              `json:"ready"`
	Stops            int               `json:"stops"`
	Open             int               `json:"open"`
	SealedSeq        int               `json:"sealedSeq"`
	ChangedSinceSeal bool              `json:"changedSinceSeal"`
}

type logRow struct {
	Seq          int    `json:"seq"`
	RecordedAt   string `json:"recordedAt"`
	Ref          string `json:"ref"`
	Supersedes   int    `json:"supersedes,omitempty"`
	SupersededBy int    `json:"supersededBy,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Hash         string `json:"hash"`
}

type stateResponse struct {
	Today          string                           `json:"today"`
	DataFile       string                           `json:"dataFile"`
	RulesAsOf      string                           `json:"rulesAsOf"`
	CITESListFloor string                           `json:"citesListFloor"`
	Settings       legality.Settings                `json:"settings"`
	Species        []legality.Species               `json:"species"`
	Sources        map[string]legality.Source       `json:"sources"`
	Products       []legality.Product               `json:"products"`
	CITES          []legality.CITESRecord           `json:"cites"`
	Shipments      []shipmentSummary                `json:"shipments"`
	Log            []logRow                         `json:"log"`
	Verify         legality.VerifyResult            `json:"verify"`
	ProductChecks  map[string][]legality.Assessment `json:"productChecks"`
}

// sealedView is the part of an evaluation that a later change would alter.
func sealedView(ev legality.Evaluation) string {
	raw, _ := json.Marshal(struct {
		S legality.Shipment
		E legality.Settings
		L []legality.LineView
		D []legality.DocView
	}{ev.Shipment, ev.Exporter, ev.Lines, ev.Documents})
	return string(raw)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	today := s.today()
	out := stateResponse{Today: today, DataFile: s.store.Path(), RulesAsOf: legality.RulesAsOf, CITESListFloor: legality.CITESListFloor,
		Species: legality.SpeciesTable, Sources: legality.Sources, Shipments: []shipmentSummary{}, Log: []logRow{}, ProductChecks: map[string][]legality.Assessment{}}
	s.store.Read(func(reg *legality.Register) {
		out.Settings = reg.Settings
		out.Products = append([]legality.Product{}, reg.Products...)
		out.CITES = append([]legality.CITESRecord{}, reg.CITES...)
		for _, p := range reg.Products {
			for _, m := range p.Materials {
				out.ProductChecks[p.ID] = append(out.ProductChecks[p.ID], legality.Assess(m, reg.CITESLookup))
			}
		}
		current := reg.Current()
		for _, sh := range reg.Shipments {
			ev := reg.Evaluate(sh, today)
			sum := shipmentSummary{Shipment: sh, Ready: ev.Ready, Stops: len(ev.Stops), Open: len(ev.Blockers)}
			if e, ok := current[legality.Normalise(sh.Ref)]; ok {
				sum.SealedSeq = e.Seq
				var sealed legality.Evaluation
				if json.Unmarshal(e.Body, &sealed) == nil {
					sum.ChangedSinceSeal = sealedView(sealed) != sealedView(ev)
				}
			}
			out.Shipments = append(out.Shipments, sum)
		}
		by := reg.SupersededBy()
		for i := len(reg.Log) - 1; i >= 0; i-- {
			e := reg.Log[i]
			out.Log = append(out.Log, logRow{Seq: e.Seq, RecordedAt: e.RecordedAt, Ref: e.Ref, Supersedes: e.Supersedes, SupersededBy: by[e.Seq], Reason: e.Reason, Hash: e.Hash})
		}
		out.Verify = reg.Verify()
	})
	sort.Slice(out.Products, func(i, j int) bool {
		return strings.ToLower(out.Products[i].Name) < strings.ToLower(out.Products[j].Name)
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	var in materialInput
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	m, err := in.material()
	if err == nil {
		err = m.Validate()
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var a legality.Assessment
	s.store.Read(func(reg *legality.Register) { a = legality.Assess(m, reg.CITESLookup) })
	writeJSON(w, http.StatusOK, a)
}

type evaluateResponse struct {
	legality.Evaluation
	SealedSeq        int  `json:"sealedSeq"`
	ChangedSinceSeal bool `json:"changedSinceSeal"`
}

func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	var out evaluateResponse
	found := false
	s.store.Read(func(reg *legality.Register) {
		sh, ok := reg.Shipment(id)
		if !ok {
			return
		}
		found = true
		out.Evaluation = reg.Evaluate(sh, s.today())
		if e, ok := reg.Current()[legality.Normalise(sh.Ref)]; ok {
			out.SealedSeq = e.Seq
			var sealed legality.Evaluation
			if json.Unmarshal(e.Body, &sealed) == nil {
				out.ChangedSinceSeal = sealedView(sealed) != sealedView(out.Evaluation)
			}
		}
	})
	if !found {
		writeError(w, http.StatusNotFound, fmt.Errorf("no shipment with id %q", id))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// entryResponse is a sealed entry and, if a correction replaced it, which one:
// a superseded declaration must never print as if it were current.
type entryResponse struct {
	legality.Entry
	SupersededBy int `json:"supersededBy,omitempty"`
}

func (s *Server) handleEntry(w http.ResponseWriter, r *http.Request) {
	seq, err := strconv.Atoi(r.URL.Query().Get("seq"))
	var out *entryResponse
	s.store.Read(func(reg *legality.Register) {
		if err == nil && seq >= 1 && seq <= len(reg.Log) {
			out = &entryResponse{Entry: reg.Log[seq-1], SupersededBy: reg.SupersededBy()[seq]}
		}
	})
	if out == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("no sealed entry %q", r.URL.Query().Get("seq")))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var v legality.VerifyResult
	s.store.Read(func(reg *legality.Register) { v = reg.Verify() })
	writeJSON(w, http.StatusOK, v)
}

// ---------- writes ----------

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	var in legality.Settings
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	in.ExporterName, in.Company, in.Address = strings.TrimSpace(in.ExporterName), strings.TrimSpace(in.Company), strings.TrimSpace(in.Address)
	if err := s.store.Write(func(reg *legality.Register) error { reg.Settings = in; return nil }); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

type productInput struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Materials []materialInput `json:"materials"`
}

func (s *Server) handlePutProduct(w http.ResponseWriter, r *http.Request) {
	var in productInput
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	p := legality.Product{ID: in.ID, Name: in.Name}
	for i, mi := range in.Materials {
		m, err := mi.material()
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("material %d: %w", i+1, err))
			return
		}
		p.Materials = append(p.Materials, m)
	}
	var saved legality.Product
	var affected []string
	if err := s.store.Write(func(reg *legality.Register) error {
		var err error
		saved, affected, err = reg.PutProduct(p, s.now())
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if affected == nil {
		affected = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"product": saved, "sealedWithOldValues": affected})
}

func (s *Server) handleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if err := s.store.Write(func(reg *legality.Register) error { return reg.DeleteProduct(id) }); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

func (s *Server) handlePutCITES(w http.ResponseWriter, r *http.Request) {
	var in legality.CITESRecord
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var saved legality.CITESRecord
	if err := s.store.Write(func(reg *legality.Register) error {
		var err error
		saved, err = reg.PutCITES(in, s.today())
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

type shipmentInput struct {
	ID              string      `json:"id"`
	Ref             string      `json:"ref"`
	Buyer           string      `json:"buyer"`
	Destination     string      `json:"destination"`
	PortOfLoading   string      `json:"portOfLoading"`
	PortOfDischarge string      `json:"portOfDischarge"`
	LoadingDate     string      `json:"loadingDate"`
	Lines           []lineInput `json:"lines"`
}

func (s *Server) handlePutShipment(w http.ResponseWriter, r *http.Request) {
	var in shipmentInput
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	sh := legality.Shipment{ID: in.ID, Ref: in.Ref, Buyer: in.Buyer, Destination: in.Destination, PortOfLoading: in.PortOfLoading,
		PortOfDischarge: in.PortOfDischarge, LoadingDate: strings.TrimSpace(in.LoadingDate), Lines: []legality.Line{}}
	for i, li := range in.Lines {
		var l legality.Line
		var err error
		l.ProductID = li.ProductID
		if l.Pieces, err = legality.ParseScaled(li.Pieces, 0); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("line %d, pieces: %w", i+1, err))
			return
		}
		if l.NetGrams, err = optional(li.NetKg, 3, fmt.Sprintf("line %d, net weight in kg", i+1)); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if l.FOBCents, err = optional(li.FOBUSD, 2, fmt.Sprintf("line %d, FOB value in US$", i+1)); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		sh.Lines = append(sh.Lines, l)
	}
	var saved legality.Shipment
	if err := s.store.Write(func(reg *legality.Register) error {
		var err error
		saved, err = reg.PutShipment(sh, s.now())
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteShipment(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if err := s.store.Write(func(reg *legality.Register) error { return reg.DeleteShipment(id) }); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

type evidenceInput struct {
	ShipmentID string `json:"shipmentId"`
	Key        string `json:"key"`
	legality.Evidence
}

func (s *Server) handlePutEvidence(w http.ResponseWriter, r *http.Request) {
	var in evidenceInput
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(reg *legality.Register) error {
		return reg.PutEvidence(in.ShipmentID, in.Key, in.Evidence, s.today(), s.now())
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"saved": in.Key})
}

type sealInput struct {
	ShipmentID string `json:"shipmentId"`
	Reason     string `json:"reason"`
}

func (s *Server) handleSeal(w http.ResponseWriter, r *http.Request) {
	var in sealInput
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var e legality.Entry
	if err := s.store.Write(func(reg *legality.Register) error {
		var err error
		e, err = reg.Seal(in.ShipmentID, in.Reason, s.today(), s.now())
		return err
	}); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"seq": e.Seq, "hash": e.Hash, "supersedes": e.Supersedes})
}

// ---------- plumbing ----------

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
