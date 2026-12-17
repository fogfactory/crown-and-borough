import { describe, expect, it } from 'vitest'

import { outcomeOf, rankHouses } from '@/lib/victory-outcome'
import type { Player, VictoryStatus } from '@/types'

const players: Player[] = [
  { id: 'P1', name: 'Alice', color: '#a84632' },
  { id: 'P2', name: 'Bob', color: '#2f6f9f' },
  { id: 'P3', name: 'Carl', color: '#3f7f4f' },
  { id: 'P4', name: 'Dora', color: '#7f4f9f' },
]

const victory: VictoryStatus = {
  soloThreshold: 20,
  allianceThreshold: 30,
  players: {
    P1: { mode: 'solo', required: 20 },
    P2: { mode: 'alliance', required: 30, partner: 'P3' },
    P3: { mode: 'alliance', required: 30, partner: 'P2' },
    P4: { mode: 'solo', required: 20 },
  },
}

describe('outcomeOf', () => {
  it('covers the spouse of a winner with a major victory', () => {
    const input = { finished: true, winners: ['P2'], victory }
    expect(outcomeOf('P2', input)).toBe('Major')
    expect(outcomeOf('P3', input)).toBe('Major')
    expect(outcomeOf('P1', input)).toBe('Failure')
  })

  it('gives the minor winner a minor victory', () => {
    expect(
      outcomeOf('P4', { finished: true, winners: [], minorWinner: 'P4', victory }),
    ).toBe('Minor')
  })

  it('reads the goal as reached while the game runs', () => {
    const scores = { P1: { total: 20 }, P4: { total: 3 } }
    expect(outcomeOf('P1', { victory, scores })).toBe('Reached')
    expect(outcomeOf('P4', { victory, scores })).toBeNull()
  })
})

describe('rankHouses', () => {
  it('orders by outcome, then total, then name', () => {
    const scores = {
      P1: { total: 9 },
      P2: { total: 4 },
      P3: { total: 12 },
      P4: { total: 9 },
    }
    const ranked = rankHouses(players, {
      finished: true,
      winners: ['P2'],
      minorWinner: 'P1',
      victory,
      scores,
    })
    expect(ranked.map((house) => house.player.id)).toEqual(['P3', 'P2', 'P1', 'P4'])
  })

  it('breaks total ties by name', () => {
    const ranked = rankHouses([players[1], players[0]], {
      scores: { P1: { total: 5 }, P2: { total: 5 } },
    })
    expect(ranked.map((house) => house.player.name)).toEqual(['Alice', 'Bob'])
  })
})
