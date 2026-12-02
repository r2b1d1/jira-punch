# Jira Punch

A lightweight desktop timesheet for self-hosted Jira (Server/Data Center). Jira Punch shows your tracked issues in a weekly/monthly grid, lets you log or edit work directly from a cell, and exports the period to Excel — without opening Jira in a browser.

Built with [Wails](https://wails.io) (Go backend, native webview), Vue 3 + Vuetify, and [AG Grid](https://www.ag-grid.com) for the timesheet table.

## Features

- **Sign in with a Personal Access Token** — domain + PAT, no account creation. The token is kept in memory only; it's never written to disk, so you re-enter it each time you launch the app or sign out.
- **Week / Month / Period views** — pick a period type from the dropdown, step through with the arrows or jump back to today. "Period" lets you pick an arbitrary custom date range.
- **One row per tracked issue** — every issue currently assigned to you, plus any issue you logged time on in the period (even if it's not yours or already closed). Closed issues are hidden by default; toggle "Include closed issues" to show them.
- **Click a cell to log work** — enter worked time and a description; date defaults to the day you clicked. Original/remaining estimate are shown read-only for context.
- **Edit in place** — clicking a cell that already has a single logged entry lets you edit that entry (time + description), instead of adding a second entry on top of it.
- **Weekends and public holidays highlighted in red** when nothing was logged. Holidays are fetched from the free [Nager.Date](https://date.nager.at) API for the country picked from the ⋮ menu (defaults to France; "None" turns holiday highlighting off). The choice is remembered across launches.
- **Sortable, resizable, stuck-in-place Issue/Logged columns** (powered by AG Grid) — click the "Issue" header to sort by key; drag any column edge to resize; the Issue and Logged columns stay pinned while the day columns scroll.
- **Total in hours or days** (toggle), and an **Excel export** (`.xlsx`) of the current view, with per-issue and grand totals.
- **Click an issue's key chip** to open it in your browser.
- **English / French UI**, auto-detected from your system locale, switchable from the ⋮ menu. Light/dark theme follows your OS preference and is also switchable there. Language, theme, holiday country and the hours/days total toggle are all remembered across launches.

## Installation

Download the archive for your platform from the [Releases](../../releases) page. Each release includes a `SHA256SUMS.txt`; you can check a download against it, e.g. `sha256sum -c SHA256SUMS.txt --ignore-missing` on Linux or `Get-FileHash <file> -Algorithm SHA256` on Windows.

The binaries are not code-signed, so the first launch needs one extra step:

- **Windows** — if SmartScreen shows a warning, click **More info** → **Run anyway**.
- **Linux** — install the GTK 3 and WebKitGTK 4.1 runtime libraries (`libgtk-3-0` and `libwebkit2gtk-4.1-0` on Debian/Ubuntu).

Linux and Windows builds only — there's no macOS build (no Mac available to maintain/test it).

## Requirements

- A self-hosted Jira instance (Server or Data Center) reachable at a domain/URL, using **REST API v2**.
- A **Personal Access Token** for that Jira account (Jira profile → Personal Access Tokens). Authentication uses `Authorization: Bearer <token>` — this is not the same as a Jira Cloud API token (email + token / Basic Auth), which this app does not support.

### Signing in

On first launch, enter:
- **Jira domain** — e.g. `jira.example.com` (no `https://` needed; it's assumed. Plain `http://` is refused for anything except localhost (e.g. `http://localhost:8089` for the local mock server below), so your token is never sent unencrypted.)
- **Personal access token**.

### Worked time format

Jira's duration grammar only understands English unit letters (`w`/`d`/`h`/`m`), regardless of what language your Jira instance displays in. Jira Punch normalizes common French shorthand automatically (`2j` → `2d`, `1 semaine` → `1w`, `3 heures` → `3h`, `30 minutes` → `30m`), so you can type naturally in either language; anything else is passed through for Jira itself to validate.

## Development

Requires Go 1.26+, Node.js 24+ (see `frontend/.nvmrc`), and the [Wails CLI](https://wails.io/docs/gettingstarted/installation) (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```bash
wails dev
```

Runs the app with hot reload for the frontend. A dev server is also available at http://localhost:34115 if you want to open it in a regular browser (useful for inspecting with browser devtools; Go-bound methods are only callable from inside the actual Wails window, not a plain browser tab).

### Testing without a real Jira server

`cmd/mockjira` is a small standalone Go program that simulates the Jira endpoints this app uses (`myself`, issue search, worklogs), with a handful of dummy issues:

```bash
go run ./cmd/mockjira
```

It listens on `http://localhost:8089` by default and prints the token to use (`mock-token`). Point Jira Punch's login screen at `http://localhost:8089` with that token to exercise the full app — including period switching, logging/editing work, closed-issue filtering, and Excel export — without touching a real Jira instance. Flags: `-port` and `-token` to override the defaults.

### Logs

Jira Punch writes `jira-punch.log` to your per-user config directory (`%AppData%\jira-punch` on Windows, `~/.config/jira-punch` on Linux), readable only by you. It logs Jira API calls only when they fail — successful calls aren't logged — including the first 512 bytes of the request and response bodies, which is usually enough to see why Jira rejected something. The log is rotated at 1 MiB, keeping one previous file (`jira-punch.log.1`). Check it before sharing: bodies can contain worklog text.

## Building

```bash
wails build                        # current platform, standalone binary
wails build -platform windows/amd64
wails build -platform windows/amd64 -nsis   # also produce a Windows installer
```

Output goes to `build/bin/`. By default `wails build` does **not** produce an installer — pass `-nsis` explicitly if you want one.

## CI & releases

GitHub Actions workflows live in `.github/workflows/`:

- **CI** (`ci.yml`) — runs on every push to `main` and every pull request: frontend tests and build, `gofmt`, `go mod tidy` drift, `go vet`, `go build`, `go test`, plus a vulnerability scan (`govulncheck` and `npm audit --omit=dev`, failing on high severity). CI uses the latest stable Go toolchain so standard-library vulnerabilities are caught early; when `govulncheck` flags one, bump the `toolchain` line in `go.mod`.
- **Build** (`build.yml`) — runs on pushes to `main` and on manual dispatch. Generates `THIRD_PARTY_NOTICES.txt` (via `scripts/gen-notices.mjs`) and builds Linux amd64/arm64 and Windows amd64/arm64 (portable archive each) with the Go toolchain pinned by `go.mod`, uploaded as workflow artifacts named `jira-punch_<version>_<os>_<arch>`. The Windows targets are cross-compiled from a Linux runner (Wails' Windows backend has no CGO dependency, so no mingw toolchain is needed) — only the Linux targets build on their native/arm64 runners, for the CGO webkit2gtk bindings. Untagged builds are versioned `dev-<short sha>`. The version is taken from the git tag and stamped into `wails.json` and `frontend/package.json` at build time; the committed files keep `0.0.0` as a placeholder.
- **Dependency report** (`deps-report.yml`) — every Monday (or on manual dispatch), writes a report to the run's summary page: `govulncheck`, `npm audit`, Go direct dependencies with newer versions, and `npm outdated`. It only reports and never fails or opens PRs.
- **Dependabot** (`.github/dependabot.yml`) — tracks Go modules, npm packages and the pinned GitHub Actions with `open-pull-requests-limit: 0`, so it never opens pull requests.
- **Release** (`release.yml`) — pushing a tag like `v1.2.0` runs the build workflow at that version and publishes a GitHub Release with all archives and a `SHA256SUMS.txt`, with notes generated from the commits since the previous release. Tags with a suffix (`v1.2.0-rc1`) are published as prereleases. Malformed tags are rejected before anything is built.

### Cutting a release

```bash
git tag v1.2.0
git push origin v1.2.0
```

To retry a failed release, re-run the failed jobs from the Actions tab (the release is only created once every build has succeeded).

## Disclaimer

Jira Punch is an independent project. It is not affiliated with, endorsed by or sponsored by Atlassian. Jira is a trademark of Atlassian Pty Ltd.

## License

Licensed under the [MIT License](LICENSE). The app icon and logo (`build/appicon.png`, `frontend/public/logo.png`) are original artwork created for this project and are covered by the same license. The bundled Nunito font is under the SIL Open Font License; full third-party license texts ship with each release as `THIRD_PARTY_NOTICES.txt`.
