import { z } from 'zod'

/**
 * Reglas de contraseña alineadas con el backend (internal/feature/auth/service.go
 * validatePassword): mínimo 8, máximo 128, al menos una letra y un dígito.
 */
const passwordSchema = z
  .string()
  .min(8, 'Mínimo 8 caracteres')
  .max(128, 'Máximo 128 caracteres')
  .refine((v) => /\p{L}/u.test(v) && /\d/.test(v), {
    message: 'Debe incluir al menos una letra y un número',
  })

export const loginSchema = z.object({
  email: z.string().email('Introduce un correo válido'),
  password: z.string().min(1, 'La contraseña es obligatoria'),
  next: z.string().default(''),
})

export type LoginValues = z.infer<typeof loginSchema>

export const registerSchema = z.object({
  email: z.string().email('Introduce un correo válido'),
  password: passwordSchema,
})

export type RegisterValues = z.infer<typeof registerSchema>

export const emailOnlySchema = z.object({
  email: z.string().email('Introduce un correo válido'),
})

export type EmailOnlyValues = z.infer<typeof emailOnlySchema>

export const resetPasswordSchema = z.object({
  token: z.string(),
  password: passwordSchema,
})

export type ResetPasswordValues = z.infer<typeof resetPasswordSchema>

export const twoFactorSchema = z.object({
  code: z.string().min(1, 'Introduce el código'),
  next: z.string().default(''),
  trust_device: z.enum(['0', '1']).default('0'),
})

export type TwoFactorValues = z.infer<typeof twoFactorSchema>
