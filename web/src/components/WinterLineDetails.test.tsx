import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { MapLinksProvider, type MapLinks } from '@/components/MapLinks'
import { WinterLineDetails } from '@/components/WinterLineDetails'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { OrdersPreview } from '@/types'

const preview = {
  errors: [],
  chains: [],
  winter: [
    {
      line: 1,
      status: 'applied',
      territory: 'SVT',
      debits: [
        { territory: 'SVT', amount: 3 },
        { territory: 'FGR', amount: 2 },
      ],
      payers: ['SVT', 'FGR'],
    },
    {
      line: 2,
      status: 'rejected',
      territory: 'BCH',
      reason: 'target_outside_grids',
      payers: [],
    },
  ],
  winterCost: {
    spent: 5,
    available: 11,
    conserved: 5,
    divisor: 2,
    stocks: [
      {
        territory: 'SVT',
        before: 6,
        afterSheet: 3,
        repatriated: -2,
        handout: 0,
        beforeConservation: 1,
        after: 1,
      },
      {
        territory: 'FGR',
        before: 5,
        afterSheet: 3,
        repatriated: 0,
        handout: 1,
        beforeConservation: 4,
        after: 2,
      },
    ],
  },
} as unknown as OrdersPreview

function renderDetails(highlight = vi.fn()) {
  const links = { highlight } as unknown as MapLinks
  render(
    <LanguageProvider initialLanguage="fr">
      <MapLinksProvider value={links}>
        <WinterLineDetails preview={preview} />
      </MapLinksProvider>
    </LanguageProvider>,
  )
  return highlight
}

describe('WinterLineDetails', () => {
  it('keeps both folds closed, with a summary, until they are opened', () => {
    renderDetails()
    const payments = document.querySelector(
      '[data-winter-fold="payments"]',
    ) as HTMLDetailsElement
    const conservation = document.querySelector(
      '[data-winter-fold="conservation"]',
    ) as HTMLDetailsElement
    expect(payments.open).toBe(false)
    expect(conservation.open).toBe(false)
    expect(payments.querySelector('summary')?.textContent).toContain(
      'Qui paie chaque ligne (2)',
    )
    expect(conservation.querySelector('summary')?.textContent).toContain('3 R conservées')
  })

  it('explains which stocks pay each line and why a line is refused', () => {
    renderDetails()
    const paid = document.querySelector('[data-winter-payment="1"]')
    expect(paid?.textContent).toContain('SVT -3 R (reste 3)')
    expect(paid?.textContent).toContain('FGR -2 R (reste 3)')
    const refused = document.querySelector('[data-winter-payment="2"]')
    expect(refused?.textContent).toContain('hors de toutes vos grilles')
    expect(refused?.textContent).toContain('Aucun stock')
  })

  it('follows each stock through the end of the winter and explains the total', () => {
    renderDetails()
    const svt = document.querySelector('[data-winter-conservation-row="SVT"]')
    expect(svt?.textContent).toContain(
      '3 R après la feuille (envoie 2 à la capitale) → 1 R, conserve ⌈1/2⌉ = 1',
    )
    const fgr = document.querySelector('[data-winter-conservation-row="FGR"]')
    expect(fgr?.textContent).toContain('reçoit 1 de la répartition')
    expect(
      document.querySelector('[data-winter-conservation-total]')?.textContent,
    ).toContain('Total : 5 R avant conservation, 3 R conservées.')
    expect(document.body.textContent).toContain('chaque nœud garde au moins 1 R')
  })

  it('asks the map for the payment of a line on hover and focus, and clears it after', () => {
    const highlight = renderDetails()
    const line = document.querySelector('[data-winter-payment="1"]') as HTMLElement
    fireEvent.mouseEnter(line)
    expect(highlight).toHaveBeenLastCalledWith({ territories: [], winterLine: 1 })
    fireEvent.mouseLeave(line)
    expect(highlight).toHaveBeenLastCalledWith(null)
    fireEvent.focus(line)
    expect(highlight).toHaveBeenLastCalledWith({ territories: [], winterLine: 1 })
    fireEvent.blur(line)
    expect(highlight).toHaveBeenLastCalledWith(null)
    expect(screen.getByLabelText('Paiement des lignes d’hiver')).toBeInTheDocument()
  })
})
