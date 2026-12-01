package server

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
)

// The pocket:records contract (docs/records.md in pocket-homelab-core): Bo's
// items and movements, cut down to the listed fields; never Ana's, never a
// note, a serial number, a link or a photo; the scope reaches this route and
// nothing else. POCKET_RECORDS_FIXTURE=<file> writes the answer (test data
// only) for Pocket Insights' fixture.
func TestRecordsContract(t *testing.T) {
	h := moveHarness(t)
	const secret = "SECRET-NOTE-kept-in-the-app"
	h.json(h.anaTok, "PUT", "/api/v1/settings", map[string]any{"currency": "EUR"}, nil)
	h.json(h.boTok, "PUT", "/api/v1/settings", map[string]any{"currency": "BAM"}, nil)
	ana := h.add(h.anaTok, map[string]any{"name": "Ana's drill", "quantity": 1, "location": "Garage", "notes": secret})
	drill := h.add(h.boTok, map[string]any{"name": "Cordless drill", "quantity": 1, "unit": "pcs", "location": "Garage", "category": "Tools",
		"brand": "Bosch", "model": "GSR 12V-15", "barcode": "3165140879463", "serial": "SN-SECRET-123", "price": 129.9, "purchase_date": "2026-03-14",
		"tags": "power tools, diy", "url": "https://shop.example.com/drill?token=abc", "notes": secret})
	coffee := h.add(h.boTok, map[string]any{"name": "Coffee beans", "quantity": 3, "unit": "bag", "location": "Pantry", "category": "Food",
		"price": 12.5, "purchase_date": "2026-11-20", "expiry_date": "2027-05-01", "min_quantity": 1})
	h.change(h.boTok, coffee.ID, -1, secret, "2026-11-25 08:00:00")
	if code, body := h.do(h.boTok, "POST", "/api/v1/items/"+itoa(drill.ID)+"/archive", nil); code != 200 {
		t.Fatalf("archive: %d %s", code, body)
	}

	code, body := h.do("pcx_bo_records", "GET", core.RecordsPath, nil)
	if code != 200 {
		t.Fatalf("records → %d %s", code, body)
	}
	var out struct {
		Format   string `json:"format"`
		Filtered bool   `json:"filtered"`
		Meta     struct {
			App           string              `json:"app"`
			SchemaVersion string              `json:"schema_version"`
			Fields        map[string][]string `json:"fields"`
		} `json:"meta"`
		Changes []struct {
			Kind   string         `json:"kind"`
			ID     string         `json:"id"`
			Record map[string]any `json:"record"`
		} `json:"changes"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out.Format != "pocket-records/1" || out.Meta.SchemaVersion != "1" || !out.Filtered || out.Meta.App != "pocket-inventory" {
		t.Fatalf("answer: %s", body)
	}
	seen := map[string]map[string]bool{}
	items := map[string]map[string]any{}
	for _, c := range out.Changes {
		if seen[c.Kind] == nil {
			seen[c.Kind] = map[string]bool{}
		}
		for _, p := range core.RecordPaths(c.Record) {
			seen[c.Kind][p] = true
		}
		if c.Kind == "item" {
			items[c.ID] = c.Record
		}
	}
	for _, k := range records.Kinds {
		for _, f := range k.Fields {
			if !seen[k.Kind][f] {
				t.Errorf("%s.%s is listed but in no record", k.Kind, f)
			}
		}
	}
	if len(items) != 2 || items[itoa(ana.ID)] != nil {
		t.Fatalf("items: %v", items)
	}
	if d := items[itoa(drill.ID)]; d["price"] != 129.9 || d["currency"] != "BAM" || d["category"] != "Tools" || d["location"] != "Garage" || d["archived"] != true {
		t.Fatalf("drill: %v", d)
	}
	for _, bad := range []string{secret, "SN-SECRET-123", "token=abc", "Ana's drill", "notes", "serial", "photo"} {
		if strings.Contains(body, bad) {
			t.Errorf("the answer carries %q", bad)
		}
	}

	// the scope reaches this route and nothing else; move:export does not reach it
	for _, c := range []struct {
		tok, method, path string
		want              int
	}{
		{"pcx_bo_records", "GET", "/api/v1/export.json", 403},
		{"pcx_bo_records", "GET", core.PortablePath, 403},
		{"pcx_bo_records", "GET", "/api/v1/items", 403},
		{"pcx_bo_export", "GET", core.RecordsPath, 403},
		{"pcx_bo_read", "GET", core.RecordsPath, 403},
	} {
		if code, b := h.do(c.tok, c.method, c.path, nil); code != c.want {
			t.Errorf("%s %s %s → %d, want %d (%s)", c.tok, c.method, c.path, code, c.want, b)
		}
	}
	if p := os.Getenv("POCKET_RECORDS_FIXTURE"); p != "" {
		var pretty any
		_ = json.Unmarshal([]byte(body), &pretty)
		b, _ := json.MarshalIndent(pretty, "", " ")
		if err := os.WriteFile(p, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
