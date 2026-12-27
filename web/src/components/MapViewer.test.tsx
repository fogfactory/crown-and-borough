import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { MapViewer } from '@/components/MapViewer'
import { DRAFT_INTENTION_OPACITY } from '@/lib/map-palette'
import { HERALDIC_TEXT_COLORS } from '@/lib/region-color'
import { buildIntentions } from '@/lib/intent-overlay'
import { draftOrders } from '@/test/parse-orders'
import type { Intention } from '@/lib/intent-overlay'
import type { WinterIntention } from '@/lib/winter-overlay'
import type { Fief, MapData, Order, StateData, SupplyLine } from '@/types'

const map: MapData = {
  territories: [
    {
      id: 'ROS',
      name: 'Alpilles',
      terrain: 'plain',
      village: false,
      points: [
        [0, 0],
        [50, 0],
        [50, 50],
        [0, 50],
      ],
      borders: [{ id: 'BRU', kind: 'none' }],
    },
    {
      id: 'BRU',
      name: 'Brisecote',
      terrain: 'forest',
      village: false,
      points: [
        [50, 0],
        [100, 0],
        [100, 50],
        [50, 50],
      ],
      borders: [{ id: 'ROS', kind: 'none' }],
    },
  ],
}

const state: StateData = {
  turn: 1,
  season: 'spring',
  phase: 'regular',
  players: [],
  territories: [
    { id: 'ROS', owner: 'P1', resources: 0, army: null, infrastructures: [] },
    { id: 'BRU', owner: 'P2', resources: 0, army: null, infrastructures: [] },
  ],
  nobles: [],
}

function nobleMarkers(svg: SVGSVGElement): Element[] {
  const livingLayer = svg.querySelector('g[aria-label="Live layer"]')
  return Array.from(livingLayer?.querySelectorAll(':scope > g > g[transform]') ?? [])
}

function renderMap(
  testMap: MapData = map,
  testState: StateData = state,
  onSelect = vi.fn(),
  supply: SupplyLine | null = null,
  intentions: Intention[] = [],
  showIntentions = true,
  intentionsColor = '#a84632',
  showRegions = false,
  winterIntentions: WinterIntention[] = [],
  showWinterOrders = true,
) {
  const result = render(
    <MapViewer
      map={testMap}
      state={testState}
      onSelect={onSelect}
      supply={supply}
      intentions={intentions}
      winterIntentions={winterIntentions}
      showIntentions={showIntentions}
      showWinterOrders={showWinterOrders}
      intentionsColor={intentionsColor}
      showRegions={showRegions}
    />,
  )
  const svg = result.container.querySelector(
    'svg[aria-label="Territory map"]',
  ) as SVGSVGElement | null
  const firstTerritory = result.container.querySelector(
    '[data-territory-id="ROS"]',
  ) as SVGPathElement | null

  if (!svg || !firstTerritory) {
    throw new Error('Map test fixture did not render the expected SVG elements')
  }

  return { ...result, firstTerritory, onSelect, svg }
}

function renderMapWithColors(testState: StateData) {
  const result = render(
    <MapViewer map={map} state={testState} onSelect={vi.fn()} showTerritoryColors />,
  )
  const svg = result.container.querySelector(
    'svg[aria-label="Territory map"]',
  ) as SVGSVGElement
  return { ...result, svg }
}

function pointerPosition(
  clientX = 100,
  clientY = 100,
  pointerType: 'mouse' | 'touch' = 'mouse',
) {
  return { button: 0, clientX, clientY, pointerId: 1, pointerType }
}

function clickTarget(svg: SVGSVGElement, target: Element, clientX = 100) {
  fireEvent.pointerDown(target, pointerPosition(clientX))
  fireEvent.pointerUp(svg, pointerPosition(clientX))
}

describe('MapViewer selection and panning', () => {
  it('does not render the legend inside the map canvas', () => {
    renderMap()

    expect(screen.queryByText('Légende')).not.toBeInTheDocument()
  })

  it('selects and toggles a territory with a left click', () => {
    const { firstTerritory, onSelect, svg } = renderMap()

    const now = vi.spyOn(Date, 'now')
    now.mockReturnValue(1000)
    clickTarget(svg, firstTerritory)
    expect(onSelect).toHaveBeenLastCalledWith('ROS')

    // Slower than a double click.
    now.mockReturnValue(2000)
    clickTarget(svg, firstTerritory)
    now.mockRestore()
    expect(onSelect).toHaveBeenLastCalledWith(null)
  })

  it('clears the selection when the SVG background is clicked', () => {
    const { firstTerritory, onSelect, svg } = renderMap()
    const background = svg.querySelector('rect')

    if (!background) {
      throw new Error('Map test fixture did not render the SVG background')
    }

    clickTarget(svg, firstTerritory)
    clickTarget(svg, background, 900)

    expect(onSelect).toHaveBeenLastCalledWith(null)
  })

  it('uses the same toggle rule for keyboard selection', () => {
    const { firstTerritory, onSelect } = renderMap()

    fireEvent.keyDown(firstTerritory, { key: 'Enter' })
    expect(onSelect).toHaveBeenLastCalledWith('ROS')

    fireEvent.keyDown(firstTerritory, { key: ' ' })
    expect(onSelect).toHaveBeenLastCalledWith(null)
  })

  it('pans after the drag threshold without selecting the territory', async () => {
    const { firstTerritory, onSelect, svg } = renderMap()
    const mapGroup = svg.querySelector('g[transform]')

    if (!mapGroup) {
      throw new Error('Map test fixture did not render the transformed map group')
    }

    fireEvent.pointerDown(firstTerritory, pointerPosition())
    fireEvent.pointerMove(firstTerritory, { ...pointerPosition(300), buttons: 1 })
    fireEvent.pointerUp(svg, pointerPosition(300))

    expect(onSelect).not.toHaveBeenCalled()
    await waitFor(() => {
      expect(mapGroup).not.toHaveAttribute('transform', 'translate(0 0) scale(1)')
    })
  })

  it('keeps a sub-threshold movement as a click', () => {
    const { firstTerritory, onSelect, svg } = renderMap()

    fireEvent.pointerDown(firstTerritory, pointerPosition())
    fireEvent.pointerMove(svg, { ...pointerPosition(110), buttons: 1 })
    fireEvent.pointerUp(svg, pointerPosition(110))

    expect(onSelect).toHaveBeenLastCalledWith('ROS')
  })

  it('keeps touch dragging as a pan without selecting', async () => {
    const { firstTerritory, onSelect, svg } = renderMap()
    const mapGroup = svg.querySelector('g[transform]')

    if (!mapGroup) {
      throw new Error('Map test fixture did not render the transformed map group')
    }

    fireEvent.pointerDown(firstTerritory, pointerPosition(100, 100, 'touch'))
    fireEvent.pointerMove(svg, {
      ...pointerPosition(300, 100, 'touch'),
      buttons: 1,
    })
    fireEvent.pointerUp(svg, pointerPosition(300, 100, 'touch'))

    expect(onSelect).not.toHaveBeenCalled()
    await waitFor(() => {
      expect(mapGroup).not.toHaveAttribute('transform', 'translate(0 0) scale(1)')
    })
  })
})

