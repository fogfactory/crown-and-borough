import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { SupportTotalsLayer } from '@/components/MapIntentionsOverlay'
import { attackingSupported, type Intention } from '@/lib/intent-overlay'

const link = {
  from: [0, 0] as [number, number],
  to: [10, 0] as [number, number],
  inward: [0, 1] as [number, number],
}

const support = (supported: string, turn: number): Intention => ({
  armyTerritory: 'SUP',
  position: 'SUP',
  type: 'support',
  turn,
  turnLabel: String(turn),
  source: 'draft',
  from: [0, 0],
  label: `SUP S ${supported}`,
  segments: [
    {
      from: [0, 0],
      to: [10, 10],
      kind: 'support-defensive',
      defensive: { supported, value: 3, link, slot: 0, slots: 1 },
    },
  ],
})

const attack = (position: string, turn: number): Intention => ({
  armyTerritory: position,
  position,
  type: 'attack',
  turn,
  turnLabel: String(turn),
  source: 'draft',
  from: [10, 10],
  label: `${position} A XXX`,
  segments: [{ from: [10, 10], to: [20, 10], kind: 'attack' }],
})

describe('attackingSupported', () => {
  it('lists the supported armies that attack on the turn of the support', () => {
    expect(attackingSupported([support('ROS', 1), attack('ROS', 1)])).toEqual(
      new Set(['ROS']),
    )
  })

  it('ignores an attack on another turn, or another army', () => {
    expect(attackingSupported([support('ROS', 1), attack('ROS', 2)]).size).toBe(0)
    expect(attackingSupported([support('ROS', 1), attack('BRU', 1)]).size).toBe(0)
    expect(attackingSupported([support('ROS', 1)]).size).toBe(0)
  })
})

describe('SupportTotalsLayer', () => {
  const render1 = (intentions: Intention[]) =>
    render(
      <svg>
        <SupportTotalsLayer
          intentions={intentions}
          armyPacks={new Map([['ROS', { foot: [50, 50], owner: 'P1' }]])}
          playerColors={new Map([['P1', '#a84632']])}
          annotationScale={1}
        />
      </svg>,
    )

  it('strikes the total through when the supported army attacks', () => {
    const { container } = render1([support('ROS', 1), attack('ROS', 1)])
    expect(container.querySelector('[data-intent-support-total="3"]')).not.toBeNull()
    expect(container.querySelector('[data-intent-support-crossed]')).not.toBeNull()
  })

  it('leaves the total alone when it does not', () => {
    const { container } = render1([support('ROS', 1)])
    expect(container.querySelector('[data-intent-support-total="3"]')).not.toBeNull()
    expect(container.querySelector('[data-intent-support-crossed]')).toBeNull()
  })
})
