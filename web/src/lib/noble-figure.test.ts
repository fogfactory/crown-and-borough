import { describe, expect, it } from 'vitest'

import { nobleFigure } from '@/lib/noble-figure'

const house = (nobleLimit: number) => ({
  id: 'P1',
  name: 'One',
  color: '#000',
  nobleCount: 3,
  nobleLimit,
  nobleLimitMax: 6,
})

describe('nobleFigure', () => {
  it('leaves the bonus of the bastards still to come as spare', () => {
    expect(nobleFigure(house(4))).toEqual({ count: 3, limit: 4, spare: 2 })
    expect(nobleFigure(house(5))).toEqual({ count: 3, limit: 5, spare: 1 })
    expect(nobleFigure(house(6))).toEqual({ count: 3, limit: 6, spare: 0 })
  })

  it('has no figure for a state that carries no cap', () => {
    expect(nobleFigure({ id: 'P1', name: 'One', color: '#000' })).toBeNull()
    expect(nobleFigure(undefined)).toBeNull()
  })
})
