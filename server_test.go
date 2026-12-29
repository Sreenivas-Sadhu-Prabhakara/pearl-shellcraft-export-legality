package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/sreenivas-sadhu-prabhakara/pearl-shellcraft-export-legality/internal/legality"
)

func newTestServer(t *testing.T, path string) *Server {
	t.Helper()
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>t</title>")}}
	srv := NewServer(store, ui)
	srv.now = func() time.Time { return time.Date(2026, 12, 29, 4, 0, 0, 0, time.Local) }
	return srv
}

func do(t *testing.T, srv *Server, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(method, target, reader))
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body.String(), err)
	}
	return out
}

func must(t *testing.T, rec *httptest.ResponseRecorder, what string) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", what, rec.Code, rec.Body.String())
	}
}

// The whole job once, through the API: a capiz product, a CITES check, a
// shipment, every paper, a seal, a restart, and the record still verifying.
func TestWholeShipmentThroughTheAPI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	srv := newTestServer(t, path)

	must(t, do(t, srv, "PUT", "/api/settings", legality.Settings{ExporterName: "Exporter"}), "settings")

	// A typed decimal comma is refused, not read as 795.
	bad := do(t, srv, "PUT", "/api/product", map[string]any{"name": "Lamp", "materials": []map[string]any{
		{"speciesKey": "placuna-placenta", "part": "shell", "source": "wild", "sizeEvidence": "measured", "sizes": map[string]string{"diameter": "79,5"}}}})
	if bad.Code != http.StatusBadRequest || !strings.Contains(bad.Body.String(), "comma") {
		t.Fatalf("a decimal comma was not refused: %d %s", bad.Code, bad.Body.String())
	}
	// An unknown species key from a tampered form is refused.
	if rec := do(t, srv, "PUT", "/api/product", map[string]any{"name": "Lamp", "materials": []map[string]any{
		{"speciesKey": "— choose —", "part": "shell", "source": "wild"}}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("an unknown species key was accepted: %d", rec.Code)
	}

	rec := do(t, srv, "PUT", "/api/product", map[string]any{"name": "Capiz lamp", "materials": []map[string]any{
		{"speciesKey": "placuna-placenta", "part": "shell", "source": "wild", "sizeEvidence": "measured", "sizes": map[string]string{"diameter": "85"}}}})
	must(t, rec, "product")
	product := decode[struct{ Product legality.Product }](t, rec).Product

	check := decode[legality.Assessment](t, do(t, srv, "POST", "/api/check", map[string]any{"name": "Kapis", "part": "shell", "source": "wild"}))
	if check.Match.Key != "placuna-placenta" || check.Level != legality.LevelOpen {
		t.Errorf("quick check of 'Kapis' = %s %s", check.Match.Key, check.Level)
	}

	must(t, do(t, srv, "PUT", "/api/cites", legality.CITESRecord{Key: "placuna-placenta", Appendix: "not-listed", ListValidFrom: "2026-03-05", CheckedOn: "2026-12-28"}), "cites")

	rec = do(t, srv, "PUT", "/api/shipment", map[string]any{"ref": "INV-7", "buyer": "Buyer", "destination": "Japan", "loadingDate": "2027-01-08",
		"lines": []map[string]string{{"productId": product.ID, "pieces": "1,200", "netKg": "36.5", "fobUSD": "4,800.00"}}})
	must(t, rec, "shipment")
	sh := decode[legality.Shipment](t, rec)
	if sh.Lines[0].Pieces != 1200 || sh.Lines[0].NetGrams != 36500 || sh.Lines[0].FOBCents != 480000 {
		t.Errorf("line parsed as %+v", sh.Lines[0])
	}

	ev := decode[evaluateResponse](t, do(t, srv, "GET", "/api/evaluate?id="+sh.ID, nil))
	if ev.Ready {
		t.Fatal("a shipment with no papers is ready")
	}
	if rec := do(t, srv, "POST", "/api/seal", sealInput{ShipmentID: sh.ID}); rec.Code != http.StatusConflict {
		t.Fatalf("an unready shipment was sealed: %d", rec.Code)
	}
	for _, d := range ev.Documents {
		e := map[string]string{"shipmentId": sh.ID, "key": d.Item.Key, "status": "provided", "reference": "R-1", "date": "2026-12-20", "supplier": "S", "origin": "Roxas City"}
		if d.Item.Conditional {
			e = map[string]string{"shipmentId": sh.ID, "key": d.Item.Key, "status": "not-needed", "reason": "BFAR said so"}
		}
		must(t, do(t, srv, "PUT", "/api/evidence", e), d.Item.Key)
	}
	ev = decode[evaluateResponse](t, do(t, srv, "GET", "/api/evaluate?id="+sh.ID, nil))
	if !ev.Ready {
		t.Fatalf("not ready after every paper: %v %v", ev.Stops, ev.Blockers)
	}
	must(t, do(t, srv, "POST", "/api/seal", sealInput{ShipmentID: sh.ID}), "seal")

	// Restart on the same file: everything is still there and verifies.
	srv2 := newTestServer(t, path)
	state := decode[stateResponse](t, do(t, srv2, "GET", "/api/state", nil))
	if len(state.Log) != 1 || !state.Verify.OK || state.Shipments[0].SealedSeq != 1 || state.Shipments[0].ChangedSinceSeal {
		t.Fatalf("after restart: log %d verify %+v shipments %+v", len(state.Log), state.Verify, state.Shipments)
	}

	// A product edit names the sealed shipment and marks the draft as changed.
	rec = do(t, srv2, "PUT", "/api/product", map[string]any{"id": product.ID, "name": "Capiz lamp", "materials": []map[string]any{
		{"speciesKey": "placuna-placenta", "part": "shell", "source": "wild", "sizeEvidence": "measured", "sizes": map[string]string{"diameter": "90"}}}})
	must(t, rec, "edit product")
	if got := decode[struct{ SealedWithOldValues []string }](t, rec).SealedWithOldValues; len(got) != 1 {
		t.Errorf("sealed shipments not named: %v", got)
	}
	state = decode[stateResponse](t, do(t, srv2, "GET", "/api/state", nil))
	if !state.Shipments[0].ChangedSinceSeal {
		t.Error("the draft differs from its sealed record but is not flagged")
	}

	// Tamper with the file on disk: the next start shows the break, and sealing is refused.
	raw, _ := os.ReadFile(path)
	os.WriteFile(path, bytes.Replace(raw, []byte(`"buyer": "Buyer"`), []byte(`"buyer": "Other"`), -1), 0o600)
	srv3 := newTestServer(t, path)
	state = decode[stateResponse](t, do(t, srv3, "GET", "/api/state", nil))
	if state.Verify.OK || state.Verify.BadSeq != 1 {
		t.Errorf("a tampered file verified: %+v", state.Verify)
	}
	if rec := do(t, srv3, "POST", "/api/seal", sealInput{ShipmentID: sh.ID, Reason: "x"}); rec.Code != http.StatusConflict {
		t.Errorf("sealing onto a damaged chain: %d", rec.Code)
	}
}

