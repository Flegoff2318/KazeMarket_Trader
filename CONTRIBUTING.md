# Contributing

Create a `feature/*`, `fix/*`, or `release/*` branch from `main` and open a pull request. Use Conventional Commit messages. Describe observed behavior, compatibility effects, and test results. An owner must approve a merge or stable release.

Run the commands in [README](README.md) and report the Go and Node versions used. For changes to calculations, use synthetic fixtures and exercise the JavaScript embedded in the application. For changes to persistence or packaging, verify a fresh Windows install, upgrade from a copy of representative legacy files, and check that uninstall preserves those files.

Use requests sparingly when checking provider compatibility and observe the providers' attribution and data-use terms. Keep credentials, personal data, and release artifacts out of patches. See [engineering instructions](AGENTS.md) and [security reporting](SECURITY.md).
