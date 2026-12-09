import { describe, expect, it } from 'vitest'

import { mobilizableMarks, winterPayments } from '@/lib/winter-payment'
import type { WinterLinePreview } from '@/types'

const stocks = [
  { territory: 'FGR', before: 5, after: 1 },
  { territory: 'SVT', before: 6, after: 2 },
  { territory: 'BCH', before: 6, after: 3 },
]

describe('winterPayments', () => {
  it('lists the stocks that pay a line, with what each has left and keeps', () => {
    const lines: WinterLinePreview[] = [
      {
        line: 1,
        status: 'applied',
        territory: 'SVT',
        debits: [
          { territory: 'SVT', amount: 3 },
          { territory: 'FGR', amount: 4 },
        ],
        payers: ['SVT', 'FGR'],
      },
      {
        line: 2,
        status: 'applied',
        territory: 'SVT',
        debits: [{ territory: 'SVT', amount: 2 }],
      },
    ]
    expect(winterPayments(lines, stocks)).toEqual([
      {
        line: 1,
        sources: [
          { territory: 'SVT', amount: 3, left: 3, kept: 2 },
          { territory: 'FGR', amount: 4, left: 1, kept: 1 },
        ],
        mobilizable: [],
        reason: undefined,
      },
      {
        line: 2,
        sources: [{ territory: 'SVT', amount: 2, left: 1, kept: 2 }],
        mobilizable: [],
        reason: undefined,
      },
    ])
  })

  it('lists the stocks that could pay a refused line, and none outside the grids', () => {
    const refused: WinterLinePreview = {
      line: 3,
      status: 'rejected',
      territory: 'BCH',
      reason: 'target_outside_grids',
      payers: [],
    }
    expect(winterPayments([refused], stocks)).toEqual([
      { line: 3, sources: [], mobilizable: [], reason: 'target_outside_grids' },
    ])
    const short: WinterLinePreview = {
      line: 4,
      status: 'rejected',
      territory: 'SVT',
      reason: 'insufficient_resources',
      payers: ['SVT', 'FGR'],
    }
    expect(winterPayments([short], stocks)[0].mobilizable).toEqual([
      { territory: 'SVT', stock: 6 },
      { territory: 'FGR', stock: 5 },
    ])
  })

  it('lights the grid of a line and an arrow from each paying stock to its target', () => {
    const line: WinterLinePreview = {
      line: 1,
      status: 'applied',
      territory: 'SVT',
      payers: ['SVT', 'FGR'],
      grid: ['BLA', 'FGR', 'SVT'],
    }
    expect(mobilizableMarks(line)).toEqual({
      territories: ['BLA', 'FGR', 'SVT'],
      arrows: [['FGR', 'SVT']],
    })
  })
})
