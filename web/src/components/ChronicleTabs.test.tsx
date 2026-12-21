import { readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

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
    expect(screen.queryByRole('tab', { name: 'Curves' })).toBeNull()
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

  it('names the calamity of a calamity highlight', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const calamity = document.querySelector('[data-chronicle-highlight="calamity"]')
    expect(calamity).toHaveTextContent('The plague ravages the lands near')
  })

  it('words the new kinds of highlight, in English and French', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const text = (kind: string) =>
      document.querySelector(`[data-chronicle-highlight="${kind}"]`)?.textContent
    expect(text('fief_founded')).toContain('A fief is founded at FFF (Alice).')
    expect(text('prosperity')).toContain('A new village is born at FGF.')
    expect(text('annexation')).toContain('The lands of FGF are annexed (Alice).')
    expect(text('hostage_captured')).toContain('Alice takes HAL name hostage.')
    expect(text('claim')).toContain(
      'DAN name lays claim to the titles of ALA name (Bob).',
    )
    expect(text('bastard')).toContain('Declaration of bastardy: HAL name (Carl).')
    expect(text('dignity')).toContain('FAY name receives the dignity of Witch (Bob).')
    const losses = [
      ...document.querySelectorAll('[data-chronicle-highlight="troop_loss"]'),
    ]
    expect(losses[0]).toHaveTextContent('Alice sacrifices 2 troops at')
    expect(losses[1]).toHaveTextContent('Carl loses 3 troops to a slaughter at')
    expect(losses[2]).toHaveTextContent('The plague takes 2 troops from Bob near')
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
    fireEvent.click(screen.getByRole('button', { name: 'Hostages' }))
    expect(document.querySelectorAll('[data-chronicle-highlight]')).toHaveLength(1)
  })

  it('speaks the new kinds in French', async () => {
    renderChronicle(fixture, {}, 'fr')
    await openTab('Chronique')
    await screen.findByText('Faits du règne')
    const losses = [
      ...document.querySelectorAll('[data-chronicle-highlight="troop_loss"]'),
    ]
    expect(losses[0]).toHaveTextContent('Alice sacrifie 2 troupes à')
    expect(losses[1]).toHaveTextContent('Carl perd 3 troupes à la boucherie de')
    expect(losses[2]).toHaveTextContent('La peste emporte 2 troupes de Bob près de')
    expect(
      document.querySelector('[data-chronicle-highlight="hostage_captured"]'),
    ).toHaveTextContent('Alice prend HAL name en otage.')
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
  })

  it('counts a single victory in the singular', async () => {
    const single: Chronicle = {
      ...fixture,
      awards: fixture.awards.map((award) =>
        award.kind === 'sword_of_honor' ? { ...award, value: 1 } : award,
      ),
    }
    renderChronicle(single)
    await openTab('Chronicle')
    expect(await screen.findByText(/led the armies to 1 victory,/)).toBeInTheDocument()
    cleanup()
    renderChronicle(single, {}, 'fr')
    await openTab('Chronique')
    expect(
      await screen.findByText(/a mené les armées à 1 victoire, à /),
    ).toBeInTheDocument()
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
    expect(rows[0]).toHaveTextContent('Marriage: ALA name, CAL name (Alice, Bob).')
    fireEvent.click(within(rows[1] as HTMLElement).getByRole('button'))
    expect(props.onOpenReport).toHaveBeenCalledWith(3)
    fireEvent.click(screen.getByRole('button', { name: 'All' }))
    expect(document.querySelectorAll('[data-chronicle-highlight]')).toHaveLength(
      fixture.highlights.length,
    )
  })
})

describe('ChronicleDialog taxes', () => {
  it('tells the taxes in the timeline, with a filter chip, in both languages', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    fireEvent.click(screen.getByRole('button', { name: 'Taxes' }))
    const rows = [...document.querySelectorAll('[data-chronicle-highlight="tax"]')]
    expect(rows).toHaveLength(2)
    expect(rows[0]).toHaveTextContent(
      'Alice levies the seigneurial tax on the fief of FFF.',
    )
    expect(rows[1]).toHaveTextContent('Carl collects the tithe of the bishopric of RRR.')
    expect(rows[0].querySelector('svg')).not.toBeNull()
  })

  it('speaks French', async () => {
    renderChronicle(fixture, {}, 'fr')
    await openTab('Chronique')
    await screen.findByText(/Faits du règne|Chronique du règne/)
    fireEvent.click(screen.getByRole('button', { name: 'Impôts' }))
    const rows = [...document.querySelectorAll('[data-chronicle-highlight="tax"]')]
    expect(rows[0]).toHaveTextContent(
      'Alice lève l’impôt seigneurial sur le fief de FFF.',
    )
    expect(rows[1]).toHaveTextContent('Carl perçoit la dîme de l’évêché de RRR.')
  })
})

describe('ChronicleDialog resources chips', () => {
  it('lets the reader choose the calamity kinds and taxes that are marked', async () => {
    renderChronicle()
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Resources' }))
    const filters = document.querySelector(
      '[data-chronicle-label-filters]',
    ) as HTMLElement
    const chips = within(filters)
      .getAllByRole('button')
      .map((chip) => chip.textContent)
    expect(chips).toEqual(['Bad weather', 'Bad harvest', 'Taxes'])
    expect(
      within(filters).getByRole('switch', { name: 'Hide the labels' }),
    ).toBeInTheDocument()
    fireEvent.click(within(filters).getByRole('button', { name: 'Bad harvest' }))
    expect(labelsOf('bad_harvest')).toHaveLength(0)
    expect(labelsOf('bad_weather')).toHaveLength(1)
    expect(labelsOf('tax')).toHaveLength(2)
    fireEvent.click(within(filters).getByRole('button', { name: 'Taxes' }))
    expect(labelsOf('tax')).toHaveLength(0)
  })
})

