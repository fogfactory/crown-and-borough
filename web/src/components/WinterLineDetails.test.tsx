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

/** The shared preview with its grids, the grid of each line and of each stock set. */
function withGrids(
  grids: unknown[],
  lineGrids: Record<number, number>,
  stockGrids: Record<string, number>,
): OrdersPreview {
  const cost = preview.winterCost as NonNullable<OrdersPreview['winterCost']>
  return {
    ...preview,
    winter: preview.winter.map((line) => ({ ...line, grid: lineGrids[line.line] })),
    winterCost: {
      ...cost,
      grids,
      stocks: cost.stocks?.map((stock) => ({
        ...stock,
        grid: stockGrids[stock.territory],
      })),
    },
  } as unknown as OrdersPreview
}

const NAMES: Record<string, string> = {
  SVT: 'Sylverte',
  FGR: 'Fougères',
  BCH: 'Bouchelet',
}

/** Map links of the tests: lights are spied, the communes are named. */
function mapLinks(highlight: MapLinks['highlight']): MapLinks {
  return { highlight, territoryName: (id: string) => NAMES[id] } as unknown as MapLinks
}

function renderDetails(highlight = vi.fn()) {
  const links = mapLinks(highlight)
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
    expect(paid?.textContent).toContain('Sylverte (SVT) -3 R (reste 3)')
    expect(paid?.textContent).toContain('Fougères (FGR) -2 R (reste 3)')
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
    expect(highlight).toHaveBeenLastCalledWith({ territories: [], winterLines: [1] })
    fireEvent.mouseLeave(line)
    expect(highlight).toHaveBeenLastCalledWith(null)
    fireEvent.focus(line)
    expect(highlight).toHaveBeenLastCalledWith({ territories: [], winterLines: [1] })
    fireEvent.blur(line)
    expect(highlight).toHaveBeenLastCalledWith(null)
    expect(screen.getByLabelText('Paiement des lignes d’hiver')).toBeInTheDocument()
  })

  it('writes the lines in the state of the sheet: italic for a draft, bold italic for a sketch', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <WinterLineDetails
          preview={preview}
          winterDraft={'C C SVT\nC C BCH'}
          savedWinter="C C SVT"
          sheetStatus="draft"
        />
      </LanguageProvider>,
    )
    const sketched = document.querySelector('[data-winter-payment="1"]')
    const drafted = document.querySelector('[data-winter-payment="2"]')
    expect(sketched).toHaveClass('font-bold', 'italic')
    expect(drafted).toHaveClass('italic')
    expect(drafted).not.toHaveClass('font-bold')
  })

  it('lights a stock on the map while its conservation row is hovered', () => {
    const highlight = renderDetails()
    const row = document.querySelector(
      '[data-winter-conservation-row="SVT"]',
    ) as HTMLElement
    fireEvent.mouseEnter(row)
    expect(highlight).toHaveBeenLastCalledWith('SVT')
    fireEvent.mouseLeave(row)
    expect(highlight).toHaveBeenLastCalledWith(null)
  })

  it('groups the lines and the stocks by grid when there are several', () => {
    const highlight = vi.fn()
    const grouped = withGrids(
      [
        {
          root: 'SVT',
          nodes: ['SVT'],
          spent: 5,
          available: 6,
          lines: [{ line: 1, spent: 5 }],
        },
        { root: 'FGR', nodes: ['FGR'], spent: 0, available: 5, lines: [] },
      ],
      { 1: 0 },
      { SVT: 0, FGR: 1 },
    )
    render(
      <LanguageProvider initialLanguage="fr">
        <MapLinksProvider value={mapLinks(highlight)}>
          <WinterLineDetails preview={grouped} />
        </MapLinksProvider>
      </LanguageProvider>,
    )
    const heading = document.querySelector(
      '[data-winter-payments] [data-winter-grid="SVT"]',
    ) as HTMLElement
    expect(heading).toHaveTextContent('Grille de Sylverte (SVT) : 5/6 R')
    fireEvent.mouseEnter(heading)
    expect(highlight).toHaveBeenLastCalledWith({ territories: [], winterLines: [1] })
    // The refused line 2 belongs to no grid: it follows the groups, with no heading.
    expect(document.querySelector('[data-winter-payment="2"]')).not.toBeNull()

    const stocks = document.querySelector(
      '[data-winter-conservation] [data-winter-grid="FGR"]',
    ) as HTMLElement
    expect(stocks).toHaveTextContent('Grille de Fougères (FGR) : 2 R conservées')
    fireEvent.mouseEnter(stocks)
    expect(highlight).toHaveBeenLastCalledWith(['FGR'])
  })

  it('keeps both folds, and every grid, when the sheet spends nothing', () => {
    const empty = {
      errors: [],
      chains: [],
      winter: [],
      winterCost: {
        spent: 0,
        available: 11,
        conserved: 0,
        grids: [
          { root: 'SVT', nodes: ['SVT'], spent: 0, available: 6 },
          { root: 'BCH', nodes: ['BCH'], spent: 0, available: 5 },
        ],
      },
    } as unknown as OrdersPreview
    render(
      <LanguageProvider initialLanguage="fr">
        <WinterLineDetails preview={empty} />
      </LanguageProvider>,
    )
    expect(document.querySelector('[data-winter-fold="payments"]')).not.toBeNull()
    expect(document.querySelector('[data-winter-fold="conservation"]')).not.toBeNull()
    const grids = document.querySelectorAll('[data-winter-payments] [data-winter-grid]')
    expect([...grids].map((grid) => grid.textContent)).toEqual([
      'Grille de SVT : 0/6 R',
      'Grille de BCH : 0/5 R',
    ])
  })

  it('names the capital grid and points its help to the supply grid rules', () => {
    const onOpenRules = vi.fn()
    const grouped = {
      ...preview,
      winterCost: {
        ...preview.winterCost,
        grids: [
          {
            root: 'SVT',
            nodes: ['SVT'],
            capital: true,
            spent: 5,
            available: 6,
            lines: [{ line: 1, spent: 5 }],
          },
          { root: 'FGR', nodes: ['FGR'], spent: 0, available: 5 },
        ],
      },
    } as unknown as OrdersPreview
    render(
      <LanguageProvider initialLanguage="fr">
        <MapLinksProvider value={mapLinks(vi.fn())}>
          <WinterLineDetails preview={grouped} onOpenRules={onOpenRules} />
        </MapLinksProvider>
      </LanguageProvider>,
    )
    expect(
      document.querySelector('[data-winter-payments] [data-winter-grid="SVT"]'),
    ).toHaveTextContent('Grille capitale de Sylverte (SVT) : 5/6 R')
    expect(
      document.querySelector('[data-winter-conservation] [data-winter-grid="SVT"]'),
    ).toHaveTextContent('Grille capitale de Sylverte (SVT) :')
    expect(
      document.querySelector('[data-winter-payments] [data-winter-grid="FGR"]'),
    ).toHaveTextContent('Grille de Fougères (FGR) : 0/5 R')
    // One "?" per capital title, none on the other grids.
    expect(screen.getAllByRole('button', { name: /Aide/ })).toHaveLength(2)
  })
})
