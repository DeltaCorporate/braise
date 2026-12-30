# Connect an application

`braise` is a program copied into the image of your application. It is not another container. It reads the variables, starts your usual command, then stays connected to receive the changes.

Your code does not change: it keeps reading its environment variables.

## In the vault

1. Create a project. It comes with three environments: « Production », « Préproduction » and « Développement ».
2. In « Applications », click « Brancher une application ». The token is shown only once: put it in a file, for instance `secrets/app.token`, and never in git.
3. Import your `.env`. « Ranger les variables pour » asks who receives them: every application, or this one only.

## In the Dockerfile

Three additions, the first two before `USER`:

```dockerfile
COPY --from=ghcr.io/deltacorporate/braise:1.2.0 /braise /usr/local/bin/braise
RUN mkdir -m 700 /var/cache/braise && chown node /var/cache/braise
CMD ["braise", "run", "--", "node", "app.mjs"]
```

- Replace `node` with the user of the container, and the end with your usual command.
- If the image has an `ENTRYPOINT`, or the Compose file a `command:`, that is where `braise run --` goes.
- The image must contain the root certificates: on `slim` or `alpine`, install the `ca-certificates` package if it is missing.

## In the Compose file

```yaml
services:
  app:
    environment:
      BRAISE_URL: https://vault.example.com
      BRAISE_TOKEN_FILE: /run/secrets/braise_token
      BRAISE_CACHE_DIR: /var/cache/braise
      BRAISE_HEALTH_URL: http://127.0.0.1:3000/health
    secrets: [braise_token]
    volumes: ["braise-cache:/var/cache/braise"]
volumes:
  braise-cache:
secrets:
  braise_token: { file: ./secrets/app.token }
```

- `BRAISE_CACHE_DIR` keeps an encrypted copy, so that the application can start while the vault is down.
- `BRAISE_HEALTH_URL` is checked after each restart: without an answer, the previous values come back. Remove the line if your application has no such address.
- The user of the container must be able to read the token file.

## First start

```sh
docker compose up -d --build
```

In the vault, the application becomes « Connectée ». The variables of the vault win over those of the container, so the old `.env` can stay during the first try. Once everything works, remove it from the Compose file and start again.

Compose may also read this `.env` for itself, for instance `${POSTGRES_PASSWORD}` for a database. Keep those lines: a database does not go through Braise.

## Several services in one project

Take an API, a website and a worker. One project is enough, with **one application, and one token, per container**:

```yaml
services:
  api:
    environment: &braise
      BRAISE_URL: https://vault.example.com
      BRAISE_TOKEN_FILE: /run/secrets/braise_token
      BRAISE_CACHE_DIR: /var/cache/braise
    secrets: [{ source: api_token, target: braise_token }]
    volumes: ["api-braise:/var/cache/braise"]
  worker:
    environment: *braise
    secrets: [{ source: worker_token, target: braise_token }]
    volumes: ["worker-braise:/var/cache/braise"]
volumes:
  api-braise:
  worker-braise:
secrets:
  api_token: { file: ./secrets/api.token }
  worker_token: { file: ./secrets/worker.token }
```

Create the applications first, then import each `.env` for its own application. Only make global what all of them may see: see [Global, or for one application](variables.md#global-or-for-one-application).

Two copies of the same service are two processes: they need two applications too.

## A front end

Variables read while the image is built, such as `VITE_…` or `NEXT_PUBLIC_…`, end up in the files sent to the browser. They do not go through Braise: leave them in your build. A static site served by nginx has nothing to connect.

A front end with its own server, such as Next.js or Nuxt, connects like any other application for the variables that this server reads while it runs.

## Migrations and scheduled tasks

`--once` reads the variables, runs the command, then ends. It does not take the place of the running application, so it uses the same token:

```sh
docker compose run --rm app braise run --once -- npm run migrate
```

## Without Docker

The launcher also exists as a single file for Linux and macOS, in each [release](https://github.com/DeltaCorporate/braise/releases):

```sh
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/braise-linux-amd64
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/SHA256SUMS
sha256sum --ignore-missing -c SHA256SUMS
sudo install -m 755 braise-linux-amd64 /usr/local/bin/braise
```

Give it the same variables, then start your application with `braise run -- your command`.

## On your computer

You do not need Braise to develop: without `braise run`, your application reads its usual `.env`.
