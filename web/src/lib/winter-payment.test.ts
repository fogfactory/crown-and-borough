import { describe, expect, it } from 'vitest'

import { winterConservation, winterLineMarks, winterPayments } from '@/lib/winter-payment'
import type { WinterLinePreview, WinterStockStep } from '@/types'

const stock = (
  territory: string,
  before: number,
  rest: Partial<WinterStockStep> = {},
): WinterStockStep => ({
  territory,
  before,
  afterSheet: before,
  repatriated: 0,
  handout: 0,
  beforeConservation: before,
  after: Math.ceil(before / 2),
  ...rest,
})

const stocks = [stock('FGR', 5), stock('SVT', 6), stock('BCH', 6)]

describe('winterPayments', () => {
  it('lists the stocks that pay a line, with what each has left', () => {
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
          { territory: 'SVT', amount: 3, left: 3 },
          { territory: 'FGR', amount: 4, left: 1 },
        ],
        mobilizable: [],
        reason: undefined,
      },
      {
        line: 2,
        sources: [{ territory: 'SVT', amount: 2, left: 1 }],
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
})

describe('winterLineMarks', () => {
  it('asks the order overlay for the payment of a line, and lights no territory', () => {
    expect(winterLineMarks(2)).toEqual({ territories: [], winterLines: [2] })
  })
})

describe('winterConservation', () => {
  it('totals the stocks and explains a kept total above half of what is left', () => {
    // Three stocks of 1 R keep 1 R each: 3 R kept out of 3 R, though half of 3 is 1.5.
    const conservation = winterConservation(
      [stock('A', 1), stock('B', 1), stock('C', 1)],
      2,
    )
    expect(conservation).toMatchObject({
      beforeConservation: 3,
      kept: 3,
      half: 1.5,
      divisor: 2,
    })
  })

  it('has nothing to say without stocks or a divisor', () => {
    expect(winterConservation(undefined, 2)).toBeNull()
    expect(winterConservation([], 2)).toBeNull()
    expect(winterConservation([stock('A', 1)], undefined)).toBeNull()
  })
})
