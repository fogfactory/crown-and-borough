import { describe, expect, it } from 'vitest'

import {
  borderContext,
  computeMapBorders,
  impassableBorderIcons,
  type SharedBorder,
} from '@/lib/map-borders'
import type {
  BorderKind,
  CornerContact,
  MapBorder,
  MapData,
  Terrain,
  Territory,
} from '@/types'

const contextOf = (
  sharedBorders: SharedBorder[],
  territories: Territory[],
  contacts: CornerContact[] = [],
  scale = 1,
) => borderContext(sharedBorders, territories, contacts, scale)

const iconsOf = (
  sharedBorders: SharedBorder[],
  territories: Territory[],
  scale: number,
  contacts: CornerContact[] = [],
) =>
  impassableBorderIcons(
    sharedBorders,
    scale,
    contextOf(sharedBorders, territories, contacts, scale),
  )

const waterOf = (
  sharedBorders: SharedBorder[],
  territories: Territory[],
  contacts: CornerContact[] = [],
) => contextOf(sharedBorders, territories, contacts).lakeSegments

const wallsOf = (sharedBorders: SharedBorder[], contacts: CornerContact[] = []) => [
  ...contextOf(sharedBorders, [], contacts).walls.values(),
]

function square(
  id: string,
  x: number,
  adjacencies: string[],
  impassable: MapBorder[],
  terrain: Terrain = 'plain',
): Territory {
  return {
    id,
    name: id,
    terrain,
    village: false,
    points: [
      [x, 10],
      [x + 100, 10],
      [x + 100, 110],
      [x, 110],
    ],
    borders: [...adjacencies.map((id) => ({ id, kind: 'none' as const })), ...impassable],
  }
}

const map: MapData = {
  territories: [
    square('ROS', 10, ['BRU'], []),
    square('BRU', 110, ['ROS'], [{ id: 'VAL', kind: 'lake' }]),
    square('VAL', 210, [], [{ id: 'BRU', kind: 'lake' }]),
  ],
}

describe('computeMapBorders', () => {
  it('mirrors the top-left margin to size the map', () => {
    const { mapWidth, mapHeight } = computeMapBorders(map)
    expect(mapWidth).toBe(320)
    expect(mapHeight).toBe(120)
  })

  it('splits single-owner edges from shared ones', () => {
    const { outerBorders, sharedBorders } = computeMapBorders(map)
    expect(outerBorders).toHaveLength(8)
    expect(sharedBorders.map((border) => border.kind === 'none')).toEqual([true, false])
  })

  it('falls back to a unit map without territories', () => {
    const { mapWidth, mapHeight } = computeMapBorders({ territories: [] })
    expect([mapWidth, mapHeight]).toEqual([1, 1])
  })
})

describe('impassableBorderIcons', () => {
  it('chains icons along impassable borders only, depth-sorted', () => {
    const peaksMap: MapData = {
      territories: [
        square('ROS', 10, ['BRU'], []),
        square('BRU', 110, ['ROS'], [{ id: 'VAL', kind: 'mountains' }]),
        square('VAL', 210, [], [{ id: 'BRU', kind: 'mountains' }]),
      ],
    }
    const { sharedBorders } = computeMapBorders(peaksMap)
    const icons = iconsOf(sharedBorders, peaksMap.territories, 1)
    const impassableKey = sharedBorders.find((border) => border.kind !== 'none')?.key
    expect(icons.length).toBeGreaterThan(0)
    expect(icons.every((icon) => icon.key.startsWith(`${impassableKey}-`))).toBe(true)
    const ys = icons.map((icon) => icon.placement.y)
    expect(ys).toEqual([...ys].sort((first, second) => first - second))
  })
})

