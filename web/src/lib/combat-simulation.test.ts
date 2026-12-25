import { describe, expect, it } from 'vitest'

import {
  combatReportEmpty,
  combatSimulationAvailable,
  emptyHypothesisRow,
  hypothesesRequest,
  hypothesisActive,
  isCardLine,
  knownOrdersText,
  parseChainsText,
  placeSimulationNotes,
  simulationZone,
  toggleAttackCard,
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
    expect(text).toBe('ROS A BRU\n\nBRU A ROS')
  })

  it('loads the chain in progress of the viewer own army, unless a draft replaces it', () => {
    const own = {
      ...state,
      territories: state.territories.map((territory) =>
        territory.id === 'ROS'
          ? {
              ...territory,
              army: {
                owner: 'P1',
                size: 3,
                chain: {
                  visibility: 'known' as const,
                  noble: 'JEA',
                  currentIndex: 0,
                  orders: [
                    {
                      type: 'attack',
                      position: 'ROS',
                      targets: ['CHA'],
                      liaison: 'single',
                    },
                  ],
                },
              },
            }
          : territory,
      ),
    } as unknown as StateData
    expect(knownOrdersText({ ...known, state: own }, 'ROS')).toContain('ROS A CHA')
    expect(
      knownOrdersText({ ...known, state: own, chainDrafts: { JEA: 'ROS A BRU' } }, 'ROS'),
    ).not.toContain('ROS A CHA')
    expect(
      knownOrdersText({ ...known, state: own, chainDrafts: { JEA: 'ROS A BRU' } }, 'ROS'),
    ).toBe('ROS A BRU\n\nBRU A ROS') // the draft replaces ROS's chain; GUY's stays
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
    expect(text.startsWith('ROS A BRU')).toBe(true)
    expect(text).not.toContain('JEA')
  })

  it('ignores a submission of an earlier turn', () => {
    const text = knownOrdersText(
      {
        ...known,
        submission: {
          turn: 2,
          season: 'spring',
          status: 'pending',
          chains: [{ noble: 'JEA', text: 'JEA\nROS A CHA' }],
        },
      },
      'ROS',
    )
    expect(text).not.toContain('ROS A CHA')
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
  it('opens a chain for the army on the origin of a line, whoever commands it', () => {
    const parsed = parseChainsText(state, 'ROS A CHA\nBRU S ROS - CHA', 'P1')
    expect(parsed.strays).toEqual([])
    expect(parsed.chains).toEqual([
      {
        noble: 'ROS',
        player: 'P1',
        startLine: 1,
        lineNumbers: [1, 1],
        text: 'ROS A CHA',
      },
      {
        noble: 'BRU',
        player: 'P2',
        startLine: 2,
        lineNumbers: [2, 2],
        text: 'BRU S ROS - CHA',
      },
    ])
  })

  it('goes on with the chain from a territory its army may reach', () => {
    // BRU is the target of the attack: BRU A CHA is the next order of the army.
    const parsed = parseChainsText(state, 'ROS A BRU 1\nBRU A CHA', 'P1')
    expect(parsed.strays).toEqual([])
    expect(parsed.chains).toEqual([
      {
        noble: 'ROS',
        player: 'P1',
        startLine: 1,
        lineNumbers: [1, 1, 2],
        text: 'ROS A BRU 1\nBRU A CHA',
      },
    ])
    // After a support the army stays on its origin: BRU is another army.
    const support = parseChainsText(state, 'ROS S BRU\nBRU A CHA', 'P1')
    expect(support.chains.map((chain) => chain.noble)).toEqual(['ROS', 'BRU'])
  })

  it('takes a noble code as an optional header that closes the chain', () => {
    const parsed = parseChainsText(state, 'jea # lord\nROS A BRU\n\nGUY\nBRU A ROS\n')
    expect(parsed.strays).toEqual([])
    expect(parsed.chains).toEqual([
      {
        noble: 'ROS',
        player: 'P1',
        startLine: 2,
        lineNumbers: [2, 2, 3],
        text: 'ROS A BRU',
      },
      {
        noble: 'BRU',
        player: 'P2',
        startLine: 5,
        lineNumbers: [5, 5, 6],
        text: 'BRU A ROS',
      },
    ])
  })

  it('opens the chain of the army that stands where the previous line goes, after an empty line', () => {
    const attack = parseChainsText(state, 'ROS A BRU\nBRU A ROS', 'P1')
    expect(attack.chains.map((chain) => chain.noble)).toEqual(['ROS'])
    const apart = parseChainsText(state, 'ROS A BRU\n\nBRU A ROS', 'P1')
    expect(apart.chains.map((chain) => [chain.noble, chain.player])).toEqual([
      ['ROS', 'P1'],
      ['BRU', 'P2'],
    ])
  })

  it('gives a chain to the viewer when no army stands on its origin', () => {
    const parsed = parseChainsText(state, 'CHA S ROS', 'P2')
    expect(parsed.chains.map((chain) => [chain.noble, chain.player])).toEqual([
      ['CHA', 'P2'],
    ])
  })

  it('reports the lines without territory before any chain', () => {
    const parsed = parseChainsText(
      state,
      '# note\nXXX A BRU\nnonsense\nROS A CHA\nnonsense',
    )
    expect(parsed.strays).toEqual([{ line: 2 }, { line: 3 }])
    expect(parsed.chains).toHaveLength(1)
    // Once a chain is open, a line the server cannot read goes on with it.
    expect(parsed.chains[0].text).toBe('ROS A CHA\nnonsense')
  })
})

