# Ayase

A terminal inbox for GitHub pull requests. Switch between review requests, your own PRs, and Dependabot PRs, read descriptions, and inspect CI status without leaving your terminal.

## Prerequisites

- **Go** 1.27.4 or later
- **GitHub CLI (`gh`)** installed and authenticated:
  ```sh
  gh auth status --hostname github.com
  # If not signed in:
  gh auth login --hostname github.com
  ```
- **Glow** *(optional)*: Renders PR descriptions as Markdown when available in `PATH`.

## Installation & Quick Start

Install the binary from the repository root:

```sh
go install ./cmd/ayase
```

Ensure Go's binary directory (`$(go env GOBIN)` or `$(go env GOPATH)/bin`) is in your `PATH`, then run:

```sh
ayase
```

To run directly from source without installing:

```sh
go run ./cmd/ayase
```

## Usage & Search Scope

Ayase searches repositories accessible to your authenticated `gh` account. It loads the review tab at startup and fetches the other tabs when you first open them. Search results appear as they arrive. The active tab refreshes every hour by default, and Ayase refreshes older results when you revisit a tab. Each search fetches up to 100 PRs by default.

### Tabs

| Tab | Included Pull Requests |
| --- | --- |
| `Need to review` | Open PRs requesting review from you or your teams (excludes drafts and Dependabot by default). |
| `Mine` | Open PRs created by you, including drafts. |
| `Dependabot` | Open PRs created by Dependabot that are assigned to you or request your review directly. |

### CLI Options

| Flag | Description | Default |
| --- | --- | --- |
| `-scope <owner/repo>` | Restrict all tabs to the specified repository (repeatable). | All accessible repos |
| `-repo <owner/repo>` | Override the repository scope for the `Dependabot` tab (repeatable). | Inherits `-scope` |
| `-exclude-repo <owner/repo>` | Exclude a repository from all tabs (repeatable). | None |
| `-team <org/team-slug>` | Include review requests for an additional team (repeatable). | User's teams |
| `-include-dependabot` | Include Dependabot PRs in the `Need to review` tab. | `false` |
| `-limit <int>` | Maximum number of PRs fetched per search. | `100` |
| `-interval <duration>` | Auto-refresh interval (e.g., `30m`, `1h`). | `1h` |

Run `ayase -help` for all available flags.

## Keybindings & Mouse Controls

| Action | Key / Mouse |
| --- | --- |
| Switch tabs | `Tab`, `Shift+Tab`, or click tab |
| Navigate list | `↑`, `↓`, or mouse wheel |
| Scroll details | `↑`, `↓`, `Page Up`, or `Page Down` |
| Select text in details | Drag with the mouse using your terminal or multiplexer |
| Switch between description and comments | `c` in PR details |
| Open PR details | `Enter` or click PR row |
| Back to list | `Delete` or `Backspace` |
| Open PR in browser | `o` |
| Filter by repository | `/` (or click `Repo:`), type query, `Enter` |
| Refresh the current tab | `r` |
| Quit | `q` or `Ctrl+C` |

The list shows unread conversation comments for the current Ayase session. Opening the comments view marks the fetched comments as read. The count uses the difference from the last viewed total, so deletions can affect it. GitHub notification read state is managed separately.

## Agent Skill

Install the Ayase skill via [Vercel's Skills CLI](https://github.com/vercel-labs/skills/blob/main/docs/commands.md#skills-add) (`npx` required):

```sh
# Install in the current project from GitHub
npx skills add yumuranaoki/ayase --skill ayase

# Install globally or target a specific agent
npx skills add yumuranaoki/ayase --skill ayase --global --agent claude-code # or codex

# Install from a local checkout (run from repo root)
npx skills add . --skill ayase
```

Invoke the skill using `/ayase` in Claude Code or `$ayase` in Codex. *(Requires `ayase` installed and `gh` authenticated.)*

## Development

### Repository Layout

- `cmd/ayase/` — CLI entrypoint, terminal UI, GitHub client, and tests
- `skills/ayase/` — Ayase Agent Skill definition
- `docs/` — Specifications and design notes
- `go.mod`, `go.sum` — Go module definition and dependencies

### Running CI Checks Locally

Install [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) **v2.15.0** (matching CI), then run the verification suite from the repository root:

```sh
gofmt -l cmd
go vet ./...
golangci-lint run
go test -race ./...
```
