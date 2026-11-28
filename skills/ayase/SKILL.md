---
name: ayase
description: Run, install, or troubleshoot Ayase, the GitHub PR inbox TUI for a terminal or Herdr pane. Use for Ayase repository filters, review requests, Dependabot, or launching Ayase from another checkout.
---

# Ayase

Ayase uses the active github.com credentials from `gh`. Check `command -v ayase` and `gh auth status --hostname github.com` when diagnosing startup or account issues.

If the binary is missing or older than the checkout, run `go install ./cmd/ayase` from the Ayase repository root. Go installs into `go env GOBIN` when set and otherwise into the first GOPATH entry's `bin` directory. Run the installed binary from any working directory.

- Run `ayase` for all searches. Use repeated `-scope owner/repo` flags to scope Need to review and Mine and, by default, Dependabot. Use repeated `-repo owner/repo` flags to choose separate Dependabot repositories. Use repeated `-exclude-repo owner/repo` flags to exclude repositories from every tab.
- Press `/` or click `Repo:` to filter the fetched rows by owner/repo substring. Enter applies the filter, Esc cancels, and Ctrl+U clears the input. Use `-scope` or `-repo` to search a repository omitted by the result limit.
- Need to review includes personal and team review requests and excludes Dependabot by default. Use `-include-dependabot` to include it. Diagnose missing items using the active account, repository scope, on-screen filter, and refresh status. Press `r` to refresh.
- The Dependabot tab shows only open Dependabot PRs assigned to the active account or requesting its review directly. Dependabot is identified through the GitHub App search qualifier and the `dependabot[bot]` author login. Repository labels can also be present on human-authored PRs.
