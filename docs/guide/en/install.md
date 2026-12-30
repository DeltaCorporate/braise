# Install the vault

The recommended setup: the vault on a private network, behind your HTTPS proxy (Nginx Proxy Manager, Caddy, Traefik…). The proxy handles the certificate, so there is nothing to install on your devices. No proxy? See [Without a proxy](#without-a-proxy).

You need Docker with Compose, a domain name and an authenticator application on your phone (Aegis, 2FAS, Google Authenticator…).

In the examples, the vault is on `192.168.1.20`, the proxy on `192.168.1.10`, and the name is `vault.example.com`. The interface is in French: its labels are quoted as they appear.

## The vault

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

## The proxy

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

## Your account

Open `https://vault.example.com`, type the first launch code, choose a password, scan the QR code and **write down the recovery codes**.

In « Réglages » then « Sécurité », « Session actuelle » must show the address of your device. If it shows the address of the proxy or a Docker one (`172.…`), the proxy does not see the real addresses and the filters let everything through: do not let the Internet reach that proxy.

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

## Next

[Connect an application](connect.md), then [take the backups out of the machine](operate.md#back-up).
