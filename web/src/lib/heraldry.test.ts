import { describe, expect, it } from 'vitest'

import {
  chargeShape,
  crownShape,
  greyArms,
  playerArms,
  resolveArmsByOwner,
} from '@/lib/heraldry'
import { MEUBLE_PATHS, meublePlacement } from '@/lib/meubles'
import { CHARGES, MEUBLES } from '@/types'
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

describe('new charges', () => {
  it('draws every charge of the catalogue', () => {
    for (const kind of CHARGES) {
      const shape = chargeShape(kind, 0, 0, 10, 10)
      expect(shape.d !== '' || kind === 'bordure').toBe(true)
    }
  })

  it('lays the canton, pile, lozenge and pall per the charter', () => {
    expect(chargeShape('canton', 0, 0, 10, 10)).toEqual({ d: 'M0 0 H4.2 V3.6 H0 Z' })
    expect(chargeShape('pile', 0, 0, 10, 10).d).toBe('M1.8 0 H8.2 L5 8.2 Z')
    expect(chargeShape('lozenge', 0, 0, 10, 10).d).toBe('M5 1.4 L8.6 5 L5 8.6 L1.4 5 Z')
    const pall = chargeShape('pall', 0, 0, 10, 10)
    expect(pall.d).toBe('M0 0 L5 4.5 L10 0 M5 4.5 L5 10')
    expect(pall.stroke).toBeCloseTo(3 * 0.85)
  })
})

describe('playerArms', () => {
  it('handles a house without charge or meuble', () => {
    expect(
      playerArms({ color: '#14285a', arms: { field: 'pers', metal: 'or' } }),
    ).toEqual({
      field: '#14285a',
      charge: null,
    })
  })

  it('draws the charge and the meuble in the metal of the field by default', () => {
    const arms = playerArms({
      color: '#14285a',
      arms: { field: 'pers', metal: 'or', charge: 'pall', meuble: 'lion' },
    })
    expect(arms.charge).toEqual({ kind: 'pall', metal: '#d8ab35' })
    expect(arms.meuble).toEqual({ kind: 'lion', metal: '#d8ab35' })
  })

  it('reads the charge color (a metal or a tincture) and the meuble color', () => {
    const base = { field: 'pers', metal: 'or', charge: 'bend', meuble: 'wolf' } as const
    const metal = playerArms({
      color: '#14285a',
      arms: { ...base, chargeColor: 'argent', meubleColor: 'argent' },
    })
    expect(metal.charge?.metal).toBe('#f1ede3')
    expect(metal.meuble?.metal).toBe('#f1ede3')
    const tincture = playerArms({
      color: '#14285a',
      arms: { ...base, chargeColor: 'rose', meubleColor: 'turquoise' },
    })
    expect(tincture.charge?.metal).toBe('#c24a86')
    expect(tincture.meuble?.metal).toBe('#0e5f66')
    expect(
      playerArms({ color: '#14285a', arms: { ...base, chargeColor: 'rose' } }).meuble
        ?.metal,
    ).toBe('#d8ab35')
  })

  it('keeps the meuble without charge, and greys it with its outline when occupied', () => {
    const arms = playerArms({
      color: '#14285a',
      arms: { field: 'pers', metal: 'or', meuble: 'bear' },
    })
    expect(arms.charge).toBeNull()
    const grey = greyArms(arms)
    expect(grey.meuble?.kind).toBe('bear')
    expect(grey.meuble?.metal).not.toBe('#d8ab35')
    expect(grey.meuble?.outline).toMatch(/^#([0-9a-f]{2})\1\1$/)
  })
})

describe('meubles', () => {
  it('has 22 glyphs, each a single path of the 512 box without background', () => {
    expect(MEUBLES).toHaveLength(22)
    for (const kind of MEUBLES) {
      expect(MEUBLE_PATHS[kind].length).toBeGreaterThan(100)
      expect(MEUBLE_PATHS[kind]).not.toContain('M0 0h512v512H0z')
    }
  })

  it('always centres the meuble: 0.56 of the width, at 0.46 of the height', () => {
    // Shield 15 x 19 at (-7.5, -9.5): side 8.4, centre (0, -0.76).
    expect(meublePlacement(-7.5, -9.5, 15, 19)).toBe(
      'translate(-4.2 -4.96) scale(0.016406)',
    )
  })
})
