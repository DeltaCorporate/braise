# Mesures

Prises le 24 décembre 2026 avec l'image livrée et `compose.yaml`, sur un Mac Apple Silicon (Docker Desktop, Linux arm64). Pour les refaire : `make image`, puis `MEASURE=1 make e2e-image`.

| Mesure | Résultat |
| --- | --- |
| Image, avec le serveur, le lanceur et l'interface | 28 Mo sur le disque, 8,4 Mo à télécharger |
| Serveur : 80 variables, 2 applications branchées | 13 Mo selon Docker |
| Serveur : pointe, pendant un contrôle de mot de passe | 67 Mo |
| Lanceur, par application | 10 Mo, dont 3,6 Mo de mémoire propre |
| Changement à chaud, de l'enregistrement à la réponse de l'application Node | 22 ms en médiane, 37 ms au 95e centile, 39 ms au pire (40 essais) |
| Redémarrage « maintenant » de deux petites applications | 0,26 s, du clic à la réponse des deux |

L'objectif du plan était de 150 Mo : `compose.yaml` en fait une limite stricte.

Le délai d'un redémarrage dépend surtout de l'application : le temps qu'elle met à s'arrêter, puis à répondre. L'exemple Python relit le fichier toutes les 200 ms, son délai à chaud est donc plus long.

Ces chiffres sont ceux d'une seule machine, sans réseau entre le serveur et l'application.
