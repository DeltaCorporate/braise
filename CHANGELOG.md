# Changelog

Versions follow [Semantic Versioning](https://semver.org).

## Unreleased

## 1.1.0 — 2026-12-25

### Added

- `BRAISE_PROXY_TLS=on` keeps HTTPS between the vault and an HTTPS proxy on another machine. With `BRAISE_PROXY`, only that proxy may connect, and the real addresses of the clients are shown.
- Installation guide built around an existing HTTPS proxy, in English and in French.
- Contribution guide, security policy and issue forms.

### Update from 1.0.0

Make a backup, download the new `compose.yaml`, set `BRAISE_VERSION=1.1.0` in `.env`, then run `docker compose pull && docker compose up -d --wait`. The database does not change.

## 1.0.0 — 2026-12-24

First version: the vault, its interface, the `braise run` launcher, live changes, planned restarts, automatic rollback, encrypted backups.
