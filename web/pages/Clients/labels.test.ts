import { describe, expect, it } from 'vitest'
import { clientLabelsFrom } from '@/pages/Clients/labels'

describe('clientLabelsFrom', () => {
  it('sin términos entrega los textos del rubro general', () => {
    expect(clientLabelsFrom(undefined)).toEqual({
      client: 'Cliente',
      clientPlural: 'Clientes',
      clientLocation: 'Dirección',
      clientLocationPlural: 'Direcciones',
      actionCreate: 'Nuevo cliente',
    })
  })

  it('aplica el vocabulario del rubro y deja el resto por defecto', () => {
    const labels = clientLabelsFrom({
      client: 'Paciente',
      clientPlural: 'Pacientes',
      'action.create_client': 'Nuevo paciente',
    })
    expect(labels.client).toBe('Paciente')
    expect(labels.clientPlural).toBe('Pacientes')
    expect(labels.actionCreate).toBe('Nuevo paciente')
    expect(labels.clientLocation).toBe('Dirección')
  })
})