describe('placeSimulationNotes', () => {
  it('puts a chain line on the line of the text, the header being line 1', () => {
    const { chains } = parseChainsText(state, 'ROS A CHA\n\nBRU A ROS\nBRU A XXX')
    const notes = placeSimulationNotes(chains, {
      errors: [
        {
          noble: 'BRU',
          line: 3,
          source: 'chain',
          code: 'bad',
          message: 'unknown territory',
        },
        { source: 'chain', code: 'other', message: 'general' },
      ],
      warnings: [
        {
          noble: 'ROS',
          line: 2,
          source: 'chain',
          code: 'w',
          message: 'maybe',
          level: 'warning',
        },
      ],
    })
    expect(notes.errors).toEqual([
      { line: 4, message: 'unknown territory', level: undefined },
      { message: 'general', level: undefined },
    ])
    expect(notes.warnings).toEqual([{ line: 1, message: 'maybe', level: 'warning' }])
  })

  it('offsets the lines of a chain whose header is virtual', () => {
    const { chains } = parseChainsText(state, '# note\nROS A BRU\n\nROS A XXX', 'P1')
    const notes = placeSimulationNotes(chains, {
      errors: [
        { noble: 'ROS', line: 1, source: 'chain', code: 'a', message: 'header' },
        { noble: 'ROS', line: 2, source: 'chain', code: 'b', message: 'first' },
        { noble: 'ROS', line: 4, source: 'chain', code: 'c', message: 'last' },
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
  it('sends the cards that change something, with signed integers', () => {
    const rows = [
      { ...emptyHypothesisRow('ROS'), troops: -2, nobles: 1, attack: 1 },
      emptyHypothesisRow('BRU'),
      { ...emptyHypothesisRow('CHA'), owner: 'P2', support: -3 },
    ]
    expect(hypothesesRequest(rows)).toEqual([
      { territory: 'ROS', nobles: 1, troops: -2, attackModifier: 1 },
      { territory: 'CHA', owner: 'P2', nobles: 0, supportModifier: -3 },
    ])
    expect(rows.map(hypothesisActive)).toEqual([true, false, true])
  })
})

describe('card lines', () => {
  it('recognizes card plays and discards, not orders', () => {
    for (const line of [
      'P BO BLA FGR',
      'p em a b',
      '  P SO A - B # why',
      'D C XYZ',
      'P',
    ]) {
      expect(isCardLine(line)).toBe(true)
    }
    for (const line of ['ROS A BRU', 'PAR A ROS', 'D T XXX', '# P BO', '']) {
      expect(isCardLine(line)).toBe(false)
    }
  })

  it('splits them from the chains, keeping the line numbers of the text', () => {
    const parsed = parseChainsText(
      state,
      'P BO ROS BRU\nROS A BRU 1\nP EM A B\n\nBRU A CHA\nD C XYZ',
      'P1',
    )
    expect(parsed.strays).toEqual([])
    expect(parsed.special).toBe('P BO ROS BRU\n\nP EM A B\n\n\nD C XYZ')
    expect(parsed.chains).toEqual([
      {
        noble: 'ROS',
        player: 'P1',
        startLine: 2,
        // The card line, blanked, does not break the chain.
        lineNumbers: [2, 2, 3, 4],
        text: 'ROS A BRU 1',
      },
      {
        // The empty line before a line that starts on an army opens its chain.
        noble: 'BRU',
        player: 'P2',
        startLine: 5,
        lineNumbers: [5, 5, 6],
        text: 'BRU A CHA',
      },
    ])
  })

  it('has no special text without a card line', () => {
    expect(parseChainsText(state, 'ROS A BRU', 'P1').special).toBe('')
  })

  it('places the card notes on the line of the typed text', () => {
    const notes = placeSimulationNotes([], {
      errors: [
        { source: 'special', code: 'card_missing', message: 'no card', line: 2 },
        { source: 'chain', code: 'x', message: 'chain' },
      ],
      warnings: [],
    })
    expect(notes.errors).toEqual([
      { line: 2, message: 'no card', level: undefined },
      { message: 'chain', level: undefined },
    ])
  })
})

describe('toggleAttackCard', () => {
  it('appends the card line on a new line, with a dash for the tunnel', () => {
    expect(toggleAttackCard('ROS A BRU', 'BO', 'ROS', 'BRU')).toBe(
      'ROS A BRU\nP BO ROS BRU',
    )
    expect(toggleAttackCard('ROS A BRU\n', 'SO', 'ROS', 'BRU')).toBe(
      'ROS A BRU\nP SO ROS - BRU',
    )
    expect(toggleAttackCard('', 'EM', 'ROS', 'BRU')).toBe('P EM ROS BRU')
  })

  it('removes the line that plays the same card on the same attack, only', () => {
    expect(
      toggleAttackCard('ROS A BRU\nP BO ROS BRU\nP EM ROS BRU', 'BO', 'ROS', 'BRU'),
    ).toBe('ROS A BRU\nP EM ROS BRU')
  })
})