describe('MapViewer winter overlay', () => {
  it('renders translucent winter markers and stacks errors by territory', () => {
    const winterState: StateData = {
      ...state,
      season: 'winter',
      phase: 'winter',
      territories: state.territories.map((territory) =>
        territory.id === 'ROS'
          ? {
              ...territory,
              infrastructures: [{ type: 'village' as const, level: 1 }],
            }
          : territory,
      ),
    }
    const winterIntentions: WinterIntention[] = [
      {
        kind: 'build',
        line: 1,
        valid: true,
        source: 'draft',
        territory: 'ROS',
        infrastructure: 'castle',
        level: 1,
        label: 'C C ROS',
      },
      {
        kind: 'recruit_troop',
        line: 2,
        valid: true,
        source: 'draft',
        territory: 'ROS',
        label: 'R T ROS',
      },
      {
        kind: 'error',
        line: 3,
        valid: false,
        source: 'draft',
        territory: 'ROS',
        reason: 'noble_requires_owned_army',
        label: 'R N ROS',
      },
      {
        kind: 'error',
        line: 4,
        valid: false,
        source: 'draft',
        territory: 'ROS',
        reason: 'troop_requires_adjacent_noble',
        label: 'R T ROS',
      },
    ]
    const actionIntentions: Intention[] = [
      {
        armyTerritory: 'ROS',
        position: 'ROS',
        from: [25, 25],
        type: 'attack',
        turn: 1,
        turnLabel: '1',
        source: 'chain',
        label: 'ROS A BRU',
        segments: [{ from: [25, 25], to: [75, 25], kind: 'attack' }],
      },
    ]
    const { svg } = renderMap(
      map,
      winterState,
      vi.fn(),
      null,
      actionIntentions,
      true,
      '#a84632',
      false,
      winterIntentions,
    )

    const overlay = svg.querySelector('[data-winter-orders-overlay="true"]')
    expect(overlay).toBeInTheDocument()
    expect(overlay).toHaveAttribute('aria-label', 'Winter orders overlay')
    expect(svg.querySelector('g[aria-label="Winter veil"]')).toBeInTheDocument()
    expect(overlay?.querySelector('[data-winter-error="true"]')).toBeInTheDocument()
    expect(overlay?.querySelectorAll('[data-winter-error="true"]').length).toBe(2)
    const ghost = overlay?.querySelector('g[data-winter-ghost="true"]')
    expect(ghost).toBeInTheDocument()
    expect(ghost?.querySelector('circle')).toHaveAttribute('r', '18.5')
    expect(ghost?.querySelector('path[fill="#fff8e7"]')).toBeInTheDocument()
    const liseré = ghost?.querySelector('path[stroke="#30291f"]')
    expect(liseré).toHaveAttribute('stroke-width', '10')
    expect(liseré).not.toHaveAttribute('stroke-opacity')
    expect(overlay?.textContent).toContain('+1')

    const actionOverlay = svg.querySelector('g[aria-label="Intentions overlay"]')
    const winterVeil = svg.querySelector('g[aria-label="Winter veil"]')
    // Installed chains and winter orders both read above the winter veil.
    expect(winterVeil?.compareDocumentPosition(actionOverlay as Node)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )
    expect(winterVeil?.compareDocumentPosition(overlay as Node)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )
  })

  it('offers the winter orders checkbox only in winter', () => {
    for (const [season, expected] of [
      ['winter', true],
      ['spring', false],
    ] as const) {
      const { unmount } = render(
        <MapViewer
          map={map}
          state={{ ...state, season }}
          displayToggles={[
            {
              id: 'intentions',
              label: 'legend.intentions',
              checked: true,
              onChange: vi.fn(),
            },
            {
              id: 'winterOrders',
              label: 'legend.winterOrders',
              checked: true,
              onChange: vi.fn(),
              when: (current) => current.season === 'winter',
            },
          ]}
        />,
      )
      fireEvent.click(screen.getByRole('button', { name: /Show legend: Display/ }))
      expect(screen.queryByText('Winter orders overlay') !== null).toBe(expected)
      unmount()
    }
  })

  it('toggles winter orders and army movements independently', () => {
    const winterState: StateData = { ...state, season: 'winter', phase: 'winter' }
    const winterIntentions: WinterIntention[] = [
      {
        kind: 'fief_found',
        line: 1,
        valid: true,
        source: 'draft',
        color: '#a84632',
        territory: 'ROS',
        territories: ['ROS'],
        label: 'T F HUG ROS',
        player: 'P1',
      },
    ]
    const winterOnly = renderMap(
      map,
      winterState,
      vi.fn(),
      null,
      [],
      false,
      '#a84632',
      false,
      winterIntentions,
      true,
    )
    expect(
      winterOnly.svg.querySelector('[data-winter-orders-overlay="true"]'),
    ).toBeInTheDocument()
    winterOnly.unmount()

    const movementsOnly = renderMap(
      map,
      winterState,
      vi.fn(),
      null,
      [],
      true,
      '#a84632',
      false,
      winterIntentions,
      false,
    )
    expect(
      movementsOnly.svg.querySelector('[data-winter-orders-overlay="true"]'),
    ).not.toBeInTheDocument()
  })

  it('renders orange warnings next to markers for resource-short orders', () => {
    const winterState: StateData = {
      ...state,
      season: 'winter',
      phase: 'winter',
    }
    const winterIntentions: WinterIntention[] = [
      {
        kind: 'build',
        line: 1,
        valid: true,
        warning: true,
        source: 'draft',
        territory: 'ROS',
        infrastructure: 'castle',
        level: 1,
        reason: 'insufficient_resources',
        label: 'C C ROS',
      },
      {
        kind: 'recruit_troop',
        line: 2,
        valid: true,
        warning: true,
        source: 'draft',
        territory: 'ROS',
        reason: 'insufficient_resources',
        label: 'R T ROS',
      },
    ]
    const { svg } = renderMap(
      map,
      winterState,
      vi.fn(),
      null,
      [],
      true,
      '#a84632',
      false,
      winterIntentions,
    )

    const overlay = svg.querySelector('[data-winter-orders-overlay="true"]')
    expect(overlay).toBeInTheDocument()
    expect(overlay?.querySelectorAll('[data-winter-warning="true"]').length).toBe(2)
    expect(overlay?.querySelector('[data-winter-error="true"]')).not.toBeInTheDocument()
    expect(overlay?.querySelectorAll('g[data-winter-ghost="true"]').length).toBe(1)
  })
})

