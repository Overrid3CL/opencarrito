import { useCallback, useEffect } from 'react'
import { useForm as useInertiaForm } from '@inertiajs/react'
import {
  useForm as useReactHookForm,
  type DefaultValues,
  type FieldValues,
  type Path,
  type UseFormProps,
  type UseFormReturn,
} from 'react-hook-form'

type InertiaMethod = 'get' | 'post' | 'put' | 'patch' | 'delete'

type InertiaFormHelper<T extends FieldValues> = ReturnType<typeof useInertiaForm<T>>
type InertiaSubmitOptions = NonNullable<Parameters<InertiaFormHelper<FieldValues>['post']>[1]>

export type UseInertiaRHFOptions<T extends FieldValues> = {
  /** Valores iniciales enviados al servidor (snake_case si el handler Go los espera así). */
  inertiaDefaults: T
  /** Opciones de React Hook Form (`resolver`, `mode`, etc.). */
  rhf?: Omit<UseFormProps<T>, 'defaultValues'>
  /** Errores del servidor en props de página (`ValidationError` 422 o `errors` compartidos). */
  serverErrors?: Record<string, string>
}

export type InertiaRHFSubmitOptions = InertiaSubmitOptions & {
  /** Resetea RHF tras éxito (por defecto `true`). */
  resetOnSuccess?: boolean
}

function applyServerErrors<T extends FieldValues>(
  rhf: UseFormReturn<T>,
  errors: Record<string, string> | undefined
) {
  if (!errors) return
  for (const [key, message] of Object.entries(errors)) {
    if (message) {
      rhf.setError(key as Path<T>, { type: 'server', message })
    }
  }
}

/**
 * Puente Inertia (`useForm`) + React Hook Form: validación cliente con RHF, envío con Inertia.
 */
export function useInertiaRHF<T extends FieldValues>({
  inertiaDefaults,
  rhf: rhfOptions,
  serverErrors,
}: UseInertiaRHFOptions<T>) {
  const inertia = useInertiaForm(inertiaDefaults)
  const rhf = useReactHookForm<T>({
    defaultValues: inertiaDefaults as DefaultValues<T>,
    ...rhfOptions,
  })

  useEffect(() => {
    applyServerErrors(rhf, serverErrors)
  }, [serverErrors, rhf])

  useEffect(() => {
    const bag = inertia.errors as Record<string, string>
    if (Object.keys(bag).length > 0) {
      applyServerErrors(rhf, bag)
    }
  }, [inertia.errors, rhf])

  const submit = useCallback(
    (method: InertiaMethod, url: string, options?: InertiaRHFSubmitOptions) => {
      const { resetOnSuccess = true, onSuccess, onError, ...visit } = options ?? {}

      return rhf.handleSubmit((values) => {
        inertia.clearErrors()
        inertia.transform(() => values)
        const visitOptions = {
          ...visit,
          onSuccess: (page: Parameters<NonNullable<InertiaSubmitOptions['onSuccess']>>[0]) => {
            onSuccess?.(page)
            if (resetOnSuccess) {
              rhf.reset(values)
            }
          },
          onError: (errors: Record<string, string>) => {
            applyServerErrors(rhf, errors)
            onError?.(errors)
          },
        } satisfies InertiaSubmitOptions

        switch (method) {
          case 'get':
            inertia.get(url, visitOptions)
            break
          case 'post':
            inertia.post(url, visitOptions)
            break
          case 'put':
            inertia.put(url, visitOptions)
            break
          case 'patch':
            inertia.patch(url, visitOptions)
            break
          case 'delete':
            inertia.delete(url, visitOptions)
            break
        }
      })
    },
    [inertia, rhf]
  )

  return { inertia, rhf, submit }
}
