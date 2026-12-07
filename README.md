# KazeMarket Trader

KazeMarket Trader is a standalone World of Warcraft Forever auction-house analysis tool for Windows x64. The v0.18.1 source baseline includes a market screener, charts and historical analysis, crafting estimates, portfolio accounting, watchlists, alerts, and paper trading. Its French interface includes five themes. The application cannot place auctions or execute in-game trades.

## Desktop v0.18.1

Run `KazeMarketTrader.exe` after building it from the repository root. This edition opens an isolated Microsoft Edge app-mode window and runs a Go service on a random loopback port. Closing the Edge process ends the service. Market data requires internet access. End users need Microsoft Edge for this baseline.

The optional legacy `Install-KazeMarket.ps1` copies an adjacent executable to the current user's local Programs directory and creates a Start menu shortcut. `Uninstall-KazeMarket.ps1` removes the executable and shortcut. The baseline build is unsigned.

User files live in `%APPDATA%\KazeMarketTrader`. Close every instance before upgrading or backing up. `Backup-KazeMarket.ps1` copies the four JSON files and available backups to a timestamped folder. Keep the backup private if it contains portfolio activity or notes.

## Build and verify

Use a maintained Go toolchain that satisfies the Go 1.23 module directive and Node.js for the JavaScript tests. The Go application uses only the standard library. The frontend is embedded and requires no npm installation.

```powershell
go test ./...
go vet ./...
node --test craft-engine.test.js exposure-engine.test.js portfolio-engine.test.js
.\build.ps1
```

`build.ps1` writes `KazeMarketTrader.exe` in the repository root and displays its SHA-256 digest. The digest checks file integrity. Windows publisher identity requires a valid code signature.

TK.GG supplies market data, and AHledger supplies an optional price comparison. Review provider terms and attribution requirements before distributing or changing the integration. See [Third-party notices](THIRD_PARTY_NOTICES.md).

## Project documentation

- [Architecture](ARCHITECTURE.md) and [baseline audit](AUDIT.md)
- [Security](SECURITY.md) and [privacy](PRIVACY.md)
- [Contributing](CONTRIBUTING.md) and [engineering rules](AGENTS.md)
- [Changelog](CHANGELOG.md) and [roadmap](ROADMAP.md)
- [Repository license](LICENSE)
