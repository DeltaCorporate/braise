# Every setting

All of them are environment variables.

## Server

| Variable | Default | Role |
| --- | --- | --- |
| `BRAISE_HOSTS` | required | Accepted names and addresses |
| `BRAISE_NETWORKS` | private networks | Accepted clients, for instance `192.168.1.0/24,127.0.0.1` |
| `BRAISE_PROXY` | none | Address of your HTTPS proxy: the vault then answers only to it, in HTTP |
| `BRAISE_PROXY_TLS` | `off` | `on` keeps HTTPS between the proxy and the vault. Essential when they are on two machines |
| `BRAISE_TLS_CERT`, `BRAISE_TLS_KEY` | local authority | Your own certificate |
| `BRAISE_LISTEN`, `BRAISE_DATA`, `BRAISE_BACKUPS`, `BRAISE_MASTER_KEY_FILE` | those of the image | Paths and port |

## Launcher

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
