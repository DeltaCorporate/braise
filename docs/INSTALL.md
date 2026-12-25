# Install Braise

English · [Français](INSTALL.fr.md)

The recommended setup: the vault on a private network, behind your HTTPS proxy (Nginx Proxy Manager, Caddy, Traefik…). The proxy handles the certificate, so there is nothing to install on your devices. No proxy? See [Without a proxy](#without-a-proxy).

You need Docker with Compose, a domain name and an authenticator application on your phone (Aegis, 2FAS, Google Authenticator…).

In the examples, the vault is on `192.168.1.20`, the proxy on `192.168.1.10`, and the name is `vault.example.com`. The interface is in French: its labels are quoted as they appear.

## 1. The vault

Nothing to clone or build: the server downloads the image of a [published version](https://github.com/DeltaCorporate/braise/releases).

```sh
mkdir braise && cd braise
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/compose.yaml
cat > .env <<'EOF'
BRAISE_VERSION=1.2.0
BRAISE_HOSTS=vault.example.com
BRAISE_BIND=192.168.1.20
BRAISE_PROXY=192.168.1.10
BRAISE_PROXY_TLS=on
EOF
```

- `BRAISE_HOSTS`: the name you will type.
- `BRAISE_BIND`: the **private** address of this machine. Never `0.0.0.0`: Docker goes around most firewalls.
- `BRAISE_PROXY`: the address of the proxy. The vault drops every other connection.
- `BRAISE_PROXY_TLS=on`: the link between the proxy and the vault stays encrypted.

Is the proxy in Docker on the same machine? Read [Proxy on the same machine](#proxy-on-the-same-machine) first.

Create the master key:

```sh
mkdir -m 700 secrets
docker run --rm ghcr.io/deltacorporate/braise:1.2.0 keygen > secrets/master.key
cat secrets/master.key
```

**Copy this key into your password manager.** Without it, nobody can read the database or the backups, you included.

```sh
sudo chown 65532 secrets/master.key && sudo chmod 400 secrets/master.key   # Linux only
docker compose up -d --wait
docker compose logs braise | grep "first launch"
```

The last line gives the first launch code.

## 2. The proxy

In your local DNS, point `vault.example.com` to the **proxy**. Then, in Nginx Proxy Manager:

| Setting | Value |
| --- | --- |
| Scheme, Forward IP, Port | `https`, `192.168.1.20`, `8443` |
| Websockets Support | on |
| Cache Assets | off |
| SSL | a Let's Encrypt certificate through a **DNS Challenge**, and **Force SSL** |
| Access List | `allow 192.168.1.0/24`, no user, **Satisfy Any** off, **Pass Auth to Upstream** on |

Applications go through the proxy too: their address must be in the Access List. A password in that list would block them, and without « Pass Auth to Upstream » their token could be removed.

With another proxy: keep the `Host` header, pass WebSockets, `Authorization` and `X-Forwarded-For`, and accept the certificate that the vault made for itself.

**Check from mobile data**, Wi-Fi off: the page must be refused.

## 3. Your account

Open `https://vault.example.com`, type the first launch code, choose a password, scan the QR code and **write down the recovery codes**. Then create a project and import your `.env`.

In « Réglages » then « Sécurité », « Session actuelle » must show the address of your device. If it shows the address of the proxy or a Docker one (`172.…`), the proxy does not see the real addresses and the filters let everything through: do not let the Internet reach that proxy.

## 4. Connect an application

`braise` is a program copied into the image of your application, not another container.

In « Applications », click « Brancher une application ». The token is shown only once: put it in a file, one token per container.

In the `Dockerfile`, three additions, the first two before `USER`:

```dockerfile
COPY --from=ghcr.io/deltacorporate/braise:1.2.0 /braise /usr/local/bin/braise
RUN mkdir -m 700 /var/cache/braise && chown node /var/cache/braise
CMD ["braise", "run", "--", "node", "app.mjs"]
```

Replace `node` with the user of the container, and the end with your usual command. If the image has an `ENTRYPOINT`, put `braise run --` in front of it. The image must contain the root certificates: on `slim` or `alpine`, install the `ca-certificates` package if it is missing.

In its `compose.yaml`:

```yaml
services:
  app:
    environment:
      BRAISE_URL: https://vault.example.com
      BRAISE_TOKEN_FILE: /run/secrets/braise_token
      BRAISE_CACHE_DIR: /var/cache/braise
    secrets: [braise_token]
    volumes: ["braise-cache:/var/cache/braise"]
volumes:
  braise-cache:
secrets:
  braise_token: { file: ./secrets/app.token }
```

The user of the container must be able to read the token file. Once started, the application is shown as « Connectée ». The variables of the vault win over those of the container: remove the old `.env` once you have checked the import. Variables read while the image is built, like those of a front end, do not go through Braise.

### Variables for all, or for one application

A variable is **global** (« Globale »): every application of the environment receives it. Or it **belongs to one application**, and the others learn neither its value nor its name. Choose when you create it, or in « Ranger les variables pour » when you import a `.env`. The menu of a line moves a variable from one level to the other.

- With the same name at both levels, the application receives its own.
- A change to its own variables restarts this application only, at a time of its own.
- « Rendre globale » gives the value to all the applications. After « Réserver », those that had it may still remember it: change the value if it is a secret.
- « Retirer » an application erases its own variables too.

### Live changes

A program never sees its environment variables change. For a live change, the application must read a small file kept in memory:

- **Node**: copy `node/index.js` into your project ([how to use it](../node/README.md)).
- **Python**: copy [`examples/python/braise_hot.py`](../examples/python/braise_hot.py).
- **Another language**: the format is described at the top of the Python file. `BRAISE_HOT_SIGNAL=HUP` also sends a signal at each change.

Otherwise, leave the « à chaud » box unticked. An application that reads nothing stays on « Transmise » (sent), never « Appliquée » (applied).

Two complete applications, Node and Python, are in [`examples/`](../examples).

## 5. Back up

An encrypted copy is made every night in the volume, and the last fourteen are kept. **Take them out of the machine**:

```sh
docker compose cp braise:/data/backups ./backups
```

Restoring replaces the database; the old one stays next to it:

```sh
docker compose stop
docker compose run --rm -v "$PWD/backups/THE_FILE:/copy.db:ro" braise restore /copy.db
docker compose up -d --wait
```

On Linux, first give the file to the user of the container: `sudo chown 65532 backups/THE_FILE`. If it is still in the volume, there is no need to mount it: `restore /data/backups/THE_FILE` is enough. Tokens revoked after the backup work again: revoke them again.

## 6. Day to day

| Need | Command |
| --- | --- |
| Update | Read the [changelog](../CHANGELOG.md), back up, change `BRAISE_VERSION` in `.env`, then `docker compose pull && docker compose up -d --wait` |
| Phone and recovery codes lost | `docker compose stop`, `docker compose run --rm braise reset-account`, `docker compose up -d`, then the new code in the logs |
| Change the master key | Vault stopped: `docker compose run --rm -v "$PWD/secrets/new.key:/new.key:ro" braise rekey /new.key`, then replace `master.key` |
| Change the name | Edit `BRAISE_HOSTS` and the proxy, then `docker compose up -d --wait` |
| Error 502 in the proxy | From the machine of the proxy: `curl -k https://192.168.1.20:8443/healthz`. `ok`: check that the scheme is `https`. Otherwise: a firewall, or a wrong `BRAISE_PROXY` |

## Other setups

### Proxy on the same machine

If the proxy runs in Docker on the same machine, the vault can open no port at all: both talk on a private Docker network.

1. Also download `compose.proxy.yaml`, next to `compose.yaml`. The `.env` becomes:

   ```sh
   COMPOSE_FILE=compose.yaml:compose.proxy.yaml
   BRAISE_VERSION=1.2.0
   BRAISE_HOSTS=vault.example.com
   BRAISE_BIND=127.0.0.1
   ```

   `BRAISE_BIND` is still required, but not used.

2. After `docker compose up -d --wait`, connect the proxy: `docker network connect braise-proxy CONTAINER_NAME`. To make it last, add `braise-proxy` (`external: true`) to the networks of its `compose.yaml`. Put nothing else there: everything on that network is trusted.

3. In the proxy: scheme `http`, host `braise`, port `8443`. The rest does not change. If applications of this machine go through the proxy, allow their Docker network too.

### Without a proxy

The vault then makes its own certificate, to be given to your devices and applications.

1. In `.env`, remove `BRAISE_PROXY` and `BRAISE_PROXY_TLS`, and put everything you will type in `BRAISE_HOSTS`: `192.168.1.20,vault.lan`.
2. Get the certificate **from the machine of the vault**, so that the request crosses no network: `curl -k https://192.168.1.20:8443/ca.pem -o secrets/braise_ca.pem`.
3. Install it on your devices as a trusted authority. It is only valid for the names of `BRAISE_HOSTS`: if you change them, hand it out again.
4. In each application, add it as a secret and give its path in `BRAISE_CA_FILE`.

Do you already have a certificate? Give it with `BRAISE_TLS_CERT` and `BRAISE_TLS_KEY`.

## Every setting

### Server

| Variable | Default | Role |
| --- | --- | --- |
| `BRAISE_HOSTS` | required | Accepted names and addresses |
| `BRAISE_NETWORKS` | private networks | Accepted clients, for instance `192.168.1.0/24,127.0.0.1` |
| `BRAISE_PROXY` | none | Address of your HTTPS proxy: the vault then answers only to it, in HTTP |
| `BRAISE_PROXY_TLS` | `off` | `on` keeps HTTPS between the proxy and the vault. Essential when they are on two machines |
| `BRAISE_TLS_CERT`, `BRAISE_TLS_KEY` | local authority | Your own certificate |
| `BRAISE_LISTEN`, `BRAISE_DATA`, `BRAISE_BACKUPS`, `BRAISE_MASTER_KEY_FILE` | those of the image | Paths and port |

### Launcher

| Variable | Default | Role |
| --- | --- | --- |
| `BRAISE_URL` | required | Address of the vault, in `https://` |
| `BRAISE_TOKEN_FILE` | required | File of the token |
| `BRAISE_CA_FILE` | system authorities | Certificate of the vault, without a proxy |
| `BRAISE_CACHE_DIR` | none | Encrypted copy, to start while the vault is down |
| `BRAISE_HEALTH_URL` | none | Address to check after a restart, for instance `http://127.0.0.1:3000/health` |
| `BRAISE_HEALTH_TIMEOUT` | `1m` | Time given to that address to answer |
| `BRAISE_GRACE` | `10s` | Without a health address: how long the application must hold |
| `BRAISE_STOP_TIMEOUT` | `8s` | Time given to stop properly |
| `BRAISE_BOOT_TIMEOUT` | `10s` | Wait for the vault before using the copy |
| `BRAISE_HOT` | on | `off` disables live changes |
| `BRAISE_HOT_DIR` | `/dev/shm` | Folder, in memory, of the live file |
| `BRAISE_HOT_SIGNAL` | none | Signal sent at each live change |

`braise run --once -- command` reads the variables then steps aside: for a migration or a scheduled task.
