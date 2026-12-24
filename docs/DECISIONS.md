# Décisions

Un choix, sa raison, son prix. Le plan (`PLAN.md`) dit le « quoi » ; ici, le « comment ».

## 1. Go pour le serveur et le lanceur

Un binaire statique, sans rien à installer à côté, et quelques dizaines de Mo de mémoire. Un seul langage et un seul protocole partagé par les deux pièces. SQLite passe par `modernc.org/sqlite`, en Go pur : pas de compilateur C, donc une image vide autour du binaire.

## 2. Preact et Vite pour l'interface

Environ 5 ko de bibliothèque, le rendu échappe tout par défaut et n'écrit jamais par `innerHTML`. Les fichiers construits sont inclus dans le binaire du serveur. La CSP n'autorise aucun script ni style en ligne.

## 3. Des « états complets », pas des différences

Chaque environnement a un état actif et, au plus, un état prévu (le redémarrage). Chaque changement crée un nouvel état complet et numéroté. Le lanceur reçoit toujours l'état entier : après une coupure, il n'a rien à rattraper. Prix : quelques ko par message, sans importance ici.

## 4. Un seul redémarrage prévu par environnement

Tous les changements en attente partent ensemble, une seule coupure. Le lanceur reçoit à l'avance les valeurs et l'heure, et garde les deux dans sa copie chiffrée : l'heure tient même si le serveur est en panne.

## 5. Six états au lieu de quatre

Le design en prévoit quatre. Deux s'ajoutent pour ne pas mentir :

- **Enregistrée** : aucune application n'est branchée, personne n'a pu confirmer.
- **Transmise** : le fichier à chaud est à jour, mais l'application n'a pas confirmé l'avoir relu.

« Appliquée » n'apparaît que si chaque application a démarré avec la valeur ou confirmé sa lecture.

## 6. Refus : retour pour tout l'environnement pendant dix minutes

Si une application refuse un changement dans les dix minutes, l'ancienne valeur revient partout. Plus tard (une application revenue le lendemain, par exemple), elle seule garde l'ancienne valeur : on ne redémarre pas les autres sans prévenir.

## 7. XChaCha20-Poly1305, clé maîtresse dans un fichier

Un nonce de 24 octets se tire au hasard sans risque de répétition. Chaque valeur est liée à sa variable et à sa version : la déplacer dans la base la rend illisible. Le serveur ne crée jamais la clé tout seul : une clé apparue en silence serait une clé que personne n'a sauvegardée.

## 8. TLS dans le serveur, avec sa propre autorité

« Un seul conteneur » exclut un proxy obligatoire. Au premier démarrage, le serveur crée une autorité locale, limitée aux noms configurés et rangée chiffrée dans la base ; le lanceur reçoit son certificat public. On peut aussi fournir son propre certificat, ou se placer derrière un proxy existant.

## 9. Un seul compte

Le design et le besoin sont ceux d'une personne. Pas de rôles, donc pas de droits à mal régler.

## 10. Un code TOTP ne sert qu'une fois

C'est la règle de la RFC 6238 : un code vu par-dessus l'épaule ne vaut plus rien. Prix : deux lectures de suite demandent d'attendre le code suivant (30 secondes au plus).

## 11. Le nom à un seul endroit

`internal/brand` côté Go et `web/src/brand.ts` côté interface portent le nom et les préfixes.
