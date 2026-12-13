# KazeMarket Trader

KazeMarket Trader is a standalone World of Warcraft Forever auction-house analysis tool for Windows x64. The v0.18.1 source baseline includes a market screener, charts and historical analysis, crafting estimates, portfolio accounting, watchlists, alerts, and paper trading. Its French interface includes five themes. The application cannot place auctions or execute in-game trades.

## Install on Windows

When an installer is attached to a release, open [GitHub Releases](https://github.com/Flegoff2318/KazeMarket_Trader/releases), expand **Assets**, and download **KazeMarketTrader-Setup-x64.exe**. Double-click it, follow the wizard, then launch **KazeMarket Trader** from the Start menu. This edition uses Microsoft Edge and requires internet access for market data.

The wizard installs for the Windows account that runs it. To remove the app, open **Settings → Apps → Installed apps**, find **KazeMarket Trader**, and choose **Uninstall**. Your application data stays in `%APPDATA%\KazeMarketTrader` through upgrades and uninstallation. Close the app before upgrading or backing up.

## Run a source build

Run `KazeMarketTrader.exe` after building it from the repository root. This edition opens an isolated Microsoft Edge app-mode window and runs a Go service on a random loopback port. The service stops shortly after the app window closes. Market data requires internet access. End users need Microsoft Edge for this baseline.

`Backup-KazeMarket.ps1` copies the four JSON files and available backups to a timestamped folder. Keep the backup private if it contains portfolio activity or notes. The original PowerShell installation helper remains available for source checkouts.

## Build and verify

Use a maintained Go toolchain that satisfies the Go 1.23 module directive and Node.js for the JavaScript tests. The Go application uses only the standard library. The frontend is embedded and requires no npm installation.

```powershell
go test ./...
go vet ./...
node --test craft-engine.test.js exposure-engine.test.js portfolio-engine.test.js
.\build.ps1
```

`build.ps1` writes `KazeMarketTrader.exe` in the repository root and displays its SHA-256 digest. The digest checks file integrity. Windows publisher identity requires a valid code signature.

On a Windows build machine with [NSIS 3](https://nsis.sourceforge.io/Download) installed, run `.\Build-Installer.ps1` to compile the app and write `dist\KazeMarketTrader-Setup-x64.exe`. The output is an unsigned candidate unless it goes through the publisher’s signing process. Approved release assets belong under GitHub Releases.

TK.GG supplies market data, and AHledger supplies an optional price comparison. Review provider terms and attribution requirements before distributing or changing the integration. See [Third-party notices](THIRD_PARTY_NOTICES.md).

## Project documentation

- [Architecture](ARCHITECTURE.md) and [baseline audit](AUDIT.md)
- [Security](SECURITY.md) and [privacy](PRIVACY.md)
- [Contributing](CONTRIBUTING.md) and [engineering rules](AGENTS.md)
- [Changelog](CHANGELOG.md) and [roadmap](ROADMAP.md)
- [Repository license](LICENSE)
