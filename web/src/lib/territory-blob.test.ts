import { describe, expect, it } from 'vitest'

import { groupBlobs, territoryBlobPath } from '@/lib/territory-blob'
import type { Point, Territory } from '@/types'

const square: Point[] = [
  [0, 0],
  [100, 0],
  [100, 100],
  [0, 100],
]

function coordinates(path: string): number[] {
  return (path.match(/-?\d+(\.\d+)?/g) ?? []).map(Number)
}

describe('territoryBlobPath', () => {
  it('is a closed path, stable for a territory id', () => {
    const path = territoryBlobPath('AAA', square)
    expect(path.startsWith('M ')).toBe(true)
    expect(path.endsWith('Z')).toBe(true)
    expect(territoryBlobPath('AAA', square)).toBe(path)
    expect(territoryBlobPath('BBB', square)).not.toBe(path)
  })

  it('stays inside the territory', () => {
    for (const value of coordinates(territoryBlobPath('AAA', square))) {
      expect(value).toBeGreaterThan(0)
      expect(value).toBeLessThan(100)
    }
  })

  it('returns nothing for a degenerate polygon', () => {
    expect(territoryBlobPath('AAA', [[0, 0]])).toBe('')
  })
})

describe('groupBlobs', () => {
  const cell = (id: string, x: number): Territory =>
    ({
      id,
      points: [
        [x, 0],
        [x + 40, 0],
        [x + 40, 40],
        [x, 40],
      ],
    }) as unknown as Territory
  const territories = [cell('AAA', 0), cell('BBB', 40), cell('CCC', 120)]

  it('merges adjacent territories of one key into a single blob', () => {
    const blobs = groupBlobs(territories, (id) => (id === 'CCC' ? undefined : 'P1'))
    expect(blobs).toHaveLength(1)
    expect(blobs[0].ids).toEqual(['AAA', 'BBB'])
    expect(blobs[0].path.match(/M /g)).toHaveLength(1)
  })

  it('keeps separate blobs for different keys and for non-adjacent runs', () => {
    expect(groupBlobs(territories, (id) => (id === 'BBB' ? 'P2' : 'P1'))).toHaveLength(3)
    expect(groupBlobs(territories, () => 'P1')).toHaveLength(2)
  })

  it('leaves out territories without a key', () => {
    expect(groupBlobs(territories, () => undefined)).toEqual([])
  })
})
