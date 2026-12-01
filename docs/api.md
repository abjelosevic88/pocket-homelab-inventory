# API

Base path `/api/v1`. JSON in, JSON out. Authenticate with the session cookie (browser) or a personal token:

```
Authorization: Bearer pi_xxxxxxxx…
```

Create tokens under **Settings → API tokens**. Dates are `YYYY-MM-DD`. Quantities are numbers (decimals allowed).

Everything is per person. A token, session, Pocket Core device token or single sign-on all act as one account, and that account sees only its own items, places and categories plus the items someone shared with it (`user_ids`). Anyone else's id answers `404`. On an item shared with you, you may adjust, edit and archive it; its place, category, sharing and deleting it (`403`) stay with its owner (`owner_id`).

For a ready-made client, [Pocket Homelab](https://pockethomelab.com/) (iPhone, iPad, Mac, Android) uses this API with a token: the items with − and +, the quick add, an item's page and editor, the shopping list, places and categories, the activity feed. See the README's [Companion app](../README.md#companion-app-pocket-homelab) section.

## Items

| Method | Path | Notes |
|---|---|---|
| `GET` | `/items` | List. Filters: `q=` (search), `location=<id>\|none`, `category=<id>\|none`, `user=<id>\|me\|none`, `tag=`, `barcode=`, `low=1`, `expiring=<days>`, `archived=1` (include archived), `sort=name\|updated\|created\|quantity\|location\|expiry`, `limit=`. |
| `POST` | `/items` | Create (body below). Returns the item. |
| `GET` | `/items/{id}` | `{"item": …, "movements": [last 30]}` |
| `PUT` | `/items/{id}` | Update (same body as create). Fields you leave out keep their current values, so `{"tags": "pantry"}` alone is fine; `"location"` / `"category"` by name without an id move the item there. Add `"note"` to describe a quantity change. |
| `DELETE` | `/items/{id}` | Delete item, photo and history. Prefer archive. |
| `POST` | `/items/{id}/adjust` | `{"delta": -2, "note": "used"}` **or** `{"quantity": 10, "note": "stock-take"}`. Never goes below zero. Returns the item. |
| `POST` | `/items/{id}/archive` · `/unarchive` | Hide / restore. |
| `GET` | `/items/{id}/movements?limit=` | History, newest first. |
| `GET` · `POST` · `DELETE` | `/items/{id}/photo` | Fetch / upload (`multipart/form-data`, field `photo`, jpeg/png/webp/gif/heic) / remove. |
| `GET` | `/lookup?barcode=` | The item with that barcode, or 404. |

### Item body

```json
{
  "name": "AA batteries",
  "quantity": 8, "unit": "pcs", "min_quantity": 4,
  "location_id": 3,            "location": "Garage",        // id wins; a name creates the place if missing
  "category_id": 2,            "category": "Electronics",   // same
  "user_ids": [1, 2],          // people it is shared with ("whose is it?"); [] = only you
  "tags": "power, spare",
  "notes": "Top drawer of the red toolbox.",
  "brand": "Panasonic", "model": "Eneloop", "serial": "", "barcode": "4902580700416",
  "price": 0.6, "purchase_date": "2026-09-01", "expiry_date": "",
  "url": "https://…"
}
```

Every key except `name` is optional. The response adds `id`, `location_name`, `category_name`, `users` (`[{id,name}]`), `low` (true when `min_quantity > 0` and `quantity <= min_quantity`), `photo`, `archived`, timestamps.

## Lists & status

| Method | Path | Notes |
|---|---|---|
| `GET` | `/dashboard` | `{items, quantity_total, low_stock, total_value, currency, locations, categories, users, expiring, expired, updated_today, archived}` |
| `GET` | `/shopping` | `{groups: [{location, items}], low_count, expiring: [items], today}` |
| `GET` | `/activity?limit=` | Latest movements across all items, with `item_name`, `unit`, `user_name`. |
| `GET` | `/tags` | Distinct tags in use. |

## Places, categories, users

| Method | Path | Notes |
|---|---|---|
| `GET` · `POST` | `/locations` | `{"name", "description"}`; names are unique (case-insensitive). |
| `PUT` · `DELETE` | `/locations/{id}` | Deleting detaches items. |
| `PUT` | `/locations/reorder` | `{"ids":[3,1,2]}` |
| `GET` · `POST` | `/categories` | `{"name", "color"}` |
| `PUT` · `DELETE` | `/categories/{id}` | |
| `PUT` | `/categories/reorder` | `{"ids":[…]}` |
| `GET` | `/users` | Every signed-in user can list users (needed to link items). |
| `POST` | `/users` | Admin only. `{"email", "name", "password", "role": "member"\|"admin"}` |
| `PUT` · `DELETE` | `/users/{id}` | Admin only. There must always be one admin; you cannot delete yourself. |

## Account, settings, data

| Method | Path | Notes |
|---|---|---|
| `GET` | `/auth/status` | `{needs_setup, auth_mode, authenticated, user, version, title}` |
| `POST` | `/auth/setup` · `/auth/login` · `/auth/logout` | |
| `GET` · `PUT` | `/auth/me` | Own profile, `{"name","email","current_password","new_password"}` |
| `GET` · `PUT` | `/settings` | `{title, currency, default_unit, landing, expiry_warn_days}`. Everything but `title` is your own preference; `title` is box-wide and only an admin's change is kept. |
| `GET` | `/settings/system` | Version and runtime; admins also get paths, sizes and box-wide counts. |
| `GET` · `POST` · `DELETE` | `/tokens` | Personal tokens. The plaintext is returned once on create. |
| `GET` | `/backup` | Consistent SQLite copy of the whole box. Admin only. |
| `GET` | `/export.json` · `/export.csv` | Your own data: the items you own, your places and categories, their history / one row per item. |
| `POST` | `/import` | The JSON export, into your own inventory. Places matched by name, items by name + place among your items; it only adds (an item you already have is skipped), so the same file twice adds nothing: `{created, skipped}`. |
| `POST` | `/import.csv` | CSV body or `multipart/form-data` field `file`. Needs a `name` column; others optional (see export). `owners` is `;`-separated user names. |

Unauthenticated: `/healthz`, `/readyz`, `/metrics` (Prometheus row counts and HTTP stats only; disable with `METRICS_ENABLED=false` or block at the proxy).

## Pocket Core app links

Another Pocket app the person allowed in Pocket Core calls this API for them with a five-minute `pcx_` token (see `docs/links.md` in pocket-homelab-core). The token acts as that person (exactly what they see with their own login) and opens only these routes; everything else answers `403`:

| Scope | Routes |
|---|---|
| any linked app | `GET /auth/me` |
| `items:read` | `GET /items`, `GET /items/{id}`, `GET /lookup`, `GET /locations` |
| `items:adjust` | `POST /items/{id}/adjust` |
| `items:write` | `POST /items`, `PUT /items/{id}`, `POST /items/{id}/archive` |
| `activity:read` | `GET /activity` |

A linked app never changes who an item is shared with (`user_ids` is ignored), cannot delete, unarchive or touch photos, and a quantity change it makes without a `note` is recorded with the app's name.

## Found by Pocket Search, Day and Hub

With Pocket Core 0.49 or newer the app says in its manifest what it can do (category `Home`), and Pocket Search, Pocket Day and Pocket Hub find it without knowing anything about Inventory (`docs/capabilities.md` in pocket-homelab-core). Each route below answers in the shape every Pocket app uses, as the person the caller acts for: their own items and the ones shared with them, like the rest of this API. A signed-in person or a personal token may call them too. A linked app needs the route's own scope; the scopes above do not open these routes, and these scopes open nothing else.

| Scope | Route | Answer |
|---|---|---|
| `pocket:search` | `GET /pocket/search?q=&limit=` | Items found by the search behind `GET /items?q=` (name, brand, model, serial, barcode, notes, tags, place, category; archived ones left out). The item called exactly that comes first, then names that have the words, then the rest. `snippet` is how many there are, the place, and the expiry date when it is near or past: `0.5 l · Pantry · expires in 3 days`. A query without a letter or digit finds nothing. Bangs in Pocket Search: `!inv`, `!inventory`. |
| `pocket:day` | `GET /pocket/day/{YYYY-MM-DD}?tz=` | What happened that day, from the activity log: one line per item with its changes added up. `kind` is `added` (`Olive oil: new, 1 l`, `Milk: 6 l more`), `used` (`Flour: 500 g used`, `Eggs: 10 used, none left`), `adjusted` (changed, and the same at the end: `Rice: 2 kg, same as before`) or `expired` (the item's date ran out that day). `sub` is the place, `time` the last change, `note` the notes of the changes. The day runs in `tz` (an IANA name), else in the server's time zone. |
| `pocket:widget` | `GET /pocket/widget` | What needs attention: `line` like `3 running low, 1 expired, 2 expiring soon` (empty when all is fine), the same three numbers as `metrics`, and up to 8 `items`, the ones running low first (`2 pcs left`, `none left`), then by expiry date (`expired yesterday`, `expires in 3 days`). "Soon" is the person's own *expiry warning* setting. Opens the Shopping page. |
| `pocket:capture` | `POST /pocket/capture` | `{"request_id": "…", "kind": "item", "title": "", "text": "Olive oil"}` adds one item the way the app's own form does from a name alone: one of it, in the person's default unit, without a place or category, theirs alone. The title (or the first line of the text) is the name, the rest becomes the notes. Answers `201 {"id", "title", "url"}`. A name the person already has (capitals aside, archived items not counted) answers `400 {"error": "“Olive oil” is already in your inventory"}`: a quick line never changes how many there are. The same `request_id` again answers the item made the first time and adds nothing; the same id with other words answers `400`. |

## Listed fields for analysis (pocket:records)

`GET /pocket/records` under its own link scope `pocket:records` (`docs/records.md` in pocket-homelab-core) is what a reader that only analyses, such as Pocket Insights, may read: every item the person owns (archived ones too) and those items' quantity changes, cut down in the app to these fields. Nothing else leaves: never the notes, photos, serial numbers, links or movement notes. The scope opens this route only; it does not open the export, and `move:export` does not open this route.

| Kind | Fields |
|---|---|
| `item` | `id`, `name`, `category`, `location`, `brand`, `model`, `barcode`, `quantity`, `unit`, `price` (major units), `currency` (the person's currency setting), `purchase_date`, `expiry_date`, `tags[]`, `archived`, `created_at`, `updated_at` |
| `movement` | `id`, `item_id`, `delta`, `quantity_after`, `created_at` |

`meta` carries `app` (`pocket-inventory`), `version` and the contract version `schema_version` (`1`).

## Pocket Core events

With Pocket Core configured, every change below is queued in the same transaction as the write (subject `item:<id>`) and delivered to Core. Each payload carries `item_id`, `item` (the name), `quantity`, `unit` and, for the person who made the change, `user` / `user_email`.

| Topic | When | Extra fields |
|---|---|---|
| `inventory.item_created` | `POST /items`, `POST /pocket/capture` | `name`, `category_id`, `category`, `location_id`, `location`, `tags`, `expiry_date` (`YYYY-MM-DD` or `""`) |
| `inventory.item_updated` | `PUT /items/{id}`, and each existing item an import updates | same as `item_created`, as saved |
| `inventory.adjusted` | `POST /items/{id}/adjust` | `delta`, `set_to`, `note`, `low` |
| `inventory.item_archived` | `POST /items/{id}/archive` | – |

## Homepage widget

```yaml
- Pocket Inventory:
    href: https://inventory.example.com/
    icon: mdi-package-variant-closed
    widget:
      type: customapi
      url: http://pocket-inventory:8080/api/v1/dashboard
      refreshInterval: 300000
      headers:
        Authorization: Bearer {{HOMEPAGE_VAR_POCKET_INVENTORY_TOKEN}}
      mappings:
        - { field: items, label: Items, format: text }
        - { field: low_stock, label: Low, format: text }
        - { field: expiring, label: Expiring, format: text }
        - { field: total_value, label: Value, format: number }
```

## iOS Shortcut: scan → minus one

1. *Scan QR/Barcode* → 2. *Get Contents of URL* `GET …/lookup?barcode=[Barcode]` with the bearer header → 3. *Get Dictionary Value* `id` → 4. *Get Contents of URL* `POST …/items/[id]/adjust` with JSON `{"delta": -1, "note": "scanned"}`.
