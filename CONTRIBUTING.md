# Contributing to Jira Punch

Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md).

Thanks for your interest in improving Jira Punch. This is a small, mostly
solo-maintained project, so please open an issue to discuss anything beyond
a small, obvious fix before investing time in a PR — it avoids wasted work
on either side.

## Development setup

Requires Go 1.26+, Node.js 24+ (see `frontend/.nvmrc`), and the [Wails CLI](https://wails.io/docs/gettingstarted/installation).

```bash
wails dev
```

Runs the app with hot reload. See the [README](README.md#testing-without-a-real-jira-server)
for `cmd/mockjira`, a standalone mock Jira server so you can test changes
without a real Jira instance or credentials.

## Before opening a PR

CI runs these checks on every PR; please run them locally first:

```bash
gofmt -l $(git ls-files '*.go')   # must print nothing
go vet ./...
go build ./...
go test ./...
```

```bash
cd frontend && npm test && npm run build
```

If you changed Go dependencies, also run `go mod tidy` and commit the result.

## Commit style

- Keep commits focused and scoped to one change.
- Write the "why", not just the "what" — the diff already shows what changed.
- Please sign off your commits (`git commit -s`) per the [Developer Certificate
  of Origin](https://developercertificate.org/).

## Code style

- Go: standard `gofmt` formatting, no linter beyond `go vet`.
- Frontend: Vue 3 `<script setup>`, Vuetify components; no new UI library
  without discussion first.
- Don't add abstractions or config options for hypothetical future needs —
  keep changes scoped to what they fix or add.

## Reporting bugs

Open a GitHub issue with: what you expected, what happened, and your OS/
Jira Server-or-Data-Center version. For anything that looks like a security
issue, see [SECURITY.md](SECURITY.md) instead of opening a public issue.
