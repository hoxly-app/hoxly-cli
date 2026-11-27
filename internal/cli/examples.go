package cli

// examples are the Example section of each operation's help, by resource.method.
// TestEveryOperationIsACommandWithAnExample keeps the list complete.
var examples = map[string]string{
	"cash.get_drawer":   `  hoxly cash get-drawer 2a7c9e1f-4b6d-4e8a-9c3f-5d1b7e2a8c46`,
	"cash.list_drawers": `  hoxly cash list-drawers --from 2026-11-01 --to 2026-11-30 --ubicacion-id 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21`,
	"cash.z_report":     `  hoxly cash z-report --date 2026-11-26 --ubicacion-id 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21`,
	"invoices.export":   `  hoxly invoices export --from 2026-10-01 --to 2026-12-31 > invoices-q4.csv`,
	"invoices.get":      `  hoxly invoices get 8e3a1f5c-9b2d-4c7e-a1f6-3d5b7c9e1a24`,
	"invoices.list": `  hoxly invoices list --from 2026-11-01 --to 2026-11-30 --kind company
  hoxly invoices list --from 2026-11-01 --to 2026-11-30 --all | jq 'map(.total) | add'`,
	"locations.get":       `  hoxly locations get 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21`,
	"locations.list":      `  hoxly locations list`,
	"me.get":              `  hoxly me get`,
	"menus.get":           `  hoxly menus get 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59`,
	"menus.get_published": `  hoxly menus get-published 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 --lang en`,
	"menus.list":          `  hoxly menus list`,
	"menus.set_sold_out": `  hoxly menus set-sold-out 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12 --sold-out
  hoxly menus set-sold-out 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12 --sold-out=false`,
	"menus.update_prices": `  hoxly menus update-prices 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 \
    --mode percent --direction increase --value 3 --rounding half \
    --section-id 4b8e1c2d-7a6f-4d3e-9c5b-2f1a0e9d8c76`,
	"orders.create": `  hoxly orders create --table-id 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45 \
    --menu-id 9a1d4e7b-2c3f-4b8a-a6d5-1e0f2c3b4a59 \
    --lines '[{"itemId": "c7e2b9a4-5d1f-4e3a-8b6c-0a9d8e7f6b12", "qty": 2}]' \
    --notes "No onion" --idempotency-key table-12-round-3
  hoxly orders create --data @order.json --idempotency-key table-12-round-4`,
	"orders.list": `  hoxly orders list
  hoxly orders list --updated-since 2026-11-27T08:00:00Z --ubicacion-id 3f6c2a1e-8b4d-4c2a-9e1f-7d5b6a4c3e21`,
	"orders.get":           `  hoxly orders get 5b0e9a52-6f1c-4a8e-9d4b-2f7c1e8a9d30`,
	"orders.update_status": `  hoxly orders update-status 5b0e9a52-6f1c-4a8e-9d4b-2f7c1e8a9d30 --status ready --expected-status preparing`,
	"organization.get":     `  hoxly organization get`,
	"reports.kitchen":      `  hoxly reports kitchen --from 2026-11-01 --to 2026-11-30`,
	"reports.orders": `  hoxly reports orders --from 2026-11-01 --to 2026-11-30 --source diner
  hoxly reports orders --from 2026-11-01 --to 2026-11-30 --status done --all`,
	"reports.orders_export": `  hoxly reports orders-export --from 2026-11-01 --to 2026-11-30 > orders-november.csv`,
	"reviews.list":          `  hoxly reviews list --from 2026-11-01 --to 2026-11-30 --status pending --rating 1`,
	"reviews.update":        `  hoxly reviews update 7f1b3d5e-2a4c-4e6f-8b9d-1c3e5a7f9b28 --reviewed`,
	"shifts.copy_week":      `  hoxly shifts copy-week --from 2026-11-23 --to 2026-11-30`,
	"shifts.create": `  hoxly shifts create --member-id e4a6c8d2-1f3b-4d5e-9a7c-6b8d0f2e4a13 \
    --job-id d3b5f7a9-1c2e-4f4a-8d6b-7e9c1a3b5d82 --date 2026-12-01 \
    --start 18:00 --end 23:30 --break-minutes 30 --repeat-weeks 3
  hoxly shifts create --member-id null --job-id d3b5f7a9-1c2e-4f4a-8d6b-7e9c1a3b5d82 \
    --date 2026-12-05 --start 12:00 --end 16:00 --note "Open shift"`,
	"shifts.week":   `  hoxly shifts week --week 2026-11-30`,
	"shifts.delete": `  hoxly shifts delete 1c5e7a9b-3d2f-4a6c-8e1b-9f7d5c3a2e64 --updated-at 2026-11-27T09:14:03.512Z`,
	"shifts.update": `  hoxly shifts update 1c5e7a9b-3d2f-4a6c-8e1b-9f7d5c3a2e64 \
    --member-id e4a6c8d2-1f3b-4d5e-9a7c-6b8d0f2e4a13 --job-id d3b5f7a9-1c2e-4f4a-8d6b-7e9c1a3b5d82 \
    --date 2026-12-01 --start 19:00 --end 23:30 --updated-at 2026-11-27T09:14:03.512Z`,
	"shifts.publish":      `  hoxly shifts publish --week 2026-11-30`,
	"tables.get":          `  hoxly tables get 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45`,
	"tables.list":         `  hoxly tables list`,
	"tables.list_orders":  `  hoxly tables list-orders 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45`,
	"time_entries.export": `  hoxly time-entries export --from 2026-11-01 --to 2026-11-30 > time-record-november.csv`,
	"time_entries.list":   `  hoxly time-entries list --from 2026-11-24 --to 2026-11-30 --member-id e4a6c8d2-1f3b-4d5e-9a7c-6b8d0f2e4a13`,
	"time_off.decide": `  hoxly time-off decide 0b2d4f6a-8c1e-4a3b-9d5f-7e9a1c3b5d64 --approve
  hoxly time-off decide 0b2d4f6a-8c1e-4a3b-9d5f-7e9a1c3b5d64 --approve=false --note "Short-staffed that weekend"`,
	"time_off.list": `  hoxly time-off list --from 2026-12-01 --to 2026-12-31`,
}
