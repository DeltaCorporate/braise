# Variables et redémarrages

## Deux façons d'appliquer un changement

| | Ce qui se passe | Quand la choisir |
| --- | --- | --- |
| **À chaud** | La valeur arrive pendant que l'application tourne, sans coupure | L'application la relit pendant qu'elle tourne : voir [À chaud](live.md) |
| **Au redémarrage** | Le lanceur redémarre le processus, pas le conteneur | Tout le reste. C'est le choix sûr |

## Choisir l'heure

Un changement qui demande un redémarrage demande aussi quand : maintenant, aujourd'hui à 22 h, ou une date précise. Les changements en attente partent ensemble, avec une seule coupure. D'ici là, les valeurs actuelles restent actives.

Le lanceur reçoit les valeurs et l'heure à l'avance. Le redémarrage a lieu à l'heure, même si le coffre est en panne à ce moment-là.

## Globale, ou pour une application

![Les variables d'un projet : certaines sont globales, d'autres propres à une application](../../images/niveaux-light.png)

Une variable **globale** va à toutes les applications de l'environnement. Une variable peut aussi être **propre à une application** : les autres n'en connaissent ni la valeur, ni le nom.

- **Même nom aux deux niveaux** : l'application reçoit la sienne, et le tableau le dit.
- **Son propre redémarrage** : changer une variable propre ne redémarre que son application, à son heure à elle.
- **Déplacer une variable** : le menu d'une ligne propose **Rendre globale** ou **Réserver à une application**. L'application qui avait déjà la valeur ne redémarre pas.
- **Avant de rendre un secret global**, pense à toutes les applications qui le recevront. Après **Réserver**, celles qui l'avaient peuvent encore le connaître : change la valeur.
- **Retirer** une application efface aussi ses variables propres.

## Ce que disent les états

| État | Sens |
| --- | --- |
| Enregistrée | Aucune application ne la reçoit pour l'instant |
| En cours | Envoyée, en attente d'une réponse |
| En attente | Prévue pour le prochain redémarrage, à l'heure affichée |
| Transmise | Remise à chaud, mais l'application n'a pas dit qu'elle l'a relue |
| Appliquée | Chaque application concernée a démarré avec, ou a confirmé sa lecture |
| Refusée | Une application l'a refusée ou n'est pas revenue. L'ancienne valeur est active |

## Quand une valeur est mauvaise

Une mauvaise valeur s'annule toute seule quand :

- l'application la refuse, [à chaud](live.md#refuser-une-valeur) ;
- l'application s'arrête dans les 10 secondes après le redémarrage ;
- `BRAISE_HEALTH_URL` est réglée et ne répond pas en une minute.

Si cela arrive dans les dix minutes, une variable globale reprend son ancienne valeur pour toutes les applications. Plus tard, seule celle qui a refusé garde l'ancienne valeur : les autres ne redémarrent pas sans prévenir.

## Copier les valeurs ailleurs

L'export donne soit les globales, soit tout ce que reçoit une application, dans un fichier `.env`. Il demande un nouveau code, car les valeurs y sont lisibles.
