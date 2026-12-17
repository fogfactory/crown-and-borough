import { readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ChronicleDialog, type ChronicleDialogProps } from '@/components/ChronicleDialog'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { Chronicle } from '@/types'

const fixture = JSON.parse(
  readFileSync(
    path.resolve(
      path.dirname(fileURLToPath(import.meta.url)),
      '../../../specs/fixtures/chronicle.json',
    ),
    'utf8',
  ),
) as Chronicle

function renderChronicle(
  chronicle: Chronicle | Promise<Chronicle> = fixture,
  overrides: Partial<ChronicleDialogProps> = {},
  language: 'en' | 'fr' = 'en',
) {
  const loadChronicle = vi.fn(() => Promise.resolve(chronicle))
  const props: ChronicleDialogProps = {
    open: true,
    onOpenChange: vi.fn(),
    players: [
      { id: 'P1', name: 'Alice', color: '#a84632' },
      { id: 'P2', name: 'Bob', color: '#2f6f9f' },
      { id: 'P3', name: 'Carl', color: '#3f7f4f' },
    ],
    crowned: ['P1'],
    finished: true,
    winners: ['P1'],
    scores: {
      P1: { titles: 1, total: 1 },
      P2: { titles: 1, total: 1 },
      P3: { titles: 1, total: 1 },
    },
    latestReportIndex: 3,
    loadChronicle,
    territoryName: (id) => (id === 'AAA' ? 'Avallon' : undefined),
    onViewMap: vi.fn(),
    onOpenReport: vi.fn(),
    ...overrides,
  }
  render(
    <LanguageProvider initialLanguage={language}>
      <ChronicleDialog {...props} />
    </LanguageProvider>,
  )
  return props
}

async function openTab(name: string) {
  fireEvent.click(await screen.findByRole('tab', { name }))
}

describe('ChronicleDialog highlights tab', () => {
  it('has no new tab without a loader', () => {
    renderChronicle(fixture, { loadChronicle: undefined })
    expect(screen.queryByRole('tab', { name: 'Chronicle' })).toBeNull()
    expect(screen.queryByRole('tab', { name: 'Houses' })).toBeNull()
  })

  it('shows the loading then the error state with a retry', async () => {
    const loadChronicle = vi
      .fn<NonNullable<ChronicleDialogProps['loadChronicle']>>()
      .mockRejectedValueOnce(new Error('boom'))
      .mockResolvedValue(fixture)
    renderChronicle(fixture, { loadChronicle })
    await openTab('Chronicle')
    expect(
      await screen.findByText('The chronicle could not be read.'),
    ).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Events of the reign')).toBeInTheDocument()
    expect(loadChronicle).toHaveBeenCalledTimes(2)
  })

  it('renders the boards and the awards present, and hides empty boards', async () => {
    const trimmed: Chronicle = {
      ...fixture,
      awards: fixture.awards.filter(
        (award) => award.kind !== 'gallant' && award.category !== 'house',
      ),
    }
    renderChronicle(trimmed)
    await openTab('Chronicle')
    await screen.findByText('Feats of arms')
    expect(screen.getByText('Deeds of the court')).toBeInTheDocument()
    expect(screen.getByText('Lands of the realm')).toBeInTheDocument()
    expect(screen.queryByText('Fortunes of the houses')).toBeNull()
    expect(document.querySelector('[data-chronicle-award="gallant"]')).toBeNull()
    expect(
      document.querySelector('[data-chronicle-award="sword_of_honor"]'),
    ).not.toBeNull()
    expect(document.querySelectorAll('[data-chronicle-award]')).toHaveLength(
      trimmed.awards.length,
    )
  })

  it('words the citation, names the laureate and lists runners-up of personages only', async () => {
    const props = renderChronicle()
    await openTab('Chronicle')
    const sword = (
      await screen.findByRole('heading', { name: 'Sword of Honor' })
    ).closest('article') as HTMLElement
    expect(within(sword).getByText('ALA name')).toBeInTheDocument()
    expect(
      within(sword).getByText(/ALA name of Alice led the armies to 2 victories/),
    ).toBeInTheDocument()
    expect(sword.querySelector('[data-shield-icon]')).not.toBeNull()
    expect(sword.querySelectorAll('[data-chronicle-runner-up]')).toHaveLength(2)

    const field = document.querySelector(
      '[data-chronicle-award="field_of_mars"]',
    ) as HTMLElement
    expect(within(field).getByText('Avallon')).toBeInTheDocument()
    expect(field.querySelector('[data-chronicle-runner-up]')).toBeNull()
    expect(within(field).queryByText('Those the chronicle also cites')).toBeNull()
    const house = document.querySelector(
      '[data-chronicle-award="phoenix"]',
    ) as HTMLElement
    expect(house.querySelector('[data-chronicle-runner-up]')).toBeNull()
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)

    fireEvent.click(
      within(sword).getByRole('button', { name: /Read the chronicle of year 1/ }),
    )
    expect(props.onOpenReport).toHaveBeenCalledWith(1)
  })

  it('words a conquered fief with its conqueror only', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const fief = document.querySelector('[data-chronicle-highlight="fief_conquered"]')
    expect(fief).toHaveTextContent('The fief of FFF passes to Bob.')
  })

  it('speaks French', async () => {
    renderChronicle(fixture, {}, 'fr')
    await openTab('Chronique')
    expect(
      await screen.findByRole('heading', { name: 'Épée d’honneur' }),
    ).toBeInTheDocument()
    expect(screen.getByText('Gestes d’armes')).toBeInTheDocument()
    expect(screen.getByText('Fortunes des maisons')).toBeInTheDocument()
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
    expect(
      screen.getAllByRole('button', { name: /Relire la chronique de l’an 1/ }).length,
    ).toBeGreaterThan(0)
  })

  it('shows only the timeline before the end of the game', async () => {
    renderChronicle({ ...fixture, finished: false, awards: [] })
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    expect(document.querySelector('[data-chronicle-board]')).toBeNull()
    expect(document.querySelectorAll('[data-chronicle-highlight]').length).toBe(
      fixture.highlights.length,
    )
  })

  it('groups the timeline by season, filters by kind and rereads a turn', async () => {
    const props = renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    expect(document.querySelectorAll('[data-chronicle-group]')).toHaveLength(1)
    fireEvent.click(screen.getByRole('button', { name: 'Marriages' }))
    const rows = document.querySelectorAll('[data-chronicle-highlight]')
    expect(rows).toHaveLength(2)
    expect(
      [...rows].every(
        (row) => row.getAttribute('data-chronicle-highlight') === 'marriage',
      ),
    ).toBe(true)
    expect(rows[0]).toHaveTextContent('Marriage: ALA, CAL (Alice, Bob).')
    fireEvent.click(within(rows[1] as HTMLElement).getByRole('button'))
    expect(props.onOpenReport).toHaveBeenCalledWith(3)
    fireEvent.click(screen.getByRole('button', { name: 'All' }))
    expect(document.querySelectorAll('[data-chronicle-highlight]')).toHaveLength(
      fixture.highlights.length,
    )
  })
})

