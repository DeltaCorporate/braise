# Sécurité

Pour signaler une faille, voir [SECURITY.md](../SECURITY.md). Pas de ticket public.

## Ce qui est protégé

Les valeurs des variables, la clé maîtresse, les jetons des applications et le compte.

| Attaquant | Ce qui l'arrête |
| --- | --- |
| Une machine du réseau privé, sans compte | TLS, mot de passe (Argon2id) puis code TOTP, essais limités, réseaux et noms d'hôte autorisés, connexions et tailles limitées |
| Une page web malveillante ouverte dans ton navigateur | Cookie `HttpOnly`, `Secure`, `SameSite=Strict`, contrôle de l'origine (WebSocket compris), jeton CSRF, contrôle du nom d'hôte contre le « DNS rebinding », CSP sans script en ligne |
| Quelqu'un qui vole la base ou une sauvegarde | Valeurs, clé TOTP et clé de l'autorité chiffrées en XChaCha20-Poly1305, liées à leur emplacement ; jetons, sessions et codes de secours gardés en empreintes |
| Quelqu'un qui vole une session | Un code par lecture, par export et par jeton ; un code de moins de quinze minutes pour tout changement ; fin après 2 h d'inactivité ou 24 h |
| Une application compromise, ou son jeton volé | Les variables globales d'un seul environnement et les siennes, en lecture seule, sans même le nom de celles des autres ; révocation immédiate ; nombre de messages limité |
| Une mauvaise valeur | Retour automatique à la précédente |

Une valeur n'apparaît jamais dans un journal, une erreur du serveur, une adresse ou l'historique du navigateur. `TestNoValueLeaks` et les tests du navigateur le vérifient.

## Ce qui ne l'est pas

- **Root sur la machine d'une application lit ses valeurs.** Elles sont dans la mémoire de l'application, et le jeton du lanceur est sur le disque. La copie locale est chiffrée avec une clé tirée de ce jeton : elle protège une sauvegarde du disque sans le jeton, pas la machine.
- **Root sur la machine du coffre lit tout** : la base et la clé maîtresse y sont ensemble.
- **La base seule laisse voir** les noms des projets, des variables et des applications, les dates, les adresses IP des sessions, le journal et les raisons des refus.
- **Une session volée dans les quinze minutes qui suivent un code** peut changer des variables, donc prendre la main sur une application. Elle ne peut toujours pas afficher une valeur dans l'interface. L'aperçu d'un import lui dirait seulement si une valeur devinée est la bonne.
- **Une session volée plus tard** voit encore les noms, les états et le journal.
- **Une application** peut refuser un changement récent qu'elle reçoit : si la variable est globale, l'ancienne valeur revient alors pour toutes. Elle ne peut rien contre les variables propres aux autres.
- **La raison d'un refus** est écrite par l'application. Les valeurs connues y sont masquées, pas toutes leurs transformations possibles.
- **Restaurer une sauvegarde** ranime les jetons révoqués depuis, et l'ancien mot de passe.
- **Un déni de service par une machine autorisée** reste possible : elle peut occuper toutes les connexions. Les applications continuent avec leurs valeurs.
- **Un proxy ou un NAT devant le coffre** peut donner la même adresse à tous. Un attaquant y bloquerait aussi ta connexion pendant une heure au plus. Une session déjà ouverte n'est pas touchée.
- **Entre un proxy sur une autre machine et le coffre**, `BRAISE_PROXY_TLS=on` chiffre, mais nginx ne vérifie pas le certificat par défaut : une machine qui prend l'adresse du coffre peut se faire passer pour lui.
- **Un autre service HTTPS sur le même nom d'hôte** reçoit le cookie de session, car les cookies ignorent le port. Donne au coffre un nom à lui.
- **Les images de base et les dépendances** sont suivies par version, contrôlées par `govulncheck` et `pnpm audit` à chaque fusion, pas auditées à la main.

## Tes responsabilités

1. Ne jamais publier le port sur Internet.
2. Garder la clé maîtresse à part des sauvegardes.
3. Sans proxy : récupérer `ca.pem` depuis la machine du coffre.
4. Sortir les sauvegardes de la machine.

## Revue avant la v1.0.0

Faite le 24 décembre 2026 par deux lectures du code, dont une indépendante, avec des essais d'attaque. Aucun chemin vers une valeur sans compte n'a été trouvé. Les onze défauts relevés sont corrigés :

| Défaut | Correction | Preuve |
| --- | --- | --- |
| Une session volée contournait le code en changeant une variable | Code récent exigé pour tout changement | `TestChangingNeedsARecentCode` |
| Mémoire épuisable sans compte | 4 Ko par demande publique, 300 connexions, 100 par adresse | `TestAStrangerSendsLittle`, `TestLimitListener` ; 1 000 connexions hostiles : 27 Mo relevés au plus |
| Essais parallèles non comptés | Compte avant la vérification | `TestParallelTriesDoNotGetAroundTheLimit` |
| Un inconnu pouvait bloquer le propriétaire | Limites par origine et par session | `TestAStrangerCannotLockTheOwnerOut` |
| Valeur visible dans la raison d'un refus | Masquage élargi, anciennes valeurs comprises | `TestScrub`, `TestApplicationRefusesALiveValue` |
| Une session volée pouvait user les sauvegardes | Code récent, et les sauvegardes manuelles ne chassent plus les automatiques | `TestAutomaticBackups` |
| L'aperçu d'import permettait de deviner une valeur | Code récent | `TestChangingNeedsARecentCode` |
| Un jeton révoqué pouvait encore recevoir une valeur | Jeton contrôlé dans la même transaction que la lecture | `TestARevokedTokenReadsNothing` |
| Un jeton pouvait remplir le disque | Quota par application | `TestAnApplicationCannotFillTheTrail` |
| Restaurer après un crash perdait les derniers changements de l'ancienne base | Son journal est déplacé avec elle | `TestRestoreKeepsTheOldJournal` |
| Le nom affiché pouvait imiter le serveur dans le journal | Nom réservé, changement noté | `TestNameOfTheServerIsReserved` |

Ce n'est pas un audit par une société extérieure.
