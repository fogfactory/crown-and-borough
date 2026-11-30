import { describe, expect, it } from 'vitest'

import { crownShape, resolveArmsByOwner } from '@/lib/heraldry'
import type { StateData } from '@/types'

const state = {
  players: [
    {
      id: 'P1',
      name: 'One',
      color: '#b3322b',
      arms: { field: 'gules', metal: 'or', charge: 'bend' },
    },
    { id: 'P2', name: 'Two', color: '#2b5c9e' },
  ],
} as unknown as StateData

describe('resolveArmsByOwner', () => {
  it('lays the charge in its metal over the player color', () => {
    const arms = resolveArmsByOwner(state, new Map([['P1', '#b3322b']]))
    expect(arms.get('P1')).toEqual({
      field: '#b3322b',
      charge: { kind: 'bend', metal: '#d8ab35' },
    })
  })

  it('draws a plain field for a player without arms', () => {
    const arms = resolveArmsByOwner(state, new Map([['P2', '#2b5c9e']]))
    expect(arms.get('P2')).toEqual({ field: '#2b5c9e', charge: null })
  })

  it('always provides the ashen neutral arms, for rebels and vacant fiefs', () => {
    const arms = resolveArmsByOwner(state, new Map())
    expect(arms.get('NEUTRAL')).toEqual({ field: '#7d766a', charge: null })
  })
})

describe('crownShape', () => {
  // Each pic is one closed sub-path above the circlet: the higher the rank,
  // the fewer the pics.
  const pics = (kind: Parameters<typeof crownShape>[0]) =>
    (crownShape(kind).solid.match(/Z/g) ?? []).length - 1

  it('has fewer pics as the rank rises', () => {
    expect([pics('barony'), pics('county'), pics('marquisate'), pics('duchy')]).toEqual([
      0, 7, 5, 3,
    ])
  })

  it('closes the king crown with a central arch and a cross', () => {
    expect(crownShape('king').solid).toContain('M-0.55 -2.2 V-5.5 H0.55 V-2.2 Z')
  })
})
