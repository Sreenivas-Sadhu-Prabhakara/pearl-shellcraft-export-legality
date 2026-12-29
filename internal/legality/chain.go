package legality

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// EntryVersion tags how an entry is hashed. If the entry shape ever changes,
// add a new version and keep hashing old entries under the one they carry,
// or every existing chain would read as broken.
const EntryVersion = "pscl-entry-v1"

// Entry is one sealed shipment record. Entries are only ever appended: there
// is no edit and no delete. A correction is a new entry that names the one it
// supersedes and says why. Each entry's hash covers the previous entry's hash
// and its own content, so a changed byte anywhere breaks the chain from there.
type Entry struct {
	Seq        int             `json:"seq"`
	Version    string          `json:"version"`
	RecordedAt string          `json:"recordedAt"` // when it was sealed, by this machine's clock
	Ref        string          `json:"ref"`
	Supersedes int             `json:"supersedes,omitempty"`
	Reason     string          `json:"reason,omitempty"`
	Body       json.RawMessage `json:"body"` // the Evaluation as it was sealed
	PrevHash   string          `json:"prevHash"`
	Hash       string          `json:"hash"`
}

func (e Entry) computeHash() (string, error) {
	switch e.Version {
	case EntryVersion:
		canon, err := json.Marshal(struct {
			Version    string          `json:"version"`
			Seq        int             `json:"seq"`
			RecordedAt string          `json:"recordedAt"`
			Ref        string          `json:"ref"`
			Supersedes int             `json:"supersedes"`
			Reason     string          `json:"reason"`
			Body       json.RawMessage `json:"body"`
			PrevHash   string          `json:"prevHash"`
		}{e.Version, e.Seq, e.RecordedAt, e.Ref, e.Supersedes, e.Reason, e.Body, e.PrevHash})
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256(canon)
		return hex.EncodeToString(sum[:]), nil
	default:
		return "", fmt.Errorf("entry version %q is not one this tool knows", e.Version)
	}
}

// Seal checks the shipment is ready and appends its evaluation to the log.
// If the same reference is already sealed, this is a correction: a reason is
// required and the new entry supersedes the current one.
func (r *Register) Seal(shipmentID, reason, today string, now time.Time) (Entry, error) {
	s, ok := r.Shipment(shipmentID)
	if !ok {
		return Entry{}, fmt.Errorf("no shipment with id %q", shipmentID)
	}
	if v := r.Verify(); !v.OK {
		return Entry{}, fmt.Errorf("the sealed record is damaged (%s); nothing more can be sealed onto it until it is restored from a backup", v.Problem)
	}
	ev := r.Evaluate(s, today)
	if !ev.Ready {
		return Entry{}, fmt.Errorf("not sealed: %d stop(s) and %d open item(s) remain — see the shipment's verdict", len(ev.Stops), len(ev.Blockers))
	}
	reason = strings.TrimSpace(reason)
	e := Entry{Seq: len(r.Log) + 1, Version: EntryVersion, RecordedAt: stamp(now), Ref: s.Ref, Reason: reason}
	if cur, ok := r.Current()[Normalise(s.Ref)]; ok {
		if reason == "" {
			return Entry{}, fmt.Errorf("shipment %q is already sealed as entry %d: say what this correction changes", s.Ref, cur.Seq)
		}
		e.Supersedes = cur.Seq
	}
	body, err := json.Marshal(ev)
	if err != nil {
		return Entry{}, err
	}
	e.Body = body
	if len(r.Log) > 0 {
		e.PrevHash = r.Log[len(r.Log)-1].Hash
	}
	if e.Hash, err = e.computeHash(); err != nil {
		return Entry{}, err
	}
	r.Log = append(r.Log, e)
	return e, nil
}

// VerifyResult says whether the chain is whole, and if not, where it breaks.
type VerifyResult struct {
	OK      bool   `json:"ok"`
	Entries int    `json:"entries"`
	BadSeq  int    `json:"badSeq,omitempty"`
	Problem string `json:"problem,omitempty"`
}

// Verify re-walks the whole log from the first entry.
func (r *Register) Verify() VerifyResult {
	out := VerifyResult{OK: true, Entries: len(r.Log)}
	fail := func(seq int, format string, args ...any) VerifyResult {
		return VerifyResult{OK: false, Entries: len(r.Log), BadSeq: seq, Problem: fmt.Sprintf("entry %d: ", seq) + fmt.Sprintf(format, args...)}
	}
	prev := ""
	supersededBy := map[int]int{}
	refOf := map[int]string{}
	for i, e := range r.Log {
		want := i + 1
		if e.Seq != want {
			return fail(want, "numbered %d where %d was expected — an entry is missing or out of order", e.Seq, want)
		}
		if e.PrevHash != prev {
			return fail(want, "does not follow from the entry before it")
		}
		h, err := e.computeHash()
		if err != nil {
			return fail(want, "%v", err)
		}
		if h != e.Hash {
			return fail(want, "its content does not match its hash — it has been changed since it was sealed")
		}
		if e.Supersedes != 0 {
			if e.Supersedes >= e.Seq || e.Supersedes < 1 {
				return fail(want, "supersedes entry %d, which is not an earlier entry", e.Supersedes)
			}
			if Normalise(refOf[e.Supersedes]) != Normalise(e.Ref) {
				return fail(want, "supersedes entry %d, which is a different shipment", e.Supersedes)
			}
			if by, twice := supersededBy[e.Supersedes]; twice {
				return fail(want, "supersedes entry %d, already superseded by entry %d", e.Supersedes, by)
			}
			supersededBy[e.Supersedes] = e.Seq
		}
		refOf[e.Seq] = e.Ref
		prev = e.Hash
	}
	return out
}

// Current is the latest record of each sealed shipment, keyed by normalised
// reference. It is worked out from which entries are superseded, not by
// replaying in order, so the answer does not depend on the order entries
// are read in.
func (r *Register) Current() map[string]Entry {
	superseded := map[int]bool{}
	for _, e := range r.Log {
		if e.Supersedes != 0 {
			superseded[e.Supersedes] = true
		}
	}
	out := map[string]Entry{}
	for _, e := range r.Log {
		if !superseded[e.Seq] {
			out[Normalise(e.Ref)] = e
		}
	}
	return out
}

// SupersededBy maps each superseded entry to the entry that replaced it.
func (r *Register) SupersededBy() map[int]int {
	out := map[int]int{}
	for _, e := range r.Log {
		if e.Supersedes != 0 {
			out[e.Supersedes] = e.Seq
		}
	}
	return out
}

// sealedUsing lists the references of current sealed records whose body
// includes the product.
func (r *Register) sealedUsing(productID string) []string {
	var refs []string
	for _, e := range r.Current() {
		var body struct {
			Lines []struct {
				Line struct {
					ProductID string `json:"productId"`
				} `json:"line"`
			} `json:"lines"`
		}
		if json.Unmarshal(e.Body, &body) != nil {
			continue
		}
		for _, l := range body.Lines {
			if l.Line.ProductID == productID {
				refs = append(refs, fmt.Sprintf("%s (entry %d)", e.Ref, e.Seq))
				break
			}
		}
	}
	sort.Strings(refs)
	return refs
}
