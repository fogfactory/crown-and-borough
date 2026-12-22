import { describe, expect, it } from 'vitest'

import {
  attackCardSuggester,
  buildCodeIndex,
  chainSuggester,
  sheetSuggester,
  SPECIAL_SLOTS,
  suggestCodes,
  typedAttacks,
  WINTER_SLOTS,
  wordAtCursor,
} from '@/lib/order-suggestions'
import type { StateData, Territory, WinterAids } from '@/types'

function territory(
  id: string,
  name: string,
  adjacencies: string[] = [],
  village = false,
): Territory {
  return {
    id,
    name,
    terrain: 'plain',
    village,
    points: [],
    borders: adjacencies.map((id) => ({ id, kind: 'none' as const })),
  }
}

const territories = [
  territory('RVE', 'Rochevent', ['ECP', 'RLG']),
  territory('ECP', 'Escarpelle', ['RVE']),
  territory('RLG', 'Rochelong', ['RVE'], true),
  territory('REV', 'Révelin'),
]

const army = (owner: string) => ({ owner, size: 1, chain: null })
const state = {
  territories: [
    {
      id: 'RVE',
      owner: 'P1',
      army: army('P1'),
      infrastructures: [{ type: 'castle', level: 1 }],
    },
    { id: 'ECP', owner: null, army: null, infrastructures: [] },
    { id: 'RLG', owner: 'P1', army: null, infrastructures: [] },
    {
      id: 'REV',
      owner: 'P2',
      army: army('P2'),
      infrastructures: [{ type: 'village', level: 1 }],
    },
  ],
  nobles: [
    { code: 'RAI', name: 'Rainaud', owner: 'P1' },
    { code: 'ROB', name: 'Robert', owner: 'P2' },
  ],
  revoltTargets: ['ECP'],
} as unknown as StateData

const index = buildCodeIndex({
  territories,
  state,
  player: 'P1',
  regions: [{ id: 'R1', seed: 'RLG', territories: ['RLG', 'RVE'] }],
  nobleCards: [
    { code: 'ALI', name: 'Aliénor', kind: 'noble' },
    { code: 'BAS', name: 'Bâtard', kind: 'dignity' },
  ],
  specialCards: [
    { code: 'BT', name: 'Beau temps' },
    { code: 'RE', name: 'Révolte' },
  ],
  calamities: [{ code: 'PE', name: 'Peste' }],
  aids: {
    excommunicable: [{ code: 'ROB' }],
    rituals: [
      { noble: 'RAI', dignity: 'witch', region: 'R1' },
      { noble: 'ROB', dignity: 'enchantress', region: 'R1' },
      { noble: 'ALI', dignity: 'astrologer', region: 'R1' },
    ],
  } as unknown as WinterAids,
})
const codes = (word: string, slot?: string[]) =>
  suggestCodes(index, word, slot).map((suggestion) => suggestion.code)
const chain = chainSuggester(index)
const chainCodes = (textBefore: string, word = '') =>
  chain(word, textBefore).map((suggestion) => suggestion.code)
const winter = sheetSuggester(index, WINTER_SLOTS)
const winterCodes = (textBefore: string, word = '') =>
  winter(word, textBefore).map((suggestion) => suggestion.code)
const special = sheetSuggester(index, SPECIAL_SLOTS)
const specialCodes = (textBefore: string, word = '') =>
  special(word, textBefore).map((suggestion) => suggestion.code)

describe('wordAtCursor', () => {
  it('finds the word the cursor ends, even empty, but not inside a word', () => {
    expect(wordAtCursor('RVE A EC', 8)).toEqual({ start: 6, end: 8, text: 'EC' })
    expect(wordAtCursor('RVE A ', 6)).toEqual({ start: 6, end: 6, text: '' })
    expect(wordAtCursor('RVE A ECP', 7)).toBeNull()
  })

  it('ignores comments', () => {
    expect(wordAtCursor('RVE A ECP # vers Ro', 19)).toBeNull()
    expect(wordAtCursor('# note\nRo', 9)).toEqual({ start: 7, end: 9, text: 'Ro' })
  })
})

describe('suggestCodes', () => {
  it('ranks the slot first, then own codes, then by code', () => {
    expect(codes('R')).toEqual(['RAI', 'RE', 'RLG', 'RVE', 'REV', 'ROB'])
    expect(codes('R', ['ROB'])[0]).toBe('ROB')
  })

  it('matches names, accents aside', () => {
    expect(codes('reve')).toEqual(['REV'])
    expect(codes('rain')).toEqual(['RAI'])
  })

  it('lists the slot alone for an empty word, and nothing without one', () => {
    expect(codes('', ['ECP', 'RVE'])).toEqual(['ECP', 'RVE'])
    expect(codes('')).toEqual([])
  })

  it('offers nothing for a whole code', () => {
    expect(codes('ecp')).toEqual([])
    expect(codes('bt', ['BT'])).toEqual([])
  })
})

