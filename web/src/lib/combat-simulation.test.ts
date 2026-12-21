import { describe, expect, it } from 'vitest'

import {
  combatReportEmpty,
  addHypotheticalCards,
  combatSimulationAvailable,
  emptyHypothesisRow,
  hypothesesRequest,
  knownOrdersText,
  parseChainsText,
  placeSimulationNotes,
  simulationZone,
  specialRequest,
} from '@/lib/combat-simulation'
import type { MapData, StateData, TurnReport } from '@/types'

const map = {
  territories: [
    {
      id: 'ROS',
      borders: [
        { id: 'BRU', kind: 'none' },
        { id: 'CHA', kind: 'none' },
      ],
    },
    { id: 'BRU', borders: [{ id: 'ROS', kind: 'none' }] },
    { id: 'CHA', borders: [{ id: 'ROS', kind: 'none' }] },
  ],
} as unknown as MapData

const state = {
  turn: 3,
  season: 'summer',
  phase: 'regular',
  players: [{ id: 'P1' }, { id: 'P2' }],
  nobles: [
    { code: 'JEA', owner: 'P1', location: 'ROS' },
    { code: 'MAR', owner: 'P1', location: 'CHA' },
    { code: 'GUY', owner: 'P2', location: 'BRU' },
  ],
  territories: [
    { id: 'ROS', owner: 'P1', army: { owner: 'P1', size: 3, chain: null } },
    {
      id: 'BRU',
      owner: 'P2',
      army: {
        owner: 'P2',
        size: 2,
        chain: {
          visibility: 'known',
          noble: 'GUY',
          currentIndex: 1,
          orders: [
            { type: 'attack', position: 'BRU', targets: ['CHA'], liaison: 'single' },
            { type: 'attack', position: 'BRU', targets: ['ROS'], liaison: 'single' },
          ],
        },
      },
    },
    { id: 'CHA', owner: null, army: null },
  ],
} as unknown as StateData

describe('combatSimulationAvailable', () => {
  const ok = { gameOver: false, player: 'P1', spectator: false }

  it('is offered in a regular season to a house', () => {
    expect(combatSimulationAvailable(state, ok)).toBe(true)
  })

  it('is hidden when the game is over, in winter or candidacy, and to a bare observer', () => {
    expect(combatSimulationAvailable(state, { ...ok, gameOver: true })).toBe(false)
    expect(combatSimulationAvailable({ ...state, finished: true }, ok)).toBe(false)
    expect(combatSimulationAvailable({ ...state, phase: 'winter' }, ok)).toBe(false)
    expect(combatSimulationAvailable({ ...state, phase: 'candidacy' }, ok)).toBe(false)
    expect(combatSimulationAvailable({ ...state, season: 'winter' }, ok)).toBe(false)
    expect(combatSimulationAvailable(state, { ...ok, spectator: true })).toBe(false)
    expect(combatSimulationAvailable(state, { ...ok, player: null })).toBe(false)
    expect(combatSimulationAvailable(null, ok)).toBe(false)
  })
})

describe('simulationZone', () => {
  it('lists the territory then its neighbours', () => {
    expect(simulationZone(map, 'ROS')).toEqual(['ROS', 'BRU', 'CHA'])
    expect(simulationZone(map, 'BRU')).toEqual(['BRU', 'ROS'])
  })
})

describe('knownOrdersText', () => {
  const known = {
    state,
    chainDrafts: {} as Record<string, string>,
    submission: null,
    player: 'P1',
  }

  it('loads the drafts of the viewer that involve the territory', () => {
    const text = knownOrdersText(
      { ...known, chainDrafts: { JEA: 'ROS A BRU', MAR: 'CHA M CHA' } },
      'BRU',
    )
    // MAR's draft does not involve BRU; JEA's does. GUY's known chain is loaded too.
    expect(text).toBe('JEA\nROS A BRU\n\nGUY\nBRU A ROS')
  })

  it('falls back on the submitted chain and drops the header', () => {
    const text = knownOrdersText(
      {
        ...known,
        submission: {
          turn: 3,
          season: 'summer',
          status: 'pending',
          chains: [{ noble: 'JEA', text: 'JEA\nROS A BRU' }],
        },
      },
      'ROS',
    )
    expect(text.startsWith('JEA\nROS A BRU')).toBe(true)
  })

  it('lets an emptied draft hide the submitted chain', () => {
    const text = knownOrdersText(
      {
        ...known,
        chainDrafts: { JEA: '  ' },
        submission: {
          turn: 3,
          season: 'summer',
          status: 'pending',
          chains: [{ noble: 'JEA', text: 'JEA\nROS A BRU' }],
        },
      },
      'ROS',
    )
    expect(text).not.toContain('JEA')
  })

  it('does not load a chain that is hidden or that only passes elsewhere', () => {
    const hidden = {
      ...state,
      territories: state.territories.map((territory) =>
        territory.id === 'BRU' && territory.army?.chain
          ? {
              ...territory,
              army: {
                ...territory.army,
                chain: { ...territory.army.chain, visibility: 'hidden' as const },
              },
            }
          : territory,
      ),
    }
    expect(knownOrdersText({ ...known, state: hidden }, 'ROS')).toBe('')
  })
})