describe('MapViewer territorial overlays', () => {
  describe('player colour layer', () => {
    const players = [
      { id: 'P1', name: 'One', color: '#112233' },
      { id: 'P2', name: 'Two', color: '#445566' },
    ] as StateData['players']
    const fiefs = [
      { capital: 'ROS', title: 'barony', owner: 'P1', territories: ['ROS'] },
    ] as StateData['fiefs']
    const withArmy = (id: string, owner: string): StateData['territories'] =>
      state.territories.map((territory) =>
        territory.id === id
          ? { ...territory, army: { owner, size: 3, chain: null } }
          : territory,
      ) as StateData['territories']

    it('is hidden unless enabled', () => {
      const { svg } = renderMap(map, { ...state, players, fiefs })
      expect(svg.querySelector('[data-territory-colors]')).toBeNull()
    })

    it('washes controlled territories in their controller colour', () => {
      const { svg } = renderMapWithColors({ ...state, players, fiefs })
      expect(svg.querySelector('[data-territory-color="ROS"]')).toHaveAttribute(
        'fill',
        '#112233',
      )
      // BRU is neither a fief nor a player capital, and no army holds it.
      expect(svg.querySelector('[data-territory-color="BRU"]')).toBeNull()
      expect(svg.querySelector('[data-territory-occupied]')).toBeNull()
    })

    it('hatches in the occupier colour over the controller wash', () => {
      const { svg } = renderMapWithColors({
        ...state,
        players,
        fiefs,
        territories: withArmy('ROS', 'P2'),
      })
      expect(svg.querySelector('[data-territory-color="ROS"]')).toHaveAttribute(
        'fill',
        '#112233',
      )
      expect(svg.querySelector('[data-territory-occupied="ROS"]')).toHaveAttribute(
        'fill',
        'url(#territory-hatch-P2)',
      )
      expect(svg.querySelector('pattern#territory-hatch-P2 rect')).toHaveAttribute(
        'fill',
        '#445566',
      )
    })

    it('sits under the borders, the selection and the shields', () => {
      const { svg } = renderMapWithColors({ ...state, players, fiefs })
      const colors = svg.querySelector('[data-territory-colors]')
      const targets = [
        svg.querySelector('g[aria-label="Borders"]'),
        svg.querySelector('g[aria-label="Selection"]'),
        svg.querySelector('[data-ownership-badge="P1"]'),
      ]
      for (const target of targets) {
        expect(target).toBeInTheDocument()
        expect(colors?.compareDocumentPosition(target as Node)).toBe(
          Node.DOCUMENT_POSITION_FOLLOWING,
        )
      }
    })

    it('hatches an uncontrolled territory held by an army without any wash', () => {
      const { svg } = renderMapWithColors({
        ...state,
        players,
        fiefs,
        territories: withArmy('BRU', 'P2'),
      })
      expect(svg.querySelector('[data-territory-occupied="BRU"]')).toBeInTheDocument()
      expect(svg.querySelector('[data-territory-color="BRU"]')).toBeNull()
    })
  })

  it('renders canonical territory trigrams from territory ids', () => {
    renderMap()

    expect(screen.getByText('ROS')).toBeInTheDocument()
    expect(screen.getByText('BRU')).toBeInTheDocument()
  })

  it('renders visible regional boundaries and seed markers', () => {
    const regionMap: MapData = {
      ...map,
      territories: map.territories.map((territory) => ({ ...territory, village: true })),
      regions: [
        { id: 'RROS', seed: 'ROS', territories: ['ROS'] },
        { id: 'RBRU', seed: 'BRU', territories: ['BRU'] },
      ],
    }
    const { svg } = renderMap(
      regionMap,
      {
        ...state,
        activeRegionEffects: [
          { kind: 'fair_weather', regionSeed: 'ROS', season: 'spring', year: 1 },
          { kind: 'famine', regionSeed: 'BRU', season: 'spring', year: 1 },
        ],
      },
      vi.fn(),
      null,
      [],
      true,
      '#a84632',
      true,
    )

    expect(svg.querySelector('g[aria-label="Regional boundaries"]')).toBeInTheDocument()
    expect(svg.querySelectorAll('[data-region-fill]').length).toBe(0)
    expect(svg.querySelectorAll('[data-region-pattern]').length).toBe(0)
    expect(svg.querySelectorAll('[data-region-ring]').length).toBe(2)
    expect(svg.querySelectorAll('[data-region-boundary="true"]').length).toBe(0)
    expect(svg.querySelectorAll('[data-region-seed]').length).toBe(0)
    expect(svg.querySelectorAll('[data-region-band]').length).toBe(2)
    expect(svg.querySelectorAll('[data-region-label]').length).toBe(2)
    expect(screen.getByText('Bishopric of Alpilles (ROS)')).toBeInTheDocument()
    expect(screen.getByText('Bishopric of Brisecote (BRU)')).toBeInTheDocument()
    expect(
      svg.querySelector('[data-region-effect-kind="fair_weather"]'),
    ).toBeInTheDocument()
    expect(svg.querySelector('[data-region-effect-kind="famine"]')).toBeInTheDocument()
  })

  it('renders one uniquely keyed band per stretch when a region touches the edge twice', () => {
    // ROS | BRU | CAL side by side: the ROS+CAL region meets the map edge in
    // two separate stretches, split by BRU's top and bottom edges.
    const stripMap: MapData = {
      territories: [
        ...map.territories.map((territory) => ({ ...territory, village: true })),
        {
          id: 'CAL',
          name: 'Calanques',
          terrain: 'plain',
          village: true,
          points: [
            [100, 0],
            [150, 0],
            [150, 50],
            [100, 50],
          ],
          borders: [{ id: 'BRU', kind: 'none' }],
        },
      ],
      regions: [
        { id: 'RROS', seed: 'ROS', territories: ['ROS', 'CAL'] },
        { id: 'RBRU', seed: 'BRU', territories: ['BRU'] },
      ],
    }
    const stripState: StateData = {
      ...state,
      territories: [
        ...state.territories,
        { id: 'CAL', owner: 'P1', resources: 0, army: null, infrastructures: [] },
      ],
    }
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
    try {
      const { svg } = renderMap(
        stripMap,
        stripState,
        vi.fn(),
        null,
        [],
        true,
        '#a84632',
        true,
      )

      expect(svg.querySelectorAll('[data-region-band="RROS"]').length).toBe(2)
      expect(svg.querySelectorAll('[data-region-label="RROS"]').length).toBe(2)
      expect(svg.querySelectorAll('[data-region-band="RBRU"]').length).toBe(2)
      const duplicateKeyWarnings = consoleError.mock.calls.filter((args) =>
        args.some((arg) => String(arg).includes('same key')),
      )
      expect(duplicateKeyWarnings).toEqual([])
    } finally {
      consoleError.mockRestore()
    }
  })

  it('keeps only the code of an ordinary territory whose name would read under 10 px', () => {
    // A 100 × 50 map drawn 60 px wide: names would render at about 3 px.
    const rect = vi.spyOn(SVGElement.prototype, 'getBoundingClientRect').mockReturnValue({
      width: 60,
      height: 30,
      top: 0,
      left: 0,
      right: 60,
      bottom: 30,
    } as DOMRect)
    try {
      const capitalState: StateData = {
        ...state,
        players: [{ id: 'P1', name: 'One', color: '#a84632', capitalTerritory: 'ROS' }],
      }
      const { svg } = renderMap(map, capitalState)

      // ROS is a player's capital: its name always shows; BRU is ordinary.
      expect(svg.querySelector('[data-territory-name="ROS"]')).not.toBeNull()
      expect(svg.querySelector('[data-territory-name="BRU"]')).toBeNull()
      expect(svg.querySelector('[data-territory-code="BRU"]')).not.toBeNull()
    } finally {
      rect.mockRestore()
    }
  })

  it('colors the chef-lieu territory label with its region color', () => {
    const regionMap: MapData = {
      ...map,
      territories: map.territories.map((territory) => ({ ...territory, village: true })),
      regions: [{ id: 'RROS', seed: 'ROS', territories: ['ROS', 'BRU'] }],
    }
    renderMap(regionMap, state, vi.fn(), null, [], true, '#a84632', true)

    const chefLieu = screen.getByText('Alpilles').closest('text') as SVGTextElement
    expect(chefLieu.getAttribute('data-chef-lieu')).toBe('ROS')
    expect(chefLieu.getAttribute('fill')).toBe(HERALDIC_TEXT_COLORS[0])
    expect(screen.getByText('ROS')).toBeInTheDocument()
    expect(screen.getByText('BRU')).toBeInTheDocument()
  })

  it('labels interior regions with a badge instead of a frame band', () => {
    const ids = ['AAA', 'BBB', 'CCC', 'DDD', 'EEE', 'FFF', 'GGG', 'HHH', 'III']
    const gridMap: MapData = {
      territories: ids.map((id, index) => {
        const column = index % 3
        const row = Math.floor(index / 3)
        const x = column * 50
        const y = row * 50
        return {
          id,
          name: id,
          terrain: 'plain' as const,
          village: false,
          points: [
            [x, y],
            [x + 50, y],
            [x + 50, y + 50],
            [x, y + 50],
          ] as Array<[number, number]>,
          borders: [],
        }
      }),
      regions: [
        {
          id: 'RRING',
          seed: 'AAA',
          territories: ['AAA', 'BBB', 'CCC', 'DDD', 'FFF', 'GGG', 'HHH', 'III'],
        },
        { id: 'RCORE', seed: 'EEE', territories: ['EEE'] },
      ],
    }
    const { container } = render(<MapViewer map={gridMap} state={state} showRegions />)
    const svg = container.querySelector(
      'svg[aria-label="Territory map"]',
    ) as SVGSVGElement

    const badge = svg.querySelector('[data-region-label="RCORE"]')
    expect(badge).toBeInTheDocument()
    expect(badge?.querySelector('title')?.textContent).toBe('Bishopric of EEE (EEE)')
    expect(badge?.querySelector('text')?.textContent).toBe('BISHOPRIC OF EEE (EEE)')
    expect(svg.querySelectorAll('[data-region-ring="RCORE"]').length).toBe(1)
  })

  it('renders ownership badges instead of control outlines', () => {
    const { svg } = renderMap()

    expect(svg.querySelectorAll('[data-ownership-badge="P1"]').length).toBe(1)
    expect(svg.querySelectorAll('[data-ownership-badge="P2"]').length).toBe(1)
    const controlLayer = svg.querySelector('g[aria-label="Territorial control"]')
    expect(controlLayer?.querySelector('path[stroke-opacity="0.55"]')).toBeNull()
  })

  it('crowns the fief capital shield and marks members with its trigram', () => {
    const fiefState: StateData = {
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#123456' }],
      territories: [
        { id: 'ROS', owner: 'P1', resources: 0, army: null, infrastructures: [] },
        { id: 'BRU', owner: 'P1', resources: 0, army: null, infrastructures: [] },
      ],
      fiefs: [
        {
          capital: 'ROS',
          title: 'county',
          territories: ['ROS', 'BRU'],
          owner: 'P1',
          holder: 'HUG',
        },
      ],
    }
    const { svg } = renderMap(map, fiefState)

    // The fief name moves from a map tag to the shield tooltip.
    expect(svg.querySelector('g[aria-label="Fiefs"]')).toBeNull()
    const capital = svg.querySelector('[data-fief-capital="ROS"]')
    expect(capital?.querySelector('[data-crown="county"]')).toBeInTheDocument()
    expect(capital?.querySelector('[data-control-owner]')).toHaveAttribute(
      'data-control-owner',
      'P1',
    )
    expect(capital?.querySelector('title')?.textContent).toBe(
      'County of Alpilles (ROS) · One controls this territory',
    )
    const member = Array.from(svg.querySelectorAll('[data-ownership-badge="P1"]')).find(
      (badge) => !badge.hasAttribute('data-fief-capital'),
    )
    expect(member?.querySelector('[data-fief-attachment]')?.textContent).toBe('ROS')
    expect(member?.querySelector('[data-crown]')).toBeNull()
  })

  it('crowns a crown fief with the closed crown and a vacant fief over a neutral shield', () => {
    const fiefState = (fief: Partial<Fief>): StateData => ({
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#123456' }],
      territories: [
        { id: 'ROS', owner: null, resources: 0, army: null, infrastructures: [] },
        { id: 'BRU', owner: null, resources: 0, army: null, infrastructures: [] },
      ],
      fiefs: [
        { capital: 'ROS', title: 'barony', territories: ['ROS'], owner: 'P1', ...fief },
      ],
    })

    const crownFief = renderMap(map, fiefState({ crown: true })).svg
    const crowned = crownFief.querySelector('[data-fief-capital="ROS"]')
    expect(crowned?.querySelector('[data-crown="king"]')).toBeInTheDocument()
    expect(crowned?.querySelector('[data-control-owner]')).toHaveAttribute(
      'data-control-owner',
      'P1',
    )
    cleanup()

    const vacant = renderMap(map, fiefState({})).svg.querySelector(
      '[data-fief-capital="ROS"]',
    )
    expect(vacant?.querySelector('[data-crown="barony"]')).toBeInTheDocument()
    expect(vacant?.querySelector('[data-control-owner]')).toHaveAttribute(
      'data-control-owner',
      'NEUTRAL',
    )
    expect(vacant?.querySelector('title')?.textContent).toBe(
      'Barony of Alpilles (ROS) · Vacant fief, no lord holds it',
    )
  })

  it('greys the shield of an occupied territory; the occupant army shows and the tooltip names it', () => {
    const occupiedState: StateData = {
      ...state,
      players: [
        { id: 'P1', name: 'One', color: '#123456' },
        { id: 'P2', name: 'Two', color: '#2d5f9e' },
      ],
      territories: [
        { id: 'ROS', owner: 'P1', resources: 0, army: null, infrastructures: [] },
        {
          id: 'BRU',
          owner: 'P1',
          resources: 0,
          army: { owner: 'P2', size: 2, chain: null },
          infrastructures: [],
        },
      ],
      fiefs: [
        {
          capital: 'ROS',
          title: 'barony',
          territories: ['ROS', 'BRU'],
          owner: 'P1',
          holder: 'HUG',
        },
      ],
    }

    const { svg } = renderMap(map, occupiedState)

    expect(svg.querySelector('g[aria-label="Occupied territories"]')).toBeNull()
    expect(
      svg.querySelector('[data-army-owner="P2"] use[data-army-soldier]'),
    ).toHaveAttribute('href', '#arms-soldier-P2')
    const shields = svg.querySelectorAll('[data-ownership-badge="P1"] use')
    expect(Array.from(shields).map((shield) => shield.getAttribute('href'))).toEqual([
      '#arms-shield-P1',
      '#arms-shield-grey-P1',
    ])
    expect(
      svg.querySelectorAll('[data-ownership-badge="P1"] [data-control-grey]'),
    ).toHaveLength(1)
    const badgeTitles = svg.querySelectorAll('[data-ownership-badge="P1"] title')
    const occupiedBadgeTitle = Array.from(badgeTitles).find((title) =>
      title.textContent?.includes('occupied by'),
    )
    expect(occupiedBadgeTitle).toHaveTextContent(
      'One controls this territory, part of the fief of ROS, occupied by Two',
    )
  })

  it('marks a territory held only by its owner army with the army, not a shield', () => {
    const held = (extra: Partial<StateData>): StateData => ({
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#123456' }],
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 0,
          army: { owner: 'P1', size: 3, chain: null },
          infrastructures: [],
        },
      ],
      fiefs: [],
      ...extra,
    })

    const loose = renderMap(map, held({}))
    expect(loose.svg.querySelector('[data-ownership-badge]')).toBeNull()
    expect(loose.svg.querySelector('[data-army-owner="P1"]')).toBeInTheDocument()
    // Defs follow the pieces: a soldier and a banner, but no greyed shield.
    expect(loose.svg.querySelector('symbol#arms-soldier-P1')).toBeInTheDocument()
    expect(loose.svg.querySelector('symbol#arms-shield-grey-P1')).toBeNull()
  })

  it('keeps the shield of an anchored territory that its owner army stands on', () => {
    const capital: StateData = {
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#123456', capitalTerritory: 'ROS' }],
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 0,
          army: { owner: 'P1', size: 3, chain: null },
          infrastructures: [],
        },
      ],
      fiefs: [],
    }
    const { svg } = renderMap(map, capital)
    expect(svg.querySelectorAll('[data-ownership-badge="P1"]')).toHaveLength(1)
    const fief: StateData = {
      ...capital,
      players: [{ id: 'P1', name: 'One', color: '#123456' }],
      fiefs: [
        {
          capital: 'ROS',
          title: 'barony',
          territories: ['ROS'],
          owner: 'P1',
          holder: 'HUG',
        },
      ],
    }
    expect(
      renderMap(map, fief).svg.querySelectorAll('[data-ownership-badge="P1"]'),
    ).toHaveLength(1)
  })

  it('scales map annotations with the mean territory area', () => {
    const scaledState: StateData = {
      ...state,
      players: Array.from({ length: 16 }, (_, index) => ({
        id: `P${index + 1}`,
        name: `Player ${index + 1}`,
        color: '#a84632',
      })),
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 3,
          army: { owner: 'P1', size: 4, chain: null },
          infrastructures: [{ type: 'castle', level: 2 }],
        },
        {
          id: 'BRU',
          owner: null,
          resources: 0,
          army: null,
          infrastructures: [],
        },
      ],
      nobles: [
        {
          id: 'N1',
          code: 'ALP',
          name: 'Noble Alp',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
        },
      ],
    }

    const { svg } = renderMap(map, scaledState)
    const livingLayer = svg.querySelector('g[aria-label="Live layer"]')
    const resourceLabel = Array.from(livingLayer?.querySelectorAll('text') ?? []).find(
      (element) => element.textContent === '3 R',
    )
    const armyMarker = livingLayer?.querySelector('[data-army-owner]')?.parentElement
    const infrastructureMarker = livingLayer?.querySelector('g[transform*="scale("]')
    const codeLabel = svg.querySelector('[data-territory-code="ROS"]')
    const nameLabel = svg.querySelector('[data-territory-name="ROS"]')
    const referenceMeanArea = (1000 * 700) / (8 * 4 + 4 * (4 + 1))
    const expectedScale = Math.sqrt((50 * 50) / referenceMeanArea)

    expect(Number(resourceLabel?.getAttribute('font-size'))).toBeCloseTo(
      11 * expectedScale,
    )
    expect(Number(resourceLabel?.getAttribute('stroke-width'))).toBeCloseTo(
      3 * expectedScale,
    )
    expect(armyMarker?.getAttribute('transform')).toContain(`scale(${expectedScale})`)
    expect(infrastructureMarker?.getAttribute('transform')).toContain(
      `scale(${expectedScale})`,
    )
    // Name: Alegreya italic, 12 units; code: Cinzel, 8 units, spaced 0.08 em.
    expect(Number(nameLabel?.getAttribute('font-size'))).toBeCloseTo(12 * expectedScale)
    expect(nameLabel).toHaveAttribute('font-style', 'italic')
    expect(Number(nameLabel?.getAttribute('stroke-width'))).toBeCloseTo(3 * expectedScale)
    expect(Number(codeLabel?.getAttribute('font-size'))).toBeCloseTo(8 * expectedScale)
    expect(Number(codeLabel?.getAttribute('letter-spacing'))).toBeCloseTo(
      0.64 * expectedScale,
    )
  })

  it('shows the village level, and a ruin marker at level 0', () => {
    const villageState = (level: number): StateData => ({
      ...state,
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 0,
          army: null,
          infrastructures: [{ type: 'village', level, ruined: level === 0 }],
        },
      ],
    })
    const badge = (level: number) =>
      renderMap(map, villageState(level)).svg.querySelector('[data-infrastructure-level]')

    expect(badge(0)).toBeNull()
    expect(badge(1)?.textContent).toBe('1')
    expect(badge(3)?.textContent).toBe('3')
    expect(
      renderMap(map, villageState(0)).svg.querySelector('[data-ruined-marker]'),
    ).not.toBeNull()
    expect(
      renderMap(map, villageState(1)).svg.querySelector('[data-ruined-marker]'),
    ).toBeNull()
  })

  it('draws a pillaged castle as a ruin', () => {
    const ruinedCastle = (ruined: boolean): StateData => ({
      ...state,
      territories: state.territories.map((territory, index) =>
        index === 0
          ? { ...territory, infrastructures: [{ type: 'castle', level: 1, ruined }] }
          : territory,
      ),
    })
    expect(
      renderMap(map, ruinedCastle(true)).svg.querySelector('[data-ruined-marker]'),
    ).not.toBeNull()
    expect(
      renderMap(map, ruinedCastle(false)).svg.querySelector('[data-ruined-marker]'),
    ).toBeNull()
  })

  it('marks the capital castle with a crown', () => {
    const capitalState: StateData = {
      ...state,
      players: [
        { id: 'P1', name: 'One', color: '#a84632', capitalTerritory: 'ROS' },
        { id: 'P2', name: 'Two', color: '#2d5f9e', capitalTerritory: 'BRU' },
      ],
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 0,
          army: null,
          infrastructures: [{ type: 'castle', level: 1 }],
        },
        {
          id: 'BRU',
          owner: 'P2',
          resources: 0,
          army: null,
          infrastructures: [{ type: 'village', level: 1 }],
        },
      ],
    }

    const { svg } = renderMap(map, capitalState)

    expect(svg.querySelectorAll('[data-capital-marker="true"]')).toHaveLength(1)
    const capitalMarker = svg.querySelector('[data-capital-marker="true"]')
    const infrastructureTitle = capitalMarker?.parentElement?.querySelector('title')
    expect(infrastructureTitle).toHaveTextContent(/Capital/)
    expect(svg.querySelector('[data-ownership-badge="P1"] title')).toHaveTextContent(
      'One controls this territory',
    )
  })

  it('renders the selected army supply zone and path', () => {
    const supplyState: StateData = {
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#a84632' }],
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 0,
          army: { owner: 'P1', size: 2, chain: null },
          infrastructures: [],
        },
        {
          id: 'BRU',
          owner: 'P1',
          resources: 0,
          army: null,
          infrastructures: [{ type: 'castle', level: 1 }],
        },
      ],
    }
    const supply: SupplyLine = {
      kind: 'army',
      territory: 'ROS',
      armyOwner: 'P1',
      armySize: 2,
      terrainProduction: 3,
      localProduction: 3,
      rations: 1,
      totalDemand: 2,
      demand: 1,
      source: 'BRU',
      distance: 1,
      reachable: ['ROS'],
      potential: ['ROS', 'BRU'],
      selfSupplied: false,
    }
    const { svg } = renderMap(map, supplyState, vi.fn(), supply)
    const armyTerritory = svg.querySelector('[data-territory-id="ROS"]')

    if (!armyTerritory) {
      throw new Error('Supply test fixture did not render the army territory')
    }
    clickTarget(svg, armyTerritory)

    const supplyZone = svg.querySelector('g[aria-label="Supply zone"]')
    expect(supplyZone).toBeInTheDocument()
    expect(supplyZone?.querySelectorAll('[data-supply-territory-id]')).toHaveLength(1)
    expect(supplyZone?.querySelectorAll('[data-supply-potential-id="BRU"]')).toHaveLength(
      1,
    )
    expect(supplyZone?.querySelector('[data-supply-potential-id]')).toHaveAttribute(
      'fill',
      'url(#supply-potential-hatch)',
    )
    expect(supplyZone?.querySelector('path')).toHaveAttribute('fill', '#a84632')
    expect(
      supplyZone?.querySelectorAll('[data-supply-footprint-edge]').length,
    ).toBeGreaterThan(0)
    expect(svg.querySelector('#supply-zone-hatch')).toBeNull()
  })

  it('renders the reachable zone when a source territory is selected', () => {
    const sourceState: StateData = {
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#a84632' }],
      territories: [
        {
          id: 'ROS',
          owner: 'P1',
          resources: 0,
          army: null,
          infrastructures: [{ type: 'castle', level: 1 }],
        },
        { id: 'BRU', owner: 'P1', resources: 0, army: null, infrastructures: [] },
      ],
    }
    const sourceZone: SupplyLine = {
      kind: 'source',
      territory: 'ROS',
      armyOwner: 'P1',
      armySize: 0,
      terrainProduction: 0,
      localProduction: 0,
      rations: 0,
      totalDemand: 0,
      demand: 0,
      source: 'ROS',
      distance: 0,
      reachable: ['ROS', 'BRU'],
      selfSupplied: false,
    }
    const { firstTerritory, svg } = renderMap(map, sourceState, vi.fn(), sourceZone)
    clickTarget(svg, firstTerritory)

    expect(svg.querySelector('g[aria-label="Supply zone"]')).toBeInTheDocument()
    expect(svg.querySelectorAll('[data-supply-territory-id]')).toHaveLength(2)
    expect(svg.querySelector('g[aria-label="Supply line"]')).not.toBeInTheDocument()
  })

  it('does not render a supply overlay for a selected territory without an army', () => {
    const { firstTerritory, svg } = renderMap(map, state, vi.fn(), {
      kind: 'army',
      territory: 'ROS',
      armyOwner: 'P1',
      armySize: 1,
      terrainProduction: 3,
      localProduction: 3,
      rations: 1,
      totalDemand: 1,
      demand: 0,
      source: null,
      distance: 0,
      reachable: ['ROS'],
      selfSupplied: true,
    })
    clickTarget(svg, firstTerritory)

    expect(svg.querySelector('g[aria-label="Supply zone"]')).not.toBeInTheDocument()
    expect(svg.querySelector('g[aria-label="Supply line"]')).not.toBeInTheDocument()
  })

  it('does not treat a depot as a supply source', () => {
    const depotState: StateData = {
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#a84632' }],
      territories: [
        {
          ...state.territories[0],
          owner: 'P1',
          infrastructures: [{ type: 'supply_depot', level: 1 }],
        },
        state.territories[1],
      ],
    }
    const { firstTerritory, svg } = renderMap(map, depotState, vi.fn(), {
      kind: 'source',
      territory: 'ROS',
      armyOwner: 'P1',
      armySize: 0,
      terrainProduction: 0,
      localProduction: 0,
      rations: 0,
      totalDemand: 0,
      demand: 0,
      source: 'ROS',
      distance: 0,
      reachable: ['ROS', 'BRU'],
      selfSupplied: false,
    })
    clickTarget(svg, firstTerritory)

    expect(svg.querySelector('g[aria-label="Supply zone"]')).not.toBeInTheDocument()
  })

  it('does not render a stale supply overlay from another territory', () => {
    const armyState: StateData = {
      ...state,
      players: [{ id: 'P1', name: 'One', color: '#a84632' }],
      territories: [
        {
          ...state.territories[0],
          owner: 'P1',
          army: { owner: 'P1', size: 2, chain: null },
        },
        state.territories[1],
      ],
    }
    const { firstTerritory, svg } = renderMap(map, armyState, vi.fn(), {
      kind: 'army',
      territory: 'BRU',
      armyOwner: 'P1',
      armySize: 2,
      terrainProduction: 3,
      localProduction: 3,
      rations: 1,
      totalDemand: 2,
      demand: 1,
      source: 'BRU',
      distance: 0,
      reachable: ['BRU'],
      selfSupplied: false,
    })
    clickTarget(svg, firstTerritory)

    expect(svg.querySelector('g[aria-label="Supply zone"]')).not.toBeInTheDocument()
    expect(svg.querySelector('g[aria-label="Supply line"]')).not.toBeInTheDocument()
  })

  it('veils the map in the season tint and only snows in winter', () => {
    const { svg: winterSvg } = renderMap(map, {
      ...state,
      season: 'winter',
      phase: 'winter',
    })
    const winterVeil = winterSvg.querySelector('g[aria-label="Winter veil"]')

    expect(winterVeil).toBeInTheDocument()
    expect(winterVeil?.querySelector('rect')).toHaveAttribute('fill', '#e3edf7')
    expect(winterVeil?.querySelector('rect')).toHaveAttribute('opacity', '0.42')
    expect(winterVeil).toHaveAttribute('pointer-events', 'none')
    expect(winterVeil?.querySelector('rect')).toHaveAttribute('x', '0')
    expect(winterVeil?.querySelector('rect')).toHaveAttribute('width', '100')

    const snowOverlay = winterSvg.querySelector('g[aria-label="Winter snow"]')

    expect(snowOverlay).toBeInTheDocument()
    expect(snowOverlay).toHaveAttribute('pointer-events', 'none')
    expect(snowOverlay?.querySelector('path')?.getAttribute('fill')).toMatch(
      /^url\(#winter-snow-\d+\)$/,
    )
    expect(winterSvg.querySelector('pattern[id^="winter-snow-"]')).toBeInTheDocument()

    const { svg: springSvg } = renderMap()
    const springVeil = springSvg.querySelector('g[aria-label="Season veil"]')
    expect(springVeil).toHaveAttribute('data-season-veil', 'spring')
    expect(springVeil?.querySelector('rect')).toHaveAttribute('fill', '#9cc36b')
    expect(springVeil?.querySelector('rect')).toHaveAttribute('opacity', '0.14')
    expect(springSvg.querySelector('g[aria-label="Winter veil"]')).not.toBeInTheDocument()
    expect(springSvg.querySelector('g[aria-label="Winter snow"]')).not.toBeInTheDocument()
  })

  it('keeps the autumn veil and no snow during the candidacy turn', () => {
    const { svg } = renderMap(map, { ...state, season: 'winter', phase: 'candidacy' })

    expect(svg.querySelector('g[aria-label="Season veil"]')).toHaveAttribute(
      'data-season-veil',
      'autumn',
    )
    expect(svg.querySelector('g[aria-label="Winter veil"]')).not.toBeInTheDocument()
    expect(svg.querySelector('g[aria-label="Winter snow"]')).not.toBeInTheDocument()
  })

  it.each(['plain', 'forest', 'hill', 'mountain', 'swamp'] as const)(
    'engraves the %s terrain under the winter veil',
    (terrain) => {
      const testMap: MapData = {
        territories: [{ ...map.territories[0], terrain }],
      }
      const testState: StateData = {
        ...state,
        season: 'winter',
        phase: 'winter',
        territories: [state.territories[0]],
      }
      const { svg } = renderMap(testMap, testState)
      const symbols = svg.querySelector(`[data-terrain-symbols="${terrain}"]`)
      const winterVeil = svg.querySelector('g[aria-label="Winter veil"]')

      expect(svg.querySelector('[data-territory-id="ROS"]')).toHaveAttribute(
        'fill',
        '#f1e6cb',
      )
      expect(symbols?.querySelector('use')).toHaveAttribute(
        'href',
        `#terrain-symbol-${terrain}`,
      )
      expect(symbols?.compareDocumentPosition(winterVeil as Node)).toBe(
        Node.DOCUMENT_POSITION_FOLLOWING,
      )
    },
  )

  it('extends the winter veil over the regional frame', () => {
    const regionMap: MapData = {
      ...map,
      territories: map.territories.map((territory) => ({ ...territory, village: true })),
      regions: [{ id: 'RROS', seed: 'ROS', territories: ['ROS', 'BRU'] }],
    }
    const { svg } = renderMap(
      regionMap,
      { ...state, season: 'winter', phase: 'winter' },
      vi.fn(),
      null,
      [],
      true,
      '#a84632',
      true,
    )
    const veilRect = svg.querySelector(
      'g[aria-label="Winter veil"] rect',
    ) as SVGRectElement | null

    if (!veilRect) {
      throw new Error('Map test fixture did not render the winter veil')
    }

    expect(veilRect.getAttribute('x')).toBe('-26')
    expect(veilRect.getAttribute('y')).toBe('-26')
    expect(Number(veilRect.getAttribute('width'))).toBe(100 + 2 * 26)
    expect(Number(veilRect.getAttribute('height'))).toBe(50 + 2 * 26)
  })

  it('draws the brass selection above the borders and ownership badges', () => {
    const { firstTerritory, svg } = renderMap(map, {
      ...state,
      season: 'winter',
      phase: 'winter',
    })
    const referenceMeanArea = (1000 * 700) / (8 * 4 + 4 * (4 + 1))
    const expectedScale = Math.sqrt((50 * 50) / referenceMeanArea)
    const expectedDots = `0.1 ${4.5 * expectedScale}`
    const ownershipBadge = svg.querySelector('[data-ownership-badge="P1"]')
    const winterVeil = svg.querySelector('g[aria-label="Winter veil"]')

    if (!ownershipBadge) {
      throw new Error('Map test fixture did not render the ownership badge')
    }

    expect(svg.querySelector('#territory-clip-ROS')).toBeInTheDocument()
    expect(winterVeil?.compareDocumentPosition(ownershipBadge)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )

    clickTarget(svg, firstTerritory)
    const [halo, stroke] = Array.from(
      svg.querySelectorAll('g[aria-label="Selection"] path'),
    )

    if (!halo || !stroke) {
      throw new Error('Map test fixture did not render the selection stroke')
    }

    expect(halo).toHaveAttribute('fill', 'none')
    expect(halo).toHaveAttribute('stroke', '#c9a24a')
    expect(halo).toHaveAttribute('stroke-opacity', '0.3')
    expect(halo).toHaveAttribute('clip-path', 'url(#territory-clip-ROS)')
    expect(Number(halo.getAttribute('stroke-width'))).toBeCloseTo(16 * expectedScale)
    expect(stroke).toHaveAttribute('stroke', '#7d5a1c')
    expect(stroke).toHaveAttribute('stroke-width', '2.5')
    expect(stroke).toHaveAttribute('vector-effect', 'non-scaling-stroke')

    const borderGroup = svg.querySelector('g[aria-label="Borders"]')
    const passableBorder = borderGroup?.querySelector('line')
    const outerBorder = svg.querySelector('g[aria-label="Outer borders"] line')
    expect(passableBorder).toHaveAttribute('stroke', '#30291f')
    expect(passableBorder).toHaveAttribute('stroke-opacity', '0.75')
    expect(passableBorder).toHaveAttribute('stroke-width', '1.7')
    expect(passableBorder).toHaveAttribute('stroke-dasharray', expectedDots)
    expect(outerBorder).toHaveAttribute('stroke-width', '2.2')
    expect(borderGroup?.compareDocumentPosition(halo)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )
    // Shields are pieces: they stand above the borders.
    expect(borderGroup?.compareDocumentPosition(ownershipBadge)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )
  })

  it('strings an icon series along impassable borders, by adjacent terrain', () => {
    const impassableMap: MapData = {
      ...map,
      territories: map.territories.map((territory) => ({
        ...territory,
        borders: [{ id: territory.id === 'ROS' ? 'BRU' : 'ROS', kind: 'lake' as const }],
      })),
    }
    const { svg } = renderMap(impassableMap, {
      ...state,
      season: 'winter',
      phase: 'winter',
    })
    const bordersGroup = svg.querySelector('g[aria-label="Borders"]')
    const lakeLayer = svg.querySelector('[data-lake-layer]')
    const winterVeil = svg.querySelector('g[aria-label="Winter veil"]')

    expect(lakeLayer).toBeInTheDocument()
    // A plain against a forest: a lake, drawn as a body of water.
    expect(lakeLayer?.querySelectorAll('[data-lake]').length).toBeGreaterThan(0)
    expect(bordersGroup?.querySelector('line[stroke-width="4"]')).toBeNull()
    expect(winterVeil).toBeInTheDocument()
    // Water lies under every overlay: the veil is painted over it.
    expect(winterVeil?.compareDocumentPosition(lakeLayer as Node)).toBe(
      Node.DOCUMENT_POSITION_PRECEDING,
    )
    expect(
      svg.querySelector('g[aria-label="Territorial control"] path[stroke-dasharray]'),
    ).not.toBeInTheDocument()
    expect(
      svg.querySelector('g[aria-label="Selection"] path[stroke-dasharray]'),
    ).not.toBeInTheDocument()
  })
})