describe('ChronicleDialog houses tab', () => {
  it('shows the statistics of each house with a dash for the unknown', async () => {
    const hidden: Chronicle = {
      ...fixture,
      stats: fixture.stats.map((stats) =>
        stats.player === 'P3'
          ? { ...stats, battlesFought: null, battlesWon: null }
          : stats,
      ),
    }
    renderChronicle(hidden)
    await openTab('Houses')
    const cards = await waitFor(() => {
      const found = document.querySelectorAll('[data-chronicle-house-card]')
      expect(found).toHaveLength(3)
      return found
    })
    const first = cards[0] as HTMLElement
    expect(within(first).getByText('Battles fought').nextSibling).toHaveTextContent('4')
    expect(within(first).getByText('Fiefs lost').nextSibling).toHaveTextContent('1')
    const third = cards[2] as HTMLElement
    expect(within(third).getByText('Battles fought').nextSibling).toHaveTextContent('—')
    expect(within(third).getByText('Battles won').nextSibling).toHaveTextContent('—')
  })

  it('draws one line and marker shape per house, with alliance bands and sums', async () => {
    renderChronicle()
    await openTab('Houses')
    const chart = await waitFor(() => {
      const found = document.querySelector('[data-chronicle-chart="score"]')
      expect(found).not.toBeNull()
      return found as SVGElement
    })
    const series = [...chart.querySelectorAll('[data-series]')]
    expect(series.map((item) => item.getAttribute('data-series'))).toEqual([
      'P1',
      'P2',
      'P3',
    ])
    expect(new Set(series.map((item) => item.getAttribute('data-marker'))).size).toBe(3)
    expect(chart.querySelectorAll('[data-alliance-band="P1+P2"]')).toHaveLength(2)
    expect(chart.querySelectorAll('[data-alliance-sum="P1+P2"]')).toHaveLength(2)
    const sums = [...chart.querySelectorAll('[data-alliance-sum]')]
    // Turn 1: the sum of P1 (2) and P2 (8) lies above both lines at that turn.
    const sumY = Number(sums[0].getAttribute('points')?.split(',')[1])
    const p2Y = Number(
      chart
        .querySelector('[data-series="P2"] polyline')
        ?.getAttribute('points')
        ?.split(' ')[1]
        .split(',')[1],
    )
    expect(sumY).toBeLessThan(p2Y)

    fireEvent.click(screen.getByRole('button', { name: 'Marriages' }))
    expect(document.querySelector('[data-chronicle-chart="marriages"]')).not.toBeNull()
    expect(document.querySelector('[data-chronicle-chart="score"]')).toBeNull()
    expect(screen.getByRole('button', { name: 'Marriages' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
  })

  it('shows the value of each house at the hovered turn and keeps a table fallback', async () => {
    renderChronicle()
    await openTab('Houses')
    const column = await waitFor(() => {
      const found = document.querySelector('[data-chronicle-column="1"]')
      expect(found).not.toBeNull()
      return found as Element
    })
    fireEvent.mouseEnter(column)
    const tooltip = screen.getByRole('status')
    expect(tooltip).toHaveTextContent('Turn 2')
    expect(within(tooltip).getByText('Bob').nextSibling).toHaveTextContent('8')
    const table = screen.getByRole('table')
    expect(within(table).getAllByRole('row')).toHaveLength(fixture.turns.length + 1)
  })
})
