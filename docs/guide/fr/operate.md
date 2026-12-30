# Au quotidien

## Les gestes courants

| Besoin | Commande |
| --- | --- |
| Mettre à jour | Lis le [changelog](../../../CHANGELOG.md), sauvegarde, change `BRAISE_VERSION` dans `.env`, puis `docker compose pull && docker compose up -d --wait` |
| Téléphone et codes de secours perdus | `docker compose stop`, `docker compose run --rm braise reset-account`, `docker compose up -d`, puis le nouveau code dans les journaux |
| Changer la clé maîtresse | Coffre arrêté : `docker compose run --rm -v "$PWD/secrets/new.key:/new.key:ro" braise rekey /new.key`, puis remplace `master.key` |
| Changer de nom | Modifie `BRAISE_HOSTS` et le proxy, puis `docker compose up -d --wait` |
| Erreur 502 dans le proxy | Depuis la machine du proxy : `curl -k https://192.168.1.20:8443/healthz`. `ok` : vérifie le schéma `https`. Sinon : pare-feu, ou `BRAISE_PROXY` faux |

## Sauvegarder

Une copie chiffrée est faite chaque nuit dans le volume, les quatorze dernières sont gardées. **Sors-les de la machine** :

```sh
docker compose cp braise:/data/backups ./backups
```

Restaurer remplace la base ; l'ancienne reste à côté :

```sh
docker compose stop
docker compose run --rm -v "$PWD/backups/LE_FICHIER:/copy.db:ro" braise restore /copy.db
docker compose up -d --wait
```

Sous Linux, donne d'abord le fichier à l'utilisateur du conteneur : `sudo chown 65532 backups/LE_FICHIER`. S'il est encore dans le volume, inutile de le monter : `restore /data/backups/LE_FICHIER` suffit. Les jetons révoqués après la sauvegarde remarchent : révoque-les à nouveau.

## L'application ne se connecte pas

Regarde ses journaux : `docker compose logs app`. Le lanceur écrit une ligne par problème, en anglais.

| Ligne | Que faire |
| --- | --- |
| `server unreachable`, avec `certificate signed by unknown authority` | L'image n'a pas les certificats racine : installe `ca-certificates`. [Sans proxy](install.md#sans-proxy), donne `BRAISE_CA_FILE` |
| `server unreachable`, avec une autre raison | Depuis la machine de l'application, ouvre l'adresse du coffre avec `curl`. Vérifie le DNS, et que l'Access List du proxy autorise cette machine |
| `the server does not know this token` | Le jeton est révoqué, vient d'un autre coffre, ou le proxy l'a retiré : active « Pass Auth to Upstream » |
| `another launcher uses the same token` | Un jeton par conteneur : crée une deuxième application |
| `BRAISE_TOKEN_FILE: … permission denied` | L'utilisateur du conteneur doit pouvoir lire le fichier du jeton |
| `is not a tmpfs` | Le fichier à chaud doit rester en mémoire. Ne touche pas à `BRAISE_HOT_DIR`, ou mets `BRAISE_HOT=off` |
| `there is no local copy to start from` | Le coffre n'a pas répondu et `BRAISE_CACHE_DIR` manque, ou était encore vide |
