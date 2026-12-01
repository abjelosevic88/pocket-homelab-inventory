package server

import (
	"net/http"
	"strconv"
	"strings"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
	"github.com/abjelosevic88/pocket-homelab-inventory/internal/store"
)

// records is what a reader that only analyses (Pocket Insights) may read
// under pocket:records (docs/records.md in pocket-homelab-core): the items
// the person owns and their quantity changes, cut down to these fields.
// Never the notes, photos, serial numbers, links or movement notes.
var records = &core.Records{
	Schema: "1",
	Meta: func(r *http.Request) (map[string]any, error) {
		return map[string]any{"app": "pocket-inventory", "version": Version}, nil
	},
	Kinds: []core.RecordKind{
		{
			Kind: "item",
			Fields: []string{"id", "name", "category", "location", "brand", "model", "barcode", "quantity", "unit",
				"price", "currency", "purchase_date", "expiry_date", "tags[]", "archived", "created_at", "updated_at"},
		},
		{
			Kind:   "movement",
			Fields: []string{"id", "item_id", "delta", "quantity_after", "created_at"},
		},
	},
}

// recordItem is one item as Insights may see it.
type recordItem struct {
	ID           int64    `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Location     string   `json:"location"`
	Brand        string   `json:"brand"`
	Model        string   `json:"model"`
	Barcode      string   `json:"barcode"`
	Quantity     float64  `json:"quantity"`
	Unit         string   `json:"unit"`
	Price        float64  `json:"price"` // major units, in Currency
	Currency     string   `json:"currency"`
	PurchaseDate string   `json:"purchase_date"`
	ExpiryDate   string   `json:"expiry_date"`
	Tags         []string `json:"tags"`
	Archived     bool     `json:"archived"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

// recordMovement is one quantity change (its note is left out).
type recordMovement struct {
	ID            int64   `json:"id"`
	ItemID        int64   `json:"item_id"`
	Delta         float64 `json:"delta"`
	QuantityAfter float64 `json:"quantity_after"`
	CreatedAt     string  `json:"created_at"`
}

// recordsRoute is records with its listings bound to this server's store; the
// same scope as the export: the items the person owns (archived too) and
// those items' movements.
func (s *Server) recordsRoute() *core.Records {
	rs := *records
	rs.Kinds = append([]core.RecordKind(nil), records.Kinds...)
	rs.Kinds[0].List = func(r *http.Request) (map[string]any, error) {
		uid := actorID(r.Context())
		st, err := s.store.GetSettings(r.Context(), uid)
		if err != nil {
			return nil, err
		}
		items, err := s.store.ListItems(r.Context(), uid, store.ItemFilter{Archived: true, OwnedOnly: true})
		if err != nil {
			return nil, err
		}
		out := make(map[string]any, len(items))
		for _, it := range items {
			tags := []string{}
			for _, t := range strings.Split(it.Tags, ",") {
				if t = strings.TrimSpace(t); t != "" {
					tags = append(tags, t)
				}
			}
			out[strconv.FormatInt(it.ID, 10)] = recordItem{ID: it.ID, Name: it.Name, Category: it.CategoryName, Location: it.LocationName,
				Brand: it.Brand, Model: it.Model, Barcode: it.Barcode, Quantity: it.Quantity, Unit: it.Unit, Price: it.Price, Currency: st.Currency,
				PurchaseDate: it.PurchaseDate, ExpiryDate: it.ExpiryDate, Tags: tags, Archived: it.Archived, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt}
		}
		return out, nil
	}
	rs.Kinds[1].List = func(r *http.Request) (map[string]any, error) {
		moves, err := s.store.RecentActivity(r.Context(), actorID(r.Context()), 1000000, true)
		if err != nil {
			return nil, err
		}
		out := make(map[string]any, len(moves))
		for _, m := range moves {
			out[strconv.FormatInt(m.ID, 10)] = recordMovement{ID: m.ID, ItemID: m.ItemID, Delta: m.Delta, QuantityAfter: m.QuantityAfter, CreatedAt: m.CreatedAt}
		}
		return out, nil
	}
	return &rs
}