describe('corner contacts', () => {
  const quad = (id: string, x: number, y: number, terrain: Terrain): Territory => ({
    id,
    name: id,
    terrain,
    village: false,
    points: [
      [x, y],
      [x + 100, y],
      [x + 100, y + 100],
      [x, y + 100],
    ],
    borders: [],
  })

  it('draws a mountain corner contact as one peaks icon', () => {
    const territories = [
      quad('AAA', 0, 0, 'mountain'),
      quad('BBB', 100, 100, 'plain'),
      quad('CCC', 100, 0, 'plain'),
    ]
    const contacts = [
      {
        point: [100, 100] as [number, number],
        between: ['AAA', 'BBB'] as [string, string],
      },
    ]
    const icons = iconsOf([], territories, 1, contacts)
    expect(icons).toHaveLength(1)
    expect(icons[0]).toMatchObject({ kind: 'mountains', placement: { x: 100, y: 100 } })
    expect(waterOf([], territories, contacts)).toHaveLength(0)
  })

  it('draws other corner contacts, marsh ones included, as small lakes', () => {
    const territories = [quad('AAA', 0, 0, 'swamp'), quad('BBB', 100, 100, 'plain')]
    const contacts = [
      {
        point: [100, 100] as [number, number],
        between: ['AAA', 'BBB'] as [string, string],
      },
    ]
    expect(iconsOf([], territories, 1, contacts)).toHaveLength(0)
    expect(waterOf([], territories, contacts)).toEqual([
      { from: [100, 100], to: [100, 100] },
    ])
  })

  it('turns a mountain corner into a lake where a lake border ends', () => {
    const territories = [quad('AAA', 0, 0, 'mountain'), quad('BBB', 100, 100, 'plain')]
    const contacts = [
      {
        point: [100, 100] as [number, number],
        between: ['AAA', 'BBB'] as [string, string],
      },
    ]
    const lakeBorder = {
      key: 'lake',
      from: [100, 100] as [number, number],
      to: [100, 200] as [number, number],
      passable: false,
      kind: 'lake' as const,
      between: ['BBB', 'CCC'] as [string, string],
    }
    const withCcc = [...territories, quad('CCC', 100, 200, 'plain')]
    expect(iconsOf([lakeBorder], withCcc, 1, contacts)).toHaveLength(0)
    expect(waterOf([lakeBorder], withCcc, contacts)).toHaveLength(2)
  })

  it('turns a mountain corner into a lake when a lake border passes close by', () => {
    const territories = [
      quad('AAA', 0, 0, 'mountain'),
      quad('BBB', 100, 100, 'plain'),
      quad('CCC', 200, 100, 'plain'),
    ]
    const contacts = [
      {
        point: [100, 100] as [number, number],
        between: ['AAA', 'BBB'] as [string, string],
      },
    ]
    const nearBorder = {
      key: 'near',
      from: [110, 105] as [number, number],
      to: [110, 205] as [number, number],
      passable: false,
      kind: 'lake' as const,
      between: ['BBB', 'CCC'] as [string, string],
    }
    expect(iconsOf([nearBorder], territories, 1, contacts)).toHaveLength(0)
    expect(waterOf([nearBorder], territories, contacts)).toHaveLength(2)
  })

  it('draws nothing without declared corner contacts', () => {
    const territories = [quad('AAA', 0, 0, 'plain'), quad('BBB', 100, 0, 'plain')]
    expect(iconsOf([], territories, 1)).toHaveLength(0)
  })
})

describe('icon stacking', () => {
  it('paints mountains over marsh icons, whatever their depth', () => {
    // MAR is a swamp, MTN a mountain: both frontiers share the vertical edge.
    const territories = [
      square('MAR', 10, ['MTN'], [], 'swamp'),
      square('MTN', 110, ['MAR'], [], 'mountain'),
      square(
        'FOR',
        210,
        [],
        [
          { id: 'MAR', kind: 'marsh' },
          { id: 'MTN', kind: 'mountains' },
        ],
        'forest',
      ),
    ]
    const { sharedBorders } = computeMapBorders({ territories })
    const kinds = iconsOf(sharedBorders, territories, 1).map((icon) => icon.kind)
    expect(kinds).toContain('mountains')
    expect(kinds.lastIndexOf('marsh')).toBeLessThan(kinds.indexOf('mountains'))
  })
})

describe('border tags', () => {
  it('strings icons along mountain and marsh borders, as tagged', () => {
    const tag = (kind: BorderKind): MapData => ({
      territories: [
        square('ROS', 10, [], [{ id: 'BRU', kind }]),
        square('BRU', 110, [], [{ id: 'ROS', kind }]),
      ],
    })
    for (const kind of ['mountains', 'marsh'] as const) {
      const { sharedBorders } = computeMapBorders(tag(kind))
      const icons = iconsOf(sharedBorders, tag(kind).territories, 1)
      expect(icons.length).toBeGreaterThan(0)
      expect(icons.every((icon) => icon.kind === kind)).toBe(true)
      expect(waterOf(sharedBorders, tag(kind).territories)).toHaveLength(0)
    }
  })

  it('draws lake borders as water, not as icons', () => {
    const { sharedBorders } = computeMapBorders(map)
    expect(iconsOf(sharedBorders, map.territories, 1)).toHaveLength(0)
    // BRU and VAL are both plains: their impassable border is a lake.
    expect(waterOf(sharedBorders, map.territories)).toHaveLength(1)
  })
})

