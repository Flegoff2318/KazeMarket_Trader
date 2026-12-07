# v0.18.1 source baseline audit

Reviewed 7 December 2026 on Windows x64. This report covers the supplied standalone source, its build and test scripts, and the existing GitHub history. The supplied executable was identified and checked against its manifest. This report describes the source baseline and the scope of its verification.

## Inventory

| Files | Role |
| --- | --- |
| `main.go`, `desktop_windows.go`, `desktop_other.go` | Embedded UI, loopback HTTP service, provider proxy and file storage, Windows Edge launcher, non-Windows fallback. |
| `index.html` | Runtime HTML, styles, charts, market analytics, portfolio, settings, and educational content. |
| `craft-engine.js`, `portfolio-engine.js` | Standalone calculation modules exercised by Node tests. |
| `hardening_test.go`, `craft-engine.test.js`, `portfolio-engine.test.js`, `exposure-engine.test.js` | Existing tests for the HTTP guard, file replacement, recursive crafts, portfolio arithmetic, and exposure grouping. |
| `build.ps1`, `Install-KazeMarket.ps1`, `Uninstall-KazeMarket.ps1`, `Backup-KazeMarket.ps1` | Windows GUI build, legacy per-user shortcuts and executable install, uninstall, and local backup. |
| `go.mod` | Go 1.23 module directive and zero external module requirements. There is no npm manifest or installed frontend dependency in the supplied tree. |
| `KazeMarketTrader.exe`, `SHA256SUMS.txt`, `README.txt` | Original unsigned Go 1.23.2 executable, distribution manifest, and mixed-language distribution notes. These supplied files are local. The 17 manifest entries matched the supplied files. |

The original workspace had no Git metadata. The remote already had one commit containing an MIT license. The baseline uses that commit as its parent. The source inventory and application data paths are documented in [Architecture](ARCHITECTURE.md).

## Findings

| Priority | Observed condition | Follow-up |
| --- | --- | --- |
| High | User or provider-derived values feed some HTML templates. Several fields are escaped, but saved alert numeric fields are rendered as HTML without a storage schema. The page uses inline scripts and event handlers and has no Content Security Policy. | Validate schemas and create DOM text nodes at trust boundaries. Test hostile data fixtures and enforce a compatible restrictive content policy before exposing desktop bindings. |
| High | The HTTP guard protects the browser origin. Other local processes can reach the same loopback listener. The lock for data saves is process-local, and independent instances share the same files. Writes replace whole documents, while startup can save preferences automatically. | Give the native host a narrow capability boundary and enforce single-instance ownership or cross-process coordination. Validate inputs and prevent stale or default state from overwriting valid files. Verify interrupted replacement and recovery on Windows. |
| High | The proxy accepts provider path prefixes and passes along arbitrary remaining paths and query strings. The HTTP client follows redirects by default. Responses have a byte cap but lack schema or media-type validation, and truncation may be passed through with the upstream status. | Allowlist endpoint shapes and parameters, restrict redirect destinations, use request-aware timeouts and cancellation, and reject oversize or malformed responses as a whole. |
| High | AHledger returned an anonymous price table with a 60-second cache lifetime. The application accepts a table based on a 24-hour snapshot age and retains derived values in the session without tracking the response cache lifetime. The credit link lacks the provider's requested `rel` attribute. | Check the announced 10 December access changes and enforce provider cache policy and attribution. Keep the optional provider degraded gracefully. See [Third-party notices](THIRD_PARTY_NOTICES.md). |
| Medium | Market export quotes item names as CSV but does not neutralize spreadsheet formulas. | Apply spreadsheet-safe encoding for exported text and verify round trips with realistic fixtures. |
| Medium | The checkout includes an unsigned original executable built with Go 1.23.2. The release manifest matched the file bytes. | Rebuild with a current patched toolchain and treat this file as a local historical artifact. Report signature status separately from checksums. |
| Medium | Tests cover duplicated frontend code. The portfolio module and browser copy differ in fallback name resolution. The exposure test runs its own function copy. | Make the runtime import the tested modules and add browser regression coverage using synthetic data. |
| Medium | Browser storage is tied to an ephemeral port and profile, so guide progress is not reliably durable. Current and legacy portfolio shapes both occur. Windows file operations and script-driven upgrades need broader compatibility coverage. | Define versioned, reversible storage changes and verify backups, legacy formats, explicit recovery, and preserved preferences in a clean Windows environment. |
| Medium | TK.GG refresh pacing is enforced in session. Wishlist history can fan out across multiple requests. Raw Go client and file errors can reach the UI. | Add shared provider throttles and bounded request concurrency, keep useful general user messages, and retain technical diagnostics locally. |
| Low | Stale labels include the Analytics document title, the Portable header, and the Craft Intelligence internal version label. The monolithic frontend and legacy navigation remnants make ownership hard to trace. The legacy uninstaller leaves its own script and provides no Windows uninstall registration. | Align branding and simplify navigation after adding coverage. Replace legacy installation with a graphical installer and standard uninstall registration. |

Manual inspection of the supplied text and source found no hardcoded credentials, personal records, or private Analytics implementation. The word Analytics appears in legacy branding and historical distribution notes. No provider data archive or user configuration file was supplied.

## Validation scope

- The original distribution manifest matched all 17 listed files. Authenticode inspection returned `NotSigned`.
- Gitleaks v8.30.1 reported no findings in the inherited commit or the staged source. Git's whitespace check reported two existing trailing spaces in the embedded CSS. They are retained to preserve the supplied source.
- Both Go unit tests passed with 21.5% statement coverage. They cover the HTTP Host, Origin and method guard and successive writes through the backup helper. Module verification and `go vet` passed. The Windows amd64 GUI build succeeded with Go 1.27.4.
- The source `govulncheck` run on Go 1.27.3 reported [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859) in the Go standard library. The source scan on the patched Go 1.27.4 toolchain reported no vulnerabilities.
- All three Node.js 24.15.0 suites passed. They cover the standalone engines and the copied exposure calculation. Syntax checks passed for all five JavaScript files, the embedded script, and all four PowerShell scripts.
- A headless Edge smoke test using synthetic responses verified dashboard startup, default market and market row rendering, all five theme choices, theme persistence requests, reading a legacy portfolio lot, and the current-format portfolio write payload.
- Provider samples returned HTTP 200 for TK.GG market discovery (30 houses), its EU PvP Horde snapshot (7,316 items), and the anonymous AHledger EU PvP Horde `AHL1` table (7,214 rows). These samples cover three specific requests.
- Full Windows desktop lifecycle, installer and uninstaller execution against a clean Windows installation, and upgrade and rollback on a real profile remain release acceptance tests.
