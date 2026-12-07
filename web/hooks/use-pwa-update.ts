import { useEffect } from 'react'
import { toast } from 'sonner'

export function usePWAUpdate() {
  useEffect(() => {
    if (!('serviceWorker' in navigator)) return

    navigator.serviceWorker.ready.then((registration) => {
      const checkForWaiting = (reg: ServiceWorkerRegistration) => {
        if (reg.waiting) {
          toast.info('Nueva versión disponible', {
            description: 'Actualiza para ver los últimos cambios.',
            duration: Infinity,
            action: {
              label: 'Actualizar',
              onClick: () => {
                reg.waiting!.postMessage({ type: 'SKIP_WAITING' })
              },
            },
          })
        }
      }

      checkForWaiting(registration)
      registration.addEventListener('updatefound', () => {
        const newWorker = registration.installing
        if (!newWorker) return
        newWorker.addEventListener('statechange', () => {
          if (newWorker.state === 'installed') {
            checkForWaiting(registration)
          }
        })
      })
    })

    const onControllerChange = () => {
      window.location.reload()
    }
    navigator.serviceWorker.addEventListener('controllerchange', onControllerChange)

    return () => {
      navigator.serviceWorker.removeEventListener('controllerchange', onControllerChange)
    }
  }, [])
}
