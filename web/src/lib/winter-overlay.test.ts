import { describe, expect, it } from 'vitest'

import { buildWinterIntentions, winterSpending } from '@/lib/winter-overlay'
import type { WinterLinePreview } from '@/types'

const draft = [
  'C M ROS',
  'R T BRU',
  'NOT A LINE',
  'C C ROS',
  'G ROS ATL 3',
  'D C GR',
].join('\n')

const lines: WinterLinePreview[] = [
  {
    line: 1,
    status: 'applied',
    type: 'build',
    territory: 'ROS',
    infrastructure: 'mill',
    level: 2,
    cost: 5,
  },
  {
    line: 2,
    status: 'rejected',
    type: 'recruit_troop',
    territory: 'BRU',
    reason: 'insufficient_resources',
  },
  { line: 3, status: 'invalid', message: 'Ligne mal formée' },
  {
    line: 4,
    status: 'rejected',
    type: 'build',
    territory: 'ROS',
    infrastructure: 'castle',
    reason: 'structure_present',
  },
  {
    line: 5,
    status: 'applied',
    type: 'transfer',
    territory: 'ROS',
    source: 'ROS',
    target: 'ATL',
    amount: 3,
    cost: 3,
  },
  { line: 6, status: 'discard' },
]

describe('buildWinterIntentions', () => {
  const intentions = buildWinterIntentions(lines, draft, { color: '#123456' })

  it('draws applied lines as their order kind, labelled with the draft line', () => {
    expect(intentions[0]).toMatchObject({
      kind: 'build',
      line: 1,
      valid: true,
      territory: 'ROS',
      infrastructure: 'mill',
      level: 2,
      label: 'C M ROS',
      color: '#123456',
      source: 'draft',
    })
  })

  it('keeps a line refused only for lack of resources as a warning', () => {
    expect(intentions[1]).toMatchObject({
      kind: 'recruit_troop',
      valid: true,
      warning: true,
      reason: 'insufficient_resources',
      territory: 'BRU',
    })
  })

  it('turns malformed lines and other refusals into errors', () => {
    expect(intentions[2]).toMatchObject({
      kind: 'error',
      valid: false,
      message: 'Ligne mal formée',
      label: 'NOT A LINE',
    })
    expect(intentions[3]).toMatchObject({
      kind: 'error',
      valid: false,
      reason: 'structure_present',
      territory: 'ROS',
    })
  })

  it('draws transfers between their source and target and skips discards', () => {
    expect(intentions[4]).toMatchObject({
      kind: 'transfer',
      sourceTerritory: 'ROS',
      targetTerritory: 'ATL',
      amount: 3,
      territory: undefined,
    })
    expect(intentions).toHaveLength(5)
  })

  it('marks submitted lines for the observer overlay', () => {
    expect(
      buildWinterIntentions([lines[0]], draft, { source: 'submitted' })[0].source,
    ).toBe('submitted')
  })

  it('carries the fief group for a found_fief line, capital first', () => {
    const foundLine: WinterLinePreview[] = [
      {
        line: 1,
        status: 'applied',
        type: 'found_fief',
        territory: 'ROS',
        territories: ['ROS', 'BOI', 'BRU'],
        noble: 'HUG',
        cost: 6,
      },
    ]
    expect(buildWinterIntentions(foundLine, 'T F HUG ROS BOI BRU')[0]).toMatchObject({
      kind: 'fief_found',
      valid: true,
      territory: 'ROS',
      territories: ['ROS', 'BOI', 'BRU'],
      noble: 'HUG',
    })
  })

  it('maps an assign_fief line without a territory group', () => {
    const assignLine: WinterLinePreview[] = [
      {
        line: 1,
        status: 'applied',
        type: 'assign_fief',
        territory: 'ROS',
        noble: 'HUG',
        cost: 0,
      },
    ]
    expect(buildWinterIntentions(assignLine, 'T A HUG ROS')[0]).toMatchObject({
      kind: 'fief_assign',
      valid: true,
      territory: 'ROS',
      territories: undefined,
      noble: 'HUG',
    })
  })

  it('maps annex and rank lines, and flags a refused annexation', () => {
    const lines: WinterLinePreview[] = [
      {
        line: 1,
        status: 'applied',
        type: 'annex_territory',
        territory: 'BRU',
        noble: 'HUG',
        cost: 2,
      },
      {
        line: 2,
        status: 'applied',
        type: 'change_rank',
        territory: 'ROS',
        noble: 'HUG',
        cost: 6,
      },
      {
        line: 3,
        status: 'rejected',
        type: 'annex_territory',
        territory: 'FOU',
        noble: 'HUG',
        reason: 'annex_not_adjacent',
      },
    ]
    const [annex, rank, refused] = buildWinterIntentions(
      lines,
      'T X HUG ROS BRU\nT R HUG ROS\nT X HUG ROS FOU',
    )
    expect(annex).toMatchObject({
      kind: 'fief_annex',
      valid: true,
      territory: 'BRU',
      noble: 'HUG',
    })
    expect(rank).toMatchObject({ kind: 'fief_rank', valid: true, territory: 'ROS' })
    expect(refused).toMatchObject({
      kind: 'error',
      valid: false,
      reason: 'annex_not_adjacent',
    })
  })

  it('maps a title renunciation to a fief marker and draws nothing for a claim renunciation', () => {
    const lines: WinterLinePreview[] = [
      {
        line: 1,
        status: 'applied',
        type: 'renounce_title',
        territory: 'ROS',
        noble: 'HUG',
        cost: 0,
      },
      { line: 2, status: 'applied', type: 'renounce_claim', noble: 'HUG', cost: 0 },
    ]
    const intentions = buildWinterIntentions(lines, 'T D HUG ROS\nT C HUG')
    expect(intentions).toHaveLength(1)
    expect(intentions[0]).toMatchObject({
      kind: 'fief_renounce',
      valid: true,
      territory: 'ROS',
    })
  })

  it('maps royal order lines to a royal marker, and flags a refused one', () => {
    const lines: WinterLinePreview[] = [
      {
        line: 1,
        status: 'applied',
        type: 'royal_rank',
        territory: 'ROS',
        noble: 'HUG',
        cost: 0,
      },
      {
        line: 2,
        status: 'rejected',
        type: 'royal_grant',
        territory: 'FOU',
        noble: 'HUG',
        reason: 'royal_fief_not_crown',
      },
    ]
    const [accord, refused] = buildWinterIntentions(lines, 'W R HUG ROS\nW G HUG FOU ANN')
    expect(accord).toMatchObject({
      kind: 'royal',
      valid: true,
      territory: 'ROS',
      noble: 'HUG',
    })
    expect(refused).toMatchObject({
      kind: 'error',
      valid: false,
      reason: 'royal_fief_not_crown',
    })
  })
})

