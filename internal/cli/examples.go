package cli

// examples are the Example section of each operation's help, by resource.method.
// TestEveryOperationIsACommandWithAnExample keeps the list complete.
var examples = map[string]string{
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
	"tables.get":            `  hoxly tables get 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45`,
	"tables.list":           `  hoxly tables list`,
	"tables.list_orders":    `  hoxly tables list-orders 6d2f8a1b-3e4c-4a5d-b7e9-8c1f0a2b3d45`,
}
