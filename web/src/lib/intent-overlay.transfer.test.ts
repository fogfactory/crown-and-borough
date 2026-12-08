import { describe, expect, it } from 'vitest'

import { buildIntentions, markTransferInterceptions } from '@/lib/intent-overlay'
import type { MapData, Order, StateData, Territory } from '@/types'

function square(id: string, x: number, y: number): Territory {
  return {
    id,
    name: id,
    terrain: 'plain',
    village: false,
    points: [
      [x, y],
      [x + 50, y],
      [x + 50, y + 50],
      [x, y + 50],
    ],
    borders: [],
  }
}

// ROS (25,25) - BRU (75,25) - CHA (75,75): the route bends at BRU.
const map: MapData = {
  territories: [square('ROS', 0, 0), square('BRU', 50, 0), square('CHA', 50, 50)],
}

const state: StateData = {
  turn: 1,
  season: 'spring',
  phase: 'regular',
  players: [{ id: 'P1', name: 'One', color: '#a84632' }],
  territories: [
    {
      id: 'ROS',
      owner: 'P1',
      resources: 8,
      army: { owner: 'P1', size: 3, chain: null },
      infrastructures: [],
    },
    { id: 'BRU', owner: 'P1', resources: 0, army: null, infrastructures: [] },
    { id: 'CHA', owner: 'P1', resources: 0, army: null, infrastructures: [] },
  ],
  nobles: [
    {
      id: 'N1',
      code: 'HUG',
      name: 'Hugues',
      owner: 'P1',
      location: 'ROS',
      status: 'free',
    },
  ],
}

function transfer(path?: string[]): Record<string, Order[]> {
  return {
    HUG: [
      {
        type: 'transfer',
        position: 'ROS',
        targets: ['CHA'],
        liaison: 'single',
        amount: 4,
        ...(path && { path }),
      },
    ],
  }
}

describe('transfer intentions', () => {
  it('follow the planned path through the crossed cells', () => {
    const [intention] = buildIntentions(map, state, 'P1', transfer(['ROS', 'BRU', 'CHA']))

    const [segment] = intention.segments
    expect(segment.kind).toBe('transfer')
    expect(segment.via).toEqual([[75, 25]])
    expect(segment.to).toEqual([75, 75])
  })

  it('stay straight without a planned path', () => {
    const [intention] = buildIntentions(map, state, 'P1', transfer())

    expect(intention.segments[0].via).toBeUndefined()
  })

  it('mark the cells the server says would be intercepted', () => {
    const intentions = buildIntentions(map, state, 'P1', transfer(['ROS', 'BRU', 'CHA']))

    const marked = markTransferInterceptions(map, intentions, {
      source: 'ROS',
      target: 'CHA',
      interceptions: ['BRU'],
    })

    expect(marked[0].segments[0].interceptions).toEqual([{ id: 'BRU', at: [75, 25] }])
  })

  it('leave other transfers and uncut lines alone', () => {
    const intentions = buildIntentions(map, state, 'P1', transfer(['ROS', 'BRU', 'CHA']))

    expect(
      markTransferInterceptions(map, intentions, {
        source: 'ROS',
        target: 'CHA',
        interceptions: [],
      }),
    ).toBe(intentions)
    const elsewhere = markTransferInterceptions(map, intentions, {
      source: 'ROS',
      target: 'BRU',
      interceptions: ['BRU'],
    })
    expect(elsewhere[0].segments[0].interceptions).toBeUndefined()
  })
})
