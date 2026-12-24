# braise-hot

Live environment variables for Node applications started by [`braise run`](../README.md). No dependency, and not published on npm: copy `index.js` (and `index.d.ts`) into your project, for instance as `braise-hot.js`.

```js
import { get, on } from './braise-hot.js'

// Read it when you need it.
app.get('/', () => (get('MAINTENANCE') === 'on' ? 'Back soon' : 'Hello'))

// Or be told: called at once, then at each change.
on('LOG_LEVEL', (level) => {
  if (!['debug', 'info', 'warn', 'error'].includes(level)) throw new Error('unknown level')
  logger.level = level
})
```

- Throwing refuses the change: the previous value comes back and Braise shows the message. Never put the value in it: known values are masked, but not every form of them.
- A variable that is neither read with `get` nor followed with `on` is shown as « Transmise » in Braise, not « Appliquée »: nothing says the application uses the new value.
- Reading `process.env` always gives the value from the start of the process.
- Without `braise run`, `get` and `on` read `process.env`: nothing to change in development.