describe('wall vertices', () => {
  // Three territories meet at (100, 100): A and B share a vertical border,
  // A and C a horizontal one, B and C the third.
  const polygon = (points: Array<[number, number]>) => points
  const meeting = (lakeKind: BorderKind, otherKind: BorderKind): MapData => ({
    territories: [
      {
        id: 'AAA',
        name: 'AAA',
        terrain: 'plain',
        village: false,
        points: polygon([
          [0, 0],
          [100, 0],
          [100, 100],
          [0, 100],
        ]),
        borders: [
          { id: 'BBB', kind: lakeKind },
          { id: 'CCC', kind: otherKind },
        ],
      },
      {
        id: 'BBB',
        name: 'BBB',
        terrain: 'plain',
        village: false,
        points: polygon([
          [100, 0],
          [200, 0],
          [200, 100],
          [100, 100],
        ]),
        borders: [
          { id: 'AAA', kind: lakeKind },
          { id: 'CCC', kind: 'none' },
        ],
      },
      {
        id: 'CCC',
        name: 'CCC',
        terrain: 'plain',
        village: false,
        points: polygon([
          [0, 100],
          [100, 100],
          [200, 100],
          [200, 200],
          [0, 200],
        ]),
        borders: [
          { id: 'AAA', kind: otherKind },
          { id: 'BBB', kind: 'none' },
        ],
      },
    ],
  })

  it('stands a mountain on a vertex where mountains meet a lake, and leaves it room', () => {
    const map = meeting('lake', 'mountains')
    const { sharedBorders } = computeMapBorders(map)
    expect(wallsOf(sharedBorders)).toEqual([[100, 100]])
    const icons = iconsOf(sharedBorders, map.territories, 1, [])
    expect(icons).toContainEqual(
      expect.objectContaining({
        kind: 'mountains',
        pinned: true,
        placement: expect.objectContaining({ x: 100, y: 100 }),
      }),
    )
  })

  it('keeps marsh icons away from a vertex where mountains meet them', () => {
    const map = meeting('marsh', 'mountains')
    const { sharedBorders } = computeMapBorders(map)
    const icons = iconsOf(sharedBorders, map.territories, 1, [])
    const marshes = icons.filter((icon) => icon.kind === 'marsh')
    expect(marshes.length).toBeGreaterThan(0)
    for (const { placement } of marshes) {
      expect(Math.hypot(placement.x - 100, placement.y - 100)).toBeGreaterThanOrEqual(12)
    }
  })

  it('has no wall vertex where mountains meet neither a marsh nor a lake', () => {
    const map = meeting('lake', 'marsh')
    const { sharedBorders } = computeMapBorders(map)
    expect(wallsOf(sharedBorders)).toEqual([])
    expect(
      iconsOf(sharedBorders, map.territories, 1, []).some((icon) => icon.pinned),
    ).toBe(false)
  })

  it('makes a point contact a wall where a mountain border ends, not a lake', () => {
    // Four plains in a 2x2 grid meet at (100, 100). A and B share a mountain
    // border; A and D, B and C only touch at the vertex.
    const cell = (id: string, x: number, y: number, borders: MapBorder[]): Territory => ({
      id,
      name: id,
      terrain: 'plain',
      village: false,
      points: [
        [x, y],
        [x + 100, y],
        [x + 100, y + 100],
        [x, y + 100],
      ],
      borders,
    })
    const territories = [
      cell('AAA', 0, 0, [
        { id: 'BBB', kind: 'mountains' },
        { id: 'CCC', kind: 'none' },
      ]),
      cell('BBB', 100, 0, [
        { id: 'AAA', kind: 'mountains' },
        { id: 'DDD', kind: 'none' },
      ]),
      cell('CCC', 0, 100, [
        { id: 'AAA', kind: 'none' },
        { id: 'DDD', kind: 'none' },
      ]),
      cell('DDD', 100, 100, [
        { id: 'BBB', kind: 'none' },
        { id: 'CCC', kind: 'none' },
      ]),
    ]
    const contacts = [
      {
        point: [100, 100] as [number, number],
        between: ['AAA', 'DDD'] as [string, string],
      },
      {
        point: [100, 100] as [number, number],
        between: ['BBB', 'CCC'] as [string, string],
      },
    ]
    const { sharedBorders } = computeMapBorders({ territories })
    expect(wallsOf(sharedBorders, contacts)).toEqual([[100, 100]])
    expect(waterOf(sharedBorders, territories, contacts)).toEqual([])
    const icons = iconsOf(sharedBorders, territories, 1, contacts)
    const atVertex = icons.filter(
      ({ placement }) => placement.x === 100 && placement.y === 100,
    )
    expect(atVertex).toHaveLength(1)
    expect(atVertex[0]).toMatchObject({ kind: 'mountains', pinned: true })
  })
})
