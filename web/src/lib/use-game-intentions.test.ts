import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { useGameIntentions } from '@/lib/use-game-intentions'
import { parseChainDraft } from '@/test/parse-orders'
import type { MapData, StateData, SubmittedOrdersResponse } from '@/types'

const map: MapData = {
  territories: [
    {
      id: 'ROS',
      name: 'Rosemont',
      terrain: 'plain',
      village: false,
      points: [
        [0, 0],
        [50, 0],
        [50, 50],
        [0, 50],
      ],
      borders: [{ id: 'BRU', kind: 'none' }],
    },
    {
      id: 'BRU',
      name: 'Brisecote',
      terrain: 'forest',
      village: false,
      points: [
        [50, 0],
        [100, 0],
        [100, 50],
        [50, 50],
      ],
      borders: [{ id: 'ROS', kind: 'none' }],
    },
  ],
}

const state: StateData = {
  turn: 1,
  season: 'spring',
  phase: 'regular',
  players: [
    { id: 'P1', name: 'One', color: '#a84632' },
    { id: 'P2', name: 'Two', color: '#2d5f9e' },
  ],
  territories: [
    {
      id: 'ROS',
      owner: 'P1',
      resources: 0,
      army: { owner: 'P1', size: 2, chain: null },
      infrastructures: [],
    },
    { id: 'BRU', owner: 'P2', resources: 0, army: null, infrastructures: [] },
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

function buildHook(overrides: Partial<Parameters<typeof useGameIntentions>[0]> = {}) {
  const props = {
    state,
    map,
    playerID: 'P1',
    preview: {
      errors: [],
      chains: [{ noble: 'HUG', orders: parseChainDraft('ROS A BRU') }],
      winter: [],
    },
    winterText: '',
    spectator: false,
    submittedOrders: null,
    ...overrides,
  }
  return renderHook(() => useGameIntentions(props))
}

describe('useGameIntentions', () => {
  it('draws the own orders as drafts, or as sealed ones once sealed and unchanged', () => {
    expect(
      buildHook({ ownOrdersSealed: false }).result.current.intentions[0].source,
    ).toBe('draft')
    expect(buildHook({ ownOrdersSealed: true }).result.current.intentions[0].source).toBe(
      'submitted',
    )
  })

  it('tags the own drafted attacks with the cards of the special draft', () => {
    const tagged = buildHook({ specialDraft: 'P BO ROS BRU\nP EM ROS BRU\nP BO BRU ROS' })
    expect(tagged.result.current.intentions[0].cards).toEqual(['BO', 'EM'])
    expect(buildHook().result.current.intentions[0].cards).toBeUndefined()
    // The installed chains are no draft: they carry no card.
    const installed = buildHook({
      preview: { errors: [], chains: [], winter: [] },
      state: {
        ...state,
        territories: [
          {
            ...state.territories[0],
            army: {
              owner: 'P1',
              size: 2,
              chain: {
                noble: 'HUG',
                visibility: 'known',
                currentIndex: 0,
                orders: parseChainDraft('ROS A BRU'),
              },
            },
          },
          state.territories[1],
        ],
      } as unknown as StateData,
      specialDraft: 'P BO ROS BRU',
    })
    expect(installed.result.current.intentions[0]?.cards).toBeUndefined()
  })

  it('builds the active player drafts and color', () => {
    const { result } = buildHook()

    expect(result.current.intentions).toHaveLength(1)
    expect(result.current.intentions[0]).toMatchObject({
      type: 'attack',
      source: 'draft',
      color: '#a84632',
    })
    expect(result.current.winterIntentions).toHaveLength(0)
    expect(result.current.intentionsColor).toBe('#a84632')
  })

  it('builds winter investments for the active player in winter', () => {
    const { result } = buildHook({
      state: { ...state, season: 'winter', phase: 'winter' },
      preview: {
        errors: [],
        chains: [],
        winter: [
          {
            line: 1,
            status: 'applied',
            type: 'build',
            territory: 'ROS',
            infrastructure: 'castle',
          },
        ],
      },
      winterText: 'C C ROS',
    })

    expect(result.current.intentions).toHaveLength(0)
    expect(result.current.winterIntentions).toHaveLength(1)
    expect(result.current.winterIntentions[0]).toMatchObject({
      kind: 'build',
      territory: 'ROS',
      valid: true,
      color: '#a84632',
    })
  })

  it('colors submitted chains and winter orders for a spectator', () => {
    const submittedOrders: SubmittedOrdersResponse = {
      turn: 1,
      season: 'spring',
      submissions: [
        {
          player: 'P2',
          chains: [{ noble: 'BOB', text: 'BOB\nBRU A ROS' }],
          winter: { lines: 'R T BRU' },
          preview: {
            errors: [],
            chains: [{ noble: 'BOB', orders: parseChainDraft('BRU A ROS') }],
            winter: [
              { line: 1, status: 'applied', type: 'recruit_troop', territory: 'BRU' },
            ],
          },
        },
      ],
    }
    const winterState: StateData = {
      ...state,
      season: 'winter',
      territories: state.territories.map((territory) =>
        territory.id === 'BRU'
          ? {
              ...territory,
              army: {
                owner: 'P2',
                size: 2,
                chain: {
                  visibility: 'known',
                  currentIndex: 0,
                  orders: [
                    {
                      type: 'pillage',
                      position: 'BRU',
                      targets: [],
                      liaison: 'loop',
                    },
                  ],
                },
              },
            }
          : territory,
      ),
      nobles: [
        ...state.nobles,
        {
          id: 'N2',
          code: 'BOB',
          name: 'Robert',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
      ],
    }
    const { result } = buildHook({
      state: winterState,
      preview: null,
      spectator: true,
      submittedOrders,
    })

    expect(result.current.intentions.length).toBeGreaterThanOrEqual(1)
    expect(
      result.current.intentions.some((intention) => intention.color === '#2d5f9e'),
    ).toBe(true)
    expect(result.current.winterIntentions).toHaveLength(1)
    expect(result.current.winterIntentions[0]).toMatchObject({
      kind: 'recruit_troop',
      color: '#2d5f9e',
      source: 'submitted',
    })
  })

  it('defaults the color when the player is unknown', () => {
    const { result } = buildHook({ playerID: null, preview: null })

    expect(result.current.intentions).toHaveLength(0)
    expect(result.current.intentionsColor).toBe('#b3322b')
  })
})
