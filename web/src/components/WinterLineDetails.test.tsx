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
      grid: ['BLA', 'FGR', 'SVT'],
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
    conserved: 4,
    stocks: [
      { territory: 'SVT', before: 6, after: 2 },
      { territory: 'FGR', before: 5, after: 2 },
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
  it('explains which stocks pay each line and why a line is refused', () => {
    renderDetails()
    const paid = document.querySelector('[data-winter-payment="1"]')
    expect(paid?.textContent).toContain('SVT -3 R (reste 3, 2 conservées en fin d’hiver)')
    expect(paid?.textContent).toContain('FGR -2 R')
    const refused = document.querySelector('[data-winter-payment="2"]')
    expect(refused?.textContent).toContain('hors de toutes vos grilles')
    expect(refused?.textContent).toContain('Aucun stock')
  })

  it('lights the grid a line can mobilize on hover and focus, and clears it after', () => {
    const highlight = renderDetails()
    const line = document.querySelector('[data-winter-payment="1"]') as HTMLElement
    fireEvent.mouseEnter(line)
    expect(highlight).toHaveBeenLastCalledWith({
      territories: ['BLA', 'FGR', 'SVT'],
      arrows: [['FGR', 'SVT']],
    })
    fireEvent.mouseLeave(line)
    expect(highlight).toHaveBeenLastCalledWith(null)
    fireEvent.focus(line)
    expect(highlight).toHaveBeenLastCalledWith(
      expect.objectContaining({ territories: ['BLA', 'FGR', 'SVT'] }),
    )
    fireEvent.blur(line)
    expect(highlight).toHaveBeenLastCalledWith(null)
    expect(screen.getByLabelText('Paiement des lignes d’hiver')).toBeInTheDocument()
  })
})
