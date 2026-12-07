# Privacy

## Local records

KazeMarket Trader stores manually entered positions and sales, watchlists, tracked items, UI preferences, notes, local alert rules, and paper-trading state under `%APPDATA%\KazeMarketTrader`. These JSON files and their backups are readable to anyone with access to the user's files. The app creates an isolated temporary Edge profile. Academy progress uses storage scoped to that browser origin and may be lost between launches.

Backups and CSV exports are regular files. Keep them in a private location and choose carefully what to share. The legacy uninstall script keeps the application data directory. To remove local records, close the app and remove the data directory and any copies or exports you created.

## Network requests

The Go service requests public auction market, item, recipe, and price-table data from TK.GG and AHledger over HTTPS. Providers receive ordinary connection information, including the network address, and the market or item identifiers requested. The application stores portfolio, wishlist, and preference files locally. Item requests triggered from a watchlist may still expose the queried item IDs to the provider.

The audited source contains no account sign-in, application telemetry integration, or user-data upload feature. Links opened in Edge and Edge's own network behavior are subject to their respective privacy policies. See [Third-party notices](THIRD_PARTY_NOTICES.md) for the provider references.
