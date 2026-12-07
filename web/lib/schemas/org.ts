import { z } from 'zod'

/**
 * Rubros registrados: espejo de `internal/platform/industry` (`Codes()`). El
 * servidor valida con `industry.Valid`; agregar un rubro allá obliga a sumarlo
 * aquí o el formulario lo rechazaría antes de enviarlo (un test de Go compara
 * las dos listas).
 */
export const INDUSTRY_CODES = ['general', 'salud', 'educacion'] as const

export type IndustryCode = (typeof INDUSTRY_CODES)[number]

export const DEFAULT_INDUSTRY: IndustryCode = 'general'

const industryCodeSchema = z.enum(INDUSTRY_CODES, {
  errorMap: () => ({ message: 'Elige un rubro' }),
})

export const orgCreateSchema = z.object({
  name: z.string().trim().min(1, 'El nombre es obligatorio'),
  industry_code: industryCodeSchema.default(DEFAULT_INDUSTRY),
})

export type OrgCreateValues = z.infer<typeof orgCreateSchema>

export const orgSettingsSchema = z.object({
  name: z.string().trim().min(2, 'El nombre debe tener al menos 2 caracteres').max(80, 'Máximo 80 caracteres'),
  legal_name: z.string().trim().max(120, 'Máximo 120 caracteres'),
  industry_code: industryCodeSchema,
  trade_name: z.string().trim().max(120, 'Máximo 120 caracteres'),
  address_line1: z.string().trim().max(200, 'Máximo 200 caracteres'),
  city: z.string().trim().max(100, 'Máximo 100 caracteres'),
  province: z.string().trim().max(100, 'Máximo 100 caracteres'),
  email: z.union([z.literal(''), z.string().trim().email('Correo inválido')]),
  phone: z.string().trim().max(30, 'Máximo 30 caracteres'),
})

export type OrgSettingsValues = z.infer<typeof orgSettingsSchema>

export const taxRateSchema = z.object({
  id: z.string(),
  name: z.string().trim().min(1, 'Ingresa un nombre.'),
  percent: z.coerce
    .number({ invalid_type_error: 'Ingresa un porcentaje válido.' })
    .gt(0, 'El porcentaje debe estar entre 0 y 100.')
    .max(100, 'El porcentaje debe estar entre 0 y 100.'),
  is_default: z.boolean(),
})

export type TaxRateValues = z.infer<typeof taxRateSchema>
