# Braise

A small, self-hosted vault for environment variables. Change a value in a web page, save, and the running application receives it. No commit, no deployment.

- **One container**, one SQLite file.
- **Any language**: put `braise run --` in front of your usual command. No code to change.
- **Two ways to apply a change**: live, or through a restart at the time you choose.
- **Safe by default**: encrypted values, TOTP, TLS, one read-only token per application, automatic rollback of a bad value.

The interface and the guides are in French.

- [Installer](docs/INSTALL.md)
- [Sécurité et modèle de menaces](docs/SECURITY.md)
- [Décisions](docs/DECISIONS.md)

MIT licence.
