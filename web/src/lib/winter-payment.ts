import type { EventMarks } from '@/lib/map-frame'
import type { WinterLinePreview, WinterStockStep } from '@/types'

/** What one stock gives to a line, and what is left of it. */
export interface PaymentSource {
  territory: string
  amount: number
  /** Stock left once this line, and the lines before it, are paid. */
  left: number
}

/** How a line of the winter sheet is paid, for the detail under the sheet. */
export interface LinePayment {
  line: number
  /** The stocks that pay it, nearest first; empty when the line pays nothing. */
  sources: PaymentSource[]
  /** When the line is not paid: the stocks that could have paid it, with what they hold. */
  mobilizable: Array<{ territory: string; stock: number }>
  /** Engine reason of a refused line. */
  reason?: string
  /** Index in `winterCost.grids` of the grid that pays the line. */
  grid?: number
}

/**
 * The payment of each winter line that spends or asks for a stock, from the
 * simulated winter: its debits in line order with what each stock has left, and
 * the stocks that could pay a line the engine refuses.
 */
export function winterPayments(
  lines: WinterLinePreview[],
  stocks: WinterStockStep[] | undefined,
): LinePayment[] {
  const before = new Map(stocks?.map((stock) => [stock.territory, stock.before]))
  const left = new Map(before)
  const payments: LinePayment[] = []
  for (const line of [...lines].sort((a, b) => a.line - b.line)) {
    const debits = line.status === 'applied' ? (line.debits ?? []) : []
    const sources = debits
      .filter((debit) => debit.amount > 0)
      .map((debit) => {
        const remaining = Math.max(0, (left.get(debit.territory) ?? 0) - debit.amount)
        left.set(debit.territory, remaining)
        return {
          territory: debit.territory,
          amount: debit.amount,
          left: remaining,
        }
      })
    const refused =
      line.status === 'rejected' &&
      line.reason !== undefined &&
      (line.payers !== undefined || line.reason === 'target_outside_grids')
    if (sources.length === 0 && !refused) continue
    payments.push({
      line: line.line,
      sources,
      mobilizable: refused
        ? (line.payers ?? []).map((territory) => ({
            territory,
            stock: before.get(territory) ?? 0,
          }))
        : [],
      reason: refused ? line.reason : undefined,
      grid: line.grid,
    })
  }
  return payments
}

/** What hovering a payment line asks of the map: the order overlay draws that line's payment. */
export function winterLineMarks(line: number): EventMarks {
  return winterLinesMarks([line])
}

/** What hovering a group of lines (a grid) asks of the map: the payment of each. */
export function winterLinesMarks(lines: number[]): EventMarks {
  return { territories: [], winterLines: lines }
}

/** The whole end of the winter: the stocks and the totals that explain the sum. */
export interface Conservation {
  rows: WinterStockStep[]
  divisor: number
  /** Sum of what the conservation divides, and of what it keeps. */
  beforeConservation: number
  kept: number
  /** The former divided by the divisor, without rounding. */
  half: number
}

/**
 * The stocks the end of the winter touches, with their totals: the sum kept can
 * exceed half of what is left because every stock rounds up to the next unit
 * and every node keeps at least 1 R.
 */
export function winterConservation(
  stocks: WinterStockStep[] | undefined,
  divisor: number | undefined,
): Conservation | null {
  if (!stocks || stocks.length === 0 || !divisor) return null
  const beforeConservation = stocks.reduce(
    (sum, stock) => sum + stock.beforeConservation,
    0,
  )
  const kept = stocks.reduce((sum, stock) => sum + stock.after, 0)
  return {
    rows: stocks,
    divisor,
    beforeConservation,
    kept,
    half: beforeConservation / divisor,
  }
}
