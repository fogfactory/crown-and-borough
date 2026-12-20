import { describe, expect, it } from 'vitest'

import {
  allianceBands,
  METRIC_LABEL_CATEGORIES,
  metricBands,
  awardCitation,
  clampRange,
  fullRange,
  isFullRange,
  panRange,
  turnAtX,
  visibleChronicle,
  zoomRange,
  boardAwards,
  chartLabels,
  groupHighlights,
  labelCategory,
  curveOverlap,
  placeCrests,
  placeLabels,
  segmentLengthInBox,
  splitByBands,
  type Box,
  type Point,
  niceMax,
  truncateLabel,
  type ChartLabel,
} from '@/lib/chronicle'
import type { ChronicleAward, ChronicleHighlight, ChronicleTurn } from '@/types'

const header = (turn: number) => ({
  year: 1,
  season: 'spring' as const,
  turn,
  phase: 'regular' as const,
  calendarTurn: turn + 1,
})

function turn(index: number, pairs: Array<[string, string]>): ChronicleTurn {
  return {
    index,
    header: header(index),
    players: [],
    alliances: pairs.map((players) => ({ players, marriages: 1 })),
  }
}

describe('allianceBands', () => {
  it('merges the consecutive turns of a pair and splits it when the alliance lapses', () => {
    const bands = allianceBands([
      turn(0, []),
      turn(1, [['P2', 'P1']]),
      turn(2, [['P1', 'P2']]),
      turn(3, []),
      turn(4, [['P1', 'P2']]),
    ])
    expect(bands).toEqual([
      { players: ['P1', 'P2'], from: 1, to: 2 },
      { players: ['P1', 'P2'], from: 4, to: 4 },
    ])
  })
})

describe('metricBands', () => {
  const turns = [turn(0, []), turn(1, [['P1', 'P2']]), turn(2, [['P1', 'P2']])]

  it('keeps the alliances on influence only', () => {
    expect(metricBands(turns, 'score')).toEqual([
      { players: ['P1', 'P2'], from: 1, to: 2 },
    ])
    for (const metric of [
      'territories',
      'marriages',
      'troops',
      'resources',
      'nobles',
    ] as const) {
      expect(metricBands(turns, metric)).toEqual([])
    }
  })
})

describe('boardAwards', () => {
  it('keeps the board order and drops the empty boards', () => {
    const award = (kind: ChronicleAward['kind']) =>
      ({ kind, category: 'house', laureate: {}, value: 1, turn: 0 }) as ChronicleAward
    const boards = boardAwards([
      award('kingmaker'),
      award('field_of_mars'),
      award('sword_of_honor'),
    ])
    expect(
      boards.map((board) => [board.id, board.awards.map((item) => item.kind)]),
    ).toEqual([
      ['arms', ['sword_of_honor', 'field_of_mars']],
      ['fortunes', ['kingmaker']],
    ])
  })
})

describe('groupHighlights', () => {
  it('groups by year and season in the order of the reports', () => {
    const highlight = (turnIndex: number, season: 'spring' | 'summer') =>
      ({
        turn: turnIndex,
        header: { ...header(turnIndex), season },
        kind: 'battle',
        players: [],
      }) as ChronicleHighlight
    const groups = groupHighlights([
      highlight(2, 'summer'),
      highlight(0, 'spring'),
      highlight(1, 'spring'),
    ])
    expect(groups.map((group) => [group.key, group.highlights.length])).toEqual([
      ['1-spring', 2],
      ['1-summer', 1],
    ])
  })
})

describe('niceMax', () => {
  it('rounds up to a readable axis bound', () => {
    expect([0, 3, 11, 20, 37, 101].map(niceMax)).toEqual([4, 4, 12, 20, 40, 120])
  })
})

const event = (
  turn: number,
  kind: ChronicleHighlight['kind'],
  data = {},
  players = ['P1'],
) =>
  ({
    turn,
    header: header(turn),
    kind,
    players,
    nobles: ['AAA'],
    data,
  }) as ChronicleHighlight

