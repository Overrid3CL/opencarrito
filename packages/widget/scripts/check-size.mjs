#!/usr/bin/env node
import { readFileSync } from 'node:fs'
import { gzipSync } from 'node:zlib'

const filePath = process.argv[2] || '../../static/widget/opencarrito.js'
const limitBytes = Number.parseInt(process.argv[3] || '25000', 10)

try {
  const content = readFileSync(filePath)
  const compressed = gzipSync(content)
  const size = compressed.length

  console.log(`opencarrito.js: ${size} bytes gzip (límite ${limitBytes})`)

  if (size > limitBytes) {
    process.exit(1)
  }
} catch (error) {
  console.error(`Error al comprobar tamaño: ${error.message}`)
  process.exit(1)
}
