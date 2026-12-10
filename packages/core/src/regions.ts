/** Datos de ISO 3166-2:CL, fecha de consulta: 2026-12-07. */
export const REGIONS = [
  { code: 'AP', name: 'Arica y Parinacota' },
  { code: 'TA', name: 'Tarapacá' },
  { code: 'AN', name: 'Antofagasta' },
  { code: 'AT', name: 'Atacama' },
  { code: 'CO', name: 'Coquimbo' },
  { code: 'VS', name: 'Valparaíso' },
  { code: 'RM', name: 'Metropolitana de Santiago' },
  { code: 'LI', name: "Libertador General Bernardo O'Higgins" },
  { code: 'ML', name: 'Maule' },
  { code: 'NB', name: 'Ñuble' },
  { code: 'BI', name: 'Biobío' },
  { code: 'AR', name: 'La Araucanía' },
  { code: 'LR', name: 'Los Ríos' },
  { code: 'LL', name: 'Los Lagos' },
  { code: 'AI', name: 'Aysén del General Carlos Ibáñez del Campo' },
  { code: 'MA', name: 'Magallanes y de la Antártica Chilena' },
] as const

export type RegionCode = (typeof REGIONS)[number]['code']

export function isRegionCode(value: string): value is RegionCode {
  return REGIONS.some((region) => region.code === value)
}
