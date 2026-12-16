import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { isInLake } from '@/lib/lake-shapes'
import { useMapBorders } from '@/lib/use-map-borders'
import type { BorderKind, MapData, Territory } from '@/types'

const cell = (
  id: string,
  points: Array<[number, number]>,
  borders: Array<{ id: string; kind: BorderKind }>,
): Territory => ({
  id,
  name: id,
  terrain: 'plain',
  village: false,
  points,
  borders,
})

// Three territories meet at (100, 100): AAA and BBB share a lake border down
// to it, AAA and CCC a mountain border across it.
const map: MapData = {
  territories: [
    cell(
      'AAA',
      [
        [0, 0],
        [100, 0],
        [100, 100],
        [0, 100],
      ],
      [
        { id: 'BBB', kind: 'lake' },
        { id: 'CCC', kind: 'mountains' },
      ],
    ),
    cell(
      'BBB',
      [
        [100, 0],
        [200, 0],
        [200, 100],
        [100, 100],
      ],
      [
        { id: 'AAA', kind: 'lake' },
        { id: 'CCC', kind: 'none' },
      ],
    ),
    cell(
      'CCC',
      [
        [0, 100],
        [100, 100],
        [200, 100],
        [200, 200],
        [0, 200],
      ],
      [
        { id: 'AAA', kind: 'mountains' },
        { id: 'BBB', kind: 'none' },
      ],
    ),
  ],
}

describe('useMapBorders', () => {
  it('leaves the lake out of the vertex where a mountain stands', () => {
    const { result } = renderHook(() => useMapBorders(map))
    const { lakes, impassableBorderIcons } = result.current
    expect(lakes).toHaveLength(1)
    // The lake keeps its border away from the wall vertex, and not the vertex.
    expect(isInLake([100, 40], lakes)).toBe(true)
    expect(isInLake([100, 100], lakes)).toBe(false)
    expect(impassableBorderIcons).toContainEqual(
      expect.objectContaining({
        kind: 'mountains',
        pinned: true,
        placement: expect.objectContaining({ x: 100, y: 100 }),
      }),
    )
  })
})
