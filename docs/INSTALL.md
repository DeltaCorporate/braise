# Installer Braise

Il faut Docker avec Compose, et un téléphone avec une application de codes (Aegis, 2FAS, Google Authenticator…). Compte cinq minutes.

## 1. Le coffre

Rien à cloner ni à construire : le serveur télécharge l'image d'une version publiée.

```sh
mkdir braise && cd braise
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.0.0/compose.yaml
```

Crée un fichier `.env` à côté :

```sh
BRAISE_VERSION=1.0.0
BRAISE_BIND=192.168.1.20
BRAISE_HOSTS=192.168.1.20,coffre.lan,braise
```

- `BRAISE_VERSION` : la [version](https://github.com/DeltaCorporate/braise/releases) installée. `1` suit toutes les 1.x, un numéro complet ne bouge pas.
- `BRAISE_BIND` : l'adresse **privée** de la machine (réseau local ou VPN), par exemple `192.168.1.20`. Jamais `0.0.0.0` : Docker contourne la plupart des pare-feu.
- `BRAISE_HOSTS` : les noms et adresses que tu taperas, par exemple `192.168.1.20,coffre.lan,braise`. Garde `braise` si des applications tournent sur la même machine.

Crée la clé maîtresse :

```sh
mkdir -p -m 700 secrets
docker run --rm ghcr.io/deltacorporate/braise:1.0.0 keygen > secrets/master.key
```

Sous Linux, donne le fichier à l'utilisateur du conteneur (inutile avec Docker Desktop) :

```sh
sudo chown 65532 secrets/master.key && sudo chmod 400 secrets/master.key
```

**Copie cette clé dans ton gestionnaire de mots de passe.** Sans elle, la base et les sauvegardes sont illisibles, pour toi aussi.

```sh
docker compose up -d --wait
docker compose logs braise | grep "first launch"
```

La dernière ligne donne le code de premier lancement.

## 2. Ton compte

Récupère le certificat **depuis la machine du coffre** : la demande ne traverse alors aucun réseau.

```sh
curl -k https://192.168.1.20:8443/ca.pem -o secrets/braise_ca.pem
```

Installe `braise_ca.pem` sur tes appareils, comme autorité de confiance. Il ne vaut que pour les noms de `BRAISE_HOSTS`.

Ouvre `https://192.168.1.20:8443`, tape le code, choisis un mot de passe, scanne le QR code et note les codes de secours. Crée ensuite un projet et importe ton `.env`.

Tu as déjà un proxy HTTPS ? Voir [Derrière Nginx Proxy Manager](#derrière-nginx-proxy-manager).

## 3. Une application

Dans **Applications**, clique sur **Brancher une application**. Le jeton n'est montré qu'une fois : range-le dans un fichier, un jeton par conteneur.

Dans le `Dockerfile` de l'application, trois ajouts :

```dockerfile
COPY --from=ghcr.io/deltacorporate/braise:1 /braise /usr/local/bin/braise
RUN mkdir -m 700 /var/cache/braise && chown node /var/cache/braise
CMD ["braise", "run", "--", "node", "app.mjs"]
```

Remplace `node` par l'utilisateur du conteneur, et la fin par ta commande habituelle. Si l'image a un `ENTRYPOINT`, mets `braise run --` devant lui.

Dans son `compose.yaml` :

```yaml
services:
  app:
    environment:
      BRAISE_URL: https://192.168.1.20:8443
      BRAISE_TOKEN_FILE: /run/secrets/braise_token
      BRAISE_CA_FILE: /run/secrets/braise_ca
      BRAISE_CACHE_DIR: /var/cache/braise
    secrets: [braise_token, braise_ca]
    volumes: ["braise-cache:/var/cache/braise"]
volumes:
  braise-cache:
secrets:
  braise_token: { file: ./secrets/app.token }
  braise_ca: { file: ./secrets/braise_ca.pem }
```

Le fichier du jeton doit être lisible par l'utilisateur du conteneur. Au démarrage, l'application passe à « Connectée ». Les variables du coffre l'emportent sur celles du conteneur : retire l'ancien `.env` une fois l'import vérifié.

### À chaud

Un programme ne voit jamais changer ses variables d'environnement. Pour un changement à chaud, l'application doit relire un petit fichier en mémoire :

- **Node** : copie `node/index.js` dans ton projet ([mode d'emploi](../node/README.md)).
- **Python** : copie [`examples/python/braise_hot.py`](../examples/python/braise_hot.py).
- **Autre langage** : le format est décrit en tête du fichier Python. `BRAISE_HOT_SIGNAL=HUP` envoie en plus un signal à chaque changement.

Sinon, laisse la case « à chaud » décochée. Une application qui ne relit rien reste sur « Transmise », jamais sur « Appliquée ».

### Essayer avec les exemples

Depuis une copie du dépôt : crée deux applications, `node` et `python`, dans un projet qui contient `GREETING` (à chaud) et `COLOR`. Range les jetons dans `secrets/node.token` et `secrets/python.token`, puis :

```sh
docker compose -f examples/compose.yaml up -d --build
curl http://127.0.0.1:8801 http://127.0.0.1:8802
```

## 4. Sauvegarder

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

## 5. Au quotidien

| Besoin | Commande |
| --- | --- |
| Mettre à jour | Sauvegarde, change `BRAISE_VERSION` dans `.env`, puis `docker compose pull && docker compose up -d --wait` |
| Téléphone et codes de secours perdus | `docker compose stop`, `docker compose run --rm braise reset-account`, `docker compose up -d`, puis le nouveau code dans les journaux |
| Changer la clé maîtresse | Coffre arrêté : `docker compose run --rm -v "$PWD/secrets/new.key:/new.key:ro" braise rekey /new.key`, puis remplace `master.key` |
| Changer `BRAISE_HOSTS` | Modifie `.env`, relance, puis redonne le nouveau `ca.pem` aux applications et à tes appareils |

## Derrière Nginx Proxy Manager

Le proxy s'occupe du certificat : rien à installer sur tes appareils. Essayé avec nginx et les mêmes en-têtes.

### Sur une autre machine

Le coffre reste en HTTPS jusqu'au proxy : rien ne passe en clair entre les deux. Seul `compose.yaml` est utile.

1. Dans `.env`, avec l'adresse du coffre puis celle du proxy :

   ```sh
   BRAISE_VERSION=1.1.0
   BRAISE_HOSTS=coffre.exemple.fr
   BRAISE_BIND=192.168.1.20
   BRAISE_PROXY=192.168.1.10
   BRAISE_PROXY_TLS=on
   ```

   Le coffre coupe toute connexion qui ne vient pas de `BRAISE_PROXY`.

2. `docker compose up -d --wait`.

3. Dans Nginx Proxy Manager, un « Proxy Host » : ton nom, schéma `https`, hôte `192.168.1.20`, port `8443`. La suite est à [Réglages du proxy](#réglages-du-proxy).

nginx chiffre mais ne vérifie pas le certificat du coffre : une machine capable de prendre l'adresse du coffre sur ton réseau pourrait se faire passer pour lui.

### Sur la même machine

1. Télécharge aussi `compose.proxy.yaml`, au même endroit que `compose.yaml`. Dans `.env` :

   ```sh
   COMPOSE_FILE=compose.yaml:compose.proxy.yaml
   BRAISE_VERSION=1.0.0
   BRAISE_HOSTS=coffre.exemple.fr
   BRAISE_BIND=127.0.0.1
   ```

   Aucun port n'est publié : `BRAISE_BIND` reste demandé, mais ne sert pas.

2. `docker compose up -d --wait`, puis relie le conteneur du proxy au réseau du coffre :

   ```sh
   docker network connect braise-proxy NOM_DU_CONTENEUR_NPM
   ```

   Pour que ça tienne quand le conteneur est recréé, ajoute `braise-proxy` (`external: true`) aux réseaux de son `compose.yaml`. N'y mets rien d'autre : tout ce qui est sur ce réseau est cru sur parole.

3. Dans Nginx Proxy Manager, un « Proxy Host » : ton nom, schéma `http`, hôte `braise`, port `8443`.

### Réglages du proxy

1. **Websockets Support** activé, **Cache Assets** désactivé. Onglet SSL : un certificat Let's Encrypt par **DNS Challenge**, et **Force SSL**.

2. Une « Access List » sans utilisateur, seulement `allow 192.168.1.0/24` (ton réseau). Si des applications passent par le proxy depuis la même machine, autorise aussi leur réseau Docker. Un mot de passe dans cette liste bloquerait les lanceurs.

3. Dans ton DNS local, fais pointer le nom vers l'adresse privée du proxy.

**Vérifie depuis la 4G**, Wi-Fi coupé : la page doit être refusée. Vérifie aussi, dans Réglages puis Sécurité, que « Session actuelle » montre l'adresse de ton appareil. Si elle montre une adresse Docker (`172.…`), le proxy ne voit pas les vraies adresses : son filtre et celui du coffre laissent alors tout passer. Dans ce cas, ne laisse pas Internet atteindre ce proxy.

Côté application, `BRAISE_URL` devient `https://coffre.exemple.fr`, et `BRAISE_CA_FILE` ne sert plus.

## Tous les réglages

### Serveur

| Variable | Défaut | Rôle |
| --- | --- | --- |
| `BRAISE_HOSTS` | obligatoire | Noms et adresses acceptés |
| `BRAISE_NETWORKS` | réseaux privés | Clients acceptés, par exemple `192.168.1.0/24,127.0.0.1` |
| `BRAISE_TLS_CERT`, `BRAISE_TLS_KEY` | autorité locale | Ton propre certificat |
| `BRAISE_PROXY` | aucun | Adresse de ton proxy HTTPS : le coffre ne répond plus qu'à lui, en HTTP |
| `BRAISE_PROXY_TLS` | `off` | `on` garde HTTPS entre le proxy et le coffre. Indispensable s'ils sont sur deux machines |
| `BRAISE_LISTEN`, `BRAISE_DATA`, `BRAISE_BACKUPS`, `BRAISE_MASTER_KEY_FILE` | ceux de l'image | Chemins et port |

### Lanceur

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
