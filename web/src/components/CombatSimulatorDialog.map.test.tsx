import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { CombatSimulatorDialog } from '@/components/CombatSimulatorDialog'
import type { CombatSimulation, MapData, StateData } from '@/types'

// The real map: the arrows must reach its overlay, not only the props of a stub.

const map = {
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
} as unknown as MapData

const state = {
  turn: 3,
  season: 'summer',
  phase: 'regular',
  players: [
    { id: 'P1', name: 'Alice', color: '#a84632' },
    { id: 'P2', name: 'Bob', color: '#2f5d8a' },
  ],
  nobles: [
    { code: 'JEA', name: 'Jean', owner: 'P1', location: 'ROS', status: 'free' },
    { code: 'GUY', name: 'Guy', owner: 'P2', location: 'BRU', status: 'free' },
  ],
  territories: [
    {
      id: 'ROS',
      owner: 'P1',
      resources: 0,
      infrastructures: [],
      army: { id: 'A1', owner: 'P1', size: 3, chain: null },
    },
    {
      id: 'BRU',
      owner: 'P2',
      resources: 0,
      infrastructures: [],
      army: { id: 'A2', owner: 'P2', size: 2, chain: null },
    },
  ],
} as unknown as StateData

const attack = (position: string, target: string) => ({
  type: 'attack',
  position,
  targets: [target],
  liaison: 'single',
})

const arrows = () =>
  document.querySelectorAll(
    'g[aria-label="Intentions overlay"] line:not([data-intent-outline])',
  )

describe('CombatSimulatorDialog with the real map', () => {
  it('draws the typed arrows live, then those of every house after the simulation', async () => {
    const previewRequest = vi.fn().mockResolvedValue({
      errors: [],
      winter: [],
      chains: [{ noble: 'JEA', orders: [attack('ROS', 'BRU')] }],
    })
    // The resolved state: the P1 army took BRU, the P2 army is gone.
    const resolved = {
      ...state,
      turn: 4,
      territories: [
        { ...state.territories[0], army: null },
        {
          ...state.territories[1],
          owner: 'P1',
          army: { id: 'A1', owner: 'P1', size: 3, chain: null },
        },
      ],
    }
    const request = vi.fn().mockResolvedValue({
      errors: [],
      warnings: [],
      chains: [
        { player: 'P1', noble: 'JEA', orders: [attack('ROS', 'BRU')] },
        { player: 'P2', noble: 'GUY', orders: [attack('BRU', 'ROS')] },
      ],
      report: { header: { turn: 3 }, combats: [{ territory: 'BRU' }] },
      state: resolved,
    } as unknown as CombatSimulation)
    render(
      <CombatSimulatorDialog
        open
        onOpenChange={() => undefined}
        map={map}
        state={state}
        territoryId="ROS"
        known={{ state, chainDrafts: {}, submission: null, player: 'P1' }}
        request={request}
        previewRequest={previewRequest}
      />,
    )
    expect(arrows()).toHaveLength(0)

    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: 'ROS A BRU 1' },
    })
    await waitFor(() => expect(arrows()).toHaveLength(1))

    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(arrows()).toHaveLength(2))
  })

  it('draws the arrows although the movements layer is hidden on the game map', async () => {
    window.localStorage.setItem('cb.intentionsOverlay', 'false')
    try {
      const previewRequest = vi.fn().mockResolvedValue({
        errors: [],
        winter: [],
        chains: [{ noble: 'JEA', orders: [attack('ROS', 'BRU')] }],
      })
      render(
        <CombatSimulatorDialog
          open
          onOpenChange={() => undefined}
          map={map}
          state={state}
          territoryId="ROS"
          known={{
            state,
            chainDrafts: { JEA: 'ROS A BRU' },
            submission: null,
            player: 'P1',
          }}
          request={null}
          previewRequest={previewRequest}
        />,
      )
      await waitFor(() => expect(arrows()).toHaveLength(1))
    } finally {
      window.localStorage.removeItem('cb.intentionsOverlay')
    }
  })
})
