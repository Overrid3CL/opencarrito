/** Textos de estado de entregas de webhook (alineados con el DTO de Go). */

export type WebhookDeliveryStatus = 'pending' | 'sending' | 'sent' | 'failed' | 'dead' | string

export function webhookDeliveryStatusLabel(status: WebhookDeliveryStatus, attempts = 0): string {
  switch (status) {
    case 'sent':
      return 'Entregado'
    case 'sending':
      return 'Reintentando'
    case 'pending':
      return attempts > 0 ? 'Reintentando' : 'Pendiente'
    case 'failed':
    case 'dead':
      return 'Falló'
    default:
      return status
  }
}

export function webhookModeLabel(livemode: boolean): string {
  return livemode ? 'Real' : 'Prueba'
}
