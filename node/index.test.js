import assert from 'node:assert/strict'
import { mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { after, test } from 'node:test'
import { setTimeout as sleep } from 'node:timers/promises'
import { spawnSync } from 'node:child_process'

const dir = mkdtempSync(join(tmpdir(), 'braise-hot-'))
after(() => rmSync(dir, { recursive: true }))
const file = join(dir, 'values.json')
const ack = join(dir, 'ack')
let release = 0

// Writes as the launcher does, and waits for the answer of the module.
async function publish(values, removed = []) {
  release++
  writeFileSync(`${file}.new`, JSON.stringify({ release: String(release), values, removed }))
  renameSync(`${file}.new`, file)
  return answered()
}

async function answered() {
  for (let i = 0; i < 500; i++) {
    try {
      const answer = JSON.parse(readFileSync(ack, 'utf8'))
      if (answer.release === String(release)) return answer
    } catch {}
    await sleep(5)
  }
  assert.fail('no answer')
}

Object.assign(process.env, { LEVEL: 'start', COLD: 'cold', BRAISE_HOT_FILE: file, BRAISE_HOT_ACK: ack })
release = 1
writeFileSync(file, JSON.stringify({ release: '1', values: { LEVEL: 'info', FLAG: 'a', OTHER: 'x' }, removed: [] }))
const { get, on } = await import('./index.js')

test('reads the file, then the environment', async () => {
  assert.equal(get('LEVEL'), 'info')
  assert.equal(get('COLD'), 'cold')
  assert.equal(get('NOPE'), undefined)
  await answered()
})

test('follows changes and says what is not used', async () => {
  const seen = []
  const stop = on('LEVEL', (value) => seen.push(value))
  const answer = await publish({ LEVEL: 'debug', FLAG: 'b', OTHER: 'y' })
  assert.deepEqual(seen, ['info', 'debug'])
  assert.equal(get('LEVEL'), 'debug')
  assert.deepEqual(answer.refused, {})
  assert.deepEqual(answer.unused, ['FLAG', 'OTHER'])
  stop()
  await publish({ LEVEL: 'warn', FLAG: 'b', OTHER: 'y' })
  assert.deepEqual(seen, ['info', 'debug'])
  assert.equal(get('LEVEL'), 'warn')
})

test('refuses with a reason that never holds the value', async () => {
  const seen = []
  const stop = on('FLAG', (value) => seen.push(value))
  const stopStrict = on('FLAG', async (value) => {
    if (value.startsWith('bad')) throw new Error(`cannot use ${value}`)
  })
  const answer = await publish({ LEVEL: 'error', FLAG: 'bad-secret', OTHER: 'y' })
  assert.deepEqual(answer.refused, { FLAG: 'cannot use •••' })
  assert.equal(get('FLAG'), 'b')
  assert.equal(get('LEVEL'), 'error')
  assert.deepEqual(seen, ['b', 'bad-secret', 'b'])
  // The launcher then puts the old value back: nothing to tell.
  assert.deepEqual((await publish({ LEVEL: 'error', FLAG: 'b', OTHER: 'y' })).refused, {})
  assert.deepEqual(seen, ['b', 'bad-secret', 'b'])
  stop()
  stopStrict()
})

test('forgets a removed variable, keeps one that stopped being live', async () => {
  await publish({ LEVEL: 'last' }, ['FLAG'])
  assert.equal(get('FLAG'), undefined)
  await publish({}, [])
  assert.equal(get('LEVEL'), 'last')
})

test('only the last of many quick changes matters', async () => {
  const seen = []
  const stop = on('LEVEL', async (value) => { await sleep(5); seen.push(value) })
  for (let i = 0; i < 20; i++) publish({ LEVEL: `v${i}` }).catch(() => {})
  await answered()
  assert.equal(get('LEVEL'), 'v19')
  assert.equal(seen.at(-1), 'v19')
  stop()
})

test('works without the launcher, and never keeps the process alive', () => {
  const script = "import { get, on } from './index.js'; on('A', (v) => console.log(v)); console.log(get('A'))"
  for (const env of [{ A: '1' }, { A: '1', BRAISE_HOT_FILE: file, BRAISE_HOT_ACK: `${ack}2` }]) {
    const run = spawnSync(process.execPath, ['--input-type=module', '-e', script], { cwd: import.meta.dirname, env, encoding: 'utf8', timeout: 5000 })
    assert.equal(run.stdout, '1\n1\n', run.stderr)
  }
})
