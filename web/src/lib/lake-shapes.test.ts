import { describe, expect, it } from 'vitest'

import { polygonContains } from '@/lib/region-geometry'
import {
  computeLakes,
  iconTouchesLake,
  isInLake,
  groupLakeSegments,
  type LakeSegment,
} from '@/lib/lake-shapes'

const segment = (x1: number, y1: number, x2: number, y2: number): LakeSegment => ({
  from: [x1, y1],
  to: [x2, y2],
})

describe('groupLakeSegments', () => {
  it('joins borders that share an endpoint and separates the others', () => {
    const groups = groupLakeSegments([
      segment(0, 0, 50, 0),
      segment(50, 0, 50, 60),
      segment(300, 300, 340, 300),
    ])
    expect(groups.map((group) => group.length).sort()).toEqual([1, 2])
  })
})

describe('computeLakes', () => {
  const segments = [segment(100, 100, 100, 200), segment(100, 200, 180, 240)]

  it('draws one closed shore and inner rings for a lake of two borders', () => {
    const lakes = computeLakes(segments, 1)
    expect(lakes).toHaveLength(1)
    expect(lakes[0].shore).toMatch(/^M[\d. -]+( L[\d. -]+)+ Z$/)
    expect(lakes[0].rings.length).toBeGreaterThan(0)
    expect(lakes[0].rings.map((ring) => ring.opacity)).toEqual(
      [...lakes[0].rings.map((ring) => ring.opacity)].sort((a, b) => b - a),
    )
  })

  it('is deterministic and gives each separate lake its own shape', () => {
    expect(computeLakes(segments, 1)).toEqual(computeLakes(segments, 1))
    expect(computeLakes([...segments, segment(400, 400, 440, 400)], 1)).toHaveLength(2)
  })

  it('never draws a point lake smaller than a minimum area', () => {
    // Whatever the noise at the spot: 122 is the smallest lake judged readable.
    for (let x = 100; x < 1000; x += 37) {
      const [lake] = computeLakes([segment(x, x / 2, x, x / 2)], 0.75)
      const loop = lake.shore.split(' Z')[0].replace(/^M/, '').split(' L')
      const points = loop.map((pair) => pair.split(' ').map(Number))
      const area =
        Math.abs(
          points.reduce((sum, [x1, y1], index) => {
            const [x2, y2] = points[(index + 1) % points.length]
            return sum + x1 * y2 - x2 * y1
          }, 0),
        ) / 2
      expect(area).toBeGreaterThanOrEqual(122)
    }
  })

  it('keeps every border inside its own lake, wherever it lies', () => {
    for (let x = 100; x < 900; x += 53) {
      const border = segment(x, 120, x + 60, 120 + (x % 90))
      const [lake] = computeLakes([border], 0.75)
      const shore = lake.shore
        .split(' Z')[0]
        .replace(/^M/, '')
        .split(' L')
        .map((pair) => pair.split(' ').map(Number) as [number, number])
      for (let t = 0; t <= 1; t += 0.1) {
        const point: [number, number] = [
          border.from[0] + (border.to[0] - border.from[0]) * t,
          border.from[1] + (border.to[1] - border.from[1]) * t,
        ]
        expect(polygonContains(shore, point)).toBe(true)
      }
    }
  })

  it('tells which icons would paint over the water', () => {
    const lakes = computeLakes(segments, 1)
    expect(iconTouchesLake(100, 150, 18, lakes)).toBe(true)
    expect(iconTouchesLake(400, 400, 18, lakes)).toBe(false)
  })

  it('leaves no water inside an exclusion disk', () => {
    const border = segment(100, 100, 100, 220)
    const disk = { center: [100, 160] as [number, number], radius: 13 }
    const [lake] = computeLakes([border], 1, [disk])
    expect(isInLake(disk.center, [lake])).toBe(false)
    expect(isInLake([100, 160 + 12], [lake])).toBe(false)
    // Away from the disk the border is still in its water.
    expect(isInLake([100, 120], [lake])).toBe(true)
  })

  it('draws nothing without lake borders', () => {
    expect(computeLakes([], 1)).toEqual([])
  })
})