describe('ChronicleDialog houses tab', () => {
  it('splits the curves from the cards of the houses', async () => {
    renderChronicle()
    expect((await screen.findAllByRole('tab')).map((tab) => tab.textContent)).toEqual([
      'Ranking',
      'Chronicle',
      'Curves',
      'Houses',
    ])
    await openTab('Houses')
    await waitFor(() =>
      expect(document.querySelectorAll('[data-chronicle-house-card]')).toHaveLength(3),
    )
    expect(document.querySelector('[data-chronicle-chart]')).toBeNull()
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    expect(document.querySelector('[data-chronicle-house-card]')).toBeNull()
  })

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
    expect(within(first).getByText('Battles fought').nextSibling).toHaveTextContent('5')
    expect(within(first).getByText('Fiefs lost').nextSibling).toHaveTextContent('1')
    const third = cards[2] as HTMLElement
    expect(within(third).getByText('Battles fought').nextSibling).toHaveTextContent('—')
    expect(within(third).getByText('Battles won').nextSibling).toHaveTextContent('—')
  })

  it('draws one plain line per house, with alliance bands, dotted allied runs and alternating sums', async () => {
    renderChronicle()
    await openTab('Curves')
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
    // No marker shape: the lines alone carry the colours.
    expect(chart.querySelector('[data-marker]')).toBeNull()
    expect(chart.querySelectorAll('circle, rect[width="7"]')).toHaveLength(0)
    expect(chart.querySelectorAll('[data-alliance-band="P1+P2"]')).toHaveLength(2)
    const sums = [...chart.querySelectorAll('[data-alliance-sum="P1+P2"]')]
    expect(sums).toHaveLength(2)
    // A sum is one path drawn twice, in the colour of each ally, the dashes alternating.
    const [first, second] = [...sums[0].querySelectorAll('polyline')]
    expect(first.getAttribute('stroke')).toBe('#a84632')
    expect(second.getAttribute('stroke')).toBe('#2f6f9f')
    expect(first.getAttribute('points')).toBe(second.getAttribute('points'))
    expect(first.getAttribute('stroke-dasharray')).toBe(
      second.getAttribute('stroke-dasharray'),
    )
    expect(first.getAttribute('stroke-dashoffset')).toBeNull()
    expect(second.getAttribute('stroke-dashoffset')).not.toBeNull()
    // Turn 1: the sum of P1 (2) and P2 (8) lies above both lines at that turn.
    const sumY = Number(first.getAttribute('points')?.split(' ')[0].split(',')[1])
    const p2 = [...chart.querySelectorAll('[data-series="P2"] polyline')]
    const p2Y = Number(p2[0].getAttribute('points')?.split(' ')[0].split(',')[1])
    expect(sumY).toBeLessThan(p2Y)
    // The sum is the sum of the plotted values of the two houses (2 + 8 = 10), on the
    // same scale: the line through the points of P1 and P2 reaches it.
    const alliedY = (house: string) =>
      Number(
        chart
          .querySelector(`[data-series="${house}"] polyline[data-allied="true"]`)
          ?.getAttribute('points')
          ?.split(' ')[1]
          .split(',')[1],
      )
    const [p1Y, p2AtTurn1] = [alliedY('P1'), alliedY('P2')]
    expect(sumY).toBeCloseTo(p2AtTurn1 + ((p2AtTurn1 - p1Y) * (10 - 8)) / (8 - 2), 5)
    // The allied houses draw dotted runs during the alliance, solid ones outside it.
    expect(
      p2.some((run) => run.getAttribute('data-allied') === 'true') &&
        p2.some((run) => run.getAttribute('data-allied') !== 'true'),
    ).toBe(true)
    for (const run of p2) {
      expect(run.getAttribute('stroke-dasharray') !== null).toBe(
        run.getAttribute('data-allied') === 'true',
      )
    }
    // A house that never allies keeps one solid run.
    const p3 = [...chart.querySelectorAll('[data-series="P3"] polyline')]
    expect(p3).toHaveLength(1)
    expect(p3[0].getAttribute('stroke-dasharray')).toBeNull()
    // The legend gives colours and shields, and tells what the dots mean.
    const legend = document.querySelector('[data-chart-legend="P1"]') as HTMLElement
    expect(legend.querySelector('[data-shield-icon]')).not.toBeNull()
    expect(document.querySelector('[data-chart-legend-allied]')).toHaveTextContent(
      'Own curve while allied',
    )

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
    await openTab('Curves')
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

function labelsOf(category?: string) {
  const selector = category ? `[data-chart-label="${category}"]` : '[data-chart-label]'
  return [...document.querySelectorAll(selector)]
}

describe('ChronicleDialog alliances on the metrics', () => {
  it('draws the alliances on influence only, plain solid curves elsewhere', async () => {
    renderChronicle()
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    expect(document.querySelectorAll('[data-alliance-band]').length).toBeGreaterThan(0)
    for (const metric of ['Territories', 'Marriages', 'Troops', 'Resources', 'Nobles']) {
      fireEvent.click(screen.getByRole('button', { name: metric }))
      const chart = document.querySelector('[data-chronicle-chart]') as SVGElement
      expect(chart.querySelector('[data-alliance-band]')).toBeNull()
      expect(chart.querySelector('[data-alliance-sum]')).toBeNull()
      expect(chart.querySelector('[data-allied]')).toBeNull()
      expect(chart.querySelector('[data-end-crest-alliance]')).toBeNull()
      expect(chart.querySelectorAll('[data-series] polyline')).toHaveLength(3)
      for (const run of chart.querySelectorAll('[data-series] polyline')) {
        expect(run.getAttribute('stroke-dasharray')).toBeNull()
      }
      expect(document.querySelector('[data-chart-legend-allied]')).toBeNull()
      expect(screen.queryByText(/Allied total/)).toBeNull()
    }
  })

  it('fits the scale of a metric to the houses own curves, not to an alliance sum', async () => {
    renderChronicle()
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    // Influence: the sum of P1 and P2 (10) sets the top of the axis, above 8.
    const top = () =>
      Math.max(
        ...[...document.querySelectorAll('[data-chronicle-chart] text')]
          .map((node) => Number(node.textContent))
          .filter((value) => Number.isFinite(value) && value > 0),
      )
    expect(top()).toBeGreaterThanOrEqual(10)
    fireEvent.click(screen.getByRole('button', { name: 'Marriages' }))
    const marriages = Math.max(
      ...fixture.turns.flatMap((turn) => turn.players.map((point) => point.marriages)),
    )
    expect(top()).toBeLessThanOrEqual(Math.max(4, marriages * 2))
  })
})

describe('ChronicleDialog chart labels', () => {
  async function openHouses(
    language: 'en' | 'fr' = 'en',
    chronicle: Chronicle = fixture,
  ) {
    renderChronicle(chronicle, {}, language)
    await openTab(language === 'en' ? 'Curves' : 'Courbes')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
  }

  it('shows the events that belong to the metric, with the shields of the houses concerned', async () => {
    await openHouses()
    // Influence: a fief founded, a hostage taken, weddings.
    const categories = (list: Element[]) =>
      [...new Set(list.map((label) => label.getAttribute('data-chart-label')))].sort()
    const houses = (label: Element) => label.getAttribute('data-chart-label-houses')
    expect(categories(labelsOf())).toEqual(['fief_founded', 'hostage', 'marriage'])
    expect(houses(labelsOf('fief_founded')[0])).toBe('P1')
    // A wedding is one cartouche with both shields; a hostage shows captor and victim.
    expect(labelsOf('marriage')).toHaveLength(3)
    expect(houses(labelsOf('marriage')[0])).toBe('P1 P2')
    expect(labelsOf('marriage')[0].querySelectorAll('[data-shield-icon]')).toHaveLength(2)
    expect(labelsOf('marriage')[0]).toHaveTextContent('ALA & CAL')
    expect(houses(labelsOf('hostage')[0])).toBe('P1 P3')
    expect(labelsOf('hostage')[0]).toHaveTextContent('Hostage HAL name')
    // Each turn with events has one bar.
    expect(document.querySelectorAll('[data-chart-bar]')).toHaveLength(3)

    fireEvent.click(screen.getByRole('button', { name: 'Territories' }))
    expect(categories(labelsOf())).toEqual(['annexation', 'conquest', 'prosperity'])
    expect(labelsOf('prosperity')[0]).toHaveTextContent('Village FGF')
    expect(houses(labelsOf('prosperity')[0])).toBe('P1')
    expect(houses(labelsOf('conquest')[0])).toBe('P2 P1')

    fireEvent.click(screen.getByRole('button', { name: 'Marriages' }))
    expect(categories(labelsOf())).toEqual(['bastard', 'claim', 'marriage'])
    expect(houses(labelsOf('bastard')[0])).toBe('P3')

    fireEvent.click(screen.getByRole('button', { name: 'Troops' }))
    expect(categories(labelsOf())).toEqual(['plague', 'sacrifice', 'slaughter'])
    expect(labelsOf('sacrifice')[0]).toHaveTextContent('Sacrifice -2')
    expect(houses(labelsOf('slaughter')[0])).toBe('P3')
    expect(labelsOf('plague')[0]).toHaveTextContent('Plague -2')
    expect(houses(labelsOf('plague')[0])).toBe('P2')

    fireEvent.click(screen.getByRole('button', { name: 'Resources' }))
    // The plague stays on the troops chart; resources keep what changes them.
    expect(categories(labelsOf())).toEqual(['bad_harvest', 'bad_weather', 'tax'])
    expect(labelsOf('bad_weather')[0]).toHaveTextContent('Bad weather')
    expect(labelsOf('bad_harvest')[0]).toHaveTextContent('Bad harvest')
    expect(houses(labelsOf('bad_weather')[0])).toBe('P3')
    expect(houses(labelsOf('bad_harvest')[0])).toBe('P1')
    // Two taxes levied: a lord on his fief, a house collecting a tithe.
    expect(labelsOf('tax')).toHaveLength(2)
    expect(labelsOf('tax')[0]).toHaveTextContent('Tax FFF')
    expect(houses(labelsOf('tax')[0])).toBe('P1')
    expect(labelsOf('tax')[1]).toHaveTextContent('Tithe RRR')
    expect(houses(labelsOf('tax')[1])).toBe('P3')

    fireEvent.click(screen.getByRole('button', { name: 'Nobles' }))
    expect(categories(labelsOf())).toEqual(['dignity', 'king'])
    expect(labelsOf('dignity')[0]).toHaveTextContent('Witch FAY name')
    expect(labelsOf('king')[0]).toHaveTextContent('King ALA')
  })

  it('raises the cartouche of the hovered bar and opens the list of its turn', async () => {
    await openHouses()
    const labelsAt = () =>
      [...document.querySelectorAll('[data-chart-label]')].map((label) =>
        label.getAttribute('data-chart-label'),
      )
    const before = labelsAt()
    fireEvent.mouseEnter(labelsOf('fief_founded')[0])
    // The hovered turn is drawn last, above the other cartouches.
    expect(labelsAt().slice(-3).sort()).toEqual(['fief_founded', 'hostage', 'marriage'])
    expect(before).not.toEqual(labelsAt().slice().reverse())
    const tooltip = screen.getByRole('status')
    expect(within(tooltip).getByText(/A fief is founded at FFF/)).toBeInTheDocument()
  })

  it('words the labels in French', async () => {
    await openHouses('fr')
    fireEvent.click(screen.getByRole('button', { name: 'Troupes' }))
    expect(labelsOf('slaughter')[0]).toHaveTextContent('Boucherie -3')
    fireEvent.click(screen.getByRole('button', { name: 'Ressources' }))
    expect(labelsOf('bad_weather')[0]).toHaveTextContent('Mauvais temps')
    expect(labelsOf('bad_harvest')[0]).toHaveTextContent('Mauvaise récolte')
    expect(labelsOf('tax')[0]).toHaveTextContent('Impôt FFF')
    expect(labelsOf('tax')[1]).toHaveTextContent('Dîme RRR')
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
  })

  it('filters by category, hides every label and remembers the choice across tabs', async () => {
    await openHouses()
    const filters = document.querySelector(
      '[data-chronicle-label-filters]',
    ) as HTMLElement
    const hostages = within(filters).getByRole('button', { name: 'Hostages' })
    expect(hostages).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(hostages)
    expect(hostages).toHaveAttribute('aria-pressed', 'false')
    expect(labelsOf('hostage')).toHaveLength(0)
    expect(labelsOf('marriage').length).toBeGreaterThan(0)

    const hide = within(filters).getByRole('switch', { name: 'Hide the labels' })
    fireEvent.click(hide)
    expect(hide).toHaveAttribute('aria-checked', 'true')
    expect(labelsOf()).toHaveLength(0)
    // The events stay readable by assistive technologies.
    const list = document.querySelector('[data-chronicle-events="score"]') as HTMLElement
    expect(within(list).getAllByRole('listitem').length).toBeGreaterThan(0)
    expect(list).toHaveTextContent('A fief is founded at FFF (Alice).')
    expect(list).not.toHaveTextContent('takes HAL name hostage')

    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    expect(labelsOf()).toHaveLength(0)
    expect(screen.getByRole('switch', { name: 'Hide the labels' })).toHaveAttribute(
      'aria-checked',
      'true',
    )
    fireEvent.click(screen.getByRole('switch', { name: 'Hide the labels' }))
    expect(labelsOf('fief_founded')).toHaveLength(1)
    expect(labelsOf('hostage')).toHaveLength(0)
  })

  it('folds the events beyond three on a turn into a +N that lists them all', async () => {
    const crowded: Chronicle = {
      ...fixture,
      highlights: [
        ...fixture.highlights,
        ...Array.from({ length: 4 }, (_, index) => ({
          turn: 0,
          header: fixture.turns[0].header,
          kind: 'claim' as const,
          players: ['P1'],
          nobles: ['ALA', `X${index}`],
          data: { house: 'P1', names: ['Alaric', `Heir ${index}`] },
        })),
      ],
    }
    await openHouses('en', crowded)
    fireEvent.click(screen.getByRole('button', { name: 'Marriages' }))
    const turnClaims = labelsOf('claim').filter((label) =>
      label.textContent?.includes('Alaric'),
    )
    expect(turnClaims).toHaveLength(3)
    const more = document.querySelector('[data-chart-more="0"]') as SVGElement
    expect(more).toHaveTextContent('+1')
    expect(more).toHaveAttribute('aria-label', 'Show the other event of this turn')
    fireEvent.click(more)
    const tooltip = screen.getByRole('status')
    expect(within(tooltip).getAllByText(/lays claim to the titles of/)).toHaveLength(4)
  })

  it('keeps the labels of a crowded chart from overlapping', async () => {
    await openHouses()
    fireEvent.click(screen.getByRole('button', { name: 'Marriages' }))
    const boxes = labelsOf().map((label) => {
      const text = label.querySelector('text') as SVGTextElement
      return { x: Number(text.getAttribute('x')), y: Number(text.getAttribute('y')) }
    })
    // Two labels on the same lane never share a position.
    expect(new Set(boxes.map((box) => `${box.x}/${box.y}`)).size).toBe(boxes.length)
  })

  it('puts a crest at the end of each curve, stacked apart where curves end together', async () => {
    const ending: Chronicle = {
      ...fixture,
      turns: fixture.turns.map((turn, index) =>
        index === fixture.turns.length - 1
          ? {
              ...turn,
              players: turn.players.map((point) => ({ ...point, score: 5 })),
            }
          : turn,
      ),
    }
    await openHouses('en', ending)
    const chart = document.querySelector('[data-chronicle-chart="score"]') as SVGElement
    const crests = [...chart.querySelectorAll('[data-end-crest]')]
    expect(crests.map((crest) => crest.getAttribute('data-end-crest'))).toEqual([
      'P1',
      'P2',
      'P3',
    ])
    const tops = crests.map((crest) =>
      Number(crest.querySelector('svg')?.getAttribute('y')),
    )
    const sorted = [...tops].sort((a, b) => a - b)
    sorted.slice(1).forEach((value, index) => {
      expect(value - sorted[index]).toBeGreaterThanOrEqual(16)
    })
  })

  it('draws the cartouches on the plot, anchored to their bars', async () => {
    await openHouses()
    const chart = document.querySelector('[data-chronicle-chart="score"]') as SVGElement
    expect(chart.getAttribute('viewBox')).toBe('0 0 720 360')
    for (const label of labelsOf()) {
      const points = (label.querySelector('polygon')?.getAttribute('points') ?? '')
        .split(' ')
        .map((pair) => pair.split(',').map(Number))
      const top = Math.min(...points.map((point) => point[1]))
      const bottom = Math.max(...points.map((point) => point[1]))
      expect(top).toBeGreaterThanOrEqual(44)
      expect(bottom).toBeLessThanOrEqual(360 - 34)
    }
  })

  it('names the spouses by their given name, without the form of address', async () => {
    const named: Chronicle = {
      ...fixture,
      highlights: fixture.highlights.map((highlight) =>
        highlight.kind === 'marriage' && highlight.turn === 1
          ? {
              ...highlight,
              data: { names: ['Sieur Rainaud de Blémont', 'Dame Hersende de Orgeval'] },
            }
          : highlight,
      ),
    }
    renderChronicle(named)
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    expect(labelsOf('marriage')[0]).toHaveTextContent('Rainaud & Hersende')
  })
})

describe('ChronicleDialog chart zoom and full screen', () => {
  async function openHouses(language: 'en' | 'fr' = 'en') {
    renderChronicle(fixture, {}, language)
    await openTab(language === 'en' ? 'Curves' : 'Courbes')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
  }
  const columns = () => document.querySelectorAll('[data-chronicle-column]').length
  const range = () => document.querySelector('[data-chronicle-zoom-range]')?.textContent

  it('zooms in and out, pans and resets, recomputing the visible turns', async () => {
    await openHouses()
    expect(columns()).toBe(4)
    expect(range()).toBe('Turns 1 to 4')
    expect(screen.getByRole('button', { name: 'Zoom out' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Reset zoom' })).toBeDisabled()

    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    expect(columns()).toBe(3)
    expect(range()).toBe('Turns 2 to 4')
    expect(document.querySelector('[data-chronicle-zoom-status]')).toHaveTextContent(
      'Showing turns 2 to 4 of 4',
    )
    // The labels and bars of the turn left out are gone, those kept are placed again.
    expect(document.querySelectorAll('[data-chart-bar]')).toHaveLength(3)
    fireEvent.click(screen.getByRole('button', { name: 'Earlier turns' }))
    expect(range()).toBe('Turns 1 to 3')
    // Turn 1 holds no event of the metric, turn 4 (left out now) holds one.
    expect(document.querySelectorAll('[data-chart-bar]')).toHaveLength(2)
    fireEvent.click(screen.getByRole('button', { name: 'Later turns' }))
    fireEvent.click(screen.getByRole('button', { name: 'Reset zoom' }))
    expect(columns()).toBe(4)
    expect(range()).toBe('Turns 1 to 4')
  })

  it('drops the bands and cartouches of the turns left out', async () => {
    await openHouses()
    expect(document.querySelectorAll('[data-alliance-band="P1+P2"]')).toHaveLength(2)
    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    fireEvent.click(screen.getByRole('button', { name: 'Earlier turns' }))
    fireEvent.click(screen.getByRole('button', { name: 'Zoom out' }))
    expect(columns()).toBe(4)
    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    fireEvent.click(screen.getByRole('button', { name: 'Later turns' }))
    // Turns 2 to 4: the first alliance (turn 2) and the second (turn 4) are both inside.
    expect(labelsOf('hostage')).toHaveLength(1)
    fireEvent.click(screen.getByRole('button', { name: 'Reset zoom' }))
    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    fireEvent.click(screen.getByRole('button', { name: 'Later turns' }))
    fireEvent.click(screen.getByRole('button', { name: 'Later turns' }))
    expect(range()).toBe('Turns 2 to 4')
  })

  it('zooms with the keys, and moves with the arrows', async () => {
    await openHouses()
    const chart = screen.getByRole('group', { name: /Chart: keys/ })
    fireEvent.keyDown(chart, { key: '+' })
    expect(range()).toBe('Turns 2 to 4')
    fireEvent.keyDown(chart, { key: 'ArrowLeft' })
    expect(range()).toBe('Turns 1 to 3')
    fireEvent.keyDown(chart, { key: 'ArrowRight' })
    expect(range()).toBe('Turns 2 to 4')
    fireEvent.keyDown(chart, { key: '-' })
    expect(range()).toBe('Turns 1 to 4')
    fireEvent.keyDown(chart, { key: '+' })
    fireEvent.keyDown(chart, { key: '0' })
    expect(range()).toBe('Turns 1 to 4')
  })

  it('zooms to the turns a brush covers', async () => {
    await openHouses()
    const svg = document.querySelector('[data-chronicle-chart]') as SVGSVGElement
    Object.defineProperty(svg, 'getBoundingClientRect', {
      configurable: true,
      value: () =>
        ({
          left: 0,
          top: 0,
          width: 720,
          height: 360,
          right: 720,
          bottom: 360,
        }) as DOMRect,
    })
    // Turns sit at x = 44, 214, 384, 554 (plot from 44 to 674, four turns).
    fireEvent.mouseDown(svg, { clientX: 200, clientY: 200 })
    fireEvent.mouseMove(svg, { clientX: 400, clientY: 200 })
    expect(document.querySelector('[data-chart-brush]')).not.toBeNull()
    fireEvent.mouseUp(svg)
    expect(document.querySelector('[data-chart-brush]')).toBeNull()
    // Two turns are widened to the least a zoom shows (three).
    expect(range()).toBe('Turns 2 to 4')
    expect(columns()).toBe(3)
  })

  it('zooms with Ctrl and the wheel and moves with Shift and the wheel', async () => {
    await openHouses()
    const svg = document.querySelector('[data-chronicle-chart]') as SVGSVGElement
    Object.defineProperty(svg, 'getBoundingClientRect', {
      configurable: true,
      value: () =>
        ({
          left: 0,
          top: 0,
          width: 720,
          height: 360,
          right: 720,
          bottom: 360,
        }) as DOMRect,
    })
    fireEvent.wheel(svg, { deltaY: -100 })
    expect(range()).toBe('Turns 1 to 4')
    fireEvent.wheel(svg, { deltaY: -100, ctrlKey: true, clientX: 44 })
    expect(range()).toBe('Turns 1 to 3')
    fireEvent.wheel(svg, { deltaY: 100, shiftKey: true })
    expect(range()).toBe('Turns 2 to 4')
  })

  it('goes full screen and back, keeping the zoom, with the chips reachable', async () => {
    const props = renderChronicle()
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    const toggle = screen.getByRole('button', { name: 'Full screen' })
    expect(toggle).toHaveAttribute('aria-pressed', 'false')
    fireEvent.click(toggle)
    const section = document.querySelector('[data-chronicle-chart-section="full"]')
    expect(section).not.toBeNull()
    expect(section).toHaveClass('fixed', 'inset-0')
    expect(
      within(section as HTMLElement).getByRole('button', { name: 'Troops' }),
    ).toBeInTheDocument()
    expect(
      within(section as HTMLElement).getByRole('switch', { name: 'Hide the labels' }),
    ).toBeInTheDocument()
    expect(range()).toBe('Turns 2 to 4')
    // Esc leaves the full screen, not the dialog.
    fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(document.querySelector('[data-chronicle-chart-section]')).toBeNull()
    expect(props.onOpenChange).not.toHaveBeenCalled()
    expect(range()).toBe('Turns 2 to 4')
    fireEvent.click(screen.getByRole('button', { name: 'Full screen' }))
    fireEvent.click(screen.getByRole('button', { name: 'Leave full screen' }))
    expect(document.querySelector('[data-chronicle-chart-section]')).toBeNull()
  })

  it('speaks French', async () => {
    await openHouses('fr')
    fireEvent.click(screen.getByRole('button', { name: 'Zoomer' }))
    expect(range()).toBe('Tours 2 à 4')
    expect(screen.getByRole('button', { name: 'Plein écran' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Réinitialiser le zoom' })).toBeEnabled()
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
  })
})

describe('ChronicleDialog chart size and toolbar', () => {
  // A ResizeObserver whose callbacks the test fires after changing the measured box.
  const resizes: Array<() => void> = []
  class ControlledObserver {
    constructor(callback: () => void) {
      resizes.push(callback)
    }

    observe() {}

    unobserve() {}

    disconnect() {}
  }
  const resize = (width: number, height: number) => {
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
      width,
      height,
    } as DOMRect)
    act(() => resizes.forEach((callback) => callback()))
  }
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    resizes.length = 0
  })

  async function openCurves(chronicle: Chronicle = fixture) {
    vi.stubGlobal('ResizeObserver', ControlledObserver)
    renderChronicle(chronicle)
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
  }
  const chart = () => document.querySelector('[data-chronicle-chart]') as SVGSVGElement
  const glyphs = () => ({
    fonts: [...chart().querySelectorAll('text')].map((node) =>
      node.getAttribute('font-size'),
    ),
    strokes: [...chart().querySelectorAll('[data-series] polyline')].map((node) =>
      node.getAttribute('stroke-width'),
    ),
    crests: [...chart().querySelectorAll('[data-end-crest] svg')].map(
      (node) => `${node.getAttribute('width')}x${node.getAttribute('height')}`,
    ),
    cartouches: [...chart().querySelectorAll('[data-chart-label] polygon')].map(
      (node) => {
        const ys = (node.getAttribute('points') ?? '')
          .split(' ')
          .map((pair) => Number(pair.split(',')[1]))
        return Math.max(...ys) - Math.min(...ys)
      },
    ),
  })

  it('puts a compact icon toolbar under the chart, before the legend', async () => {
    await openCurves()
    const toolbar = document.querySelector('[data-chronicle-zoom]') as HTMLElement
    expect(
      chart().compareDocumentPosition(toolbar) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
    const legend = document.querySelector('[data-chart-legend="P1"]') as HTMLElement
    expect(
      toolbar.compareDocumentPosition(legend) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
    for (const name of [
      'Zoom in',
      'Zoom out',
      'Earlier turns',
      'Later turns',
      'Reset zoom',
      'Full screen',
    ]) {
      const button = within(toolbar).getByRole('button', { name })
      expect(button).toHaveAttribute('title', name)
      expect(button.textContent).toBe('')
      expect(button.querySelector('svg')).not.toBeNull()
    }
    expect(toolbar).toHaveTextContent('Turns 1 to 4')
  })

  it('draws at the real size of its room, with the same glyphs in full screen', async () => {
    await openCurves()
    expect(chart().getAttribute('viewBox')).toBe('0 0 720 360')
    const normal = glyphs()
    fireEvent.click(screen.getByRole('button', { name: 'Full screen' }))
    resize(1400, 800)
    expect(chart().getAttribute('viewBox')).toBe('0 0 1400 800')
    expect(chart().getAttribute('width')).toBe('1400')
    expect(chart().getAttribute('height')).toBe('800')
    // A bigger room shows more room, not bigger glyphs.
    expect(glyphs()).toEqual(normal)
    // The plot follows the room: the last turn sits at the right of the wider plot.
    const columns = [...document.querySelectorAll('[data-chronicle-column]')]
    const last = columns[columns.length - 1]
    expect(
      Number(last.getAttribute('x')) + Number(last.getAttribute('width')),
    ).toBeCloseTo(1400 - 46 + (1400 - 44 - 46) / 3 / 2, 3)
  })

  it('keeps the width of the room in normal mode, with a bounded height', async () => {
    await openCurves()
    resize(1000, 5)
    expect(chart().getAttribute('width')).toBe('1000')
    expect(chart().getAttribute('height')).toBe('400')
  })
})

describe('ChronicleDialog calamity shields', () => {
  const withHit = (players: string[]): Chronicle => ({
    ...fixture,
    highlights: fixture.highlights.map((highlight) =>
      highlight.kind === 'calamity' ? { ...highlight, players } : highlight,
    ),
  })
  async function openResources(chronicle: Chronicle) {
    renderChronicle(chronicle)
    await openTab('Curves')
    await waitFor(() =>
      expect(document.querySelector('[data-chronicle-chart]')).not.toBeNull(),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Resources' }))
  }

  it('shows the shields of the houses hit and names them in the tooltip', async () => {
    await openResources(withHit(['P2', 'P3']))
    const label = labelsOf('bad_weather')[0]
    expect(label.getAttribute('data-chart-label-houses')).toBe('P2 P3')
    expect(label.querySelectorAll('[data-shield-icon]')).toHaveLength(2)
    expect(label.querySelector('[data-chart-label-extra]')).toBeNull()
    expect(label.querySelector('title')).toHaveTextContent('(houses hit: Bob, Carl)')
    fireEvent.mouseEnter(label)
    expect(screen.getByRole('status')).toHaveTextContent('(houses hit: Bob, Carl)')
  })

  it('caps the shields and folds the others into a +N', async () => {
    await openResources(withHit(['P1', 'P2', 'P3']))
    const label = labelsOf('bad_weather')[0]
    expect(label.querySelectorAll('[data-shield-icon]')).toHaveLength(2)
    expect(label.querySelector('[data-chart-label-extra]')).toHaveTextContent('+1')
    expect(label.getAttribute('aria-label')).toContain('Alice, Bob, Carl')
  })

  it('shows no shield when the report names no house', async () => {
    await openResources(withHit([]))
    const label = labelsOf('bad_weather')[0]
    expect(label.querySelector('[data-shield-icon]')).toBeNull()
    expect(label.querySelector('title')?.textContent).not.toContain('houses hit')
  })
})

describe('ChronicleDialog awards state the exact facts', () => {
  /** An open disclosure mounts its list: the toggle event is fired by hand. */
  const openFeats = (card: HTMLElement) =>
    card.querySelectorAll('details').forEach((details) => {
      details.open = true
      fireEvent(details, new Event('toggle'))
    })
  const award = (kind: string, open = true) => {
    const card = document.querySelector(`[data-chronicle-award="${kind}"]`) as HTMLElement
    if (open) openFeats(card)
    return card
  }

  it('lists every victory of the sword of honor in a collapsed disclosure', async () => {
    const props = renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const sword = award('sword_of_honor', false)
    expect(
      within(sword).getByText(/the last at Avallon against Bob \(/),
    ).toBeInTheDocument()
    const details = sword.querySelector('details') as HTMLDetailsElement
    expect(details.open).toBe(false)
    expect(within(details).getByText('See the 2 feats')).toBeInTheDocument()
    // The list is only mounted once the disclosure has been opened.
    expect(details.querySelectorAll('[data-chronicle-feat]')).toHaveLength(0)
    openFeats(sword)
    const items = details.querySelectorAll('[data-chronicle-feat]')
    expect(items).toHaveLength(2)
    expect(items[0]).toHaveTextContent(
      'Spring of year 1: victory at Avallon against Bob (attack).',
    )
    fireEvent.click(within(items[1] as HTMLElement).getByRole('button'))
    expect(props.onOpenReport).toHaveBeenCalledWith(1)
  })

  it('lists the combats of the field of mars and the assaults of the rampart', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const mars = award('field_of_mars').querySelectorAll('[data-chronicle-feat]')
    expect(mars).toHaveLength(4)
    expect(mars[2]).toHaveTextContent('Alice, Bob clash at Avallon; house Bob wins')
    const rampart = award('unbreached_rampart').querySelectorAll('[data-chronicle-feat]')
    expect(rampart).toHaveLength(2)
    expect(rampart[0]).toHaveTextContent('assault by Alice; house Bob wins.')
  })

  it('tells what made the rising star shine and how the last breath came', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    expect(award('rising_star')).toHaveTextContent(
      'caught the eye of the court 1 turn after joining it: the title of Barony granted at FFF',
    )
    expect(award('last_breath')).toHaveTextContent(
      'assassination at Avallon, ordered by house Alice',
    )
  })

  it('words the gallant in the feminine with her spouses, in French', async () => {
    renderChronicle(fixture, {}, 'fr')
    await openTab('Chronique')
    expect(await screen.findByRole('heading', { name: 'La Galante' })).toBeInTheDocument()
    const gallant = award('gallant')
    expect(gallant).toHaveTextContent('a été mariée 2 fois')
    expect(within(gallant).getByText('Voir les 2 unions')).toBeInTheDocument()
    const unions = gallant.querySelectorAll('[data-chronicle-feat]')
    expect(unions[0]).toHaveTextContent(
      'noces avec CAL name (maison Bob) ; union dissoute : Printemps de l’an 1',
    )
    expect(unions[1]).toHaveTextContent('union encore en vigueur à la fin de la partie')
    expect(award('masked_lady')).toHaveTextContent('la dignité de Sorcière')
    expect(award('masked_lady')).toHaveTextContent('jusqu’à la fin de la partie')
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
  })

  it('keeps the masculine for a male gallant', async () => {
    const male: Chronicle = {
      ...fixture,
      awards: fixture.awards.map((a) =>
        a.kind === 'gallant' ? { ...a, laureate: { ...a.laureate, sex: 'male' } } : a,
      ),
    }
    renderChronicle(male, {}, 'fr')
    await openTab('Chronique')
    expect(await screen.findByRole('heading', { name: 'Le Galant' })).toBeInTheDocument()
    expect(award('gallant')).toHaveTextContent('a été marié 2 fois')
  })

  it('names the houses hit by a calamity and the cause of a death', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    expect(
      document.querySelector('[data-chronicle-highlight="calamity"]'),
    ).toHaveTextContent('houses hit: Alice, Bob.')
    const deaths = document.querySelectorAll('[data-chronicle-highlight="death"]')
    expect(deaths[0]).toHaveTextContent('Death of IAN (Carl): famine.')
    expect(deaths[1]).toHaveTextContent('assassination.')
  })

  it('tells only the villages that appear', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const villages = document.querySelectorAll('[data-chronicle-highlight="prosperity"]')
    expect(villages).toHaveLength(1)
    expect(villages[0]).toHaveTextContent('A new village is born at FGF.')
  })

  it('names the office of an election, the winner of a battle and the way of an execution', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const first = (kind: string) =>
      document.querySelector(`[data-chronicle-highlight="${kind}"]`)
    expect(first('election')).toHaveTextContent('Election of the king:')
    expect(first('battle')).toHaveTextContent(/Battle of .* \(.*\): victory of /)
  })

  it('lists the changes of hands of the banner and names its holder', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const banner = award('wandering_banner')
    expect(banner).toHaveTextContent('and it ends in the hands of Bob.')
    expect(within(banner).getByText('See the 2 changes of hands')).toBeInTheDocument()
    const items = banner.querySelectorAll('[data-chronicle-feat]')
    expect(items).toHaveLength(2)
    expect(items[0]).toHaveTextContent('CCC passes from Alice to Bob (by force of arms).')
  })

  it('lists the misfortunes of the cursed fief as the citation counts them', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const cursed = award('cursed_fief')
    expect(within(cursed).getByText('See the 4 misfortunes')).toBeInTheDocument()
    const items = [...cursed.querySelectorAll('[data-chronicle-feat]')]
    expect(items).toHaveLength(4)
    expect(items[0]).toHaveTextContent('The plague ravages the lands near RRR.')
    expect(items[1]).toHaveTextContent('FFF passes from Alice to Bob (by conquest')
    expect(items.filter((item) => /occupies/.test(item.textContent ?? ''))).toHaveLength(
      2,
    )
  })

  it('lists the elections the kingmaker decided, in French', async () => {
    renderChronicle(fixture, {}, 'fr')
    await openTab('Chronique')
    await screen.findByText('Faits du règne')
    const kingmaker = award('kingmaker')
    expect(within(kingmaker).getByText('Voir les 2 élections')).toBeInTheDocument()
    const items = kingmaker.querySelectorAll('[data-chronicle-feat]')
    expect(items[0]).toHaveTextContent(
      'élection du roi, ALA name (maison Alice) l’emporte avec 2 voix de la maison Bob.',
    )
    expect(screen.queryAllByText(/\{\w+\}/)).toHaveLength(0)
  })

  const shieldsOf = (root: Element | null, scope = '') =>
    [...(root?.querySelectorAll(`${scope} [data-chronicle-shield]`) ?? [])].map(
      (shield) => shield.getAttribute('aria-label'),
    )

  it('shows the shields of the houses that fought on the field of mars', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const mars = award('field_of_mars')
    const row = mars.querySelector('[data-chronicle-shields="belligerents"]')
    expect(shieldsOf(row)).toEqual(['Alice', 'Bob'])
    const line = mars.querySelectorAll('[data-chronicle-feat]')[2]
    expect(shieldsOf(line)).toEqual(['Bob, winner', 'Alice'])
    expect(line.querySelector('[data-chronicle-shield-winner]')).not.toBeNull()
  })

  it('shows the successive holders of the banner and the passing of each line', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const banner = award('wandering_banner')
    expect(shieldsOf(banner.querySelector('[data-chronicle-shields="holders"]'))).toEqual(
      ['Alice', 'Bob'],
    )
    const line = banner.querySelectorAll('[data-chronicle-feat]')[0]
    expect(shieldsOf(line)).toEqual(['Alice', 'Bob'])
    expect(line.textContent).toContain('→')
  })

  it('puts the shields of the houses concerned beside each fact of the timeline', async () => {
    renderChronicle()
    await openTab('Chronicle')
    await screen.findByText('Events of the reign')
    const row = (kind: string) =>
      document.querySelector(`[data-chronicle-highlight="${kind}"]`)
    expect(shieldsOf(row('battle'))).toEqual(['Alice, winner', 'Bob'])
    expect(shieldsOf(row('marriage'))).toEqual(['Alice', 'Bob'])
    expect(shieldsOf(row('fief_conquered'))).toEqual(['Alice', 'Bob'])
    expect(shieldsOf(row('hostage_captured'))).toEqual(['Alice', 'Carl'])
    expect(shieldsOf(row('calamity'))).toEqual(['Alice', 'Bob'])
    expect(shieldsOf(row('death'))).toEqual(['Carl'])
    expect(row('battle')?.querySelector('[role="img"]')).toHaveAttribute(
      'title',
      'Alice, winner',
    )
  })
})