describe('MapViewer noble affiliation', () => {
  const nobleState: StateData = {
    ...state,
    players: [
      { id: 'P1', name: 'One', color: '#a84632' },
      { id: 'P2', name: 'Two', color: '#2d5f9e' },
    ],
    nobles: [
      {
        id: 'N1',
        code: 'JEA',
        name: 'Jean de Rosemont',
        owner: 'P1',
        location: 'ROS',
        status: 'free',
      },
      {
        id: 'N2',
        code: 'BOB',
        name: 'Robert de Rosemont',
        owner: 'P2',
        location: 'ROS',
        status: 'hostage',
      },
    ],
  }

  it('colors noble markers with the owner color from the state', () => {
    const { svg } = renderMap(map, nobleState)
    const markers = nobleMarkers(svg)

    expect(markers).toHaveLength(2)
    expect(markers[0].querySelector('[data-part="base"]')).toHaveAttribute(
      'fill',
      '#a84632',
    )
    // A hostage keeps its owner's color and wears a sash in its captor's.
    expect(markers[1].querySelector('[data-part="base"]')).toHaveAttribute(
      'fill',
      '#2d5f9e',
    )
    expect(markers[1].querySelector('[data-attribute="hostage-sash"]')).not.toBeNull()
  })

  it('sashes a hostage in the color of the army that holds it', () => {
    const { svg } = renderMap(map, {
      ...nobleState,
      territories: nobleState.territories.map((territory) =>
        territory.id === 'ROS'
          ? { ...territory, army: { owner: 'P1', size: 3, chain: null } }
          : territory,
      ),
    })
    const hostage = svg.querySelector('[data-noble-marker="BOB"]')

    expect(hostage?.querySelector('[data-attribute="hostage-sash"]')).toHaveAttribute(
      'fill',
      '#a84632',
    )
  })

  it('draws the lower pawn in front, whatever the territory order', () => {
    // BRU lies above ROS on the map but comes after it in the territory list.
    const stagger: MapData = {
      ...map,
      territories: [
        map.territories[0],
        {
          ...map.territories[1],
          points: [
            [50, -60],
            [100, -60],
            [100, -10],
            [50, -10],
          ],
        },
      ],
    }
    const stagedState: StateData = {
      ...state,
      nobles: [
        {
          id: 'N1',
          code: 'AAA',
          name: 'Low',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
        },
        {
          id: 'N2',
          code: 'BBB',
          name: 'High',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
      ],
    }
    const { svg } = renderMap(stagger, stagedState)
    const order = Array.from(svg.querySelectorAll('[data-noble-marker]')).map((marker) =>
      marker.getAttribute('data-noble-marker'),
    )

    expect(order).toEqual(['BBB', 'AAA'])
  })

  it('greys a hostage pawn and names both nobles by code in their tooltips', () => {
    const { svg } = renderMap(map, nobleState)
    const [freeMarker, prisonerMarker] = nobleMarkers(svg)

    expect(prisonerMarker.querySelector('[data-noble-pawn]')).toHaveAttribute(
      'data-noble-pawn',
      'hostage',
    )
    expect(prisonerMarker.querySelector('title')).toHaveTextContent(
      'Robert de Rosemont (BOB) · Hostage',
    )
    expect(freeMarker.querySelector('[data-noble-pawn]')).toHaveAttribute(
      'data-noble-pawn',
      'free',
    )
    expect(freeMarker.querySelector('[data-attribute="dungeon"]')).toBeNull()
    expect(freeMarker.querySelector('title')).toHaveTextContent('Jean de Rosemont (JEA)')
  })

  it('dresses a titled pawn with its crown, crosier and robe', () => {
    const { svg } = renderMap(map, {
      ...nobleState,
      nobles: nobleState.nobles.map((noble) =>
        noble.code === 'BOB' ? { ...noble, status: 'dungeon' as const } : noble,
      ),
      fiefs: [
        {
          capital: 'ROS',
          title: 'duchy',
          territories: ['ROS'],
          owner: 'P1',
          holder: 'JEA',
        },
      ],
      cardinals: ['JEA'],
      bishoprics: [{ region: 'R1', name: 'Ros', territories: [], bishop: 'JEA' }],
    })
    const [titled, prisoner] = nobleMarkers(svg)

    expect(
      titled.querySelector('[data-attribute="crown"] [data-crown="duchy"]'),
    ).not.toBeNull()
    expect(titled.querySelector('[data-attribute="crosier"]')).not.toBeNull()
    expect(titled.querySelector('[data-part="body"]')).toHaveAttribute('fill', '#a84632')
    expect(titled.querySelector('[data-attribute="surcoat"]')).not.toBeNull()
    expect(titled.querySelector('[data-attribute="cardinal-robe"]')).not.toBeNull()
    // The crown of a fief holder replaces the cardinal's hat.
    expect(titled.querySelector('[data-attribute="cardinal-hat"]')).toBeNull()
    expect(prisoner.querySelector('[data-attribute="dungeon"]')).not.toBeNull()
    expect(prisoner.querySelector('[data-attribute="ball-and-chain"]')).not.toBeNull()
  })

  it('falls back to the tinctures when the state has no player color', () => {
    const { svg } = renderMap(map, { ...nobleState, players: [] })
    const markers = nobleMarkers(svg)

    expect(markers[0].querySelector('[data-part="base"]')).toHaveAttribute(
      'fill',
      '#b3322b',
    )
    expect(markers[1].querySelector('[data-part="base"]')).toHaveAttribute(
      'fill',
      '#2b5c9e',
    )
  })

  it('prefers the state color over the palette', () => {
    const { svg } = renderMap(map, {
      ...nobleState,
      players: [{ id: 'P1', name: 'One', color: '#123456' }],
    })
    const markers = nobleMarkers(svg)

    expect(markers[0].querySelector('[data-part="base"]')).toHaveAttribute(
      'fill',
      '#123456',
    )
  })
})

describe('MapViewer intentions overlay', () => {
  const triangleMap: MapData = {
    territories: [
      {
        ...map.territories[0],
        borders: [
          { id: 'BRU', kind: 'none' },
          { id: 'CHA', kind: 'none' },
        ],
      },
      {
        ...map.territories[1],
        borders: [
          { id: 'ROS', kind: 'none' },
          { id: 'CHA', kind: 'none' },
        ],
      },
      {
        id: 'CHA',
        name: 'Champborne',
        terrain: 'hill',
        village: false,
        points: [
          [50, 50],
          [100, 50],
          [100, 100],
          [50, 100],
        ],
        borders: [
          { id: 'ROS', kind: 'none' },
          { id: 'BRU', kind: 'none' },
        ],
      },
    ],
  }

  const armedState: StateData = {
    ...state,
    players: [{ id: 'P1', name: 'One', color: '#a84632' }],
    territories: [
      {
        id: 'ROS',
        owner: 'P1',
        resources: 0,
        army: { owner: 'P1', size: 3, chain: null },
        infrastructures: [],
      },
      { id: 'BRU', owner: null, resources: 0, army: null, infrastructures: [] },
      { id: 'CHA', owner: null, resources: 0, army: null, infrastructures: [] },
    ],
    nobles: [
      {
        id: 'N1',
        code: 'HUG',
        name: 'Hugues',
        owner: 'P1',
        location: 'ROS',
        status: 'free',
      },
    ],
  }

  const intentionsFor = (text: string) =>
    buildIntentions(triangleMap, armedState, 'P1', draftOrders({ HUG: text }))

  it('renders an attack as a sword whose tip lies on the attacked territory', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nROS A BRU'),
    )
    const group = svg.querySelector('g[aria-label="Intentions overlay"]')
    const sword = group?.querySelector('[data-intent-glyph="sword"]')
    const blade = sword?.querySelector(':scope > g:last-child > use')

    expect(group).toBeInTheDocument()
    expect(group).toHaveAttribute('pointer-events', 'none')
    expect(sword).toBeInTheDocument()
    // A draft is filled with the player's colour, without the ink downstroke.
    expect(blade).toHaveAttribute('fill', '#a84632')
    expect(sword?.querySelectorAll('use')).toHaveLength(1)
    // The sword is turned along the leg, to the east here.
    expect(blade?.parentElement?.getAttribute('transform')).toMatch(
      /^rotate\(-?[0-9.e-]+\) scale\(/,
    )
    // Only the turn remains on the badge: no letter.
    expect(group?.querySelector('[data-intent-turn="1"]')?.textContent).toBe('1')
    expect(group?.querySelector('line')).toBeNull()
  })

  it('lays the trail of a supported attack beside its line of swords, in the same axis', () => {
    const state2: StateData = {
      ...armedState,
      nobles: [
        ...armedState.nobles,
        {
          id: 'N2',
          code: 'JEA',
          name: 'Jean',
          owner: 'P1',
          location: 'CHA',
          status: 'free',
        },
      ],
      territories: armedState.territories.map((territory) =>
        territory.id === 'CHA'
          ? { ...territory, owner: 'P1', army: { owner: 'P1', size: 2, chain: null } }
          : territory,
      ),
    }
    const { svg } = renderMap(
      triangleMap,
      state2,
      vi.fn(),
      null,
      buildIntentions(
        triangleMap,
        state2,
        'P1',
        draftOrders({ HUG: 'HUG\nROS S CHA - BRU', JEA: 'JEA\nCHA A BRU' }),
      ),
    )
    const angleOf = (glyph: Element) =>
      Number(
        /rotate\(([-\d.e]+)\)/.exec(
          glyph.querySelector(':scope > g:last-child')?.getAttribute('transform') ?? '',
        )?.[1],
      )
    const swords = Array.from(
      svg.querySelectorAll('[data-intent-attack] [data-intent-glyph="sword"]'),
    )
    const arrows = Array.from(
      svg.querySelectorAll('[data-intent-affluent] [data-intent-glyph="arrow"]'),
    )

    expect(swords.length).toBeGreaterThan(0)
    expect(arrows.length).toBeGreaterThan(1)
    // The last arrow is posed on the join, in the axis of the swords it joins.
    const last = angleOf(arrows[arrows.length - 1])
    // Angles wrap around at 180 degrees: compare them on the circle.
    const gap = (a: number, b: number) => Math.abs(((a - b + 540) % 360) - 180)
    const nearest = Math.min(...swords.map((sword) => gap(angleOf(sword), last)))
    expect(nearest).toBeLessThan(20)
    expect(svg.querySelector('[data-intent-support-value="3"]')).toHaveTextContent('+3')
  })

  it('draws an attack as a line of small swords through the border it crosses', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nROS A BRU'),
    )
    const attack = svg.querySelector('[data-intent-attack]')
    const swords = Array.from(
      attack?.querySelectorAll('[data-intent-glyph="sword"]') ?? [],
    )
    const x = (sword: Element) =>
      Number(
        /translate\(([-\d.]+) ([-\d.]+)\)/.exec(
          sword.getAttribute('transform') ?? '',
        )?.[1],
      )

    expect(swords.length).toBeGreaterThan(0)
    // ROS and BRU share the edge x = 50: the swords lie around it.
    for (const sword of swords) {
      expect(x(sword)).toBeGreaterThan(30)
      expect(x(sword)).toBeLessThan(70)
    }
    // No long pen stroke leads to a big sword any more.
    expect(attack?.querySelector('path[data-intent-outline]')).toBeNull()
  })

  it('fades and dashes drafts in the player color, like installed chains', () => {
    const installedState: StateData = {
      ...armedState,
      territories: armedState.territories.map((territory) =>
        territory.id === 'ROS'
          ? {
              ...territory,
              army: {
                owner: 'P1',
                size: 3,
                chain: {
                  visibility: 'known',
                  currentIndex: 0,
                  orders: [
                    {
                      type: 'attack',
                      position: 'ROS',
                      targets: ['BRU'],
                      liaison: 'single',
                    },
                  ],
                },
              },
            }
          : territory,
      ),
    }
    const draftIntentions = intentionsFor('HUG\nROS A BRU')
    const installedIntentions = buildIntentions(triangleMap, installedState, 'P1', {})
    const { svg } = renderMap(triangleMap, installedState, vi.fn(), null, [
      ...draftIntentions,
      ...installedIntentions,
    ])
    const [draftGroup, sealedGroup] = Array.from(
      svg.querySelectorAll('g[aria-label="Intentions overlay"] > g'),
    )
    const swordsOf = (group: Element) =>
      Array.from(group.querySelectorAll('[data-intent-glyph="sword"]'))
    // The last copy of a glyph is the coloured one (the first is its ink).
    const fills = [draftGroup, sealedGroup].flatMap((group) =>
      swordsOf(group).map((sword) =>
        sword.querySelector(':scope > g:last-child > use')?.getAttribute('fill'),
      ),
    )

    expect(swordsOf(draftGroup).length).toBeGreaterThan(0)
    expect(swordsOf(sealedGroup).length).toBe(swordsOf(draftGroup).length)
    // Both are filled with the player's colour; only the sealed one carries the
    // ink downstroke, and the draft's whole group is translucent.
    expect(new Set(fills)).toEqual(new Set(['#a84632']))
    expect(
      swordsOf(draftGroup).every((sword) => sword.querySelectorAll('use').length === 1),
    ).toBe(true)
    expect(
      swordsOf(sealedGroup).every((sword) => sword.querySelectorAll('use').length === 2),
    ).toBe(true)
    // The draft is still tentative, so its whole group (line, outline,
    // badge) renders lighter than the installed chain's full-strength group.
    const groups = svg.querySelectorAll('g[aria-label="Intentions overlay"] > g')
    expect(Array.from(groups).map((group) => group.getAttribute('opacity'))).toEqual([
      String(DRAFT_INTENTION_OPACITY),
      '1',
    ])
  })

  it('renders defensive support as a link ending in a shield and a total shield', () => {
    const { svg } = renderMap(
      triangleMap,
      {
        ...armedState,
        territories: armedState.territories.map((territory) =>
          territory.id === 'BRU'
            ? { ...territory, army: { owner: 'P1', size: 2, chain: null } }
            : territory,
        ),
      },
      vi.fn(),
      null,
      intentionsFor('HUG\nROS S BRU'),
    )
    const overlay = svg.querySelector('g[aria-label="Intentions overlay"]')
    const support = overlay?.querySelector('[data-intent-defensive-support="BRU"]')

    expect(support).toBeInTheDocument()
    // The link ends in one shield carrying the value (3 troops, no noble bonus).
    const shield = support?.querySelector('[data-intent-support-value="3"]')
    expect(shield).toHaveTextContent('+3')
    expect(
      support?.querySelector(
        '[data-intent-support-link] path:not([data-intent-outline])',
      ),
    ).toHaveAttribute('stroke', '#a84632')
    // The shield beside the flag adds up every support received.
    expect(svg.querySelector('[data-intent-support-total="3"]')).toHaveTextContent('+3')
    expect(overlay?.querySelector('marker-end, [marker-end]')).toBeNull()
  })

  it('renders offensive support as a trail of arrows with its value on the bend', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nROS S CHA - BRU'),
    )
    const affluent = svg.querySelector('[data-intent-affluent="BRU"]')

    expect(affluent).toBeInTheDocument()
    expect(affluent?.querySelector('[data-intent-support-value="3"]')).toHaveTextContent(
      '+3',
    )
    expect(affluent?.querySelector('[marker-end]')).toBeNull()
    // A trail of arrows, the value written beside it: no bow, no shield.
    expect(affluent?.querySelector('[data-intent-glyph="arrow"]')).not.toBeNull()
    expect(affluent?.querySelector('[data-intent-glyph="bow"]')).toBeNull()
    expect(affluent?.querySelector('[data-intent-glyph="shield"]')).toBeNull()
  })

  it('renders one arrow per maneuver destination and a loop back to the origin', () => {
    const order: Order = {
      type: 'maneuver',
      position: 'ROS',
      liaison: 'single',
      legs: [
        { target: 'ROS', troops: 1 },
        { target: 'BRU', troops: 1 },
        { target: 'CHA', troops: 1 },
      ],
    }
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      buildIntentions(triangleMap, armedState, 'P1', { HUG: [order] }),
    )
    const group = svg.querySelector('g[aria-label="Intentions overlay"]')

    // Two trails of feet, one per destination, and a loop back to the origin.
    expect(group?.querySelectorAll('[data-intent-glyph="foot"]').length).toBeGreaterThan(
      2,
    )
    expect(group?.querySelector('path:not([data-intent-outline])')).not.toBeNull()
    expect(group?.querySelector('path:not([data-intent-outline])')).toHaveAttribute(
      'marker-end',
      'url(#intent-arrow)',
    )
  })

  it('crosses a lake in a boat where the leg runs over its border', () => {
    const lakeMap: MapData = {
      ...triangleMap,
      territories: triangleMap.territories.map((territory) => ({
        ...territory,
        borders: territory.borders.map((border) =>
          ['ROS', 'BRU'].includes(territory.id) && ['ROS', 'BRU'].includes(border.id)
            ? { ...border, kind: 'lake' as const }
            : border,
        ),
      })),
    }
    const order: Order = {
      type: 'maneuver',
      position: 'ROS',
      liaison: 'single',
      legs: [{ target: 'BRU', troops: 1 }],
    }
    const { svg } = renderMap(
      lakeMap,
      armedState,
      vi.fn(),
      null,
      buildIntentions(lakeMap, armedState, 'P1', { HUG: [order] }),
    )
    const glyphs = Array.from(
      svg.querySelectorAll('g[aria-label="Intentions overlay"] [data-intent-glyph]'),
    ).map((glyph) => glyph.getAttribute('data-intent-glyph'))

    // The leg of this small map is short: the boat takes all of it.
    expect(glyphs.filter((glyph) => glyph === 'barque')).toHaveLength(1)
    // Without the lake, the same leg is feet all the way.
    const dry = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      buildIntentions(triangleMap, armedState, 'P1', { HUG: [order] }),
    )
    expect(dry.svg.querySelector('[data-intent-glyph="barque"]')).toBeNull()
  })

  it('marks the maneuver leg that carries any nobles', () => {
    const order: Order = {
      type: 'maneuver',
      position: 'ROS',
      liaison: 'single',
      legs: [
        { target: 'BRU', troops: 1 },
        { target: 'CHA', troops: 1 },
        { target: 'ROS', troops: 1, anyNobles: true },
      ],
    }
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      buildIntentions(triangleMap, armedState, 'P1', { HUG: [order] }),
    )
    const marks = svg.querySelectorAll(
      'g[aria-label="Intentions overlay"] [data-intent-nobles]',
    )

    expect(marks).toHaveLength(1)
    expect(marks[0]).toHaveAttribute('data-intent-nobles', '*')
  })

  it('marks the maneuver leg the order sheet follows, with its nobles', () => {
    const order: Order = {
      type: 'maneuver',
      position: 'ROS',
      liaison: 'single',
      legs: [
        { target: 'BRU', troops: 1 },
        { target: 'CHA', troops: 3, nobles: ['HUG'], carriesChain: true },
      ],
    }
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      buildIntentions(triangleMap, armedState, 'P1', { HUG: [order] }),
    )
    const overlay = svg.querySelector('g[aria-label="Intentions overlay"]')

    expect(overlay?.querySelectorAll('[data-intent-chain]')).toHaveLength(1)
    expect(overlay?.querySelector('[data-intent-nobles]')).toHaveAttribute(
      'data-intent-nobles',
      'HUG',
    )
  })

  it('labels a named noble on the maneuver leg that carries it', () => {
    const order: Order = {
      type: 'maneuver',
      position: 'ROS',
      liaison: 'single',
      legs: [
        { target: 'BRU', troops: 1, nobles: ['JEA'] },
        { target: 'CHA', troops: 1 },
      ],
    }
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      buildIntentions(triangleMap, armedState, 'P1', { HUG: [order] }),
    )
    const mark = svg.querySelector(
      'g[aria-label="Intentions overlay"] [data-intent-nobles]',
    )

    expect(mark).toHaveAttribute('data-intent-nobles', 'JEA')
    expect(mark?.textContent).toContain('JEA')
  })

  it('renders pillage as a stationary icon badge without an arrow', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nP ROS'),
    )
    const group = svg.querySelector('g[aria-label="Intentions overlay"]')

    expect(group?.querySelectorAll('line')).toHaveLength(0)
    // The torch is tilted, with the turn beside it.
    const torch = group?.querySelector('[data-intent-glyph="torch"]')
    expect(torch).toBeInTheDocument()
    expect(torch?.querySelector('g[transform^="rotate(38"]')).not.toBeNull()
    expect(group?.querySelector('[data-intent-turn="1"]')).toBeInTheDocument()
  })

  it('shows uncertain turn badges after a loop order', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nROS A BRU\n(P BRU)\nBRU A CHA'),
    )
    const group = svg.querySelector('g[aria-label="Intentions overlay"]')
    const badgeTexts = Array.from(group?.querySelectorAll('text') ?? []).map(
      (text) => text.textContent,
    )

    expect(badgeTexts.filter((text) => text === '?')).toHaveLength(2)
    expect(badgeTexts).toContain('1')
  })

  it('hides the overlay when showIntentions is false', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nROS A BRU'),
      false,
    )

    expect(
      svg.querySelector('g[aria-label="Intentions overlay"]'),
    ).not.toBeInTheDocument()
  })

  it('draws the intentions above the territory labels so arrowheads stay visible', () => {
    const { svg } = renderMap(
      triangleMap,
      armedState,
      vi.fn(),
      null,
      intentionsFor('HUG\nROS A BRU'),
    )
    const labels = svg.querySelector('g[aria-label="Territory identifiers"]')
    const overlay = svg.querySelector('g[aria-label="Intentions overlay"]')

    expect(labels).not.toBeNull()
    expect(overlay).not.toBeNull()
    expect(labels?.compareDocumentPosition(overlay as Node)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )
  })
})

