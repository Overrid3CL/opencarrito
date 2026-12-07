import { z } from 'zod'
import { todayISODate } from '@/lib/api-keys'

/** Formulario "Nueva API key". `name` y `scope` coinciden con los campos del servidor. */
export const createApiKeySchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, 'Ingresa un nombre para identificar la clave.')
    .max(80, 'Máximo 80 caracteres.'),
  scope: z.enum(['read', 'read_write'], { message: 'Selecciona un alcance.' }),
  // Día (YYYY-MM-DD) o vacío = no expira. Debe ser posterior a hoy.
  expires_on: z
    .string()
    .refine((v) => v === '' || /^\d{4}-\d{2}-\d{2}$/.test(v), 'Fecha inválida.')
    .refine((v) => v === '' || v > todayISODate(), 'La expiración debe ser una fecha futura.'),
})

export type CreateApiKeyValues = z.infer<typeof createApiKeySchema>
