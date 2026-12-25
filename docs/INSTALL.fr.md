# Installer Braise

[English](INSTALL.md) · Français

Le montage conseillé : le coffre sur un réseau privé, derrière ton proxy HTTPS (Nginx Proxy Manager, Caddy, Traefik…). Le proxy s'occupe du certificat, donc rien à installer sur tes appareils. Pas de proxy ? Voir [Sans proxy](#sans-proxy).

Il te faut Docker avec Compose, un nom de domaine et une application de codes sur ton téléphone (Aegis, 2FAS, Google Authenticator…).

Dans les exemples, le coffre est sur `192.168.1.20`, le proxy sur `192.168.1.10`, et le nom est `coffre.exemple.fr`.

## 1. Le coffre

Rien à cloner ni à construire : le serveur télécharge l'image d'une [version publiée](https://github.com/DeltaCorporate/braise/releases).

```sh
mkdir braise && cd braise
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/compose.yaml
cat > .env <<'EOF'
BRAISE_VERSION=1.2.0
BRAISE_HOSTS=coffre.exemple.fr
BRAISE_BIND=192.168.1.20
BRAISE_PROXY=192.168.1.10
BRAISE_PROXY_TLS=on
EOF
```

- `BRAISE_HOSTS` : le nom que tu taperas.
- `BRAISE_BIND` : l'adresse **privée** de cette machine. Jamais `0.0.0.0` : Docker contourne la plupart des pare-feu.
- `BRAISE_PROXY` : l'adresse du proxy. Le coffre coupe toute autre connexion.
- `BRAISE_PROXY_TLS=on` : la liaison entre le proxy et le coffre reste chiffrée.

Le proxy est dans Docker sur la même machine ? Lis d'abord [Proxy sur la même machine](#proxy-sur-la-même-machine).

Crée la clé maîtresse :

```sh
mkdir -m 700 secrets
docker run --rm ghcr.io/deltacorporate/braise:1.2.0 keygen > secrets/master.key
cat secrets/master.key
```

**Copie cette clé dans ton gestionnaire de mots de passe.** Sans elle, la base et les sauvegardes sont illisibles, pour toi aussi.

```sh
sudo chown 65532 secrets/master.key && sudo chmod 400 secrets/master.key   # Linux seulement
docker compose up -d --wait
docker compose logs braise | grep "first launch"
```

La dernière ligne donne le code de premier lancement.

## 2. Le proxy

Dans ton DNS local, fais pointer `coffre.exemple.fr` vers le **proxy**. Puis, dans Nginx Proxy Manager :

| Réglage | Valeur |
| --- | --- |
| Scheme, Forward IP, Port | `https`, `192.168.1.20`, `8443` |
| Websockets Support | activé |
| Cache Assets | désactivé |
| SSL | certificat Let's Encrypt par **DNS Challenge**, et **Force SSL** |
| Access List | `allow 192.168.1.0/24`, aucun utilisateur, **Satisfy Any** désactivé, **Pass Auth to Upstream** activé |

Les applications passent aussi par le proxy : leur adresse doit être dans l'Access List. Un mot de passe dans cette liste les bloquerait, et sans « Pass Auth to Upstream » leur jeton pourrait être retiré.

Avec un autre proxy : garder l'en-tête `Host`, transmettre les WebSockets, `Authorization` et `X-Forwarded-For`, et accepter le certificat que le coffre s'est fait.

**Vérifie depuis la 4G**, Wi-Fi coupé : la page doit être refusée.

## 3. Ton compte

Ouvre `https://coffre.exemple.fr`, tape le code de premier lancement, choisis un mot de passe, scanne le QR code et **note les codes de secours**. Crée ensuite un projet et importe ton `.env`.

Dans Réglages puis Sécurité, « Session actuelle » doit montrer l'adresse de ton appareil. Si c'est celle du proxy ou une adresse Docker (`172.…`), le proxy ne voit pas les vraies adresses et les filtres laissent tout passer : ne laisse pas Internet atteindre ce proxy.

## 4. Brancher une application

`braise` est un programme copié dans l'image de ton application, pas un conteneur de plus.

Dans **Applications**, clique sur **Brancher une application**. Le jeton n'est montré qu'une fois : range-le dans un fichier, un jeton par conteneur.

Dans le `Dockerfile`, trois ajouts, les deux premiers avant `USER` :

```dockerfile
COPY --from=ghcr.io/deltacorporate/braise:1.2.0 /braise /usr/local/bin/braise
RUN mkdir -m 700 /var/cache/braise && chown node /var/cache/braise
CMD ["braise", "run", "--", "node", "app.mjs"]
```

Remplace `node` par l'utilisateur du conteneur, et la fin par ta commande habituelle. Si l'image a un `ENTRYPOINT`, mets `braise run --` devant lui. L'image doit contenir les certificats racine : sur `slim` ou `alpine`, installe le paquet `ca-certificates` s'il manque.

Dans son `compose.yaml` :

```yaml
services:
  app:
    environment:
      BRAISE_URL: https://coffre.exemple.fr
      BRAISE_TOKEN_FILE: /run/secrets/braise_token
      BRAISE_CACHE_DIR: /var/cache/braise
    secrets: [braise_token]
    volumes: ["braise-cache:/var/cache/braise"]
volumes:
  braise-cache:
secrets:
  braise_token: { file: ./secrets/app.token }
```

Le fichier du jeton doit être lisible par l'utilisateur du conteneur. Au démarrage, l'application passe à « Connectée ». Les variables du coffre l'emportent sur celles du conteneur : retire l'ancien `.env` une fois l'import vérifié. Les variables lues pendant la construction de l'image, comme celles d'un front, ne passent pas par Braise.

### Des variables pour toutes, ou pour une seule application

Une variable est **globale** : toutes les applications de l'environnement la reçoivent. Ou elle est **propre à une application** : les autres n'en connaissent ni la valeur, ni le nom. Choisis à la création, ou dans **Ranger les variables pour** quand tu importes un `.env`. Le menu d'une ligne fait passer une variable d'un niveau à l'autre.

- Même nom aux deux niveaux : l'application reçoit la sienne.
- Changer une variable propre ne redémarre que son application, à son heure à elle.
- **Rendre globale** donne la valeur à toutes les applications. Après **Réserver**, celles qui l'avaient peuvent encore la connaître : change la valeur si elle est secrète.
- **Retirer** une application efface aussi ses variables propres.

### À chaud

Un programme ne voit jamais changer ses variables d'environnement. Pour un changement à chaud, l'application doit relire un petit fichier en mémoire :

- **Node** : copie `node/index.js` dans ton projet ([mode d'emploi](../node/README.md)).
- **Python** : copie [`examples/python/braise_hot.py`](../examples/python/braise_hot.py).
- **Autre langage** : le format est décrit en tête du fichier Python. `BRAISE_HOT_SIGNAL=HUP` envoie en plus un signal à chaque changement.

Sinon, laisse la case « à chaud » décochée. Une application qui ne relit rien reste sur « Transmise », jamais sur « Appliquée ».

Deux applications complètes, Node et Python, sont dans [`examples/`](../examples).

## 5. Sauvegarder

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

## 6. Au quotidien

| Besoin | Commande |
| --- | --- |
| Mettre à jour | Lis le [changelog](../CHANGELOG.md), sauvegarde, change `BRAISE_VERSION` dans `.env`, puis `docker compose pull && docker compose up -d --wait` |
| Téléphone et codes de secours perdus | `docker compose stop`, `docker compose run --rm braise reset-account`, `docker compose up -d`, puis le nouveau code dans les journaux |
| Changer la clé maîtresse | Coffre arrêté : `docker compose run --rm -v "$PWD/secrets/new.key:/new.key:ro" braise rekey /new.key`, puis remplace `master.key` |
| Changer de nom | Modifie `BRAISE_HOSTS` et le proxy, puis `docker compose up -d --wait` |
| Erreur 502 dans le proxy | Depuis la machine du proxy : `curl -k https://192.168.1.20:8443/healthz`. `ok` : vérifie le schéma `https`. Sinon : pare-feu, ou `BRAISE_PROXY` faux |

## Autres montages

### Proxy sur la même machine

Si le proxy tourne dans Docker sur la même machine, le coffre peut n'ouvrir aucun port : les deux se parlent sur un réseau Docker privé.

1. Télécharge aussi `compose.proxy.yaml`, à côté de `compose.yaml`. Le `.env` devient :

   ```sh
   COMPOSE_FILE=compose.yaml:compose.proxy.yaml
   BRAISE_VERSION=1.2.0
   BRAISE_HOSTS=coffre.exemple.fr
   BRAISE_BIND=127.0.0.1
   ```

   `BRAISE_BIND` reste demandé, mais ne sert pas.

2. Après `docker compose up -d --wait`, relie le proxy : `docker network connect braise-proxy NOM_DU_CONTENEUR`. Pour que ça tienne, ajoute `braise-proxy` (`external: true`) aux réseaux de son `compose.yaml`. N'y mets rien d'autre : tout ce qui est sur ce réseau est cru sur parole.

3. Dans le proxy : schéma `http`, hôte `braise`, port `8443`. Le reste ne change pas. Si des applications de cette machine passent par le proxy, autorise aussi leur réseau Docker.

### Sans proxy

Le coffre fait alors son propre certificat, qu'il faut donner aux appareils et aux applications.

1. Dans `.env`, retire `BRAISE_PROXY` et `BRAISE_PROXY_TLS`, et mets dans `BRAISE_HOSTS` tout ce que tu taperas : `192.168.1.20,coffre.lan`.
2. Récupère le certificat **depuis la machine du coffre**, pour que la demande ne traverse aucun réseau : `curl -k https://192.168.1.20:8443/ca.pem -o secrets/braise_ca.pem`.
3. Installe-le sur tes appareils comme autorité de confiance. Il ne vaut que pour les noms de `BRAISE_HOSTS` : si tu les changes, il faut le redonner.
4. Dans chaque application, ajoute-le comme secret et donne son chemin dans `BRAISE_CA_FILE`.

Tu as déjà un certificat ? Donne-le avec `BRAISE_TLS_CERT` et `BRAISE_TLS_KEY`.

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