describe('MapViewer framing and controlled selection', () => {
  const mapGroupTransform = (container: HTMLElement) =>
    container.querySelector('svg g[transform]')?.getAttribute('transform')

  it('frames the given territories once per key', () => {
    const { container, rerender } = render(
      <MapViewer map={map} state={state} frame={{ territories: ['ROS'], key: 'P1' }} />,
    )
    const framed = mapGroupTransform(container)
    expect(framed).not.toBe('translate(0 0) scale(1)')
    expect(framed).toMatch(/scale\((?!1\))/)

    // Same key: the view stays where the player left it.
    fireEvent.click(
      screen.getByRole('button', { name: /Recenter the map|Recadrer la carte/ }),
    )
    rerender(
      <MapViewer map={map} state={state} frame={{ territories: ['ROS'], key: 'P1' }} />,
    )
    expect(mapGroupTransform(container)).toBe('translate(0 0) scale(1)')

    // A new key frames again.
    rerender(
      <MapViewer map={map} state={state} frame={{ territories: ['BRU'], key: 'P2' }} />,
    )
    expect(mapGroupTransform(container)).not.toBe('translate(0 0) scale(1)')
  })

  it('follows the selection of the page when it is controlled', () => {
    const { rerender } = render(<MapViewer map={map} state={state} selectedId="BRU" />)
    const territory = (id: string) =>
      document.querySelector(`[data-territory-id="${id}"]`) as Element

    expect(territory('BRU')).toHaveAttribute('aria-pressed', 'true')
    expect(territory('ROS')).toHaveAttribute('aria-pressed', 'false')

    rerender(<MapViewer map={map} state={state} selectedId={null} />)
    expect(territory('BRU')).toHaveAttribute('aria-pressed', 'false')
  })
})

