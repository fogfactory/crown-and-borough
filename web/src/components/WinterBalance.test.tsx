import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { MapLinksProvider, type MapLinks } from '@/components/MapLinks'

import { WinterBalance } from '@/components/WinterBalance'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { OrdersPreview, OrdersStatus } from '@/types'

describe('WinterBalance', () => {
  const renderWinter = (
    cost: NonNullable<OrdersPreview['winterCost']>,
    winterLines: OrdersPreview['winter'],
    props: {
      winterDraft?: string
      savedWinter?: string
      sheetStatus?: OrdersStatus
      troops?: { total: number; cap: number; vanish: number }
    } = {},
    language: 'fr' | 'en' = 'fr',
  ) =>
    render(
      <LanguageProvider initialLanguage={language}>
        <WinterBalance
          preview={{ errors: [], chains: [], winter: winterLines, winterCost: cost }}
          {...props}
        />
      </LanguageProvider>,
    )

  it('sums the troops and the resources up on one green line', () => {
    renderWinter(
      { spent: 21, available: 25, conserved: 2 },
      [{ line: 1, status: 'applied', type: 'recruit_troop', cost: 21 }],
      { troops: { total: 6, cap: 16, vanish: 0 } },
    )
    const balance = screen.getByRole('status')
    expect(balance).toHaveTextContent('Troupes : 6/16')
    expect(balance).toHaveTextContent('Ressources : 21/25')
    expect(balance).toHaveClass('text-success-700')
  })

  it('turns red when the sheet spends more than it holds', () => {
    renderWinter(
      { spent: 26, available: 25, conserved: 0 },
      [{ line: 1, status: 'applied', type: 'recruit_troop', cost: 26 }],
      {},
      'en',
    )
    const balance = screen.getByRole('status')
    expect(balance).toHaveTextContent('Resources: 26/25')
    expect(balance).toHaveClass('text-vermilion-700')
  })

  it('splits the drafted spending of the total', () => {
    renderWinter(
      {
        spent: 15,
        available: 37,
        conserved: 2,
        grids: [
          {
            root: 'LAX',
            nodes: ['LAX', 'LCX'],
            spent: 9,
            available: 12,
            lines: [{ line: 1, spent: 9 }],
          },
          {
            root: 'LHX',
            nodes: ['LHX'],
            spent: 6,
            available: 25,
            lines: [{ line: 2, spent: 6 }],
          },
        ],
      },
      [
        { line: 1, status: 'applied', type: 'build', cost: 9 },
        { line: 2, status: 'applied', type: 'build', cost: 6 },
      ],
      {
        winterDraft: 'C C LCX\nC C LHX',
        savedWinter: 'C C LCX',
        sheetStatus: 'submitted',
      },
    )
    expect(screen.getByRole('status')).toHaveTextContent(
      'Ressources : 6 (brouillon) + 9/37',
    )
    expect(screen.getByRole('status').querySelector('.italic')).not.toBeNull()
  })

  it('adds the capital grid between parentheses, with its help, when there are several grids', () => {
    renderWinter(
      {
        spent: 9,
        available: 44,
        conserved: 0,
        grids: [
          { root: 'BCH', nodes: ['BCH'], spent: 0, available: 16 },
          {
            root: 'BLA',
            nodes: ['BLA'],
            capital: true,
            spent: 9,
            available: 23,
            lines: [{ line: 1, spent: 9 }],
          },
        ],
      },
      [{ line: 1, status: 'applied', type: 'build', cost: 9 }],
      { winterDraft: 'C C BLA', savedWinter: 'C C BLA', sheetStatus: 'submitted' },
    )
    expect(screen.getByRole('status')).toHaveTextContent(
      'Ressources : 9/44 (Capitale : 9/23)',
    )
    expect(screen.getByRole('button', { name: /Aide/ })).toBeInTheDocument()
  })

  it('shows no capital figure with a single grid', () => {
    renderWinter({ spent: 1, available: 5, conserved: 0 }, [])
    expect(screen.getByRole('status')).not.toHaveTextContent('Capitale')
    expect(screen.queryByRole('button', { name: /Aide/ })).toBeNull()
  })

  it('lights the spending of every line on the map while it is hovered', () => {
    const highlight = vi.fn()
    render(
      <LanguageProvider initialLanguage="fr">
        <MapLinksProvider value={{ highlight } as unknown as MapLinks}>
          <WinterBalance
            preview={{
              errors: [],
              chains: [],
              winter: [],
              winterCost: {
                spent: 15,
                available: 37,
                conserved: 0,
                grids: [
                  {
                    root: 'LAX',
                    nodes: ['LAX'],
                    spent: 9,
                    available: 12,
                    lines: [{ line: 1, spent: 9 }],
                  },
                  {
                    root: 'LHX',
                    nodes: ['LHX'],
                    spent: 6,
                    available: 25,
                    lines: [{ line: 3, spent: 6 }],
                  },
                ],
              },
            }}
          />
        </MapLinksProvider>
      </LanguageProvider>,
    )
    const total = document.querySelector('[data-winter-total]') as HTMLElement
    fireEvent.mouseEnter(total)
    expect(highlight).toHaveBeenLastCalledWith({ territories: [], winterLines: [1, 3] })
    fireEvent.mouseLeave(total)
    expect(highlight).toHaveBeenLastCalledWith(null)
  })

  it('writes a saved but unsealed sheet in bold italics', () => {
    renderWinter(
      { spent: 3, available: 10, conserved: 0 },
      [{ line: 1, status: 'applied', type: 'recruit_troop', cost: 3 }],
      { winterDraft: 'R T ROS', savedWinter: 'R T ROS', sheetStatus: 'draft' },
    )
    expect(screen.getByRole('status').querySelector('.font-bold.italic')).not.toBeNull()
  })
})
