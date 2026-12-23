import { normalizeOrdersText } from '@/lib/orders-sync'
import type { OrdersPreview, OrdersStatus } from '@/types'

/** One line of the winter balance: a grid, or the total of the sheet. */
export interface WinterBalanceRow {
  /** First node of the grid; absent on the total row. */
  grid?: string
  /** The grid of the player's capital. */
  capital?: boolean
  /** R spent by the lines absent from the saved sheet (drafted lines). */
  draftSpent: number
  /** R spent by the lines the server holds (sketch or sealed). */
  savedSpent: number
  given: number
  available: number
  /** Sheet lines this row's spending comes from, for the hover on the map. */
  lines: number[]
}

export interface WinterBalance {
  rows: WinterBalanceRow[]
  total: WinterBalanceRow
  /** The line numbers of the editor that the server sheet does not hold. */
  drafted: Set<number>
}

/** The line numbers of the editor whose text the server does not hold. */
export function draftedLines(draft: string, saved: string | undefined): Set<number> {
  const drafted = new Set<number>()
  if (saved === undefined) return drafted
  // Each saved line covers one line of the editor: a line typed twice when the
  // server holds it once has a drafted copy.
  const held = new Map<string, number>()
  for (const text of normalizeOrdersText(saved).split('\n')) {
    const line = text.trim()
    if (line !== '') held.set(line, (held.get(line) ?? 0) + 1)
  }
  draft.split('\n').forEach((text, index) => {
    const line = text.trim()
    if (line === '') return
    const left = held.get(line) ?? 0
    if (left > 0) held.set(line, left - 1)
    else drafted.add(index + 1)
  })
  return drafted
}

function makeRow(
  available: number,
  given = 0,
  grid?: string,
  capital?: boolean,
): WinterBalanceRow {
  return { grid, capital, draftSpent: 0, savedSpent: 0, given, available, lines: [] }
}

function addSpent(row: WinterBalanceRow, amount: number, drafted: boolean) {
  if (drafted) row.draftSpent += amount
  else row.savedSpent += amount
}

/**
 * The winter balance of the sheet: the spending of each grid that carries a
 * line and the total, split between the drafted lines and the saved ones.
 * Without `saved` (hotseat) nothing is a draft.
 */
export function winterBalance(
  preview: OrdersPreview | null | undefined,
  draft: string,
  saved: string | undefined,
): WinterBalance | null {
  const cost = preview?.winterCost
  if (!preview || !cost) return null
  const drafted = draftedLines(draft, saved)
  const total = makeRow(cost.available, cost.given)
  const rows: WinterBalanceRow[] = []
  if (cost.grids && cost.grids.length > 1) {
    for (const grid of cost.grids) {
      const row = makeRow(grid.available, grid.given, grid.nodes[0] ?? '', grid.capital)
      for (const line of grid.lines ?? []) {
        row.lines.push(line.line)
        total.lines.push(line.line)
        if (line.spent) {
          addSpent(row, line.spent, drafted.has(line.line))
          addSpent(total, line.spent, drafted.has(line.line))
        }
      }
      rows.push(row)
    }
  } else {
    for (const line of preview.winter) {
      if (line.status !== 'applied' || !line.cost) continue
      total.lines.push(line.line)
      if (line.type !== 'transfer') addSpent(total, line.cost, drafted.has(line.line))
    }
  }
  return { rows, total, drafted }
}

/**
 * The state a figure or a line is written in: a draft, a sketch (the server
 * holds the sheet without the seal) or sealed.
 */
export type SheetState = 'draft' | 'sketch' | 'sealed'

/** The state of a saved line: the sketch or the seal, by the server sheet's status. */
export function savedState(status: OrdersStatus | undefined): SheetState {
  return status === 'draft' ? 'sketch' : 'sealed'
}

/** The state of one line: a draft, else the state of the sheet the server holds. */
export function lineState(
  drafted: boolean,
  saved: string | undefined,
  status: OrdersStatus | undefined,
): SheetState {
  if (drafted) return 'draft'
  return saved === undefined ? 'sealed' : savedState(status)
}

/**
 * Splits items by the grid the engine says carries them (`gridOf`, an index in
 * `rows`), in the order of the rows, then the items no grid carries under a
 * null row. Without rows there is one group with a null row holding every
 * item. A grid with no item keeps its group.
 */
export function groupByGrid<T>(
  items: T[],
  rows: WinterBalanceRow[],
  gridOf: (item: T) => number | undefined,
): Array<{ row: WinterBalanceRow | null; items: T[] }> {
  if (rows.length === 0) return [{ row: null, items }]
  const groups = rows.map((row) => ({
    row: row as WinterBalanceRow | null,
    items: [] as T[],
  }))
  const rest: T[] = []
  for (const item of items) {
    const group = groups[gridOf(item) ?? -1]
    ;(group ? group.items : rest).push(item)
  }
  return rest.length > 0 ? [...groups, { row: null, items: rest }] : groups
}

/** Tailwind classes of a state: italic for a draft, bold italic for a sketch. */
export function stateClass(state: SheetState): string | undefined {
  if (state === 'draft') return 'italic'
  if (state === 'sketch') return 'font-bold italic'
  return undefined
}
