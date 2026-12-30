# À chaud

Un programme ne voit jamais changer ses variables d'environnement : `process.env` et `os.environ` gardent les valeurs du démarrage. Pour un changement à chaud, l'application relit un petit fichier en mémoire. Les modules ci-dessous le font pour toi.

Sans eux, laisse la case « À chaud » décochée. La variable passe alors par un redémarrage, et rien ne change dans ton code.

## Node

Copie [`node/index.js`](../../../node/index.js) et `index.d.ts` dans ton projet, par exemple sous le nom `braise-hot.js`. Il n'a aucune dépendance.

```js
import { get, on } from './braise-hot.js'

// Lis la valeur quand tu en as besoin.
app.get('/', () => (get('MAINTENANCE') === 'on' ? 'Je reviens' : 'Bonjour'))

// Ou sois prévenu : appelée tout de suite, puis à chaque changement.
on('LOG_LEVEL', (level) => { logger.level = level })
```

Ne range pas la valeur dans une constante au démarrage : appelle `get` à chaque fois.

## Python

Copie [`examples/python/braise_hot.py`](../../../examples/python/braise_hot.py). Il n'utilise que la bibliothèque standard.

```python
from braise_hot import get, on

on("LOG_LEVEL", lambda level: logging.getLogger().setLevel(level or "INFO"))
```

## Refuser une valeur

Lève une erreur dans la fonction donnée à `on`. L'ancienne valeur revient, et le coffre affiche ton message :

```js
on('LOG_LEVEL', (level) => {
  if (!['debug', 'info', 'warn', 'error'].includes(level)) throw new Error('niveau inconnu')
  logger.level = level
})
```

N'écris jamais la valeur dans le message. Braise cache celles qu'il connaît, mais pas toutes leurs formes.

## Un autre langage

`BRAISE_HOT_FILE` donne le chemin d'un fichier JSON :

```json
{ "release": "12", "values": { "LOG_LEVEL": "debug" }, "removed": [] }
```

Relis-le quand il change, puis réponds dans le fichier nommé par `BRAISE_HOT_ACK`. Le [module Python](../../../examples/python/braise_hot.py) est l'exemple complet le plus court. Avec `BRAISE_HOT_SIGNAL=HUP`, le lanceur envoie en plus un signal à chaque changement.

## Sur ton ordinateur

Sans `braise run`, `get` et `on` lisent l'environnement ordinaire. Rien à changer pour développer.

## « Transmise » au lieu d'« Appliquée »

La valeur est arrivée, mais rien ne dit que l'application s'en sert. Lis la variable avec `get`, suis-la avec `on`, ou applique-la au redémarrage.
