<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/design/logos/Braise-sombre.svg">
    <img src="docs/design/logos/Braise-clair.svg" alt="Braise" width="240">
  </picture>
</p>

<p align="center">
  <b>Change une variable d'environnement dans une page web. Ton application la reçoit, sans s'arrêter ou à l'heure choisie.</b><br>
  Sans commit, sans déploiement. Chez toi, dans un seul conteneur.
</p>

<p align="center"><a href="https://deltacorporate.github.io/braise/fr/"><b>Documentation</b></a> · <a href="README.md">English</a> · Français</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/projet-dark.png">
  <img src="docs/images/projet-light.png" alt="Les variables d'un projet : une appliquée à chaud, une en attente d'un redémarrage à 22:00, une refusée par l'application">
</picture>

## Pourquoi

Changer une variable demande souvent de modifier un `.env` sur un serveur, ou un commit, une CI et un déploiement. Braise range les variables de tous tes projets au même endroit et les livre aux applications.

- **Tous les langages.** Mets `braise run --` devant ta commande habituelle. Ton code ne change pas.
- **À chaud ou au bon moment.** Applique une valeur tout de suite, ou groupe les changements dans un seul redémarrage à 22:00.
- **Une mauvaise valeur s'annule seule.** Si l'application la refuse ou ne revient pas, la précédente est rétablie.
- **Le coffre peut tomber.** Les applications continuent, et peuvent démarrer avec une copie locale chiffrée.
- **Léger.** Environ 13 Mo de mémoire pour le serveur et 10 Mo par application ([mesures](docs/MEASURES.md)).
- **Commune ou réservée.** Une variable est globale, ou propre à une application : le site ne reçoit jamais les secrets de l'API.
- **Prudent.** Valeurs chiffrées, TOTP, un jeton en lecture seule par application, un journal sans aucune valeur ([modèle de menaces](docs/SECURITY.md)).

## Comment ça marche

```mermaid
flowchart TB
  you([Toi]) -->|change une valeur| vault[(Braise)]
  vault -->|WebSocket, par ton proxy HTTPS| run
  subgraph container [Conteneur de ton application]
    run[braise run] -->|variables, redémarrages| app[ta commande]
  end
```

`braise` est un petit programme copié dans l'image de ton application. Ce n'est pas un conteneur de plus. Il lit les variables, lance ta commande, puis reste connecté au coffre pour recevoir les changements.

Un programme ne voit jamais changer ses variables d'environnement. Pour un changement **à chaud**, l'application relit un petit fichier en mémoire : il existe des [exemples](examples) pour Node et Python. Le reste passe par un redémarrage du processus, sans recréer le conteneur.

## Commencer

**[Installer Braise →](https://deltacorporate.github.io/braise/fr/install.html)** : le coffre derrière ton proxy HTTPS (Nginx Proxy Manager, Caddy, Traefik), ta première application, les sauvegardes.

## Est-ce pour toi ?

Braise est fait pour une personne, ou une petite équipe qui partage un compte, avec quelques serveurs sur un réseau privé. Il n'a **ni** rôles, ni haute disponibilité, ni rotation des secrets. Ne l'expose jamais sur Internet.

## Contribuer

Les bugs, les idées, les traductions et le code sont bienvenus, en français ou en anglais : [CONTRIBUTING.md](CONTRIBUTING.md). Pour une faille, suis plutôt [SECURITY.md](SECURITY.md).

Licence [MIT](LICENSE). Les polices et les pictogrammes ont [leurs propres licences](docs/design/licences).
