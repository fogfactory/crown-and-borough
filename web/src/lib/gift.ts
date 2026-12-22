import { draftLines } from '@/lib/winter-draft'
import type { Player, PlayerId, StateData } from '@/types'

/** Embassy tokens of a house; a state without the field counts none. */
export function embassyTokensOf(
  players: ReadonlyArray<Pick<Player, 'id' | 'embassyTokens'>>,
  id: PlayerId,
): number {
  return players.find((player) => player.id === id)?.embassyTokens ?? 0
}

/** Houses a card can be given to: every house but the giver's. */
export function giftTargets(
  players: ReadonlyArray<Pick<Player, 'id' | 'name'>>,
  giver: PlayerId,
): Array<Pick<Player, 'id' | 'name'>> {
  return players.filter((player) => player.id !== giver)
}

/** Number of `G KIND Pn` lines of the draft: a house sends one gift a turn. */
export function draftGiftCount(draft: string): number {
  return draftLines(draft).filter((line) => /^G\s+\S+\s+P\d+(\s|$)/.test(line)).length
}

/** Number of gift lines of the draft naming this card code. */
export function draftGiftsOfCard(draft: string, code: string): number {
  const gift = new RegExp(`^G\\s+${code.toUpperCase()}\\s+P\\d+(\\s|$)`)
  return draftLines(draft).filter((line) => gift.test(line)).length
}

/** Why the Give control is off, as a message key; undefined when a gift can be written. */
export function giftBlocker(
  state: Pick<StateData, 'players'>,
  player: PlayerId,
  draft: string,
): 'orders.giftNoToken' | 'orders.giftAlreadyOrdered' | 'orders.giftNoHouse' | undefined {
  if (embassyTokensOf(state.players, player) <= 0) return 'orders.giftNoToken'
  if (giftTargets(state.players, player).length === 0) return 'orders.giftNoHouse'
  if (draftGiftCount(draft) > 0) return 'orders.giftAlreadyOrdered'
  return undefined
}

/** Cards of the hand above the limit: what the next resolution discards at random. */
export function handOverflow(handSize: number, limit: number, discarding = 0): number {
  return Math.max(0, handSize - discarding - limit)
}
