# Security Policy

## Supported versions

Only the latest released version is supported. Please update before
reporting an issue to confirm it's still reproducible.

## Reporting a vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Use GitHub's private vulnerability reporting instead: go to the
[Security tab](../../security/advisories/new) of this repository and click
"Report a vulnerability". This opens a private conversation with the
maintainer.

If that's not available, open an issue asking for a private contact without
describing the vulnerability, and you'll be followed up with.

## Scope

Jira Punch is a desktop client that talks to a self-hosted Jira Server/Data
Center instance over its REST API, authenticated with a Bearer personal
access token. Relevant security properties of the current design:

- The PAT is kept in memory only for the session; it is never written to
  disk, so there's nothing to leak from local storage.
- Failed-request logging (`jira-punch.log`) includes the request/response
  body for debugging but never the `Authorization` header, so a shared log
  file cannot leak a token.
- `cmd/mockjira` is a test-only mock server with a hardcoded default token;
  it is not meant to be exposed or used against real data.

Reports about the mock server's intentionally-weak "auth" are out of scope
unless you've found a way it affects the real app.
