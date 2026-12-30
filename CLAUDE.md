# Braise

Self-hosted vault for environment variables: change a value in a web page, the application receives it over a WebSocket, live or through a restart at a chosen time. `docs/PLAN.md` says what to build, `docs/DECISIONS.md` why it is built this way, `docs/SECURITY.md` what is protected.

This repository is **public**. Never write a real secret, a personal address, or the name of a private project in code, tests, commits or docs.

## Layout

- `cmd/braise-server`, `cmd/braise`: the server and the launcher (`braise run -- command`).
- `internal/core`: business rules (states, plans, refusals). `internal/store`: SQLite. `internal/vault`: encryption.
- `internal/server`: HTTP, WebSocket. `internal/launcher`: process supervision, local copy, hot file.
- `internal/proto`: messages shared by both sides. Changing one is a compatibility decision.
- `web`: Preact interface, built into `internal/webui/dist` and embedded.
- `node`: optional Node module for hot values. `e2e`: Playwright tests with the real binaries.
- `docs/guide`: the user guide, in English and in French. `docs/site` builds the public site from it.
- `docs/design`: the reference mock-up. Read-only: it decides how things look.

## Commands

- `make check`: format, vet, unit and integration tests, web and node checks. Run it before every merge.
- `make e2e`: browser tests against real binaries on a fixed clock.
- `make site`: the documentation site, in `docs/site/dist`. A broken link stops it. A push on `main` publishes it.
- `make build`: both binaries in `bin/`.

## Rules

- A value never reaches a log, an error, a URL, the audit trail or a commit. Errors name the variable only. `TestNoValueLeaks` guards this.
- Never call `time.Now` or `time.Sleep` outside `internal/clock`: take a `clock.Clock`. Socket pings and timeouts are the only exception.
- No polling between the parts: changes travel over the WebSocket.
- No inline script or style, no `innerHTML`: the CSP forbids them.
- The interface speaks French, informal « tu », short sentences. Code, comments and commits are in English (Conventional Commits, no `Co-Authored-By` line).
- The product name lives in `internal/brand` and `web/src/brand.ts` only.
- Dependencies are kept to a handful. Adding one needs a line in `docs/DECISIONS.md`.
- `README` and `docs/guide` exist in English and in French: change both. A visible change gets a line in `CHANGELOG.md`.
