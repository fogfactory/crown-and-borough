import { describe, expect, it } from 'vitest'

import {
  draftGiftCount,
  embassyTokensOf,
  giftBlocker,
  giftTargets,
  handOverflow,
  parseGiftLine,
} from '@/lib/gift'

const players = [
  { id: 'P1', name: 'One', color: '#a84632', embassyTokens: 1 },
  { id: 'P2', name: 'Two', color: '#2f6f8f', embassyTokens: 0 },
]

describe('card gifts', () => {
  it('reads the public embassy tokens of a house', () => {
    expect(embassyTokensOf(players, 'P1')).toBe(1)
    expect(embassyTokensOf(players, 'P2')).toBe(0)
    expect(embassyTokensOf(players, 'P9')).toBe(0)
  })

  it('targets every house but the giver', () => {
    expect(giftTargets(players, 'P1').map((player) => player.id)).toEqual(['P2'])
  })

  it('counts the gift lines of a draft, comments aside', () => {
    expect(draftGiftCount('G BT P2 # give\nD C RA\n# G BT P2\n')).toBe(1)
    expect(draftGiftCount('G BT\n')).toBe(0)
  })

  it('parses a gift line', () => {
    expect(parseGiftLine('G BT P2')).toEqual({ code: 'BT', house: 'P2' })
    expect(parseGiftLine('G BT')).toBeNull()
    expect(parseGiftLine('D C BT')).toBeNull()
  })

  it('tells why a gift cannot be written', () => {
    expect(giftBlocker({ players }, 'P2', 0)).toBe('orders.giftNoToken')
    expect(giftBlocker({ players }, 'P1', 1)).toBe('orders.giftAlreadyOrdered')
    expect(giftBlocker({ players: [players[0]] }, 'P1', 0)).toBe('orders.giftNoHouse')
    expect(giftBlocker({ players }, 'P1', 0)).toBeUndefined()
  })

  it('counts the cards above the hand limit once the discards are carried out', () => {
    expect(handOverflow(5, 3)).toBe(2)
    expect(handOverflow(5, 3, 1)).toBe(1)
    expect(handOverflow(3, 3)).toBe(0)
    expect(handOverflow(2, 3, 1)).toBe(0)
  })
})