describe('winterSpending', () => {
  it('sums the debits of the paid lines per stock and leaves the rest', () => {
    const intentions = buildWinterIntentions(
      [
        {
          line: 1,
          status: 'applied',
          type: 'recruit_troop',
          territory: 'ROS',
          cost: 3,
          debits: [
            { territory: 'ROS', amount: 1 },
            { territory: 'BRU', amount: 2 },
          ],
        },
        {
          line: 2,
          status: 'rejected',
          type: 'recruit_troop',
          territory: 'ROS',
          reason: 'insufficient_resources',
          debits: [{ territory: 'ROS', amount: 9 }],
        },
        {
          line: 3,
          status: 'applied',
          type: 'build',
          territory: 'ROS',
          cost: 4,
          debits: [{ territory: 'ROS', amount: 4 }],
        },
      ],
      'R ROS\nR ROS\nC M ROS',
    )
    const spending = winterSpending(
      intentions,
      new Map([
        ['ROS', 4],
        ['BRU', 2],
      ]),
    )
    expect(spending.get('ROS')).toEqual({
      debits: [
        { line: 1, amount: 1 },
        { line: 3, amount: 4 },
      ],
      spent: 5,
      remaining: 0,
    })
    expect(spending.get('BRU')).toMatchObject({ spent: 2, remaining: 0 })
  })
})

describe('demobilization lines', () => {
  it('draws a valid D T line as a demobilize_troop intention', () => {
    const [intention] = buildWinterIntentions(
      [{ line: 1, status: 'applied', type: 'demobilize_troop', territory: 'ROS' }],
      'D T ROS',
    )
    expect(intention).toMatchObject({
      kind: 'demobilize_troop',
      valid: true,
      territory: 'ROS',
    })
  })
})