describe('labelCategory', () => {
  it('sorts the highlights into the categories of the chart', () => {
    expect(labelCategory(event(0, 'fief_founded'))).toBe('fief_founded')
    expect(labelCategory(event(0, 'hostage_captured'))).toBe('hostage')
    expect(labelCategory(event(0, 'marriage_dissolved'))).toBe('marriage')
    expect(labelCategory(event(0, 'fief_conquered'))).toBe('conquest')
    expect(labelCategory(event(0, 'troop_loss', { cause: 'slaughter' }))).toBe(
      'slaughter',
    )
    expect(labelCategory(event(0, 'troop_loss', { cause: 'famine' }))).toBeNull()
    expect(labelCategory(event(0, 'election', { election: 'pope' }))).toBe('pope')
    expect(
      labelCategory({ ...event(0, 'election', { election: 'pope' }), nobles: [] }),
    ).toBeNull()
    expect(labelCategory(event(0, 'dignity', { dignity: 'cardinal' }))).toBe('cardinal')
    expect(labelCategory(event(0, 'dignity', { dignity: 'witch' }))).toBe('dignity')
    expect(labelCategory(event(0, 'battle'))).toBeNull()
  })
})

describe('chartLabels', () => {
  const turns = [0, 1, 2].map((index) => turn(index, []))
  const highlights = [
    event(2, 'marriage', {}, ['P1', 'P2']),
    event(1, 'claim', { house: 'P2' }, ['P2']),
    event(1, 'calamity', { cardKind: 'plague' }, []),
    event(0, 'sacrifice' as ChronicleHighlight['kind']),
  ]

  it('keeps the categories of the metric, one label per highlight, in turn order', () => {
    const labels = chartLabels({ turns, highlights }, 'marriages')
    expect(labels.map((l) => [l.position, l.category, l.players])).toEqual([
      [1, 'claim', ['P2']],
      [2, 'marriage', ['P1', 'P2']],
    ])
    // The plague is a loss of troops: no label on the resources chart.
    expect(chartLabels({ turns, highlights }, 'resources')).toEqual([])
  })

  it('marks bad weather, bad harvest and taxes on the resources chart', () => {
    const labels = chartLabels(
      {
        turns,
        highlights: [
          event(0, 'calamity', { cardKind: 'bad_weather' }, ['P1']),
          event(1, 'calamity', { cardKind: 'famine' }, ['P2']),
          event(1, 'calamity', { cardKind: 'plague' }, ['P3']),
          event(2, 'tax', { house: 'P3', tax: 'tithe' }, ['P3']),
        ],
      },
      'resources',
    )
    expect(labels.map((l) => [l.position, l.category, l.players])).toEqual([
      [0, 'bad_weather', ['P1']],
      [1, 'bad_harvest', ['P2']],
      [2, 'tax', ['P3']],
    ])
    expect(METRIC_LABEL_CATEGORIES.resources).toEqual([
      'bad_weather',
      'bad_harvest',
      'tax',
    ])
  })

  it('shows the houses a calamity hit, each once', () => {
    const hit = [
      event(1, 'calamity', { cardKind: 'bad_weather' }, ['P2', 'P3', 'P2']),
      event(2, 'calamity', { cardKind: 'famine' }, []),
    ]
    const resources = chartLabels({ turns, highlights: hit }, 'resources')
    expect(resources.map((l) => l.players)).toEqual([['P2', 'P3'], []])
  })

  it('shows the captor then the victim of a hostage', () => {
    const labels = chartLabels(
      {
        turns,
        highlights: [
          event(1, 'hostage_captured', { house: 'P1', victim: 'P3' }, ['P1', 'P3']),
        ],
      },
      'score',
    )
    expect(labels[0].players).toEqual(['P1', 'P3'])
  })

  it('leaves out the hidden categories', () => {
    const labels = chartLabels({ turns, highlights }, 'marriages', new Set(['marriage']))
    expect(labels.map((l) => l.category)).toEqual(['claim'])
  })
})

