# Engineering instructions

## Scope and design

- Maintain the public standalone edition. Keep ClickHouse, Docker, autonomous collection services, and private Analytics code and data outside this repository.
- Preserve existing business features, saved data compatibility, and UI themes. Treat any feature removal as an explicit product decision.
- Prefer maintainable, modular designs. Reuse existing code and review dependencies before adding them.
- Separate observed results, assumptions, and open questions. Challenge technically incorrect assumptions and report test outcomes from actual runs.
- Document architectural decisions and their trade-offs.

## Git and releases

- Treat `main` as the stable public branch. The initial repository bootstrap may land there directly. After bootstrap, submit development through pull requests from `feature/*`, `fix/*`, or `release/*`.
- Use atomic commits with descriptive Conventional Commit messages. Preserve existing history and avoid force-pushes.
- Obtain explicit owner approval before merging any pull request, publishing a stable release, changing the project license, or undertaking destructive operations or major architectural changes.
- Keep generated binaries and archives, credentials, local configuration, and user data out of Git.

## Security and data

- Apply least privilege to runtime code, desktop bindings, CI jobs, and release credentials.
- Validate external responses and user inputs at the relevant boundary. Restrict any local HTTP listener to loopback.
- Preserve Windows security controls and disclose unsigned builds accurately.
- Preserve user data during upgrades and migrations. Validate backward compatibility with representative legacy data and make interrupted migrations recoverable.

## Quality gates

- Run Go and JavaScript unit tests, static analysis, dependency and vulnerability review, and a Windows x64 build.
- Exercise the UI and test backward compatibility where the environment permits it. Report failed and unavailable checks explicitly.
- Write source, comments, commits, and technical documentation in English. Use French for communication with the owner.
