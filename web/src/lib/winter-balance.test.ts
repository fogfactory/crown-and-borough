import { describe, expect, it } from 'vitest'

import {
  draftedLines,
  groupByGrid,
  lineState,
  savedState,
  stateClass,
  winterBalance,
  type WinterBalanceRow,
} from '@/lib/winter-balance'
import type { OrdersPreview } from '@/types'

describe('draftedLines', () => {
  it('marks the lines the server sheet does not hold', () => {
    expect([...draftedLines('C C SVT\nR T BCH\n\nR T BLA', 'C C SVT\nR T BCH')]).toEqual([
      4,
    ])
  })

  it('marks the extra copy of a line the server holds once', () => {
    expect([...draftedLines('R T BCH\nR T BCH\nR T BCH', 'R T BCH\nR T BCH')]).toEqual([
      3,
    ])
  })

  it('marks nothing without a saved sheet to compare with', () => {
    expect(draftedLines('C C SVT', undefined).size).toBe(0)
  })

  it('marks every line when nothing is saved', () => {
    expect([...draftedLines('C C SVT\nR T BCH', '')]).toEqual([1, 2])
  })
})

describe('winterBalance', () => {
  const preview = (grids?: NonNullable<OrdersPreview['winterCost']>['grids']) =>
    ({
      errors: [],
      chains: [],
      winter: [
        { line: 1, status: 'applied', type: 'build', cost: 4 },
        { line: 2, status: 'applied', type: 'transfer', cost: 3 },
        { line: 3, status: 'rejected', type: 'build', cost: 0 },
      ],
      winterCost: { spent: 4, given: 3, available: 20, conserved: 0, grids },
    }) as unknown as OrdersPreview

  it('is null without a dry run', () => {
    expect(winterBalance(null, '', '')).toBeNull()
  })

  it('splits a single-grid total from the lines costs, gifts apart', () => {
    const balance = winterBalance(preview(), 'C C SVT\nG X Y 3', 'G X Y 3')
    expect(balance?.rows).toEqual([])
    expect(balance?.total).toMatchObject({
      draftSpent: 4,
      savedSpent: 0,
      given: 3,
      available: 20,
      lines: [1, 2],
    })
  })

  it('reads each grid from its lines and sums the total', () => {
    const balance = winterBalance(
      preview([
        {
          root: 'LAX',
          nodes: ['LAX'],
          spent: 3,
          available: 12,
          lines: [{ line: 1, spent: 3 }],
        },
        {
          root: 'LHX',
          nodes: ['LHX'],
          spent: 1,
          available: 8,
          lines: [{ line: 2, spent: 1 }],
        },
        { root: 'BCH', nodes: ['BCH'], spent: 0, available: 5 },
      ]),
      'a\nb',
      'a',
    )
    expect(
      balance?.rows.map((row) => [row.grid, row.savedSpent, row.draftSpent]),
    ).toEqual([
      ['LAX', 3, 0],
      ['LHX', 0, 1],
      ['BCH', 0, 0],
    ])
    expect(balance?.total).toMatchObject({ savedSpent: 3, draftSpent: 1, lines: [1, 2] })
  })
})

describe('sheet state', () => {
  it('writes a sketch in bold italics, a draft in italics and a seal plainly', () => {
    expect(stateClass(savedState('draft'))).toBe('font-bold italic')
    expect(stateClass('draft')).toBe('italic')
    expect(stateClass(savedState('submitted'))).toBeUndefined()
  })
})

describe('groupByGrid', () => {
  const row = (grid: string): WinterBalanceRow => ({
    grid,
    draftSpent: 0,
    savedSpent: 0,
    given: 0,
    available: 0,
    lines: [],
  })
  const rows = [row('A'), row('B'), row('C')]

  it('keeps one group with no row when there are no grids', () => {
    expect(groupByGrid([1, 2], [], () => undefined)).toEqual([
      { row: null, items: [1, 2] },
    ])
  })

  it('groups by grid index, keeps empty grids and puts the others last', () => {
    const groups = groupByGrid(
      [{ id: 'x', grid: 1 }, { id: 'y' }, { id: 'z', grid: 1 }, { id: 'w', grid: 7 }],
      rows,
      (item) => item.grid,
    )
    expect(
      groups.map((group) => [group.row?.grid ?? null, group.items.map((i) => i.id)]),
    ).toEqual([
      ['A', []],
      ['B', ['x', 'z']],
      ['C', []],
      [null, ['y', 'w']],
    ])
  })
})

describe('lineState', () => {
  it('is a draft first, then sealed without a saved sheet, else the sheet state', () => {
    expect(lineState(true, 'x', 'submitted')).toBe('draft')
    expect(lineState(false, undefined, undefined)).toBe('sealed')
    expect(lineState(false, 'x', 'draft')).toBe('sketch')
    expect(lineState(false, 'x', 'submitted')).toBe('sealed')
  })
})
