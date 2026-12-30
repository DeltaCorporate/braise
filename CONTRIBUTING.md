# Contributing to Braise

Thank you for helping. Issues and pull requests are welcome in English or in French; code, comments and commits are in English.

## Before you start

- **A bug or a small fix**: open a pull request directly.
- **A feature, a new dependency, or a change to the messages between the server and the launcher**: open an issue first. Braise stays small on purpose, and a no is easier to hear before the work than after.
- **A vulnerability**: never in public. See [SECURITY.md](SECURITY.md).

Never put a real secret in an issue, a test or a screenshot.

## Set up

You need Go (version in `go.mod`), Node 24 and pnpm 11. Docker is only needed for the image.

```sh
make build                 # both programs, in bin/
mkdir -p data secrets      # both are ignored by git
bin/braise-server keygen > secrets/dev.key
BRAISE_HOSTS=localhost BRAISE_LISTEN=127.0.0.1:8443 BRAISE_DATA=data \
  BRAISE_MASTER_KEY_FILE=secrets/dev.key bin/braise-server
```

Open `https://localhost:8443`, accept the local certificate and type the code shown in the terminal. After a change in `web/`, run `make build` again.

## Test

| Command | What it runs | When |
| --- | --- | --- |
| `make check` | Format, vet, Go tests with the race detector, web and Node checks | Before every pull request |
| `make e2e` | The real programs in a real browser, on a fixed clock | When a journey changes |
| `make site` | The documentation site, in `docs/site/dist`, and its links | When `docs/guide` changes |
| `make e2e-image` | The image, the Compose file and the examples | When the delivery changes |

The browser tests need Chromium once: `cd e2e && pnpm install && pnpm exec playwright install chromium`. The CI runs all of them.

## Find your way

| Folder | Role |
| --- | --- |
| `cmd/` | The server and the launcher |
| `internal/core` | Business rules: states, planned restarts, refusals |
| `internal/server` | HTTP and WebSocket |
| `internal/launcher` | Runs the application, local copy, live file |
| `internal/vault`, `internal/store`, `internal/auth` | Encryption, SQLite, account |
| `internal/proto` | Messages shared by both sides |
| `web/` | The interface, in Preact |
| `e2e/` | Browser tests |
| `docs/guide`, `docs/site` | The guide in both languages, and the site made from it |
| `docs/design` | The reference mock-up, read-only |

[docs/DECISIONS.md](docs/DECISIONS.md) (French) says why things are the way they are.

## Rules that keep it safe

- **A value never reaches** a log, an error, a URL or the audit trail. Errors name the variable only.
- **Time comes from `internal/clock`**, never from `time.Now` or `time.Sleep`. Tests then need no waiting.
- **No inline script or style, no `innerHTML`**: the content security policy forbids them.
- **Changes travel over the WebSocket**: no polling between the server and the launcher.
- **A new dependency** needs a good reason and a line in `docs/DECISIONS.md`.
- **A new behaviour** comes with its test.

## Pull requests

One subject per pull request, with [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, `docs:`…). Say what changes for the user and how you checked it. Add a line under « Unreleased » in [CHANGELOG.md](CHANGELOG.md) when users will notice.

By contributing, you agree that your work is published under the [MIT licence](LICENSE).

## Good places to start

- **Translate the interface.** It is in French only, with its texts written in the components. Open an issue first to agree on the method.
- **A live helper for another language** (PHP, Ruby, Go…). The file format is described at the top of [`examples/python/braise_hot.py`](examples/python/braise_hot.py).
- **Try Braise with Firefox, Safari, Caddy or Traefik** and tell what happens: the tests only cover Chromium and nginx.

## Be kind

Assume good intentions, criticise code and not people. Insults, harassment and discrimination have no place here: the maintainers remove such messages and may block their author.
