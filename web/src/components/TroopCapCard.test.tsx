import { fireEvent, render } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { MapLinksProvider, type MapLinks } from '@/components/MapLinks'
import { TroopCapCard } from '@/components/TroopCapCard'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { TroopCapBreakdown, TroopCapMarkedArmy } from '@/types'

const breakdown: TroopCapBreakdown = {
  nobles: [
    { code: 'RAI', status: 'free' },
    { code: 'ELE', status: 'hostage' },
  ],
  excluded: ['BAR'],
  perNoble: 2,
  territories: ['AAA', 'BBB', 'CCC'],
  perTerritory: 1,
  ranks: [{ fief: 'F1', capital: 'BBB', title: 'county', bonus: 1 }],
  guards: [{ kind: 'king', noble: 'RAI', amount: 2 }],
  total: 11,
}

const armies: TroopCapMarkedArmy[] = [
  { territory: 'DDD', marked: 2, size: 2, grid: null, fief: null, house: 3 },
  { territory: 'CCC', marked: 2, size: 4, partial: true, grid: 4, fief: 1, house: 2 },
]

function renderCard(list: TroopCapMarkedArmy[], highlight = vi.fn()) {
  const links = {
    highlight,
    hasTerritory: () => false,
    territoryName: () => undefined,
    nobleName: () => undefined,
    nobleTerritory: () => undefined,
    isDeceased: () => false,
  } as unknown as MapLinks
  render(
    <LanguageProvider initialLanguage="fr">
      <MapLinksProvider value={links}>
        <TroopCapCard breakdown={breakdown} armies={list} vanish={4} />
      </MapLinksProvider>
    </LanguageProvider>,
  )
  return highlight
}

describe('TroopCapCard', () => {
  it('is closed at first and explains the cap term by term', () => {
    renderCard(armies)
    const fold = document.querySelector(
      '[data-winter-fold="troop-cap"]',
    ) as HTMLDetailsElement
    expect(fold.open).toBe(false)
    const text = (name: string) =>
      document.querySelector(`[data-troop-cap-term="${name}"]`)?.textContent
    expect(text('nobles')).toContain('Nobles : 2 × 2 = 4')
    expect(text('nobles')).toContain('ELE')
    expect(text('excluded')).toContain('BAR')
    expect(text('territories')).toContain('3 × 1 = 3')
    expect(text('rank')).toContain('Comté : +1')
    expect(text('guard')).toContain('Garde du roi : +2')
    expect(document.querySelector('[data-troop-cap-total]')?.textContent).toBe(
      'Total = plafond : 11',
    )
  })

  it('lists the armies in order with their ranking and lights them on hover', () => {
    const highlight = renderCard(armies)
    const rows = document.querySelectorAll('[data-troop-cap-army]')
    expect([...rows].map((row) => row.getAttribute('data-troop-cap-army'))).toEqual([
      'DDD',
      'CCC',
    ])
    expect(rows[0].textContent).toContain('toute l’armée')
    expect(rows[0].textContent).toContain('grille ∞ / fief ∞ / maison 3')
    expect(rows[1].textContent).toContain('2 troupes sur 4')
    fireEvent.mouseEnter(rows[1])
    expect(highlight).toHaveBeenLastCalledWith('CCC')
    fireEvent.mouseLeave(rows[1])
    expect(highlight).toHaveBeenLastCalledWith(null)
    expect(document.querySelector('[data-troop-cap-levers]')?.textContent).toContain(
      'D T',
    )
  })

  it('flags an army raised during winter instead of ranking it', () => {
    renderCard([
      {
        territory: 'EEE',
        marked: 1,
        size: 1,
        born: true,
        grid: null,
        fief: null,
        house: null,
      },
    ])
    const row = document.querySelector('[data-troop-cap-army="EEE"]')
    expect(row?.textContent).toContain('levée pendant l’hiver')
    expect(row?.textContent).not.toContain('sans noble')
    expect(row?.querySelector('[data-troop-cap-distances]')).toBeNull()
  })

  it('says so when nothing exceeds the cap', () => {
    renderCard([])
    expect(document.querySelector('[data-troop-cap-empty]')?.textContent).toContain(
      'Aucune troupe ne dépasse le plafond',
    )
    expect(document.querySelector('[data-troop-cap-armies]')).toBeNull()
  })
})
