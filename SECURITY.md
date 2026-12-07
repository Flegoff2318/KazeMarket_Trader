# Security

Report suspected vulnerabilities privately through GitHub's [private vulnerability reporting](https://github.com/Flegoff2318/KazeMarket_Trader/security/advisories/new) when enabled. If it is unavailable, contact the repository owner privately before sharing reproduction details. Include the affected commit or version, impact, and the minimum evidence needed to reproduce the issue. Redact tokens and user data.

The v0.18.1 baseline binds its HTTP server to loopback, checks Host and Origin, rejects requests marked cross-site, and bounds local writes and proxied response size. Local files contain user activity and should be handled as private. The application baseline is unsigned. Verify provenance and signatures when a signed distribution becomes available.

The current review and remediation priorities are in the [baseline audit](AUDIT.md). The project does not define a security support period for this baseline.
