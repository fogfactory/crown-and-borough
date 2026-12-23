import type { OrdersPreview, TroopCapStatus } from '@/types'

/**
 * Troops against the cap of the house (specs/plafond-troupes.md): at rest, then
 * after the drafted winter sheet, with the troops that would vanish.
 */
export function troopFigure(
  status: TroopCapStatus | undefined,
  after: { cap: number; total: number; vanish: number } | null | undefined,
) {
  if (after) return after
  if (!status) return null
  const marked = Object.values(status.marked ?? {}).reduce((sum, count) => sum + count, 0)
  return { ...status, vanish: marked }
}

/**
 * What the troop cap card shows: the preview of the drafted sheet, or, before
 * the preview answers (or when it fails), the state of the house at the opening
 * of winter.
 */
export function troopCardOf(
  status: TroopCapStatus | undefined,
  after: OrdersPreview['troopCap'] | null | undefined,
) {
  const source = after?.breakdown ? after : status
  const figure = troopFigure(status, after)
  if (!source?.breakdown || !figure) return null
  return {
    breakdown: source.breakdown,
    armies: source.armies ?? [],
    vanish: figure.vanish,
  }
}
