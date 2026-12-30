# Brancher une application

`braise` est un programme copié dans l'image de ton application. Ce n'est pas un conteneur de plus. Il lit les variables, lance ta commande habituelle, puis reste connecté pour recevoir les changements.

Ton code ne change pas : il continue de lire ses variables d'environnement.

## Dans le coffre

1. Crée un projet. Il arrive avec trois environnements : Production, Préproduction et Développement.
2. Dans **Applications**, clique sur **Brancher une application**. Le jeton n'est montré qu'une fois : range-le dans un fichier, par exemple `secrets/app.token`, et jamais dans git.
3. Importe ton `.env`. **Ranger les variables pour** demande qui les reçoit : toutes les applications, ou celle-ci seulement.

## Dans le Dockerfile

Trois ajouts, les deux premiers avant `USER` :

```dockerfile
COPY --from=ghcr.io/deltacorporate/braise:1.2.0 /braise /usr/local/bin/braise
RUN mkdir -m 700 /var/cache/braise && chown node /var/cache/braise
CMD ["braise", "run", "--", "node", "app.mjs"]
```

- Remplace `node` par l'utilisateur du conteneur, et la fin par ta commande habituelle.
- Si l'image a un `ENTRYPOINT`, ou le fichier Compose un `command:`, c'est là que va `braise run --`.
- L'image doit contenir les certificats racine : sur `slim` ou `alpine`, installe le paquet `ca-certificates` s'il manque.

## Dans le fichier Compose

```yaml
services:
  app:
    environment:
      BRAISE_URL: https://coffre.exemple.fr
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

- `BRAISE_CACHE_DIR` garde une copie chiffrée : l'application peut démarrer même quand le coffre est en panne.
- `BRAISE_HEALTH_URL` est vérifiée après chaque redémarrage : sans réponse, les anciennes valeurs reviennent. Retire la ligne si ton application n'a pas d'adresse de ce genre.
- L'utilisateur du conteneur doit pouvoir lire le fichier du jeton.

## Premier démarrage

```sh
docker compose up -d --build
```

Dans le coffre, l'application passe à « Connectée ». Les variables du coffre l'emportent sur celles du conteneur : l'ancien `.env` peut donc rester pendant l'essai. Quand tout marche, retire-le du fichier Compose et relance.

Compose peut aussi lire ce `.env` pour lui-même, par exemple `${POSTGRES_PASSWORD}` pour une base de données. Garde ces lignes : une base de données ne passe pas par Braise.

## Plusieurs services dans un projet

Prends une api, un site et un worker. Un seul projet suffit, avec **une application, et un jeton, par conteneur** :

```yaml
services:
  api:
    environment: &braise
      BRAISE_URL: https://coffre.exemple.fr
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

Crée d'abord les applications, puis importe chaque `.env` pour la sienne. Ne mets en global que ce que toutes peuvent voir : lis [Globale, ou pour une application](variables.md#globale-ou-pour-une-application).

Deux copies du même service sont deux processus : il leur faut aussi deux applications.

## Un front

Les variables lues pendant la construction de l'image, comme `VITE_…` ou `NEXT_PUBLIC_…`, finissent dans les fichiers envoyés au navigateur. Elles ne passent pas par Braise : laisse-les dans ton build. Un site statique servi par nginx n'a rien à brancher.

Un front qui a son propre serveur, comme Next.js ou Nuxt, se branche comme les autres, pour les variables que ce serveur lit pendant qu'il tourne.

## Migrations et tâches planifiées

`--once` lit les variables, lance la commande, puis s'arrête. Il ne prend pas la place de l'application qui tourne, donc il utilise le même jeton :

```sh
docker compose run --rm app braise run --once -- npm run migrate
```

## Sans Docker

Le lanceur existe aussi en un seul fichier pour Linux et macOS, dans chaque [version publiée](https://github.com/DeltaCorporate/braise/releases) :

```sh
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/braise-linux-amd64
curl -fLO https://github.com/DeltaCorporate/braise/releases/download/v1.2.0/SHA256SUMS
sha256sum --ignore-missing -c SHA256SUMS
sudo install -m 755 braise-linux-amd64 /usr/local/bin/braise
```

Donne-lui les mêmes variables, puis lance ton application avec `braise run -- ta commande`.

## Sur ton ordinateur

Tu n'as pas besoin de Braise pour développer : sans `braise run`, ton application lit son `.env` habituel.
