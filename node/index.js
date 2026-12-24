// Live variables for Node applications started by `braise run`. No dependency.
import { readFileSync, renameSync, watch, writeFileSync } from 'node:fs'
import { basename, dirname } from 'node:path'

const file = process.env.BRAISE_HOT_FILE
const ackFile = process.env.BRAISE_HOT_ACK

/** Last values accepted by the application. A name set to undefined was removed. */
const values = new Map()
/** Names the application reads again. The others are reported as not used live. */
const used = new Set()
/** name -> functions to call when it changes */
const listeners = new Map()

let release
let running
let again = false

function load() {
  try {
    return JSON.parse(readFileSync(file, 'utf8'))
  } catch {
    return undefined // no file, or the application is stopping
  }
}

function entries(data) {
  return [...Object.entries(data.values), ...(data.removed ?? []).map((name) => [name, undefined])]
}

/** The value now. Call it each time you need the value instead of keeping a copy. */
export function get(name) {
  used.add(name)
  return values.has(name) ? values.get(name) : process.env[name]
}

/**
 * Calls fn(value, name) at once, then at each change. If fn throws or rejects, the change is
 * refused: the previous value comes back and the message is shown in Braise.
 * Returns a function that stops listening.
 */
export function on(name, fn) {
  const first = fn(get(name), name)
  const all = listeners.get(name) ?? new Set()
  listeners.set(name, all.add(fn))
  const stop = () => all.delete(fn)
  if (typeof first?.then === 'function') first.then(undefined, (error) => { stop(); throw error })
  return stop
}

function reasonOf(error, ...secrets) {
  let text = String(error?.message ?? error)
  for (const secret of secrets) if (secret) text = text.replaceAll(secret, '•••')
  return text.slice(0, 300)
}

/** Gives a new value to the application. Returns the reason when it refuses. */
async function change(name, value) {
  const before = values.has(name) ? values.get(name) : process.env[name]
  if (before === value) {
    values.set(name, value)
    return undefined
  }
  values.set(name, value)
  const told = []
  for (const fn of listeners.get(name) ?? []) {
    told.push(fn)
    try {
      await fn(value, name)
    } catch (error) {
      values.set(name, before)
      for (const back of told) {
        try {
          await back(before, name)
        } catch {
          // It already refused once: the reason below says why.
        }
      }
      return reasonOf(error, value, before)
    }
  }
  return undefined
}

function answer(refused) {
  const unused = entries(load() ?? { values: {} }).map(([name]) => name).filter((name) => !used.has(name))
  try {
    writeFileSync(`${ackFile}.new`, JSON.stringify({ release, refused, unused }), { mode: 0o600 })
    renameSync(`${ackFile}.new`, ackFile)
  } catch {
    // The launcher is gone: nobody to answer to.
  }
}

async function refresh() {
  const data = load()
  if (!data || data.release === release) return
  release = data.release
  const refused = {}
  for (const [name, value] of entries(data)) {
    const reason = await change(name, value)
    if (reason !== undefined) refused[name] = reason
  }
  answer(refused)
}

// One change at a time, in order.
function wake() {
  again = true
  running ??= (async () => {
    while (again) {
      again = false
      await refresh()
    }
    running = undefined
  })()
}

if (file) {
  // Watch before reading, so that nothing falls in between.
  const watcher = watch(dirname(file), { persistent: false }, (_, changed) => {
    if (!changed || changed === basename(file)) wake()
  })
  watcher.on('error', () => {})
  const data = load()
  if (data) {
    release = data.release
    for (const [name, value] of entries(data)) values.set(name, value)
    // Once the modules of the application are loaded, say what was read.
    setImmediate(() => { if (release === data.release) answer({}) }).unref()
  }
}
