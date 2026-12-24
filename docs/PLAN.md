# Braise — plan

Coffre de variables d'environnement, léger, auto-hébergé, commun à tous les projets d’une même personne. « Braise » est un nom de travail : il doit pouvoir changer sans douleur.

## Le problème

Aujourd'hui, changer une variable demande un fichier SOPS, un commit, une version et un déploiement. On veut : modifier dans une interface, enregistrer, et c'est appliqué.

## Décisions du propriétaire (24 décembre 2026)

- **Un projet à part**, réutilisable partout, générique : aucune obligation de modifier le code d'une application.
- **Léger.** Infisical et OpenBao sont écartés. Un seul conteneur, base dans un fichier, moins de 150 Mo de mémoire visés.
- **Une interface complète et moderne.**
- **Importer un `.env` directement** dans l'interface, puis cocher pour chaque variable « à chaud » (`hotSwappable`) ou non.
- **WebSocket, pas d'interrogation régulière.**
- **Une variable qui ne se change pas à chaud demande une heure précise de redémarrage.**
- **Sécurisé.**

## Les deux pièces

### 1. Le serveur

Un conteneur : interface, api, WebSocket, base SQLite.

- Projets → environnements → variables. Historique par variable, comparaison, retour arrière.
- **Import d'un `.env`** : coller ou déposer le fichier ; aperçu (nouvelles, modifiées, inchangées, lignes illisibles) ; coche « à chaud » par ligne et en lot ; rien n'est écrit avant la confirmation. Export possible, après un nouveau contrôle du second facteur.
- Applications : une par jeton, connectée ou non, valeurs appliquées, en attente, refusées avec la raison.
- Redémarrages : heure choisie, plusieurs changements dans un seul, décaler, annuler, « maintenant ». Heure affichée dans le fuseau de l'utilisateur, gardée en UTC.
- Journal des lectures et des changements, sans jamais une valeur.

### 2. Le lanceur

Un petit binaire sans dépendance, placé devant la commande de l'application : `braise run -- <commande habituelle>`.

- Lit les variables au démarrage, les donne à l'application comme variables d'environnement ordinaires, puis garde un WebSocket ouvert. Reconnexion avec délai croissant ; à chaque reconnexion, il compare sa version à celle du serveur, pour ne rien manquer.
- **Pas à chaud (par défaut)** : à l'heure dite, il arrête proprement l'application et la relance avec les nouvelles valeurs. Aucun code à écrire. Un redémarrage imprévu avant l'heure garde les anciennes valeurs.
- **À chaud** : un programme ne voit jamais changer ses variables d'environnement en marche. Le lanceur tient donc à jour un fichier en mémoire (tmpfs) que l'application relit, et peut lui envoyer un signal. Un petit module facultatif le fait pour Node. L'interface doit dire clairement qu'une application qui ne relit pas ce fichier ne verra pas le changement, plutôt que de laisser croire qu'il est appliqué.
- **Mauvaise valeur** : si l'application s'arrête ou ne répond plus à son adresse de santé (facultative) après un changement, retour aux valeurs précédentes et « refusée » dans l'interface.
- **Serveur injoignable** : démarrage sur la dernière copie, chiffrée. Une heure déjà reçue reste valable.
- Transmet les signaux et le code de sortie, pour que Docker se comporte comme avant.

## Sécurité

- Valeurs chiffrées en base (chiffrement authentifié) ; clé maîtresse hors de la base et des sauvegardes.
- Connexion par mot de passe (Argon2id) et code TOTP obligatoire, codes de secours, limitation des essais. Second facteur redemandé pour afficher ou exporter une valeur.
- Un jeton par application : un seul environnement, lecture seule, empreinte seule en base, montré une fois, révocable avec coupure immédiate du WebSocket.
- TLS même sur le réseau local. Jamais exposé sur Internet.
- CSRF, CSP stricte, cookies `httpOnly` `SameSite=Strict`, contrôle de l'origine du WebSocket.
- Jamais une valeur dans un journal, une erreur, une adresse ou l'historique du navigateur. Un test le vérifie.
- Écrire un modèle de menaces (`docs/SECURITY.md`) : ce qui est protégé et ce qui ne l'est pas. Il reste un secret par machine, le jeton du lanceur, et qui est root sur cette machine lit les valeurs.

## Design

Le propriétaire a fourni le design le 24 décembre 2026 : `docs/design/` (commencer par `LIRE-MOI.txt`, puis ouvrir `index.html`). Il fait foi pour l'apparence et les parcours : logo « Le cœur » (piste B), thèmes sombre et clair, composants, écrans.

C'est une maquette : ses données, sa connexion et ses redémarrages sont simulés. On reprend ses variables CSS, ses textes et ses écrans, pas son JavaScript, qui écrit par `innerHTML` et ne tiendrait pas sous une CSP stricte.

## Hors du périmètre

Ports publiés, limites de mémoire, images : Docker doit recréer le conteneur. Changer un mot de passe dans PostgreSQL ou rechiffrer les données d'une application : travail de l’application.

## Étapes

1. **Socle** : choix techniques (ADR courts), dépôt, CI, modèle de données, chiffrement, connexion.
2. **Interface** : projets, variables, import `.env`, historique, journal.
3. **Lanceur** : démarrage, WebSocket, copie locale, redémarrage programmé, retour arrière.
4. **À chaud** : fichier en mémoire, module Node, état réel affiché.
5. **Exploitation** : image, compose, sauvegarde et restauration essayées, guide d'installation, exemple complet sur deux langages.
6. **Revue de sécurité** complète avant de proposer la v1.0.0.

## Terminé quand

- Un `.env` importé, une application de démonstration lancée par `braise run`, une valeur changée à chaud et une autre par un redémarrage programmé : tout cela par un test de bout en bout.
- Panne du serveur, mauvaise valeur, jeton révoqué, reconnexion : couverts par des tests, avec une horloge fixée.
- Mémoire et délai d'application mesurés et notés.
