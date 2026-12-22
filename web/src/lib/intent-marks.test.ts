import { describe, expect, it } from 'vitest'

import {
  supportJoin,
  tributaryCurve,
  attackCurve,
  borderCenter,
  headingBetween,
  linksBetween,
  nearestOnPath,
  markAt,
  lineSamples,
  marksAlong,
  penStrokePath,
  polylineLength,
  borderCrossing,
  borderLinks,
  routeRuns,
  sideStep,
  sampleCubic,
  spreadBadges,
  trimPolyline,
} from '@/lib/intent-marks'
import type { MapData, Point } from '@/types'

describe('polyline helpers', () => {
  const bent: Point[] = [
    [0, 0],
    [10, 0],
    [10, 10],
  ]

  it('measures a polyline and finds a point and a heading along it', () => {
    expect(polylineLength(bent)).toBe(20)
    expect(markAt(bent, 5)).toEqual({ x: 5, y: 0, angle: 0 })
    expect(markAt(bent, 15)).toMatchObject({ x: 10, y: 5, angle: 90 })
    expect(markAt(bent, 99)).toMatchObject({ x: 10, y: 10 })
  })

  it('trims both ends and keeps the bends in between', () => {
    expect(trimPolyline(bent, 4, 4)).toEqual([
      [4, 0],
      [10, 0],
      [10, 6],
    ])
    expect(trimPolyline(bent, 12, 12)).toEqual([])
  })
})

describe('borderCrossing', () => {
  const border = { from: [40, -20] as Point, to: [40, 20] as Point }

  it('gives the distance at which a leg crosses a lake border', () => {
    expect(borderCrossing([0, 0], [100, 0], [border])).toBe(40)
  })

  it('sends a leg that passes beside the border over the nearest point', () => {
    expect(borderCrossing([0, 30], [100, 30], [border])).toBe(40)
    expect(borderCrossing([0, 0], [100, 0], [])).toBeNull()
  })
})

describe('borderLinks', () => {
  const square = (
    id: string,
    x: number,
    y: number,
    borders: MapData['territories'][0]['borders'],
  ) => ({
    id,
    name: id,
    terrain: 'plain' as const,
    village: false,
    points: [
      [x, y],
      [x + 10, y],
      [x + 10, y + 10],
      [x, y + 10],
    ] as Point[],
    borders,
  })

  it('links two territories by the edge they share, or by their corner, with the kind of the border', () => {
    const map: MapData = {
      territories: [
        square('AAA', 0, 0, [
          { id: 'BBB', kind: 'lake' },
          { id: 'CCC', kind: 'lake' },
          { id: 'DDD', kind: 'marsh' },
        ]),
        square('BBB', 10, 0, [{ id: 'AAA', kind: 'lake' }]),
        square('CCC', 10, 10, [{ id: 'AAA', kind: 'lake' }]),
        square('DDD', 0, 10, [{ id: 'AAA', kind: 'marsh' }]),
      ],
    }
    expect(borderLinks(map)).toEqual([
      { between: ['AAA', 'BBB'], kind: 'lake', from: [10, 0], to: [10, 10] },
      { between: ['AAA', 'CCC'], kind: 'lake', from: [10, 10], to: [10, 10] },
      { between: ['AAA', 'DDD'], kind: 'marsh', from: [10, 10], to: [0, 10] },
    ])
  })

  it('sends a leg over a corner lake at the nearest point', () => {
    expect(borderCrossing([0, 0], [100, 0], [{ from: [30, 8], to: [30, 8] }])).toBe(30)
  })
})

describe('routeRuns', () => {
  const road: Point[] = [
    [0, 0],
    [100, 0],
  ]

  it('keeps a road without crossings whole, between its cuts', () => {
    expect(routeRuns(road, [], 30, 10, 20)).toEqual([
      {
        water: false,
        points: [
          [10, 0],
          [80, 0],
        ],
      },
    ])
  })

  it('puts the water around a crossing: land, water, land', () => {
    const runs = routeRuns(road, [50], 30, 0, 0)
    expect(runs.map((run) => run.water)).toEqual([false, true, false])
    expect(runs[1].points).toEqual([
      [35, 0],
      [65, 0],
    ])
    expect(runs[0].points[runs[0].points.length - 1]).toEqual([35, 0])
  })

  it('merges crossings that would overlap and clips the water to the cuts', () => {
    const merged = routeRuns(road, [50, 60], 30, 0, 0)
    expect(merged.map((run) => run.water)).toEqual([false, true, false])
    expect(merged[1].points).toEqual([
      [35, 0],
      [75, 0],
    ])
    const clipped = routeRuns(road, [5], 30, 10, 0)
    expect(clipped.map((run) => run.water)).toEqual([true, false])
    expect(clipped[0].points[0]).toEqual([10, 0])
  })
})