describe('chain suggestions', () => {
  it('opens a chain on the armies, the player first', () => {
    expect(chainCodes('')).toEqual(['RVE'])
    expect(chainCodes('RAI\n')).toEqual(['RVE'])
    expect(chainCodes('P ')).toEqual(['RVE'])
  })

  it('offers the neighbours after a move and the position or a neighbour in a maneuver', () => {
    expect(chainCodes('RVE A ')).toEqual(['ECP', 'RLG'])
    expect(chainCodes('RVE M ')).toEqual(['RVE', 'ECP', 'RLG'])
    expect(chainCodes('RVE S RLG - ')).toEqual([])
  })

  it('offers each order the neighbours it can cross: only M crosses a lake', () => {
    const kinds = ['none', 'marsh', 'lake', 'mountains'] as const
    const mixed = buildCodeIndex({
      territories: [
        {
          ...territory('RVE', 'Rochevent'),
          borders: [
            { id: 'PLA', kind: kinds[0] },
            { id: 'MAR', kind: kinds[1] },
            { id: 'LAC', kind: kinds[2] },
            { id: 'MON', kind: kinds[3] },
          ],
        },
        territory('PLA', 'Plaine', ['FAR']),
        territory('MAR', 'Marais', ['FAR']),
        territory('FAR', 'Lointain', ['PLA', 'MAR']),
        territory('LAC', 'Lac'),
        territory('MON', 'Monts'),
      ],
      state,
      player: 'P1',
      regions: [],
      nobleCards: [],
      specialCards: [],
      calamities: [],
      aids: { excommunicable: [], rituals: [] } as unknown as WinterAids,
    })
    const suggest = (textBefore: string) =>
      chainSuggester(mixed)('', textBefore).map((suggestion) => suggestion.code)
    expect(suggest('RVE A ')).toEqual(['PLA'])
    // A support: the army on a support neighbour, or one two steps away that
    // attacks a support neighbour.
    expect(suggest('RVE S ')).toEqual(['PLA', 'MAR', 'FAR'])
    // Then the territory `XXX` supports into and `YYY` attacks.
    expect(suggest('RVE S FAR - ')).toEqual(['PLA', 'MAR'])
    expect(suggest('RVE S PLA - ')).toEqual([])
    expect(suggest('RVE M ')).toEqual(['RVE', 'PLA', 'MAR', 'LAC'])
    // The head of a line is always an army of the player.
    expect(suggest('(RVE S PLA)\n')).toEqual(['RVE'])
  })

  it('follows the army along the chain', () => {
    expect(chainCodes('RVE A ECP\n')).toEqual(['ECP', 'RVE'])
    expect(chainCodes('(RVE S ECP)\n')).toEqual(['RVE'])
  })

  it('follows the army to the last destination of a maneuver', () => {
    expect(chainCodes('RVE M ECP RLG\n')).toEqual(['RLG', 'RVE'])
    expect(chainCodes('RVE M RLG* ECP\n')).toEqual(['ECP', 'RVE'])
  })

  it('expects no code at the verb', () => {
    expect(chainCodes('RVE ')).toEqual([])
  })
})

describe('winter suggestions', () => {
  it('reads the places of each winter order', () => {
    expect(winterCodes('R N ')).toEqual(['ALI'])
    expect(winterCodes('R N ALI ')).toEqual(['RVE', 'RLG'])
    expect(winterCodes('C M ')).toEqual(['RVE', 'RLG'])
    expect(winterCodes('O N ')).toEqual(['ROB'])
    expect(winterCodes('D N ROB ')).toEqual(['BAS'])
    // The special orders take the same card orders outside winter.
    expect(specialCodes('R N ')).toEqual(['ALI'])
    expect(specialCodes('R N ALI ')).toEqual(['RVE', 'RLG'])
    expect(specialCodes('D N ROB ')).toEqual(['BAS'])
    expect(winterCodes('G RVE ')).toEqual(['REV'])
    expect(winterCodes('H N RAI ')).toEqual(['REV'])
  })

  it('offers the Éon card after a recruit only when a lady card is in hand', () => {
    const eonCard = {
      code: 'EON',
      name: "D'Éon",
      kind: 'dignity' as const,
      dignity: 'd_eon' as const,
    }
    const suggest = (nobleCards: Parameters<typeof buildCodeIndex>[0]['nobleCards']) =>
      sheetSuggester(
        buildCodeIndex({ territories, state, player: 'P1', nobleCards }),
        WINTER_SLOTS,
      )
    const lady = {
      code: 'ALI',
      name: 'Aliénor',
      kind: 'noble' as const,
      sex: 'female' as const,
    }
    const knight = {
      code: 'ROL',
      name: 'Roland',
      kind: 'noble' as const,
      sex: 'male' as const,
    }
    const after = (
      nobleCards: Parameters<typeof buildCodeIndex>[0]['nobleCards'],
      text: string,
    ) => suggest(nobleCards)('', text).map((suggestion) => suggestion.code)
    expect(after([lady, eonCard], 'R N ALI RVE ')).toEqual(['EON'])
    expect(after([knight, eonCard], 'R N ROL RVE ')).toEqual([])
    expect(after([lady], 'R N ALI RVE ')).toEqual([])
    // The Éon card is no dignity card of a `D N` order.
    expect(after([lady, eonCard], 'D N RAI ')).toEqual([])
  })

  it('reads the title orders in the winter aids', () => {
    expect(winterCodes('X E ')).toEqual(['ROB'])
    expect(winterCodes('D S ')).toEqual(['RAI'])
    expect(winterCodes('D E ')).toEqual(['ROB'])
    expect(winterCodes('D A ')).toEqual(['ALI'])
    expect(winterCodes('D S RAI ')).toEqual(['PE'])
    expect(winterCodes('D S RAI ', 'PE')).toEqual([])
  })

  it('repeats the territories of a new fief and offers neighbours to annex', () => {
    expect(winterCodes('T F RAI RVE RLG ')).toEqual(['RVE', 'RLG'])
    expect(winterCodes('T X RAI RVE ')).toEqual(['ECP', 'RLG'])
  })
})

