// GREETING follows Braise live; COLOR is an ordinary variable, read at the start.
import { createServer } from 'node:http'
import { get, on } from './braise-hot.js'

on('GREETING', (text) => {
  if (text !== undefined && text.length > 80) throw new Error('GREETING : 80 caractères au plus')
})

createServer((req, res) => {
  res.setHeader('content-type', 'application/json')
  res.end(JSON.stringify({ greeting: get('GREETING') ?? 'hello', color: process.env.COLOR ?? null }))
}).listen(3000)
process.on('SIGTERM', () => process.exit(0))
