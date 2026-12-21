import { describe, expect, it } from 'vitest'

import { simulationIntentions } from '@/lib/combat-simulation'
import type { MapData, SimulatedChain, StateData, Territory } from '@/types'

function square(id: string, x: number, y: number, next: string[]): Territory {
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
    borders: next.map((other) => ({ id: other, kind: 'none' as const })),
  }
}

const map: MapData = {
  territories: [
    square('ROS', 0, 0, ['BRU']),
    square('BRU', 50, 0, ['ROS', 'CHA']),
    square('CHA', 100, 0, ['BRU']),
  ],
}

function noble(code: string, owner: string, location: string) {
  return {
    id: code,
    code,
    name: code,
    owner,
    location,
    status: 'free' as const,
  }
}

const state: StateData = {
  turn: 1,
  season: 'spring',
  phase: 'regular',
  players: [
    { id: 'P1', name: 'One', color: '#a84632' },
    { id: 'P2', name: 'Two', color: '#2f5d8a' },
  ],
  territories: [
    {
      id: 'ROS',
      owner: 'P1',
      resources: 0,
      army: { owner: 'P1', size: 3, chain: null },
      infrastructures: [],
    },
    {
      id: 'BRU',
      owner: 'P2',
      resources: 0,
      army: { owner: 'P2', size: 2, chain: null },
      infrastructures: [],
    },
    {
      id: 'CHA',
      owner: 'P2',
      resources: 0,
      army: { owner: 'P2', size: 2, chain: null },
      infrastructures: [],
    },
  ],
  nobles: [
    noble('HUG', 'P1', 'ROS'),
    noble('GUY', 'P2', 'BRU'),
    noble('LEO', 'P2', 'CHA'),
  ],
}

const chains: SimulatedChain[] = [
  {
    player: 'P1',
    noble: 'HUG',
    orders: [{ type: 'attack', position: 'ROS', targets: ['BRU'], liaison: 'single' }],
  },
  {
    player: 'P2',
    noble: 'GUY',
    orders: [{ type: 'attack', position: 'BRU', targets: ['ROS'], liaison: 'single' }],
  },
  {
    player: 'P2',
    noble: 'LEO',
    orders: [{ type: 'support', position: 'CHA', targets: ['BRU'], liaison: 'single' }],
  },
]

describe('simulationIntentions', () => {
  it('draws the attacks and supports of every house in its colour', () => {
    const intentions = simulationIntentions(map, state, chains)

    expect(intentions.map((item) => [item.nobleCode, item.type, item.color])).toEqual([
      ['HUG', 'attack', '#a84632'],
      ['GUY', 'attack', '#2f5d8a'],
      ['LEO', 'support', '#2f5d8a'],
    ])
    expect(intentions.every((item) => item.source === 'draft')).toBe(true)
  })

  it('draws nothing without chains', () => {
    expect(simulationIntentions(map, state, [])).toEqual([])
  })
})
