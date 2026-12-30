# Tous les réglages

Tous sont des variables d'environnement.

## Serveur

| Variable | Défaut | Rôle |
| --- | --- | --- |
| `BRAISE_HOSTS` | obligatoire | Noms et adresses acceptés |
| `BRAISE_NETWORKS` | réseaux privés | Clients acceptés, par exemple `192.168.1.0/24,127.0.0.1` |
| `BRAISE_TLS_CERT`, `BRAISE_TLS_KEY` | autorité locale | Ton propre certificat |
| `BRAISE_PROXY` | aucun | Adresse de ton proxy HTTPS : le coffre ne répond plus qu'à lui, en HTTP |
| `BRAISE_PROXY_TLS` | `off` | `on` garde HTTPS entre le proxy et le coffre. Indispensable s'ils sont sur deux machines |
| `BRAISE_LISTEN`, `BRAISE_DATA`, `BRAISE_BACKUPS`, `BRAISE_MASTER_KEY_FILE` | ceux de l'image | Chemins et port |

## Lanceur

| Variable | Défaut | Rôle |
| --- | --- | --- |
| `BRAISE_URL` | obligatoire | Adresse du coffre, en `https://` |
| `BRAISE_TOKEN_FILE` | obligatoire | Fichier du jeton |
| `BRAISE_CA_FILE` | autorités du système | Certificat du coffre |
| `BRAISE_CACHE_DIR` | aucun | Copie chiffrée, pour démarrer quand le coffre est en panne |
| `BRAISE_HEALTH_URL` | aucun | Adresse à vérifier après un redémarrage, par exemple `http://127.0.0.1:3000/health` |
| `BRAISE_HEALTH_TIMEOUT` | `1m` | Délai pour répondre à cette adresse |
| `BRAISE_GRACE` | `10s` | Sans adresse de santé : durée pendant laquelle l'application doit tenir |
| `BRAISE_STOP_TIMEOUT` | `8s` | Délai pour s'arrêter proprement |
| `BRAISE_BOOT_TIMEOUT` | `10s` | Attente du coffre avant d'utiliser la copie |
| `BRAISE_HOT` | actif | `off` coupe les changements à chaud |
| `BRAISE_HOT_DIR` | `/dev/shm` | Dossier en mémoire du fichier à chaud |
| `BRAISE_HOT_SIGNAL` | aucun | Signal envoyé à chaque changement à chaud |

`braise run --once -- commande` lit les variables puis laisse la place : pour une migration ou une tâche planifiée.