describe('placeLabels', () => {
  const label = (position: number, name: string): ChartLabel => ({
    position,
    category: 'claim',
    players: ['P1'],
    highlight: { ...event(position, 'claim'), data: { name } },
  })
  const text = (l: ChartLabel) => String(l.highlight.data?.name)
  const width = (l: ChartLabel) => 20 + text(l).length * 5
  const x = (position: number) => 100 + position * 20
  const plot = { x: 0, y: 0, w: 400, h: 200 }
  const run = (labels: ChartLabel[], curves: Point[][] = [], area: Box = plot) =>
    placeLabels(labels, width, x, area, curves)
  const boxOf = (item: { start: number; end: number; top: number }): Box => ({
    x: item.start,
    y: item.top,
    w: item.end - item.start,
    h: 16,
  })
  const noOverlap = (items: Array<{ start: number; end: number; top: number }>) => {
    items.forEach((a, i) =>
      items.slice(i + 1).forEach((b) => {
        const one = boxOf(a)
        const two = boxOf(b)
        const apart =
          one.x + one.w <= two.x ||
          two.x + two.w <= one.x ||
          one.y + one.h <= two.y ||
          two.y + two.h <= one.y
        expect(apart).toBe(true)
      }),
    )
  }

  it('anchors a cartouche to its bar, on one side, inside the plot', () => {
    const { slots } = run([label(3, 'Aldric')])
    const [slot] = slots
    const bar = x(3)
    expect(slot.side === 'right' ? slot.start > bar : slot.end < bar).toBe(true)
    expect(slot.start).toBeGreaterThanOrEqual(plot.x)
    expect(slot.end).toBeLessThanOrEqual(plot.x + plot.w)
    expect(slot.top).toBeGreaterThanOrEqual(plot.y)
    expect(slot.top + 16).toBeLessThanOrEqual(plot.y + plot.h)
  })

  it('stacks the cartouches of one turn on the same side of its bar', () => {
    const { slots } = run([label(3, 'Aldric'), label(3, 'Beatrix')])
    expect(new Set(slots.map((slot) => slot.side)).size).toBe(1)
    expect(slots[1].top).toBeGreaterThan(slots[0].top)
    noOverlap(slots)
  })

  it('moves a cartouche off a curve to the free side of the bar', () => {
    // A flat curve crosses the right side of the bar at the top of the plot.
    const curve: Point[] = [
      [x(3), 8],
      [x(3) + 200, 8],
    ]
    const { slots } = run([label(3, 'Aldric')], [curve])
    const box = boxOf(slots[0])
    expect(curveOverlap([curve], box)).toBe(0)
    // Without the curve the cartouche takes the top of the right side.
    const free = run([label(3, 'Aldric')]).slots[0]
    expect(free.side).toBe('right')
    expect(free.top).toBe(0)
    expect(slots[0].side === 'left' || slots[0].top > 8).toBe(true)
  })

  it('picks the position that hides the least of several curves', () => {
    // The right of the bar is crossed by two curves, the left only at the top.
    const right: Point[][] = [
      [
        [x(3), 20],
        [x(3) + 150, 20],
      ],
      [
        [x(3), 100],
        [x(3) + 150, 100],
      ],
      [
        [x(3), 170],
        [x(3) + 150, 170],
      ],
    ]
    const left: Point[] = [
      [x(3) - 150, 8],
      [x(3), 8],
    ]
    const { slots } = run([label(3, 'Aldric'), label(3, 'Beatrix')], [...right, left])
    // The stack of two fits between two curves on the right (y 20..100) or
    // below the one on the left.
    const hidden = slots.reduce(
      (sum, slot) => sum + curveOverlap([...right, left], boxOf(slot)),
      0,
    )
    expect(hidden).toBe(0)
  })

  it('never lets cartouches overlap, on a long and crowded game', () => {
    const labels = Array.from({ length: 30 }, (_, position) =>
      ['Aldric', 'Beatrix', 'Corin', 'Dame Elise'].map((name) => label(position, name)),
    ).flat()
    const curves: Point[][] = [
      Array.from({ length: 30 }, (_, i): Point => [44 + i * 22, 100 + Math.sin(i) * 60]),
    ]
    const { slots, overflow } = placeLabels(
      labels,
      width,
      (position) => 44 + position * 22,
      { x: 44, y: 0, w: 640, h: 250 },
      curves,
    )
    expect(
      slots.length + overflow.reduce((sum, more) => sum + more.labels.length, 0),
    ).toBe(labels.length)
    noOverlap([...slots, ...overflow])
    for (const item of [...slots, ...overflow]) {
      expect(item.start).toBeGreaterThanOrEqual(44)
      expect(item.end).toBeLessThanOrEqual(684)
      expect(item.top).toBeGreaterThanOrEqual(0)
      expect(item.top + 16).toBeLessThanOrEqual(250)
    }
  })

  it('folds what exceeds three cartouches on a turn into a +N', () => {
    const { slots, overflow } = run(
      ['a', 'b', 'c', 'd', 'e'].map((name) => label(3, `Noble ${name}`)),
    )
    expect(slots).toHaveLength(3)
    expect(overflow).toHaveLength(1)
    expect(overflow[0].labels.map(text)).toEqual(['Noble d', 'Noble e'])
    noOverlap([...slots, ...overflow])
  })

  it('takes the other side of the bar, and the plot edge, when one side is short', () => {
    const near = placeLabels([label(0, 'A long name here')], width, () => 380, plot, [])
    expect(near.slots[0].side).toBe('left')
    expect(near.slots[0].end).toBeLessThanOrEqual(400)
    const edge = placeLabels([label(0, 'A long name here')], width, () => 10, plot, [])
    expect(edge.slots[0].start).toBeGreaterThanOrEqual(0)
  })

  it('cuts long texts', () => {
    expect(truncateLabel('short')).toBe('short')
    expect(truncateLabel('a very long noble name', 10)).toBe('a very lo…')
  })
})