describe('parseChainsText', () => {
  it('splits the text on noble codes and keeps the header lines', () => {
    const parsed = parseChainsText(state, 'jea # lord\nROS A BRU\n\nGUY\nBRU A ROS\n')
    expect(parsed.strays).toEqual([])
    expect(parsed.chains).toEqual([
      {
        noble: 'JEA',
        player: 'P1',
        startLine: 1,
        lineNumbers: [1, 2, 3],
        text: 'JEA\nROS A BRU',
      },
      {
        noble: 'GUY',
        player: 'P2',
        startLine: 4,
        lineNumbers: [4, 5, 6],
        text: 'GUY\nBRU A ROS',
      },
    ])
  })

  it('infers the noble of a header-less chain from its origin territory', () => {
    const parsed = parseChainsText(state, 'ROS A BRU 1\nBRU A CHA', 'P1')
    expect(parsed.strays).toEqual([])
    expect(parsed.chains).toEqual([
      {
        noble: 'JEA',
        player: 'P1',
        startLine: 1,
        lineNumbers: [1, 1, 2],
        text: 'JEA\nROS A BRU 1\nBRU A CHA',
      },
    ])
  })

  it('starts a chain at each origin that holds a noble not yet used', () => {
    const parsed = parseChainsText(state, 'ROS A BRU\n\nCHA A ROS\nROS A CHA', 'P1')
    // CHA holds MAR: her chain opens; ROS holds JEA, already used: it continues.
    expect(
      parsed.chains.map((chain) => [chain.noble, chain.player, chain.startLine]),
    ).toEqual([
      ['JEA', 'P1', 1],
      ['MAR', 'P1', 3],
    ])
    expect(parsed.chains[1].text).toBe('MAR\nCHA A ROS\nROS A CHA')
  })

  it('goes on with the chain from a territory it already mentions', () => {
    // GUY (P2) stands on BRU, the target of the attack: BRU A CHA is JEA's.
    const parsed = parseChainsText(state, 'ROS A BRU 1\nBRU A CHA', 'P1')
    expect(parsed.chains).toHaveLength(1)
    expect(parsed.chains[0].lineNumbers).toEqual([1, 1, 2])
  })

  it("prefers the viewer's noble when several stand on the origin", () => {
    const crowded = {
      ...state,
      nobles: [
        { code: 'GUY', owner: 'P2', location: 'ROS' },
        { code: 'JEA', owner: 'P1', location: 'ROS' },
      ],
    } as unknown as StateData
    expect(parseChainsText(crowded, 'ROS A BRU', 'P1').chains[0].noble).toBe('JEA')
    expect(parseChainsText(crowded, 'ROS A BRU', 'P2').chains[0].noble).toBe('GUY')
  })

  it('keeps the lines under a typed header in its chain', () => {
    const parsed = parseChainsText(state, 'JEA\nROS A BRU\nBRU A CHA\nCHA A ROS', 'P1')
    expect(parsed.chains).toHaveLength(1)
    expect(parsed.chains[0].text).toBe('JEA\nROS A BRU\nBRU A CHA\nCHA A ROS')
  })

  it('reports the orders that start where no noble stands, and those without origin', () => {
    const parsed = parseChainsText(state, '# note\nXXX A BRU\nnonsense\nJEA\nROS A CHA')
    expect(parsed.strays).toEqual([
      { line: 2, reason: 'noHeader' },
      { line: 3, reason: 'noHeader' },
    ])
    expect(parsed.chains).toHaveLength(1)
    const lonely = parseChainsText(
      {
        ...state,
        territories: [...state.territories, { id: 'XXX' }],
      } as unknown as StateData,
      'XXX A BRU',
    )
    expect(lonely.strays).toEqual([{ line: 1, reason: 'noNoble' }])
  })
})

