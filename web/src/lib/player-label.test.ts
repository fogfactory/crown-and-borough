import { describe, expect, it } from 'vitest'

import { playerDisplayName } from '@/lib/player-label'

describe('playerDisplayName', () => {
  it('uses the display name when the state still contains a player id placeholder', () => {
    expect(
      playerDisplayName(
        'P2',
        [[{ id: 'P2', name: 'P2' }], [{ id: 'P2', name: 'Bob' }]],
        'P2',
      ),
    ).toBe('Bob')
  })

  it('falls back to the first placeholder or supplied fallback', () => {
    expect(playerDisplayName('P2', [[{ id: 'P2', name: '' }]], 'Unknown')).toBe('Unknown')
    expect(playerDisplayName(null, [], 'Nobody')).toBe('Nobody')
  })

  it('keeps the name a house chose, even one that looks like an id', () => {
    expect(playerDisplayName('P2', [[{ id: 'P2', name: 'P2' }]], 'Unknown')).toBe('P2')
  })

  it('never falls back to the raw id of an unknown house', () => {
    expect(playerDisplayName('P4', [], 'Unknown')).toBe('Unknown')
  })
})
