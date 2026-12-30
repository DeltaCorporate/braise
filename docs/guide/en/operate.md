# Run it day to day

## Common tasks

| Need | Command |
| --- | --- |
| Update | Read the [changelog](../../../CHANGELOG.md), back up, change `BRAISE_VERSION` in `.env`, then `docker compose pull && docker compose up -d --wait` |
| Phone and recovery codes lost | `docker compose stop`, `docker compose run --rm braise reset-account`, `docker compose up -d`, then the new code in the logs |
| Change the master key | Vault stopped: `docker compose run --rm -v "$PWD/secrets/new.key:/new.key:ro" braise rekey /new.key`, then replace `master.key` |
| Change the name | Edit `BRAISE_HOSTS` and the proxy, then `docker compose up -d --wait` |
| Error 502 in the proxy | From the machine of the proxy: `curl -k https://192.168.1.20:8443/healthz`. `ok`: check that the scheme is `https`. Otherwise: a firewall, or a wrong `BRAISE_PROXY` |

## Back up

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

## The application does not connect

Look at its logs: `docker compose logs app`. The launcher writes one line for each problem.

| Line | What to do |
| --- | --- |
| `server unreachable`, with `certificate signed by unknown authority` | The image has no root certificates: install `ca-certificates`. [Without a proxy](install.md#without-a-proxy), give `BRAISE_CA_FILE` |
| `server unreachable`, with another reason | From the machine of the application, open the address of the vault with `curl`. Check the DNS, and that the Access List of the proxy allows this machine |
| `the server does not know this token` | The token was revoked, belongs to another vault, or the proxy removed it: turn on « Pass Auth to Upstream » |
| `another launcher uses the same token` | One token per container: create a second application |
| `BRAISE_TOKEN_FILE: … permission denied` | The user of the container must be able to read the token file |
| `is not a tmpfs` | The live file must stay in memory. Leave `BRAISE_HOT_DIR` alone, or set `BRAISE_HOT=off` |
| `there is no local copy to start from` | The vault did not answer and `BRAISE_CACHE_DIR` is missing, or was still empty |
