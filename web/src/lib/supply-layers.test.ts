import { describe, expect, it } from 'vitest'

import { pathUntil, polylineMiddle } from '@/lib/supply-layers'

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

  it('stops a path at the blocking cell', () => {
    expect(pathUntil(['A', 'B', 'C', 'D'], 'C')).toEqual(['A', 'B', 'C'])
    expect(pathUntil(['A', 'B'], 'Z')).toEqual(['A', 'B', 'Z'])
  })
})