describe('MapViewer picks', () => {
  it('lets an open form take a Ctrl or Cmd click, the selected territory included', () => {
    const onSelect = vi.fn()
    const onPick = vi.fn(() => true)
    render(
      <MapViewer
        map={map}
        state={state}
        selectedId="ROS"
        onSelect={onSelect}
        onPick={onPick}
      />,
    )
    const territory = document.querySelector('[data-territory-id="ROS"]') as Element

    fireEvent.keyDown(territory, { key: 'Enter', ctrlKey: true })
    fireEvent.keyDown(territory, { key: 'Enter', metaKey: true })
    expect(onPick).toHaveBeenCalledTimes(2)
    expect(onPick).toHaveBeenCalledWith('ROS')
    expect(onSelect).not.toHaveBeenCalled()
  })

  it('only selects on a plain click, leaving the open form alone', () => {
    const onSelect = vi.fn()
    const onPick = vi.fn(() => true)
    render(<MapViewer map={map} state={state} onSelect={onSelect} onPick={onPick} />)
    const territory = document.querySelector('[data-territory-id="ROS"]') as Element

    fireEvent.keyDown(territory, { key: 'Enter' })
    expect(onPick).not.toHaveBeenCalled()
    expect(onSelect).toHaveBeenCalledWith('ROS')
  })

  it('takes a Ctrl or Cmd mouse click but not a plain one', () => {
    const onSelect = vi.fn()
    const onPick = vi.fn(() => true)
    const { container } = render(
      <MapViewer map={map} state={state} onSelect={onSelect} onPick={onPick} />,
    )
    const svg = container.querySelector(
      'svg[aria-label="Territory map"]',
    ) as SVGSVGElement
    const territory = document.querySelector('[data-territory-id="ROS"]') as Element

    fireEvent.pointerDown(territory, pointerPosition())
    fireEvent.pointerUp(svg, pointerPosition())
    expect(onPick).not.toHaveBeenCalled()
    expect(onSelect).toHaveBeenCalledWith('ROS')

    fireEvent.pointerDown(territory, pointerPosition())
    fireEvent.pointerUp(svg, { ...pointerPosition(), metaKey: true })
    expect(onPick).toHaveBeenCalledWith('ROS')
    expect(onSelect).toHaveBeenCalledTimes(1)
  })

  it('selects when no form takes the Ctrl click', () => {
    const onSelect = vi.fn()
    render(<MapViewer map={map} state={state} onSelect={onSelect} onPick={() => false} />)
    const territory = document.querySelector('[data-territory-id="ROS"]') as Element

    fireEvent.keyDown(territory, { key: 'Enter', ctrlKey: true })
    expect(onSelect).toHaveBeenCalledWith('ROS')
  })
})

