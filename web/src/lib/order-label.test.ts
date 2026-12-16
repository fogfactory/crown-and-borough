import { describe, expect, it } from 'vitest'

import { formatOrderLabel } from '@/lib/order-label'

describe('formatOrderLabel', () => {
  it('renders territory-targeted orders with their complete syntax', () => {
    expect(
      formatOrderLabel({
        type: 'attack',
        position: 'ROS',
        targets: ['BRU'],
        liaison: 'single',
      }),
    ).toBe('ROS A BRU')
    expect(
      formatOrderLabel({
        type: 'attack',
        position: 'ROS',
        targets: ['BRU'],
        stake: 2,
        liaison: 'loop',
      }),
    ).toBe('(ROS A BRU 2)')
    expect(
      formatOrderLabel({
        type: 'support',
        position: 'ROS',
        targets: ['BRU', 'CHA'],
        liaison: 'single',
      }),
    ).toBe('ROS S BRU - CHA')
    expect(
      formatOrderLabel({ type: 'pillage', position: 'ROS', liaison: 'single' }),
    ).toBe('P ROS')
  })

  it('renders a maneuver with its troop counts and nobles', () => {
    expect(
      formatOrderLabel({
        type: 'maneuver',
        position: 'ROS',
        targets: ['BRU', 'ROS', 'FOU'],
        counts: [2, 1, -1],
        nobleAssignments: { BRU: ['BOB'], FOU: ['*'] },
        liaison: 'loop',
      }),
    ).toBe('(ROS M BRU/2*BOB ROS FOU+*)')
  })

  it('renders an action transfer with its amount', () => {
    expect(
      formatOrderLabel({
        type: 'transfer',
        position: 'ROS',
        targets: ['BOI'],
        amount: 3,
        liaison: 'loop',
      }),
    ).toBe('(ROS T BOI 3)')
  })
})