func TestDamagedFilesAreRefused(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{"empty.json": "", "cut.json": `{"format":"pscl-register-v1","products":[`, "other.json": `{"permits":[]}`} {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(content), 0o600)
		if _, err := OpenStore(p); err == nil {
			t.Errorf("%s opened as a register", name)
		}
	}
}

func TestFailedWriteChangesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	s, err := OpenStore(filepath.Join(dir, "register.json"))
	if err != nil {
		t.Fatal(err)
	}
	name := func() (n string) { s.Read(func(r *legality.Register) { n = r.Settings.ExporterName }); return }
	rename := func(to string, fail error) error {
		return s.Write(func(r *legality.Register) error { r.Settings.ExporterName = to; return fail })
	}
	if err := rename("Good", nil); err != nil {
		t.Fatal(err)
	}
	if err := rename("Rejected", errors.New("no")); err == nil || name() != "Good" {
		t.Fatalf("a rejected edit left %q in memory", name())
	}
	os.RemoveAll(dir)
	os.WriteFile(dir, nil, 0o600) // the folder is now a file, so every save fails
	if err := rename("Unsaved", nil); err == nil || name() != "Good" {
		t.Fatalf("a failed save left %q in memory", name())
	}
}

// Review, 29 Dec 2026: the sealed copy of a superseded entry printed with no
// sign that a correction had replaced it. The entry endpoint now says which
// entry replaced it, and the declaration prints that.
func TestSupersededEntrySaysWhichEntryReplacedIt(t *testing.T) {
	srv := newTestServer(t, filepath.Join(t.TempDir(), "data.json"))
	if err := srv.store.Write(func(reg *legality.Register) error {
		reg.Log = nil
		for i, reason := range []string{"", "buyer's name corrected"} {
			e := legality.Entry{Seq: i + 1, Version: legality.EntryVersion, RecordedAt: "2026-12-29T00:00:00Z", Ref: "INV-1", Reason: reason, Body: json.RawMessage(`{}`)}
			if i == 1 {
				e.Supersedes, e.PrevHash = 1, reg.Log[0].Hash
			}
			reg.Log = append(reg.Log, e)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	type entry struct {
		Seq, Supersedes, SupersededBy int
	}
	if got := decode[entry](t, do(t, srv, "GET", "/api/entry?seq=1", nil)); got.SupersededBy != 2 {
		t.Errorf("entry 1: %+v, want supersededBy 2", got)
	}
	if got := decode[entry](t, do(t, srv, "GET", "/api/entry?seq=2", nil)); got.SupersededBy != 0 || got.Supersedes != 1 {
		t.Errorf("entry 2: %+v", got)
	}
}