describe('MapViewer selection overlay', () => {
  it('draws the overlay next to the selected territory, from its box on screen', () => {
    const overlay = vi.fn(() => <p>cartouche</p>)
    render(
      <MapViewer map={map} state={state} selectedId="BRU" selectionOverlay={overlay} />,
    )

    expect(screen.getByText('cartouche')).toBeInTheDocument()
    const [anchor, size] = overlay.mock.calls.at(-1) as unknown as [
      { left: number; right: number; top: number; bottom: number },
      { width: number; height: number },
    ]
    expect(size).toEqual({ width: 1000, height: 700 })
    // BRU is the right half of the map: its box sits right of ROS's.
    expect(anchor.left).toBeGreaterThan(0)
    expect(anchor.right).toBeGreaterThan(anchor.left)
    expect(anchor.bottom).toBeGreaterThan(anchor.top)
  })

  it('draws nothing without a selection', () => {
    render(
      <MapViewer
        map={map}
        state={state}
        selectedId={null}
        selectionOverlay={() => <p>cartouche</p>}
      />,
    )
    expect(screen.queryByText('cartouche')).toBeNull()
  })
})

describe('MapViewer hovered links and cards', () => {
  it('lights the hovered territories and draws the arrows between them', () => {
    const { container } = render(
      <MapViewer
        map={map}
        state={state}
        highlighted={{ territories: ['ROS', 'BRU'], arrows: [['ROS', 'BRU']] }}
      />,
    )

    expect(container.querySelectorAll('[data-highlighted-territory]')).toHaveLength(2)
    expect(container.querySelector('[data-event-arrow="ROS-BRU"]')).not.toBeNull()
    const arrow = container.querySelector('[data-event-arrow="ROS-BRU"]')
    // The arrow head's marker is defined in the map.
    const markerId = arrow?.getAttribute('marker-end')?.match(/^url\(#(.+)\)$/)?.[1]
    expect(markerId).toBeTruthy()
    expect(container.querySelector(`marker[id="${markerId}"]`)).not.toBeNull()
  })
})

describe('MapViewer report events', () => {
  it('outlines the event territories and arrows its moves', () => {
    const { container } = render(
      <MapViewer
        map={map}
        state={state}
        eventMarks={{ territories: ['ROS', 'BRU'], arrows: [['ROS', 'BRU']] }}
      />,
    )

    expect(container.querySelectorAll('[data-event-territory]')).toHaveLength(2)
    expect(container.querySelector('[data-event-arrow="ROS-BRU"]')).not.toBeNull()
  })
})

describe('MapViewer supply layers', () => {
  const supplyGrid = {
    grids: [
      {
        owner: 'P1',
        nodes: ['ROS', 'BRU'],
        cells: ['ROS', 'BRU'],
        links: [{ a: 'ROS', b: 'BRU' }],
      },
    ],
    inactive: [],
    cuts: [],
    mills: [],
    lines: [
      {
        owner: 'P1',
        army: 'BRU',
        need: 3,
        missing: 0,
        draws: [{ source: 'ROS', amount: 3, path: ['ROS', 'BRU'] }],
        cuts: [],
      },
    ],
  }
  function renderSupply(testState: StateData, grid: boolean, lines: boolean) {
    return render(
      <MapViewer
        map={map}
        state={testState}
        showSupplyGrid={grid}
        showSupplyLines={lines}
      />,
    )
  }

  it('draws the layers an action turn asks for', () => {
    const { container } = renderSupply({ ...state, supplyGrid }, true, true)
    expect(container.querySelector('[data-supply-grid]')).not.toBeNull()
    expect(container.querySelector('[data-supply-lines]')).not.toBeNull()
    cleanup()
    const off = renderSupply({ ...state, supplyGrid }, false, false)
    expect(off.container.querySelector('[data-supply-grid]')).toBeNull()
    expect(off.container.querySelector('[data-supply-lines]')).toBeNull()
  })

  it('keeps only the lines of the selected army when asked', () => {
    const army = { owner: 'P1', size: 3, chain: null }
    const twoArmies = {
      ...state,
      territories: state.territories.map((territory) => ({ ...territory, army })),
      supplyGrid: {
        ...supplyGrid,
        lines: [
          ...supplyGrid.lines,
          {
            owner: 'P1',
            army: 'ROS',
            need: 1,
            missing: 0,
            draws: [{ source: 'BRU', amount: 1, path: ['BRU', 'ROS'] }],
            cuts: [],
          },
        ],
      },
    } as StateData
    const draws = (selectedId: string | null, only: boolean) => {
      const { container } = render(
        <MapViewer
          map={map}
          state={twoArmies}
          selectedId={selectedId}
          showSupplyLines
          showSelectedSupplyOnly={only}
        />,
      )
      const found = Array.from(container.querySelectorAll('[data-supply-draw]')).map(
        (node) => node.getAttribute('data-supply-draw'),
      )
      cleanup()
      return found
    }
    expect(draws('BRU', false)).toHaveLength(2)
    expect(draws('BRU', true)).toEqual(['BRU<-ROS'])
    expect(draws(null, true)).toHaveLength(2)
  })

  it('draws the grid in winter, but no supply line', () => {
    const { container } = renderSupply(
      { ...state, season: 'winter', phase: 'winter', supplyGrid },
      true,
      true,
    )
    expect(container.querySelector('[data-supply-grid]')).not.toBeNull()
    expect(container.querySelector('[data-supply-lines]')).toBeNull()
    expect(container.querySelector('[data-supply-pastilles]')).toBeNull()
  })
})
