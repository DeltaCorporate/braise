// The application of the tests: shows its environment over HTTP, and follows LOG_LEVEL and LIMIT live.
import { createServer } from 'node:http'
import { get, on } from '../node/index.js'

on('LOG_LEVEL', () => {})
on('LIMIT', (value) => {
  if (value !== undefined && !(Number(value) >= 100)) throw new Error(`LIMIT=${value} : au moins 100 attendu`)
})
if (process.env.PORT_MODE === 'broken') {
  console.error('bad PORT_MODE')
  process.exit(3)
}
const started = process.pid
createServer((req, res) => {
  const name = req.url.slice(1)
  res.end(JSON.stringify({ pid: started, live: get(name) ?? null, start: process.env[name] ?? null, braise: Object.keys(process.env).filter((k) => k.startsWith('BRAISE_')) }))
}).listen(Number(process.env.DEMO_PORT), '127.0.0.1')
