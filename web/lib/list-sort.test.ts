import { describe, expect, it } from 'vitest'
import { ariaSort, NO_SORT, nextSort, parseSort, sortParams } from '@/lib/list-sort'

describe('nextSort', () => {
  it('una columna nueva arranca ascendente', () => {
    expect(nextSort(NO_SORT, 'client')).toEqual({ by: 'client', dir: 'asc' })
    expect(nextSort({ by: 'total', dir: 'desc' }, 'client')).toEqual({ by: 'client', dir: 'asc' })
  })

  it('el segundo clic invierte la dirección', () => {
    expect(nextSort({ by: 'client', dir: 'asc' }, 'client')).toEqual({ by: 'client', dir: 'desc' })
  })

  it('el tercer clic devuelve el listado a su orden por defecto', () => {
    expect(nextSort({ by: 'client', dir: 'desc' }, 'client')).toEqual(NO_SORT)
  })

  it('el ciclo completo vuelve al punto de partida', () => {
    let s = NO_SORT
    s = nextSort(s, 'total')
    s = nextSort(s, 'total')
    s = nextSort(s, 'total')
    expect(s).toEqual(NO_SORT)
  })
})

describe('parseSort', () => {
  it('sin columna no hay orden, aunque venga una dirección', () => {
    expect(parseSort({ by: '', dir: 'asc' })).toEqual(NO_SORT)
    expect(parseSort(undefined)).toEqual(NO_SORT)
    expect(parseSort(null)).toEqual(NO_SORT)
  })

  it('una dirección inválida cae a descendente, igual que en el servidor', () => {
    expect(parseSort({ by: 'client', dir: 'lo-que-sea' })).toEqual({ by: 'client', dir: 'desc' })
    expect(parseSort({ by: 'client' })).toEqual({ by: 'client', dir: 'desc' })
  })

  it('respeta un orden válido', () => {
    expect(parseSort({ by: 'plate', dir: 'asc' })).toEqual({ by: 'plate', dir: 'asc' })
  })
})

describe('sortParams', () => {
  it('el orden por defecto no ensucia la URL', () => {
    expect(sortParams(NO_SORT)).toEqual({ sort: '', dir: '' })
    expect(sortParams({ by: 'client', dir: '' })).toEqual({ sort: '', dir: '' })
  })

  it('un orden explícito viaja como sort y dir', () => {
    expect(sortParams({ by: 'client', dir: 'asc' })).toEqual({ sort: 'client', dir: 'asc' })
  })
})

describe('ariaSort', () => {
  it('solo la columna activa anuncia dirección', () => {
    expect(ariaSort({ by: 'client', dir: 'asc' }, 'client')).toBe('ascending')
    expect(ariaSort({ by: 'client', dir: 'desc' }, 'client')).toBe('descending')
    expect(ariaSort({ by: 'client', dir: 'asc' }, 'total')).toBe('none')
    expect(ariaSort(NO_SORT, 'client')).toBe('none')
  })
})