describe('special card suggestions', () => {
  it('offers the cards of the hand, then the target of each card', () => {
    expect(specialCodes('P ')).toEqual(['BT', 'RE'])
    expect(specialCodes('P BT ')).toEqual(['RLG'])
    expect(specialCodes('P RE ')).toEqual(['ECP'])
    expect(specialCodes('P AS RAI ')).toEqual(['ROB'])
  })

  it('offers only the cells holding an army, own or not, for a reinforcement', () => {
    expect(specialCodes('P RF ')).toEqual(['RVE', 'REV'])
  })
})

describe('attack card suggestions', () => {
  const attacks = typedAttacks(['rve a rlg\nRVE S RLG # note\n\nRLG A RVE', 'RVE A RLG'])
  const name = (id: string) => territories.find((item) => item.id === id)?.name ?? id
  const withAttacks = attackCardSuggester(special, attacks, name)
  const codesOf = (textBefore: string, word = '') =>
    withAttacks(word, textBefore).map((suggestion) => suggestion.code)

  it('reads the attacks of the typed chains once each, any house', () => {
    expect(attacks).toEqual([
      { origin: 'RVE', target: 'RLG' },
      { origin: 'RLG', target: 'RVE' },
    ])
  })

  it('offers the attacks as whole pairs first after a slaughter, an ambush or a tunnel', () => {
    expect(codesOf('P BO ').slice(0, 2)).toEqual(['RVE RLG', 'RLG RVE'])
    expect(codesOf('P EM ').slice(0, 2)).toEqual(['RVE RLG', 'RLG RVE'])
    expect(codesOf('P SO ').slice(0, 2)).toEqual(['RVE - RLG', 'RLG - RVE'])
    expect(withAttacks('', 'P BO ')[0]).toMatchObject({ kind: 'territory' })
    // The territories of the card follow the pairs.
    expect(codesOf('P BO ').length).toBeGreaterThan(2)
  })

  it('filters the pairs by the origin typed, even a whole code', () => {
    expect(codesOf('P BO ', 'RL').slice(0, 1)).toEqual(['RLG RVE'])
    expect(codesOf('P BO ', 'RVE')[0]).toBe('RVE RLG')
  })

  it('leaves the other cards, places and chain lines alone', () => {
    expect(codesOf('P BO RVE ')).toEqual(specialCodes('P BO RVE '))
    expect(codesOf('P BT ')).toEqual(specialCodes('P BT '))
    expect(codesOf('P ')).toEqual(specialCodes('P '))
    expect(codesOf('P BO RVE RLG\nP EM ').slice(0, 1)).toEqual(['RVE RLG'])
  })
})

describe('card gift suggestions (G KIND Pn)', () => {
  const houses = [
    { id: 'P1', name: 'Aldwin' },
    { id: 'P2', name: 'Bretagne' },
    { id: 'P3', name: 'Corvin' },
  ]
  const index = buildCodeIndex({
    territories,
    state,
    player: 'P1',
    houses,
    specialCards: [{ code: 'BT', name: 'Beau temps' }],
  })
  const suggest = sheetSuggester(index, SPECIAL_SLOTS)

  it('offers the cards of the hand first', () => {
    expect(suggest('', 'G ').map((s) => s.code)).toEqual(['BT'])
  })

  it('then lists the other houses with their ids, never the giver', () => {
    const offered = suggest('', 'G BT ')
    expect(offered.map((s) => s.code)).toEqual(['P2', 'P3'])
    expect(offered[0]).toMatchObject({ name: 'Bretagne', kind: 'house' })
  })

  it('completes a house by id or by name', () => {
    expect(suggest('P', 'G BT ').map((s) => s.code)).toEqual(['P2', 'P3'])
    expect(suggest('cor', 'G BT ').map((s) => s.code)).toEqual(['P3'])
  })

  it('offers nothing once the house is written', () => {
    expect(suggest('', 'G BT P2 ')).toEqual([])
  })

  it('does not offer house ids where no house is expected', () => {
    expect(chainSuggester(index)('P', '').map((s) => s.code)).not.toContain('P2')
    expect(suggest('P', 'D C ').map((s) => s.code)).not.toContain('P2')
  })
})