describe('marksAlong', () => {
  it('spreads marks evenly, centred in their stretch', () => {
    const marks = marksAlong(
      [
        [0, 0],
        [100, 0],
      ],
      25,
    )
    expect(marks.map((mark) => mark.x)).toEqual([12.5, 37.5, 62.5, 87.5])
    expect(marks.every((mark) => mark.angle === 0)).toBe(true)
  })

  it('puts one mark in a short stretch and none in a tiny one', () => {
    const run = (length: number): Point[] => [
      [0, 0],
      [length, 0],
    ]
    expect(marksAlong(run(15), 25)).toHaveLength(1)
    expect(marksAlong(run(10), 25)).toHaveLength(0)
  })
})

describe('lineSamples and sideStep', () => {
  it('samples a segment end to end', () => {
    expect(lineSamples([0, 0], [10, 20], 2)).toEqual([
      [0, 0],
      [5, 10],
      [10, 20],
    ])
  })

  it('steps to the side that is up for a path heading east', () => {
    const [x, y] = sideStep(0, 5)
    expect(x).toBeCloseTo(0)
    expect(y).toBeCloseTo(-5)
    const [sx, sy] = sideStep(90, 5)
    expect(sx).toBeCloseTo(5)
    expect(sy).toBeCloseTo(0)
  })
})

describe('pen strokes', () => {
  it('samples a cubic curve end to end', () => {
    const samples = sampleCubic([
      [0, 0],
      [0, 10],
      [10, 10],
      [10, 0],
    ])
    expect(samples).toHaveLength(13)
    expect(samples[0]).toEqual([0, 0])
    expect(samples[12][0]).toBeCloseTo(10)
    expect(samples[12][1]).toBeCloseTo(0)
  })

  it('draws a stroke that is thin at its ends and full in the middle', () => {
    const path = penStrokePath(
      [
        [0, 0],
        [10, 0],
        [20, 0],
        [30, 0],
        [40, 0],
      ],
      4,
    )
    expect(path.startsWith('M ')).toBe(true)
    expect(path.endsWith('Z')).toBe(true)
    const numbers = path.match(/-?\d+(\.\d+)? -?\d+(\.\d+)?/g) ?? []
    const heights = numbers.map((pair) => Number(pair.split(' ')[1]))
    // The ends are narrower than the middle: |y| is the half-width.
    expect(Math.abs(heights[0])).toBeLessThan(Math.abs(heights[2]))
    expect(Math.abs(heights[2])).toBeCloseTo(2, 0)
  })
})

describe('spreadBadges', () => {
  it('leaves badges that do not touch where they are', () => {
    const spots = [
      { at: [0, 0] as Point, normal: [0, 1] as Point },
      { at: [30, 0] as Point, normal: [0, 1] as Point },
    ]
    expect(spreadBadges(spots, 16)).toEqual([
      [0, 0],
      [30, 0],
    ])
  })

  it('slides a badge across its path when another one is in the way', () => {
    const spots = [
      { at: [0, 0] as Point, normal: [0, 1] as Point },
      { at: [4, 0] as Point, normal: [0, 1] as Point },
      { at: [2, 0] as Point, normal: [0, 1] as Point },
    ]
    const [a, b, c] = spreadBadges(spots, 16)
    expect(a).toEqual([0, 0])
    for (const [p, q] of [
      [a, b],
      [a, c],
      [b, c],
    ]) {
      expect(Math.hypot(p[0] - q[0], p[1] - q[1])).toBeGreaterThanOrEqual(16 - 1e-9)
    }
  })
})

