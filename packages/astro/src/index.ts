import { readdir, readFile, mkdir, writeFile } from 'node:fs/promises'
import { join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { AstroIntegration } from 'astro'
import { mergeFound, type CatalogProduct } from './merge'
import { validateOptions, type OpencarritoOptions, type ValidatedOptions } from './options'
import { scanHtml, type Found, type ScanProblem } from './scan'
import { buildSnippet } from './snippet'
import { syncCatalog } from './sync'

export type { OpencarritoOptions }

async function collectHtmlFiles(dir: string): Promise<string[]> {
  const out: string[] = []
  const entries = await readdir(dir, { withFileTypes: true })
  for (const entry of entries) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) {
      out.push(...(await collectHtmlFiles(full)))
    } else if (entry.isFile() && entry.name.endsWith('.html')) {
      out.push(full)
    }
  }
  return out
}

function formatProblems(problems: ScanProblem[]): string {
  return problems
    .map((p) => {
      const id = p.id ? ` id=${p.id}` : ''
      const details = p.problems.map((x) => `${x.attribute}: ${x.message}`).join('; ')
      return `  - ${p.file}${id}: ${details}`
    })
    .join('\n')
}

function formatConflicts(conflicts: ReturnType<typeof mergeFound>['conflicts']): string {
  return conflicts
    .map((c) => {
      const values = c.values.map((v) => `${v.file}=${v.value}`).join(', ')
      return `  - ${c.id}.${c.field}: ${values}`
    })
    .join('\n')
}

export default function opencarrito(options: OpencarritoOptions): AstroIntegration {
  let validated: ValidatedOptions | undefined
  let site: string | undefined
  /** Raíz del proyecto Astro (`config.root`), no `process.cwd()`. */
  let projectRoot: string | undefined

  return {
    name: '@opencarrito/astro',
    hooks: {
      'astro:config:setup': ({ config, injectScript }) => {
        validated = validateOptions(options)
        site = config.site ? String(config.site) : undefined
        projectRoot = fileURLToPath(config.root)
        injectScript('head-inline', buildSnippet(validated.publicKey, validated.apiUrl))
      },
      'astro:build:done': async ({ dir, logger }) => {
        if (!validated) {
          throw new Error('[opencarrito] la integración no se configuró (falta astro:config:setup).')
        }
        if (!projectRoot) {
          throw new Error('[opencarrito] no se pudo resolver la raíz del proyecto (config.root).')
        }
        const outDir = fileURLToPath(dir)
        const htmlFiles = await collectHtmlFiles(outDir)
        const found: Found[] = []
        const problems: ScanProblem[] = []

        for (const file of htmlFiles) {
          const html = await readFile(file, 'utf8')
          const rel = relative(outDir, file).split('\\').join('/')
          const scanned = scanHtml(html, rel, site)
          found.push(...scanned.found)
          problems.push(...scanned.problems)
        }

        if (problems.length > 0) {
          logger.error(`[opencarrito] botones inválidos:\n${formatProblems(problems)}`)
          throw new Error('[opencarrito] la compilación falló por botones inválidos.')
        }

        const { products, conflicts } = mergeFound(found)
        if (conflicts.length > 0) {
          logger.error(`[opencarrito] productos contradictorios:\n${formatConflicts(conflicts)}`)
          throw new Error('[opencarrito] la compilación falló por productos contradictorios.')
        }

        if (products.length === 0) {
          logger.warn('[opencarrito] no se encontraron productos; el catálogo no se sincronizó.')
          return
        }

        const catalog = { products }
        const ocDir = join(projectRoot, '.opencarrito')
        await mkdir(ocDir, { recursive: true })
        const catalogPath = join(ocDir, 'catalog.json')
        await writeFile(catalogPath, `${JSON.stringify(catalog, null, 2)}\n`, 'utf8')
        logger.info(`[opencarrito] catálogo escrito en ${catalogPath} (${products.length} productos).`)

        await syncCatalog(products as CatalogProduct[], {
          apiUrl: validated.apiUrl,
          sync: validated.sync,
          secretKeyEnv: validated.secretKeyEnv,
          logger: {
            info: (m) => logger.info(m),
            warn: (m) => logger.warn(m),
            error: (m) => logger.error(m),
          },
        })
      },
    },
  }
}
