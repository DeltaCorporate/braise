<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/design/logos/Braise-sombre.svg">
    <img src="docs/design/logos/Braise-clair.svg" alt="Braise" width="240">
  </picture>
</p>

<p align="center">
  <b>Change an environment variable in a web page. Your running application receives it.</b><br>
  No commit, no deployment. Self-hosted, one container.
</p>

<p align="center">
  <a href="https://github.com/DeltaCorporate/braise/actions/workflows/ci.yml"><img src="https://github.com/DeltaCorporate/braise/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/DeltaCorporate/braise/releases"><img src="https://img.shields.io/github/v/release/DeltaCorporate/braise" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/DeltaCorporate/braise" alt="MIT licence"></a>
</p>

<p align="center"><a href="https://deltacorporate.github.io/braise/"><b>Documentation</b></a> · English · <a href="README.fr.md">Français</a></p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/projet-dark.png">
  <img src="docs/images/projet-light.png" alt="The variables of a project: one applied live, one waiting for a restart at 22:00, one refused by the application">
</picture>

## Why

Changing one variable often means editing a `.env` on a server, or a commit, a pipeline and a deployment. Braise keeps the variables of all your projects in one place and delivers them to the applications.

- **Any language.** Put `braise run --` in front of your usual command. Your code does not change.
- **Live or at the right time.** Apply a value at once, or group changes in one restart at 22:00.
- **A bad value undoes itself.** If the application refuses it or does not come back, the previous one returns.
- **An outage of the vault is not yours.** Applications keep running, and can start from an encrypted local copy.
- **Small.** About 13 MB of memory for the server and 10 MB per application ([measures](docs/MEASURES.md)).
- **Shared or private.** A variable is global, or belongs to one application: the front end never receives the secrets of the API.
- **Careful.** Encrypted values, TOTP, one read-only token per application, an audit trail that never contains a value ([threat model](docs/SECURITY.md)).

## How it works

```mermaid
flowchart TB
  you([You]) -->|change a value| vault[(Braise)]
  vault -->|WebSocket, through your HTTPS proxy| run
  subgraph container [Container of your application]
    run[braise run] -->|variables, restarts| app[your command]
  end
```

`braise` is one small program copied into the image of your application. It is not another container. It reads the variables, starts your command, then stays connected to receive the changes.

A program cannot see its own environment variables change. For **live** changes, the application reads a small file kept in memory: [helpers and examples](examples) exist for Node and Python. Everything else is applied by a restart of the process, without a new container.

## Try it

You need Docker with Compose, and an authenticator application on your phone.

```sh
mkdir braise && cd braise
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/compose.yaml
printf 'BRAISE_VERSION=1.2.0\nBRAISE_HOSTS=localhost\nBRAISE_BIND=127.0.0.1\n' > .env
mkdir -m 700 secrets
docker run --rm ghcr.io/deltacorporate/braise:1.2.0 keygen > secrets/master.key
docker compose up -d --wait
docker compose logs braise | grep "first launch"
```

Open `https://localhost:8443` and type the code. Your browser warns about the certificate: for this trial, the vault made its own. A real installation goes behind your HTTPS proxy, without any warning.

**[Install it for real →](https://deltacorporate.github.io/braise/install.html)**

## Connect an application

```dockerfile
COPY --from=ghcr.io/deltacorporate/braise:1.2.0 /braise /usr/local/bin/braise
CMD ["braise", "run", "--", "node", "app.mjs"]
```

```yaml
environment:
  BRAISE_URL: https://vault.example.com
  BRAISE_TOKEN_FILE: /run/secrets/braise_token
```

The [guide](https://deltacorporate.github.io/braise/connect.html) adds the token and the local copy.

## Is it for you?

Braise is made for one person, or a small team sharing one account, with a few servers on a private network. It has **no** user roles, no high availability and no rotation of secrets. The interface is **in French only** for now: [translating it](CONTRIBUTING.md#good-places-to-start) would be a welcome contribution. Never expose it to the Internet.

## Documentation

| | |
| --- | --- |
| **[The guide](https://deltacorporate.github.io/braise/)** | Install, connect an application, back up, update, every setting |
| [Security](docs/SECURITY.md) (French) | What is protected, what is not, and the review |
| [Decisions](docs/DECISIONS.md) (French) | Each technical choice, its reason and its price |
| [Changelog](CHANGELOG.md) | What changes in each version |

## Contributing

Bug reports, ideas, translations and code are welcome, in English or in French. Start with [CONTRIBUTING.md](CONTRIBUTING.md). For a vulnerability, follow [SECURITY.md](SECURITY.md) instead of opening an issue.

## Licence

[MIT](LICENSE). The fonts and icons have [their own licences](docs/design/licences).
