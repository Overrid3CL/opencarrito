#!/usr/bin/env node
/**
 * Comprueba que la etiqueta git (astro-vX.Y.Z) coincide con version de package.json.
 * Uso: node scripts/check-tag.mjs <ref|tag> [ruta-a-package.json]
 *
 * Acepta refs como "refs/tags/astro-v0.1.0" o "astro-v0.1.0".
 * Código de salida 0 si coinciden; distinto de 0 si no.
 */
import { readFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))

/**
 * Extrae la versión semántica de una etiqueta o ref `astro-v…`.
 * @param {string} ref
 * @returns {string | null}
 */
export function versionFromTag(ref) {
  if (typeof ref !== 'string' || ref.trim() === '') return null
  const trimmed = ref.trim()
  const name = trimmed.startsWith('refs/tags/')
    ? trimmed.slice('refs/tags/'.length)
    : trimmed
  const match = /^astro-v(.+)$/.exec(name)
  return match ? match[1] : null
}

/**
 * Compara la versión de la etiqueta con la de package.json.
 * @param {string} ref
 * @param {string} packageJsonPath
 * @returns {{ ok: true, version: string } | { ok: false, reason: string, tagVersion?: string, packageVersion?: string }}
 */
export function checkTagMatchesPackage(ref, packageJsonPath) {
  const tagVersion = versionFromTag(ref)
  if (tagVersion === null) {
    return {
      ok: false,
      reason: `la etiqueta no tiene el formato astro-vX.Y.Z: ${JSON.stringify(ref)}`,
    }
  }

  let pkg
  try {
    pkg = JSON.parse(readFileSync(packageJsonPath, 'utf8'))
  } catch (err) {
    return {
      ok: false,
      reason: `no se pudo leer ${packageJsonPath}: ${err instanceof Error ? err.message : String(err)}`,
    }
  }

  const packageVersion = typeof pkg.version === 'string' ? pkg.version : ''
  if (!packageVersion) {
    return { ok: false, reason: 'package.json no declara version', tagVersion }
  }

  if (tagVersion !== packageVersion) {
    return {
      ok: false,
      reason: `la etiqueta astro-v${tagVersion} no coincide con version ${packageVersion} de package.json`,
      tagVersion,
      packageVersion,
    }
  }

  return { ok: true, version: packageVersion }
}

function main(argv = process.argv.slice(2)) {
  const ref = argv[0]
  const packageJsonPath = resolve(
    argv[1] ?? join(__dirname, '..', 'package.json'),
  )

  if (!ref) {
    console.error('[check-tag] uso: node scripts/check-tag.mjs <astro-vX.Y.Z|refs/tags/…> [package.json]')
    process.exit(2)
  }

  const result = checkTagMatchesPackage(ref, packageJsonPath)
  if (!result.ok) {
    console.error(`[check-tag] FALLÓ: ${result.reason}`)
    process.exit(1)
  }
  console.log(`[check-tag] OK: etiqueta coincide con version ${result.version}`)
}

const isDirectRun =
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)

if (isDirectRun) {
  main()
}
