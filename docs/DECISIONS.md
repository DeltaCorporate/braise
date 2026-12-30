# Décisions

Un choix, sa raison, son prix. Le plan (`PLAN.md`) dit le « quoi » ; ici, le « comment ».

## 1. Go pour le serveur et le lanceur

Un binaire statique, sans rien à installer à côté, et quelques dizaines de Mo de mémoire. Un seul langage et un seul protocole partagé par les deux pièces. SQLite passe par `modernc.org/sqlite`, en Go pur : pas de compilateur C, donc une image vide autour du binaire.

## 2. Preact et Vite pour l'interface

Environ 5 ko de bibliothèque, le rendu échappe tout par défaut et n'écrit jamais par `innerHTML`. Les fichiers construits sont inclus dans le binaire du serveur. La CSP n'autorise aucun script ni style en ligne.

## 3. Des « états complets », pas des différences

Chaque environnement a un état actif et, au plus, un état prévu (le redémarrage). Chaque changement crée un nouvel état complet et numéroté. Le lanceur reçoit toujours l'état entier : après une coupure, il n'a rien à rattraper. Prix : quelques ko par message, sans importance ici.

## 4. Un seul redémarrage prévu par environnement

*Depuis la 1.2 : un pour les variables globales et un par application, voir 24.*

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

## 12. Un code aussi pour créer un jeton

Un jeton donne les variables globales et celles de son application. Sans ce contrôle, une session volée contournerait le code demandé pour afficher ou exporter.

Changer une variable revient au même : `NODE_OPTIONS`, par exemple, fait exécuter du code à l'application. Tout changement demande donc un code saisi depuis moins de quinze minutes. Se connecter compte. Prix : un code de temps en temps ; la page le demande par-dessus la fenêtre ouverte, puis reprend. Révoquer un jeton et se déconnecter n'attendent jamais.

## 13. Un jeton par processus

Deux lanceurs avec le même jeton rendraient l'état affiché faux. Le second est refusé avec un message clair. Prix : deux répliques demandent deux applications dans l'interface.

## 14. Le fichier à chaud : un accusé de lecture, nom par nom

L'application répond quelle version elle a lue, ce qu'elle refuse et ce qu'elle n'utilise pas. Le module Node considère qu'une variable est utilisée quand l'application la demande par `get` ou la suit par `on`. Le reste s'affiche « Transmise ». Le fichier est refusé hors d'un tmpfs sous Linux, et lisible par le seul utilisateur du lanceur.

## 15. Vingt versions par variable

Assez pour revenir en arrière, sans garder d'anciens secrets pour toujours.

## 16. Pas de HSTS

Le certificat vient d'une autorité locale : après un changement de nom ou de clé, HSTS enfermerait dehors le propriétaire. Le serveur ne parle de toute façon jamais HTTP, sauf derrière un proxy déclaré.

## 17. L'interface, là où la maquette ne dit rien

- La nouvelle valeur se tape sur plusieurs lignes si besoin ; vide, elle garde la valeur actuelle.
- Renommer, supprimer et exporter un projet se trouvent dans le menu d'affichage.
- Une valeur affichée disparaît au bout de vingt secondes.
- Les pages de la charte graphique ne sont pas reprises.

## 18. Une image vide

`scratch`, deux binaires, un utilisateur sans droits, système de fichiers en lecture seule. Les applications y prennent aussi leur lanceur, par `COPY --from`. Prix : pas de shell pour dépanner, d'où les commandes du serveur (`check`, `restore`, `reset-account`…).

## 19. Des tests sur une horloge fausse, dans les vrais binaires

L'option de compilation `testclock` lit l'heure dans un fichier. Elle n'existe pas dans les binaires livrés. Les tests du navigateur avancent ainsi de sept heures en un instant, sans rien simuler d'autre.

## 20. Dépendances

Serveur et lanceur : `modernc.org/sqlite` (base), `golang.org/x/crypto` (chiffrement, Argon2id), `golang.org/x/sys`, `github.com/coder/websocket`, `rsc.io/qr`. Interface : `preact`. Le reste ne sert qu'à construire et à tester. Le module Node et l'exemple Python n'en ont aucune.

## 21. Bloquer celui qui essaie, pas le propriétaire

Les essais sont comptés avant la vérification, par adresse (par réseau /64 en IPv6) ou par session ouverte. La seule limite commune porte sur les codes à la connexion : il faut déjà connaître le mot de passe pour l'atteindre. Prix : un attaquant qui possède beaucoup d'adresses IPv4 a droit à plus de mots de passe, toujours suivis du code TOTP.

## 22. La raison d'un refus vient de l'application

Elle est utile (« au moins 100 attendu »), donc gardée. Le lanceur y masque les valeurs connues, leurs formes échappées et les identifiants contenus dans une adresse. Ce masquage ne peut pas être parfait : une application ne doit pas écrire une valeur dans ses erreurs.

## 23. HTTPS jusqu'au coffre quand le proxy est ailleurs

Sur la même machine, HTTP dans un réseau Docker privé suffit. Entre deux machines, mots de passe et valeurs traverseraient le réseau en clair : `BRAISE_PROXY_TLS=on` garde le certificat du coffre sur ce trajet. Les adresses des clients restent lues chez ce proxy seulement.

## 24. Deux niveaux : globales, et propres à une application

Un projet a souvent un service qui garde des secrets et d'autres qui ne doivent pas les voir. Une variable est donc globale à l'environnement, ou propre à une application. Un jeton lit les globales et celles de son application, rien d'autre : ni valeur, ni nom. Une seule requête en décide (`received`, dans `internal/core/levels.go`).

- **Même nom aux deux niveaux :** celle de l'application gagne. La supprimer rend la globale, qui s'applique alors à sa façon, à chaud ou au redémarrage.
- **Deux heures possibles :** les globales ont leur redémarrage, chaque application a le sien. Le protocole n'en transporte qu'un, le prochain ; le suivant part ensuite. Prix : si le coffre est injoignable à ce moment-là, le second attend son retour.
- **Déplacer sans redémarrer pour rien :** la copie garde, pour les lanceurs, le numéro de la version d'origine. L'application qui avait la valeur ne voit aucun changement.
- **Refus d'une valeur déplacée :** noté pour l'application concernée, sans retour pour les autres. La valeur marche là d'où elle vient.
- **Une globale supprimée** n'est signalée qu'aux applications qui ont pu la connaître. Une application créée ensuite n'apprend pas son nom.

Le protocole ne change pas : les lanceurs 1.0 et 1.1 conviennent. Une base plus ancienne s'ouvre avec toutes ses variables en globales. Le retour à une version antérieure demande la sauvegarde faite avant.

## 25. Le site de documentation sort des mêmes fichiers que le dépôt

`docs/guide` contient les pages en Markdown, lisibles sur GitHub. `docs/site/build.mjs` en fait le site publié, et refuse un lien ou un titre qui n'existe pas. Une seule dépendance de construction, `marked`, au lieu d'un générateur de sites complet. Prix : pas de recherche, à revoir si le guide grossit. Rien de tout cela n'entre dans l'image.
