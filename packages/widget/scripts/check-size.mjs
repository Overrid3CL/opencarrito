#!/usr/bin/env node
// Comprueba el tamaño (gzip) del widget contra sus presupuestos (ADR-0014).
//   node scripts/check-size.mjs                  -> los dos archivos de static/widget/
//   node scripts/check-size.mjs <archivo> <límite> -> un solo archivo
// OPENCARRITO_WIDGET_DIR cambia el directorio de los dos archivos (lo usan las pruebas).
import { readFileSync } from 'node:fs'
import { basename, join } from 'node:path'
import { gzipSync } from 'node:zlib'

const dir = process.env.OPENCARRITO_WIDGET_DIR || '../../static/widget'
const budgets = [
  { file: join(dir, 'opencarrito.js'), limit: 18000 },
  { file: join(dir, 'opencarrito-checkout.js'), limit: 25000 },
]

const [argFile, argLimit] = process.argv.slice(2)
const targets = argFile
  ? [{ file: argFile, limit: Number.parseInt(argLimit || '25000', 10) }]
  : budgets

let failed = false
for (const { file, limit } of targets) {
  try {
    const size = gzipSync(readFileSync(file)).length
    console.log(`${basename(file)}: ${size} bytes gzip (límite ${limit})`)
    if (size > limit) failed = true
  } catch (error) {
    console.error(`Error al comprobar tamaño: ${error.message}`)
    failed = true
  }
}
process.exit(failed ? 1 : 0)