describe('headingBetween', () => {
  it('gives the heading of a way in degrees, 0 towards +x and 90 towards +y', () => {
    expect(headingBetween([0, 0], [10, 0])).toBe(0)
    expect(headingBetween([0, 0], [0, 10])).toBe(90)
    expect(headingBetween([0, 0], [-10, 0])).toBe(180)
    expect(headingBetween([5, 5], [5, -5])).toBe(-90)
  })
})

describe('linksBetween', () => {
  it('keeps the links of the border between two territories only', () => {
    const link = (a: string, b: string) => ({
      between: [a, b] as [string, string],
      kind: 'none' as const,
      from: [0, 0] as Point,
      to: [1, 0] as Point,
    })
    const links = [link('AAA', 'BBB'), link('AAA', 'CCC'), link('BBB', 'CCC')]
    expect(linksBetween(links, 'BBB', 'AAA')).toEqual([links[0]])
    expect(linksBetween(links, 'AAA', 'DDD')).toEqual([])
  })
})

describe('attack paths', () => {
  const link = (from: Point, to: Point, a = 'AAA', b = 'BBB') => ({
    between: [a, b] as [string, string],
    kind: 'none' as const,
    from,
    to,
  })

  it('finds the middle of a border from its links', () => {
    expect(borderCenter([])).toBeNull()
    expect(borderCenter([link([50, 0], [50, 100])])).toEqual([50, 50])
    expect(borderCenter([link([50, 0], [50, 40]), link([50, 40], [50, 100])])).toEqual([
      50, 50,
    ])
  })

  it('bends the attack through the middle of the border, within a cap', () => {
    const curve = attackCurve([0, 100], [100, 100], [50, 80])
    expect(curve[0]).toEqual([0, 100])
    expect(curve[curve.length - 1]).toEqual([100, 100])
    const middle = curve[Math.floor(curve.length / 2)]
    expect(middle[0]).toBeCloseTo(50)
    expect(middle[1]).toBeCloseTo(80)
    // A border far off the chord is capped at a quarter of its length.
    const capped = attackCurve([0, 100], [100, 100], [50, -400])
    expect(capped[Math.floor(capped.length / 2)][1]).toBeCloseTo(75)
    // Without a border the attack is straight.
    expect(attackCurve([0, 0], [100, 0], null).every(([, y]) => y === 0)).toBe(true)
  })

  it('finds the place of a path nearest to a point, within a range of the path', () => {
    const line: Point[] = [
      [0, 0],
      [100, 0],
    ]
    expect(nearestOnPath(line, [30, 40])).toMatchObject({ x: 30, y: 0, angle: 0 })
    expect(nearestOnPath(line, [5, 40], 0.45, 0.85).x).toBeCloseTo(45)
    expect(nearestOnPath(line, [200, 40], 0.45, 0.85).x).toBeCloseTo(85)
  })

  it('joins the attack line beside it, on the side of the supporter, in its axis', () => {
    const attack: Point[] = [
      [0, 0],
      [100, 0],
    ]
    // The supporter is below the line (y > 0): the join is moved below it.
    const join = supportJoin(attack, [60, 80], [100, 0], 10)
    expect(join.angle).toBe(0)
    expect(join.x).toBeCloseTo(60)
    expect(join.y).toBeCloseTo(10)
    // Above the line, it is moved above.
    expect(supportJoin(attack, [60, -80], [100, 0], 10).y).toBeCloseTo(-10)
    // Without the attack on the map the trail aims straight at the army.
    const aimed = supportJoin(undefined, [0, 0], [0, 50], 10)
    expect(aimed).toMatchObject({ x: 0, y: 50, angle: 90 })
  })

  it('draws a tributary that arrives along the attack line', () => {
    const join = { x: 60, y: 50, angle: 0 }
    const curve = tributaryCurve([120, 130], join, 40)
    expect(curve[0]).toEqual([120, 130])
    expect(curve[curve.length - 1]).toEqual([60, 50])
    // The last stretch runs along the axis (heading 0): the y barely changes.
    const [px, py] = curve[curve.length - 2]
    expect(px).toBeLessThan(60)
    expect(Math.abs(py - 50)).toBeLessThan(4)
  })
})
