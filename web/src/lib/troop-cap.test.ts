import { describe, expect, it } from 'vitest'

import { troopCardOf, troopFigure } from '@/lib/troop-cap'
import type { TroopCapBreakdown, TroopCapMarkedArmy, TroopCapStatus } from '@/types'

const breakdown: TroopCapBreakdown = {
  nobles: [],
  perNoble: 2,
  territories: [],
  perTerritory: 1,
  total: 5,
}
const army: TroopCapMarkedArmy = {
  territory: 'AAA',
  marked: 3,
  size: 4,
  grid: 1,
  fief: null,
  house: 2,
}
const status: TroopCapStatus = {
  cap: 5,
  total: 8,
  marked: { AAA: 3 },
  breakdown,
  armies: [army],
}

describe('troop cap card source', () => {
  it('falls back on the state of the house without a preview', () => {
    expect(troopCardOf(status, null)).toEqual({ breakdown, armies: [army], vanish: 3 })
  })

  it('prefers the preview of the drafted sheet', () => {
    const after = {
      cap: 7,
      total: 8,
      vanish: 1,
      breakdown: { ...breakdown, total: 7 },
      armies: [],
    }
    expect(troopCardOf(status, after)).toEqual({
      breakdown: after.breakdown,
      armies: [],
      vanish: 1,
    })
    expect(troopFigure(status, after)).toBe(after)
  })

  it('shows nothing outside winter, when the state has no breakdown', () => {
    expect(troopCardOf({ cap: 5, total: 4 }, null)).toBeNull()
    expect(troopCardOf(undefined, null)).toBeNull()
  })
})
