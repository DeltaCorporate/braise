# Installer le coffre

Le montage conseillé : le coffre sur un réseau privé, derrière ton proxy HTTPS (Nginx Proxy Manager, Caddy, Traefik…). Le proxy s'occupe du certificat, donc rien à installer sur tes appareils. Pas de proxy ? Voir [Sans proxy](#sans-proxy).

Il te faut Docker avec Compose, un nom de domaine et une application de codes sur ton téléphone (Aegis, 2FAS, Google Authenticator…).

Dans les exemples, le coffre est sur `192.168.1.20`, le proxy sur `192.168.1.10`, et le nom est `coffre.exemple.fr`.

## Le coffre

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

## Le proxy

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

## Ton compte

Ouvre `https://coffre.exemple.fr`, tape le code de premier lancement, choisis un mot de passe, scanne le QR code et **note les codes de secours**.

Dans Réglages puis Sécurité, « Session actuelle » doit montrer l'adresse de ton appareil. Si c'est celle du proxy ou une adresse Docker (`172.…`), le proxy ne voit pas les vraies adresses et les filtres laissent tout passer : ne laisse pas Internet atteindre ce proxy.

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

## Ensuite

[Branche une application](connect.md), puis [sors les sauvegardes de la machine](operate.md#sauvegarder).
