# Architecture

## Runtime

`main.go` embeds `index.html`, creates a per-user configuration directory, and binds an HTTP server to `127.0.0.1:0`. The server exposes the page, a provider proxy, and four local JSON routes. It applies exact Host and HTTP Origin rules, browser fetch metadata checks, and server timeouts. Its proxy uses a Go HTTP client and the standard library.

`desktop_windows.go` launches Microsoft Edge in app mode with a temporary profile. A session-local Windows mutex keyed by the user data directory allows one listener per profile. Additional launches restore the existing app window and exit. During a close or a startup they briefly retry, without allocating a browser profile or binding a second listener. The embedded page opens a loopback event stream so the server can track the window across browser process handoffs and page reloads. The server stops shortly after the final window disconnects. `desktop_other.go` supplies non-Windows stubs, and the non-Windows code path serves the page from a foreground process. Windows x64 is the supported build target.

## Data flows

| Input | Processing and output |
| --- | --- |
| TK.GG market list and snapshots | Market selection, screener and filters, Market Pulse, sectors, current depth and inferred sales. The default is EU PvP Horde when available. |
| TK.GG item history | Canvas charts, time-based statistics, heuristic projections, and chronological backtests. Item history is fetched on demand and cached in session. |
| TK.GG recipe and vendor data | Direct-cost and recursive craft estimates. The recursive engine considers whole batches and imposes depth, cycle, and search limits. |
| AHledger price table | Optional seven-day median for matching PvP markets. The UI joins by item ID, checks the table age, and uses the median for selected signals. |
| User-entered lots and sales | Per-market weighted-average cost, net mark-to-market, realized and unrealized P&L, and exposure. The frontend accepts a legacy lot array and the current positions-and-trades object. |
| User preferences and actions | Wishlist, tracked items, themes, settings, notes, alerts, and paper trading. Guide progress uses browser storage. |

Market calculations use copper unless a display or portfolio field is expressed in gold. Calculations typically apply a simulated 5% sale commission. Inferred sales, displayed offers, projections, and backtests have distinct meanings. See [Baseline audit](AUDIT.md) for limitations.

The item analysis derives hourly and day-of-week medians from the same selectable 7-, 14-, 21- or 30-day window. The window ends at the newest available price and records the actual date range shown. Observations are grouped in the PC's local time zone. The summary and the per-day suggestions require a minimum number of observations and a price difference before ranking two slots. Changing the window reuses the loaded history.

The wishlist loads history only for the selected item, through the shared market-scoped cache. Its default chart shows observed minimum prices over the seven days ending at the last priced sample. The dashed reference uses the AHledger seven-day quote when available and falls back to the median of those TK.GG observations. Daily medians use the local calendar and leave gaps for unobserved days. Cycles, projections and order-book analysis are available separately in the selected-item panel.

Historical price, stock and sales charts share the 24-hour, seven-day, 30-day and full-history presets. Cycle presets choose the observation window before aggregation. Drag selection zooms along the horizontal axis without changing the source series. Candlestick selection translates selected buckets back to their source observations before recalculating the chart. The enlarged view keeps its own viewport and CSV scope. The provider currently returns up to 720 hours, so the 30-day and full-history choices can show the same data.

The currency formatter converts gold amounts to integer copper for presentation and uses local, embedded artwork in the HTML and charts. Stored and exported values keep their existing numeric units.

Craft Intelligence defaults to pricing direct ingredients as purchases from the lowest available auction or vendor quote. Missing ingredient quotes make a recipe unpriceable in this mode. The alternative enables recursive crafting when it lowers cost. The preference is stored with other UI settings. A recipe's component choices override that default for all occurrences of the selected item ID in the plan while the workspace is open. Costs, whole batches, commission, and margins are recomputed from the resulting plan. The recipe catalogue provides no cooldown data, so the estimate does not add a time cost.

Portfolio entries accept coins as whole denominations. A lot total is converted to the existing unit price in gold without rounding to whole copper per item. The same conversion applies to gross sale amounts before the existing fee and weighted average cost calculations.

The portfolio suggests item names from the current market snapshot and that market's named watchlists. Exact names are resolved to numeric IDs at submission. Names shared by multiple IDs are labelled with the ID in the suggestions, and manual ID entry remains available for items absent from the local data.

## Persistence

The Go service stores `portfolio.json`, `wishlist.json`, `tracked.json`, and `preferences.json` in `%APPDATA%\KazeMarketTrader` on Windows. The service bounds incoming writes, validates JSON syntax, serializes access within one process, backs up an existing file to `.json.bak`, and replaces it via a temporary file. The temporary Edge profile and ephemeral origin make browser storage, including academy progress, unreliable across launches.

## Source layout

The runtime frontend uses embedded HTML, CSS and JavaScript. Go serves the same craft engine that the Node tests load, and the engine exposes structured fabrication and purchase steps. Recipe views use the item catalogue returned with TK.GG recipes to label materials, including vendor-only items. The portfolio browser implementation still has a separate test copy with different fallback name resolution. The exposure test also contains a copy of the function it exercises. Build and legacy installation helpers are PowerShell scripts.