describe('curveOverlap', () => {
  it('measures the length of a curve inside a box', () => {
    const box = { x: 10, y: 10, w: 20, h: 20 }
    expect(segmentLengthInBox([0, 20], [100, 20], box)).toBeCloseTo(20)
    expect(segmentLengthInBox([0, 0], [5, 5], box)).toBe(0)
    expect(segmentLengthInBox([20, 20], [25, 20], box)).toBeCloseTo(5)
    expect(
      curveOverlap(
        [
          [
            [0, 20],
            [40, 20],
          ],
        ],
        box,
      ),
    ).toBeCloseTo(20)
  })
})

describe('placeCrests', () => {
  const bounds = { min: 0, max: 200 }
  const apart = (placed: Array<{ center: number }>, size: number) => {
    const centers = placed.map((crest) => crest.center).sort((a, b) => a - b)
    centers.slice(1).forEach((center, i) => {
      expect(center - centers[i]).toBeGreaterThanOrEqual(size - 1e-9)
    })
  }

  it('leaves crests that do not collide at their curve end', () => {
    const placed = placeCrests(
      [
        { key: 'a', y: 30 },
        { key: 'b', y: 100 },
      ],
      18,
      bounds,
    )
    expect(placed.map((crest) => crest.center)).toEqual([30, 100])
  })

  it('stacks crests of coinciding curves in order, around their value', () => {
    const placed = placeCrests(
      [
        { key: 'a', y: 100 },
        { key: 'b', y: 100 },
        { key: 'c', y: 100 },
      ],
      18,
      bounds,
    )
    expect(placed.map((crest) => crest.key)).toEqual(['a', 'b', 'c'])
    expect(placed[0].center).toBeLessThan(placed[1].center)
    expect(placed[1].center).toBeLessThan(placed[2].center)
    apart(placed, 18)
    expect(placed[1].center).toBeCloseTo(100)
  })

  it('chains clusters and keeps the column inside the bounds', () => {
    const placed = placeCrests(
      [
        { key: 'a', y: 4 },
        { key: 'b', y: 10 },
        { key: 'c', y: 24 },
        { key: 'd', y: 196 },
        { key: 'e', y: 199 },
      ],
      18,
      bounds,
    )
    apart(placed, 18)
    for (const crest of placed) {
      expect(crest.center - 9).toBeGreaterThanOrEqual(-1e-9)
      expect(crest.center + 9).toBeLessThanOrEqual(200 + 1e-9)
    }
    expect(placed.find((crest) => crest.key === 'a')?.y).toBe(4)
  })
})

describe('splitByBands', () => {
  const line = (...values: number[]) => values.map((value, index) => ({ index, value }))

  it('cuts a series at the edges of the alliance bands, sharing the junctions', () => {
    // The band of turns 2..3 spans 1.5..3.5 on the axis.
    const runs = splitByBands(line(0, 10, 20, 30, 40, 50), [{ from: 2, to: 3 }])
    expect(runs.map((run) => run.allied)).toEqual([false, true, false])
    expect(runs[0].points.at(-1)).toEqual({ index: 1.5, value: 15 })
    expect(runs[1].points[0]).toEqual({ index: 1.5, value: 15 })
    expect(runs[1].points.at(-1)).toEqual({ index: 3.5, value: 35 })
    expect(runs[2].points[0]).toEqual({ index: 3.5, value: 35 })
    expect(runs[2].points.at(-1)).toEqual({ index: 5, value: 50 })
  })

  it('draws a one-turn alliance dotted over its band, and the rest solid', () => {
    const runs = splitByBands(line(0, 1, 2, 3), [{ from: 1, to: 1 }])
    expect(runs.map((run) => run.allied)).toEqual([false, true, false])
  })

  it('keeps one solid run without alliance', () => {
    expect(splitByBands(line(1, 2, 3), [])).toEqual([
      { allied: false, points: line(1, 2, 3) },
    ])
  })
})

