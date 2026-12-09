import type { EventMarks } from '@/lib/map-frame'
import type { OrdersPreview, WinterLinePreview } from '@/types'

/** What one stock gives to a line, and what is left of it. */
export interface PaymentSource {
  territory: string
  amount: number
  /** Stock left once this line, and the lines before it, are paid. */
  left: number
  /** What the stock holds at the end of the simulated winter (conservation included). */
  kept: number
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
}

/**
 * The payment of each winter line that spends or asks for a stock, from the
 * simulated winter: its debits in line order with what each stock has left, and
 * the stocks that could pay a line the engine refuses.
 */
export function winterPayments(
  lines: WinterLinePreview[],
  stocks: NonNullable<NonNullable<OrdersPreview['winterCost']>['stocks']> | undefined,
): LinePayment[] {
  const before = new Map(stocks?.map((stock) => [stock.territory, stock.before]))
  const after = new Map(stocks?.map((stock) => [stock.territory, stock.after]))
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
          kept: after.get(debit.territory) ?? 0,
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
    })
  }
  return payments
}

/**
 * What the map lights while a line is hovered: the cells of the grid that can
 * pay it and an arrow from each stock that pays it to the territory it aims at.
 */
export function mobilizableMarks(line: WinterLinePreview): EventMarks {
  const payers = line.payers ?? []
  const target = line.territory
  const territories = Array.from(new Set([...(line.grid ?? []), ...payers]))
  if (target && !territories.includes(target)) territories.push(target)
  return {
    territories,
    arrows: target
      ? payers
          .filter((payer) => payer !== target)
          .map((payer): [string, string] => [payer, target])
      : [],
  }
}
