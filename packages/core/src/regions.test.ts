import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { REGIONS } from './regions'

const here = dirname(fileURLToPath(import.meta.url))
const contractPath = resolve(here, '../../../docs/contracts/public-api.openapi.yaml')

describe('REGIONS', () => {
  it('coincide con el enum Region del contrato', () => {
    const yaml = readFileSync(contractPath, 'utf8')
    const match = yaml.match(/Region:\s*\n(?:.*\n)*?\s*enum:\s*\[([^\]]+)\]/)
    expect(match).toBeTruthy()
    const codes = (match?.[1] ?? '')
      .split(',')
      .map((part) => part.trim())
      .filter(Boolean)
    expect(REGIONS.map((region) => region.code)).toEqual(codes)
  })

  it('tiene las 16 regiones de norte a sur', () => {
    expect(REGIONS).toHaveLength(16)
    expect(REGIONS[0]?.code).toBe('AP')
    expect(REGIONS[15]?.code).toBe('MA')
  })
})
