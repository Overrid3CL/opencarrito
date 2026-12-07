/** Datos del responsable del servicio que el servidor inyecta (LEGAL_* en el entorno). */
export type LegalEntity = {
  legalName: string
  address: string
  email: string
}

/** Fecha ISO (YYYY-MM-DD) a texto legible en es-CL, sin saltos de zona horaria. */
export function formatLegalDate(iso: string): string {
  const [year, month, day] = iso.split('-').map(Number)
  if (!year || !month || !day) return iso
  return new Date(year, month - 1, day).toLocaleDateString('es-CL', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
}

/**
 * Filas del bloque «Responsable del servicio»: solo los datos configurados; los
 * vacíos se omiten.
 */
export function entityRows(entity: LegalEntity): Array<[string, string]> {
  const rows: Array<[string, string]> = [
    ['Razón social', entity.legalName],
    ['Domicilio', entity.address],
    ['Contacto', entity.email],
  ]
  return rows.filter(([, value]) => Boolean(value))
}
