# Third-party notices

| Dependency | Use and attribution |
| --- | --- |
| Go standard library | Builds the embedded server and Windows launcher. See the [Go license](https://go.dev/LICENSE). The module declares no external Go dependencies. |
| Microsoft Edge | Hosts the v0.18.1 desktop UI in app mode. Users supply their installed browser. |
| Animated Coins | Gold, silver, and copper by Clint Bellanger for Liberated Pixel Art, from [Animated Coins on OpenGameArt](https://opengameart.org/content/animated-coins) under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/). Each icon uses a single cropped frame from the original sprite sheet, excluding the ground shadow. |
| NSIS | Builds the optional graphical Windows installer. See the [NSIS license](https://nsis.sourceforge.io/License). |
| TK.GG Auction House | Market directories and snapshots, item history, recipes and vendor data. The UI links to TK.GG. Its [data documentation and fair-use guidance](https://auctionhouse.tk.gg/data/) describe fetch cadence, attribution and the upstream Blizzard source. Confirm bulk, redistribution and commercial rights with the provider before expanding use. |
| AHledger | Optional market price tables and seven-day median reference. The UI includes provider credit. The [developer terms](https://ahledger.com/developers#terms) specify placement, link treatment, cache retention and commercial-use conditions. |

The AHledger terms reviewed on 7 December 2026 describe access and retention changes starting 10 December 2026. Verify anonymous access to the exact price-table endpoint after the change. The baseline uses a homepage attribution link and a session memory cache based on table age. The link needs the requested `rel` attribute, and retention needs verification against the provider response cache policy. Obtain any required permission before commercial use or keeping provider responses for archives, datasets, or models.

World of Warcraft is a Blizzard Entertainment trademark. Confirm applicable Blizzard terms and branding rights for any future distribution or bundled data. The inherited repository license covers project source. Provider data and branding follow their applicable terms.
