import { describe, expect, it } from 'vitest'

import {
  infrastructureIconAt,
  cutterColor,
  smoothPath,
  polylineMiddle,
  stopBarPath,
  supplyAnchors,
  supplyLineState,
  trimPolylineEnd,
} from '@/lib/supply-layers'
import type { TerritoryState } from '@/types'

describe('supply layer geometry', () => {
  it('finds the middle of a bent polyline by length', () => {
    expect(
      polylineMiddle([
        [0, 0],
        [10, 0],
        [10, 30],
      ]),
    ).toEqual([10, 10])
    expect(polylineMiddle([])).toBeNull()
  })

  it('stops a polyline short of its last point, across segments', () => {
    const trimmed = trimPolylineEnd(
      [
        [0, 0],
        [10, 0],
        [10, 10],
      ],
      14,
    )
    expect(trimmed?.tip).toEqual([6, 0])
    expect(trimmed?.points).toEqual([
      [0, 0],
      [6, 0],
    ])
    expect(trimmed?.angle).toBeCloseTo(0)
    expect(
      trimPolylineEnd(
        [
          [0, 0],
          [5, 0],
        ],
        5,
      ),
    ).toBeNull()
  })

  it('lays a stop bar across the heading of the line', () => {
    expect(stopBarPath([10, 10], 0, 4)).toBe('M 10 6 L 10 14')
  })

  it('tells the three supply states from the need and the missing rations', () => {
    expect(supplyLineState({ need: 0, missing: 0 })).toBe('free')
    expect(supplyLineState({ need: 4, missing: 0 })).toBe('fed')
    expect(supplyLineState({ need: 4, missing: 1 })).toBe('short')
  })

  it('anchors a territory on its first infrastructure icon, else on its centre', () => {
    const centers = new Map<string, [number, number]>([
      ['A', [100, 100]],
      ['B', [200, 100]],
    ])
    const states = [
      { id: 'A', infrastructures: [{}] },
      { id: 'B', infrastructures: [] },
    ] as unknown as TerritoryState[]
    const anchors = supplyAnchors(centers, states, 2)
    expect(anchors.get('A')).toEqual(infrastructureIconAt([100, 100], 0, 2))
    expect(anchors.get('A')).toEqual([82, 40])
    expect(anchors.get('B')).toEqual([200, 100])
  })

  it('bends a smooth curve through every point', () => {
    const d = smoothPath([
      [0, 0],
      [10, 0],
      [10, 10],
    ])
    expect(d.startsWith('M 0 0 C ')).toBe(true)
    expect(d.endsWith(' 10 10')).toBe(true)
    expect(d.match(/ C /g)).toHaveLength(2)
    expect(smoothPath([[1, 2]])).toBe('M 1 2')
  })

  it('colours a cut by the house of the cutter, grey for a neutral army', () => {
    const colors = new Map([['P2', '#0000aa']])
    expect(cutterColor('P2', colors)).toBe('#0000aa')
    expect(cutterColor('NEUTRAL', colors)).toBe('#74644d')
  })
})
