import { parseItemAttributes, type Item, type ItemProblem } from '@opencarrito/core'
import { parse } from 'node-html-parser'

export type Found = { file: string; item: Item }
export type ScanProblem = { file: string; id?: string; problems: ItemProblem[] }

const ATTRS = [
  'data-item-id',
  'data-item-name',
  'data-item-price',
  'data-item-url',
  'data-item-image',
  'data-item-description',
  'data-item-quantity',
  'data-item-max-quantity',
  'data-item-weight',
  'data-item-options',
  'data-item-selected',
] as const

function resolveOptionalUrl(
  value: string | undefined,
  site: string | undefined,
  attribute: 'data-item-url' | 'data-item-image',
): { ok: true; value?: string } | { ok: false; problem: ItemProblem } {
  if (value === undefined || value === '') return { ok: true }
  try {
    const absolute = new URL(value)
    if (absolute.protocol === 'http:' || absolute.protocol === 'https:') {
      return { ok: true, value: absolute.toString() }
    }
  } catch {
    // relativa
  }
  if (!site) {
    return {
      ok: false,
      problem: {
        field: attribute === 'data-item-url' ? 'url' : 'image',
        attribute,
        message: 'Configura site en astro.config para resolver URLs relativas.',
      },
    }
  }
  try {
    return { ok: true, value: new URL(value, site).toString() }
  } catch {
    return {
      ok: false,
      problem: {
        field: attribute === 'data-item-url' ? 'url' : 'image',
        attribute,
        message: 'La URL relativa no se pudo resolver con site.',
      },
    }
  }
}

/** Extrae los botones de un documento HTML. file solo se usa para los mensajes. */
export function scanHtml(
  html: string,
  file: string,
  site: string | undefined,
): { found: Found[]; problems: ScanProblem[] } {
  const root = parse(html)
  const nodes = root.querySelectorAll('.opencarrito-add-item')
  const found: Found[] = []
  const problems: ScanProblem[] = []

  for (const node of nodes) {
    const attrs: Record<string, string | undefined> = {}
    for (const name of ATTRS) {
      const raw = node.getAttribute(name)
      attrs[name] = raw === null ? undefined : raw
    }

    const parsed = parseItemAttributes(attrs)
    if (!parsed.ok) {
      problems.push({
        file,
        id: attrs['data-item-id'],
        problems: parsed.problems,
      })
      continue
    }

    const extra: ItemProblem[] = []
    const url = resolveOptionalUrl(parsed.item.url, site, 'data-item-url')
    if (!url.ok) extra.push(url.problem)
    const image = resolveOptionalUrl(parsed.item.image, site, 'data-item-image')
    if (!image.ok) extra.push(image.problem)

    if (extra.length > 0) {
      problems.push({ file, id: parsed.item.id, problems: extra })
      continue
    }

    const item: Item = { ...parsed.item }
    if (url.ok && url.value !== undefined) item.url = url.value
    else delete item.url
    if (image.ok && image.value !== undefined) item.image = image.value
    else delete item.image

    found.push({ file, item })
  }

  return { found, problems }
}
