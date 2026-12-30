# Live changes

A program never sees its environment variables change: `process.env` and `os.environ` keep the values of the start. For a live change, the application reads a small file kept in memory. The helpers below do it for you.

Without one, leave the « À chaud » box unticked. The variable is then applied by a restart, and nothing changes in your code.

## Node

Copy [`node/index.js`](../../../node/index.js) and `index.d.ts` into your project, for instance as `braise-hot.js`. It has no dependency.

```js
import { get, on } from './braise-hot.js'

// Read it when you need it.
app.get('/', () => (get('MAINTENANCE') === 'on' ? 'Back soon' : 'Hello'))

// Or be told: called at once, then at each change.
on('LOG_LEVEL', (level) => { logger.level = level })
```

Do not keep the value in a constant when the program starts: call `get` each time.

## Python

Copy [`examples/python/braise_hot.py`](../../../examples/python/braise_hot.py). It only uses the standard library.

```python
from braise_hot import get, on

on("LOG_LEVEL", lambda level: logging.getLogger().setLevel(level or "INFO"))
```

## Refuse a value

Raise an error in the function given to `on`. The previous value comes back, and the vault shows your message:

```js
on('LOG_LEVEL', (level) => {
  if (!['debug', 'info', 'warn', 'error'].includes(level)) throw new Error('unknown level')
  logger.level = level
})
```

Never write the value in the message. Braise hides the values it knows, but not every form of them.

## Another language

`BRAISE_HOT_FILE` gives the path of a JSON file:

```json
{ "release": "12", "values": { "LOG_LEVEL": "debug" }, "removed": [] }
```

Read it again when it changes, then answer in the file named by `BRAISE_HOT_ACK`. The [Python helper](../../../examples/python/braise_hot.py) is the shortest complete example. `BRAISE_HOT_SIGNAL=HUP` also makes the launcher send a signal at each change.

## On your computer

Without `braise run`, `get` and `on` read the ordinary environment. There is nothing to change to develop.

## « Transmise » instead of « Appliquée »

The value was delivered, but nothing says that the application uses it. Read the variable with `get`, follow it with `on`, or apply it at the restart.
