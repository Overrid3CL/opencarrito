#!/usr/bin/env node
/**
 * Empaqueta @opencarrito/astro, lo instala fuera del repositorio y comprueba
 * que tipa y compila un sitio Astro mínimo.
 */
import { spawnSync } from 'node:child_process'
import { cpSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const packageRoot = resolve(__dirname, '..')
const repoRoot = resolve(packageRoot, '../..')
const fixtureRoot = join(packageRoot, 'fixtures', 'pack-site')

const EXPECTED_FILES = new Set([
  'package/package.json',
  'package/README.md',
  'package/LICENSE',
  'package/dist/index.js',
  'package/dist/types/index.d.ts',
  'package/dist/types/options.d.ts',
])

let packedTgzPath = ''

function fail(step, detail) {
  if (packedTgzPath) {
    try {
      rmSync(packedTgzPath, { force: true })
    } catch {
      /* ignore */
    }
  }
  console.error(`[pack-smoke] FALLÓ: ${step}`)
  if (detail) console.error(detail)
  process.exit(1)
}

function run(cmd, args, opts = {}) {
  const result = spawnSync(cmd, args, {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    ...opts,
  })
  if (result.status !== 0) {
    const out = [result.stdout, result.stderr].filter(Boolean).join('\n')
    fail(
      `${cmd} ${args.join(' ')} (código ${result.status})`,
      out || result.error?.message,
    )
  }
  return result
}

function listTarball(tgzPath) {
  // Prefer `tar -tzf` (available on Linux CI and macOS).
  const listed = spawnSync('tar', ['-tzf', tgzPath], { encoding: 'utf8' })
  if (listed.status !== 0) {
    fail('listar el tarball', listed.stderr || listed.error?.message)
  }
  return listed.stdout
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
}

function assertNoCoreInDist(tgzPath, files) {
  const distFiles = files.filter((f) => f.startsWith('package/dist/'))
  for (const entry of distFiles) {
    const extracted = spawnSync('tar', ['-xOf', tgzPath, entry], { encoding: 'utf8' })
    if (extracted.status !== 0) {
      fail(`leer ${entry} del tarball`, extracted.stderr || extracted.error?.message)
    }
    if (extracted.stdout.includes('@opencarrito/core')) {
      fail(
        'Sin paquetes inexistentes',
        `${entry} nombra @opencarrito/core`,
      )
    }
  }
}

function assertPackageJsonDeps(tgzPath) {
  const extracted = spawnSync('tar', ['-xOf', tgzPath, 'package/package.json'], {
    encoding: 'utf8',
  })
  if (extracted.status !== 0) {
    fail('leer package.json del tarball', extracted.stderr || extracted.error?.message)
  }
  const pkg = JSON.parse(extracted.stdout)
  const deps = pkg.dependencies ?? {}
  for (const name of Object.keys(deps)) {
    if (name.startsWith('@opencarrito/')) {
      fail(
        'Sin paquetes inexistentes',
        `dependencies incluye ${name}, que no está publicado en npm`,
      )
    }
  }
}

async function main() {
  if (!existsSync(join(packageRoot, 'dist', 'index.js'))) {
    fail(
      'dist/index.js ausente',
      'Ejecuta antes: bun run --filter @opencarrito/astro build',
    )
  }

  // 1. npm pack
  console.log('[pack-smoke] 1/6 npm pack')
  const pack = run('npm', ['pack', '--json'], { cwd: packageRoot })
  let packInfo
  try {
    packInfo = JSON.parse(pack.stdout)
  } catch (err) {
    fail('parsear salida de npm pack --json', String(err))
  }
  const tgzName = Array.isArray(packInfo) ? packInfo[0]?.filename : packInfo?.filename
  if (!tgzName) fail('npm pack no devolvió filename', pack.stdout)
  const tgzPath = join(packageRoot, tgzName)
  if (!existsSync(tgzPath)) fail(`no existe el tarball ${tgzName}`)
  packedTgzPath = tgzPath

  const cleanupTgz = () => {
    try {
      rmSync(tgzPath, { force: true })
    } catch {
      /* ignore */
    }
  }

  try {
    // 2. Contenido exacto + sin @opencarrito/core
    console.log('[pack-smoke] 2/6 contenido del paquete')
    const files = listTarball(tgzPath)
    const fileSet = new Set(files)
    const unexpected = files.filter((f) => !EXPECTED_FILES.has(f))
    const missing = [...EXPECTED_FILES].filter((f) => !fileSet.has(f))
    if (missing.length || unexpected.length) {
      fail(
        'Contenido del paquete',
        [
          missing.length ? `faltan: ${missing.join(', ')}` : '',
          unexpected.length ? `sobran: ${unexpected.join(', ')}` : '',
          `encontrados: ${files.join(', ')}`,
        ]
          .filter(Boolean)
          .join('\n'),
      )
    }
    assertNoCoreInDist(tgzPath, files)
    assertPackageJsonDeps(tgzPath)

    // 3. Instalar fuera del repositorio
    console.log('[pack-smoke] 3/6 instalar fuera del repositorio')
    const siteDir = mkdtempSync(join(tmpdir(), 'opencarrito-astro-pack-'))
    // Garantizar que el temporal no está dentro del repo
    if (siteDir.startsWith(repoRoot)) {
      fail(
        'directorio temporal dentro del repositorio',
        `tmpdir resolvió a ${siteDir}`,
      )
    }

    try {
      cpSync(fixtureRoot, siteDir, { recursive: true })
      run(
        'npm',
        [
          'install',
          tgzPath,
          'astro@^7',
          'typescript',
          '@types/node',
        ],
        { cwd: siteDir, env: { ...process.env, npm_config_fund: 'false' } },
      )

      // 4. Tipos (correctos) + escenario "Tipos" con opción mal escrita
      console.log('[pack-smoke] 4/6 chequeo de tipos')
      run('npx', ['tsc', '--noEmit'], { cwd: siteDir })

      const badConfig = join(siteDir, 'astro.config.bad.ts')
      writeFileSync(
        badConfig,
        `import { defineConfig } from 'astro/config'
import opencarrito from '@opencarrito/astro'

export default defineConfig({
  site: 'https://pack-site.example',
  integrations: [
    opencarrito({
      publicKey: 'pk_test_abc',
      apiUrl: 'http://127.0.0.1:9',
      sync: 'off',
      typoOption: true,
    }),
  ],
})
`,
        'utf8',
      )
      const badTsconfig = join(siteDir, 'tsconfig.bad.json')
      writeFileSync(
        badTsconfig,
        JSON.stringify(
          {
            extends: './tsconfig.json',
            include: ['astro.config.bad.ts'],
          },
          null,
          2,
        ),
        'utf8',
      )
      const badCheck = spawnSync('npx', ['tsc', '--noEmit', '-p', 'tsconfig.bad.json'], {
        cwd: siteDir,
        encoding: 'utf8',
      })
      if (badCheck.status === 0) {
        fail(
          'Tipos',
          'tsc debió fallar con una opción mal escrita (typoOption) y pasó',
        )
      }
      const badOut = `${badCheck.stdout}\n${badCheck.stderr}`
      if (!badOut.includes('typoOption')) {
        fail(
          'Tipos',
          `tsc falló pero no nombró typoOption:\n${badOut}`,
        )
      }

      // 5. astro build
      console.log('[pack-smoke] 5/6 astro build')
      run('npx', ['astro', 'build'], { cwd: siteDir })

      const htmlPath = join(siteDir, 'dist', 'index.html')
      if (!existsSync(htmlPath)) {
        fail('astro build', `no existe ${htmlPath}`)
      }
      const html = readFileSync(htmlPath, 'utf8')
      if (!html.includes('OpencarritoSettings')) {
        fail(
          'Sitio fuera del repositorio',
          'dist/index.html no contiene OpencarritoSettings',
        )
      }

      const catalogPath = join(siteDir, '.opencarrito', 'catalog.json')
      if (!existsSync(catalogPath)) {
        fail(
          'Sitio fuera del repositorio',
          'no se escribió .opencarrito/catalog.json',
        )
      }
      const catalog = JSON.parse(readFileSync(catalogPath, 'utf8'))
      const products = catalog.products ?? []
      const found = products.find((p) => p.id === 'pack-producto')
      if (!found) {
        fail(
          'Sitio fuera del repositorio',
          `catalog.json no tiene pack-producto: ${JSON.stringify(catalog)}`,
        )
      }

      console.log('[pack-smoke] 6/6 limpiar')
    } finally {
      rmSync(siteDir, { recursive: true, force: true })
    }
  } finally {
    cleanupTgz()
  }

  console.log('[pack-smoke] OK')
}

main().catch((err) => {
  fail('excepción no controlada', err?.stack || String(err))
})
