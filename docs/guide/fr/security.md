# Sécurité

Braise est fait pour un réseau privé. **Ne l'expose jamais à Internet.** Pour signaler une faille, suis [SECURITY.md](../../../SECURITY.md), pas un ticket public.

## Ce qui est protégé

| Attaquant | Ce qui l'arrête |
| --- | --- |
| Une machine du réseau privé, sans compte | TLS, mot de passe puis code TOTP, essais limités, réseaux et noms d'hôte autorisés |
| Une page web malveillante ouverte dans ton navigateur | Cookies stricts, contrôle de l'origine (WebSocket compris), jeton CSRF, aucun script en ligne |
| Quelqu'un qui vole la base ou une sauvegarde | Valeurs chiffrées en XChaCha20-Poly1305 et liées à leur emplacement. Jetons et sessions gardés en empreintes |
| Quelqu'un qui vole une session | Un code pour lire une valeur, exporter ou créer un jeton, et un code récent pour tout changement |
| Une application compromise, ou son jeton volé | Elle lit les globales d'un seul environnement et ses propres variables, sans même le nom des autres. Le jeton se révoque aussitôt |

Une valeur n'apparaît jamais dans un journal, une erreur du serveur, une adresse ou l'historique du navigateur. Des tests le vérifient à chaque changement.

## Ce qui ne l'est pas

- **Root sur la machine d'une application** peut lire ses valeurs : elles sont dans sa mémoire.
- **Root sur la machine du coffre** peut tout lire : la base et la clé maîtresse y sont ensemble.
- **La base seule montre des noms** : projets, variables, applications, dates et adresses IP, mais aucune valeur.
- **Une session volée dans les quinze minutes après un code** peut changer des variables, donc prendre la main sur une application.
- **Restaurer une sauvegarde** ranime les jetons révoqués depuis, et l'ancien mot de passe.

## Ta part

1. Ne publie jamais le port sur Internet.
2. Garde la clé maîtresse à part des sauvegardes.
3. Sans proxy, récupère `ca.pem` depuis la machine du coffre.
4. Sors les sauvegardes de la machine.

Le code a été relu avant la version 1.0.0, avec des essais d'attaque, et les défauts trouvés sont corrigés. Il n'a pas été audité par une société extérieure. Le [modèle de menace complet et les défauts trouvés](../../SECURITY.md) sont dans le dépôt.
