import { addNobleHeader, hasChainContent } from '@/lib/order-text'
import type { PlayerId, StateData } from '@/types'

/** Request body shared by `POST .../orders` and `POST .../orders/preview`. */
export interface OrdersBody {
  chains: Array<{ noble: string; text: string }>
  winter: Array<{ lines: string }>
  special: Array<{ text: string }>
}

export interface OrdersDrafts {
  chainDrafts: Record<string, string>
  winterDraft: string
  specialDraft: string
}

/** Draft and 1-based line that a line of the winter sheet comes from. */
export interface WinterLineOrigin {
  draft: 'winter' | 'special'
  line: number
}

/**
 * The winter sheet sent for the drafts, one origin per line: the winter draft
 * then the special one (card discards share the sheet). There is no winter
 * sheet outside winter: the card orders travel with the special orders.
 */
export function winterSheet(
  state: StateData,
  { winterDraft, specialDraft }: Pick<OrdersDrafts, 'winterDraft' | 'specialDraft'>,
): { lines: string; origins: WinterLineOrigin[] } {
  if (state.season !== 'winter') return { lines: '', origins: [] }
  const parts: Array<[string, WinterLineOrigin['draft']]> = [
    [winterDraft, 'winter'],
    [specialDraft, 'special'],
  ]
  const kept = parts
    .filter(([text]) => text.trim() !== '')
    .flatMap(([text, draft]) =>
      text
        .split('\n')
        .map((line, index) => ({ text: line, origin: { draft, line: index + 1 } })),
    )
  return {
    lines: kept.map(({ text }) => text).join('\n'),
    origins: kept.map(({ origin }) => origin),
  }
}

/**
 * Builds the order submission of `player` from its drafts: one chain per
 * noble able to emit (with its header), the winter sheet in winter, where card
 * discards share the sheet, and the special orders (card orders of the noble
 * deck included) otherwise.
 */
export function buildOrdersBody(
  state: StateData,
  player: PlayerId,
  { chainDrafts, winterDraft, specialDraft }: OrdersDrafts,
): OrdersBody {
  const winterSeason = state.season === 'winter'
  const chains = winterSeason
    ? []
    : state.nobles
        .filter((noble) => noble.owner === player && noble.status !== 'dungeon')
        .map((noble) => ({
          noble: noble.code,
          text: addNobleHeader(noble.code, chainDrafts[noble.code] ?? ''),
        }))
        .filter((chain) => hasChainContent(chain.noble, chain.text))
  const winterLines = winterSheet(state, { winterDraft, specialDraft }).lines
  return {
    chains,
    winter: winterLines !== '' ? [{ lines: winterLines }] : [],
    special: !winterSeason && specialDraft.trim() !== '' ? [{ text: specialDraft }] : [],
  }
}

export function isEmptyOrdersBody(body: OrdersBody): boolean {
  return body.chains.length === 0 && body.winter.length === 0 && body.special.length === 0
}