describe('awardCitation', () => {
  const award = (value: number) =>
    ({
      kind: 'sword_of_honor',
      category: 'personage',
      laureate: { noble: 'ALA', player: 'P1' },
      value,
      turn: 0,
    }) as ChronicleAward
  const names = { house: () => 'House', noble: () => 'Noble', territory: () => 'Land' }
  const t = (key: string) => key

  it('uses the singular template for a single victory', () => {
    expect(awardCitation(t, award(1), header(0), names)).toBe(
      'chronicle.award.sword_of_honor.citation_one',
    )
    expect(awardCitation(t, award(2), header(0), names)).toBe(
      'chronicle.award.sword_of_honor.citation',
    )
  })

  it('uses the feminine template of a lady gallant and passes the extra values', () => {
    const gallant = {
      kind: 'gallant',
      category: 'personage',
      laureate: { noble: 'ALA', player: 'P1', sex: 'female' },
      value: 2,
      turn: 0,
    } as ChronicleAward
    expect(awardCitation(t, gallant, header(0), names)).toBe(
      'chronicle.award.gallant.citation_female',
    )
    const echo = (key: string, values?: Record<string, string | number>) =>
      `${key}:${values?.feat}`
    expect(awardCitation(echo, award(2), header(0), names, { feat: 'a victory' })).toBe(
      'chronicle.award.sword_of_honor.citation:a victory',
    )
  })
})

describe('turn ranges', () => {
  it('keeps a range inside the axis and wide enough', () => {
    expect(fullRange(10)).toEqual({ from: 0, to: 9 })
    expect(isFullRange({ from: 0, to: 9 }, 10)).toBe(true)
    expect(clampRange({ from: -4, to: 2 }, 10)).toEqual({ from: 0, to: 6 })
    expect(clampRange({ from: 8, to: 20 }, 10)).toEqual({ from: 0, to: 9 })
    expect(clampRange({ from: 8, to: 9 }, 10)).toEqual({ from: 7, to: 9 })
    expect(clampRange({ from: 4, to: 4 }, 10)).toEqual({ from: 4, to: 6 })
    expect(clampRange({ from: 0, to: 1 }, 2)).toEqual({ from: 0, to: 1 })
  })

  it('zooms around a focus turn and stays inside the axis', () => {
    const whole = fullRange(20)
    const zoomed = zoomRange(whole, 20, 0.5)
    expect(zoomed).toEqual({ from: 5, to: 14 })
    expect(zoomRange(whole, 20, 0.5, 0)).toEqual({ from: 0, to: 9 })
    expect(zoomRange(whole, 20, 0.5, 19)).toEqual({ from: 10, to: 19 })
    expect(zoomRange(zoomed, 20, 2)).toEqual({ from: 0, to: 19 })
    // A zoom always moves, however small the window.
    expect(zoomRange({ from: 5, to: 8 }, 20, 0.9)).toEqual({ from: 6, to: 8 })
    expect(zoomRange({ from: 5, to: 8 }, 20, 1.1)).toEqual({ from: 5, to: 9 })
  })

  it('pans without leaving the axis', () => {
    expect(panRange({ from: 5, to: 9 }, 20, 3)).toEqual({ from: 8, to: 12 })
    expect(panRange({ from: 5, to: 9 }, 20, -30)).toEqual({ from: 0, to: 4 })
    expect(panRange({ from: 5, to: 9 }, 20, 30)).toEqual({ from: 15, to: 19 })
  })

  it('maps an abscissa to a turn position', () => {
    expect(turnAtX(44, 44, 20, 10)).toBe(0)
    expect(turnAtX(95, 44, 20, 10)).toBe(3)
    expect(turnAtX(1000, 44, 20, 10)).toBe(9)
    expect(turnAtX(0, 44, 20, 10)).toBe(0)
  })

  it('restricts the turns, and so the alliance bands and labels, to the range', () => {
    const turns = [0, 1, 2, 3, 4].map((index) =>
      turn(index, index >= 1 && index <= 3 ? [['P1', 'P2']] : []),
    )
    const view = visibleChronicle(
      { turns, highlights: [event(0, 'claim'), event(2, 'claim'), event(4, 'claim')] },
      { from: 2, to: 4 },
    )
    expect(view.turns.map((item) => item.index)).toEqual([2, 3, 4])
    expect(view.highlights.map((item) => item.turn)).toEqual([2, 4])
    expect(allianceBands(view.turns)).toEqual([{ players: ['P1', 'P2'], from: 0, to: 1 }])
    expect(chartLabels(view, 'marriages').map((label) => label.position)).toEqual([0, 2])
  })
})
