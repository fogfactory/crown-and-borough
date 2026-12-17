import { describe, expect, it } from 'vitest'

import { allianceBands, boardAwards, groupHighlights, niceMax } from '@/lib/chronicle'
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
