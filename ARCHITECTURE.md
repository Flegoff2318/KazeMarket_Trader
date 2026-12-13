# Architecture

## Runtime

`main.go` embeds `index.html`, creates a per-user configuration directory, and binds an HTTP server to `127.0.0.1:0`. The server exposes the page, a provider proxy, and four local JSON routes. It applies exact Host and HTTP Origin rules, browser fetch metadata checks, and server timeouts. Its proxy uses a Go HTTP client and the standard library.

`desktop_windows.go` launches Microsoft Edge in app mode with a temporary profile. The embedded page opens a loopback event stream so the server can track the window across browser process handoffs and page reloads. The server stops shortly after the final window disconnects. `desktop_other.go` supplies non-Windows stubs, and the non-Windows code path serves the page from a foreground process. Windows x64 is the supported build target.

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

## Persistence

The Go service stores `portfolio.json`, `wishlist.json`, `tracked.json`, and `preferences.json` in `%APPDATA%\KazeMarketTrader` on Windows. The service bounds incoming writes, validates JSON syntax, serializes access within one process, backs up an existing file to `.json.bak`, and replaces it via a temporary file. The temporary Edge profile and ephemeral origin make browser storage, including academy progress, unreliable across launches.

## Source layout

The runtime frontend is one HTML file with inline CSS and JavaScript. The adjacent craft and portfolio modules support Node tests. The browser currently uses inline copies, with a different fallback name in the portfolio implementation. The exposure test also contains a copy of the function it exercises. Build and legacy installation helpers are PowerShell scripts.