describe('placeSimulationNotes', () => {
  it('puts a chain line on the line of the text, the header being line 1', () => {
    const { chains } = parseChainsText(
      state,
      'JEA\nROS A BRU\n\nGUY\nBRU A ROS\nBRU A XXX',
    )
    const notes = placeSimulationNotes(chains, {
      errors: [
        {
          noble: 'GUY',
          line: 3,
          source: 'chain',
          code: 'bad',
          message: 'unknown territory',
        },
        { source: 'chain', code: 'other', message: 'general' },
      ],
      warnings: [
        {
          noble: 'JEA',
          line: 2,
          source: 'chain',
          code: 'w',
          message: 'maybe',
          level: 'warning',
        },
      ],
    })
    expect(notes.errors).toEqual([
      { line: 6, message: 'unknown territory', level: undefined },
      { message: 'general', level: undefined },
    ])
    expect(notes.warnings).toEqual([{ line: 2, message: 'maybe', level: 'warning' }])
  })

  it('offsets the lines of a chain whose header is virtual', () => {
    const { chains } = parseChainsText(state, '# note\nROS A BRU\n\nROS A XXX', 'P1')
    const notes = placeSimulationNotes(chains, {
      errors: [
        { noble: 'JEA', line: 1, source: 'chain', code: 'a', message: 'header' },
        { noble: 'JEA', line: 2, source: 'chain', code: 'b', message: 'first' },
        { noble: 'JEA', line: 4, source: 'chain', code: 'c', message: 'last' },
      ],
      warnings: [],
    })
    expect(notes.errors.map((error) => error.line)).toEqual([2, 2, 4])
  })
})

describe('combatReportEmpty', () => {
  it('is true for a report stripped of everything', () => {
    expect(
      combatReportEmpty({
        header: { turn: 3 },
        combats: [],
        orders: [],
        movements: [],
        moves: [],
        nobles: [],
        seasonEffects: [],
        cards: [],
      } as unknown as TurnReport),
    ).toBe(true)
  })

  it('is false once a combat part is left', () => {
    expect(
      combatReportEmpty({ combats: [{ territory: 'BRU' }] } as unknown as TurnReport),
    ).toBe(false)
  })
})

describe('hypothesesRequest', () => {
  it('sends the filled rows only, with signed integers and uppercased codes', () => {
    const rows = [
      { ...emptyHypothesisRow('ROS'), troops: '-2', addNobles: 'abc, def', attack: '+1' },
      emptyHypothesisRow('BRU'),
      { ...emptyHypothesisRow('CHA'), owner: 'P2', support: 'x', removeNobles: 'ghi' },
    ]
    expect(hypothesesRequest(rows)).toEqual([
      {
        territory: 'ROS',
        nobles: { add: ['ABC', 'DEF'], remove: [] },
        troops: -2,
        attackModifier: 1,
      },
      { territory: 'CHA', owner: 'P2', nobles: { add: [], remove: ['GHI'] } },
    ])
  })
})

describe('card hypotheses', () => {
  it('merges the entries of a house and a kind, up to 8', () => {
    let cards = addHypotheticalCards([], { player: 'P1', kind: 'slaughter', count: 2 })
    cards = addHypotheticalCards(cards, { player: 'P2', kind: 'slaughter', count: 1 })
    cards = addHypotheticalCards(cards, { player: 'P1', kind: 'slaughter', count: 9 })
    expect(cards).toEqual([
      { player: 'P1', kind: 'slaughter', count: 8 },
      { player: 'P2', kind: 'slaughter', count: 1 },
    ])
    expect(addHypotheticalCards(cards, { player: 'P1', kind: 'tunnel', count: 0 })).toBe(
      cards,
    )
  })

  it('sends the special texts of the houses that wrote something', () => {
    expect(
      specialRequest({ P1: 'P BO BLA FGR\n\n', P2: '  ', P3: 'P AM X Y' }, [
        'P1',
        'P2',
        'P3',
      ]),
    ).toEqual([
      { player: 'P1', text: 'P BO BLA FGR' },
      { player: 'P3', text: 'P AM X Y' },
    ])
  })

  it('places the special notes on the house and the line of its text', () => {
    const notes = placeSimulationNotes(
      [],
      {
        errors: [
          {
            player: 'P2',
            line: 2,
            source: 'special',
            code: 'card_missing',
            message: 'no card',
          },
          { source: 'special', code: 'card_rejected', message: 'refused', line: 1 },
          { source: 'chain', code: 'x', message: 'chain' },
        ],
        warnings: [],
      },
      'P1',
    )
    expect(notes.errors.map((e) => e.message)).toEqual(['chain'])
    expect(notes.special.P2.errors).toEqual([
      { line: 2, message: 'no card', level: undefined },
    ])
    expect(notes.special.P1.errors[0]).toMatchObject({ line: 1, message: 'refused' })
  })
})
