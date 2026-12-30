# Changelog

Versions follow [Semantic Versioning](https://semver.org).

## Unreleased

### Added

- Documentation site: https://deltacorporate.github.io/braise/, in English and in French, with a guide for projects made of several services.
- The launcher logs the time of a planned restart as soon as it receives it.

## 1.2.0 — 2026-12-25

### Added

- Variables of one application. A variable is either global, for every application of the environment, or it belongs to one application. A token reads the globals and the variables of its own application, and never learns even the names of the others.
- When both levels have the same name, the one of the application wins, and the interface shows it.
- A planned restart for each application, next to the one of the globals.
- Import a `.env` at either level, move a variable from one level to the other, export what one application receives.

### Changed

- Removing an application also removes its own variables. The dialog says how many.

### Update from 1.1.0 or 1.0.0

Make a backup first: the database is converted when the server starts, and older releases cannot open it any more. All existing variables become globals, so nothing changes until you move some. Launchers 1.0.0 and 1.1.0 keep working: images of applications do not have to be rebuilt.

Then set `BRAISE_VERSION=1.2.0` in `.env` and run `docker compose pull && docker compose up -d --wait`.

## 1.1.0 — 2026-12-25

### Added

- `BRAISE_PROXY_TLS=on` keeps HTTPS between the vault and an HTTPS proxy on another machine. With `BRAISE_PROXY`, only that proxy may connect, and the real addresses of the clients are shown.
- Installation guide built around an existing HTTPS proxy, in English and in French.
- Contribution guide, security policy and issue forms.

### Update from 1.0.0

Make a backup, download the new `compose.yaml`, set `BRAISE_VERSION=1.1.0` in `.env`, then run `docker compose pull && docker compose up -d --wait`. The database does not change.

## 1.0.0 — 2026-12-24

First version: the vault, its interface, the `braise run` launcher, live changes, planned restarts, automatic rollback, encrypted backups.
