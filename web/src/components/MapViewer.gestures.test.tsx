import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { MapViewer } from '@/components/MapViewer'
import type { MapData, StateData } from '@/types'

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

function renderMap(
  onSelect = vi.fn(),
  props: Record<string, unknown> = {},
  fixtures: { map?: MapData; state?: StateData } = {},
) {
  const result = render(
    <MapViewer
      map={fixtures.map ?? map}
      state={fixtures.state ?? state}
      onSelect={onSelect}
      {...props}
    />,
  )
  const svg = result.container.querySelector(
    'svg[aria-label="Territory map"]',
  ) as SVGSVGElement | null
  const firstTerritory = result.container.querySelector(
    '[data-territory-id="ROS"]',
  ) as SVGPathElement | null
  const mapGroup = svg?.querySelector('g[transform]') ?? null

  if (!svg || !firstTerritory || !mapGroup) {
    throw new Error('Map test fixture did not render the expected SVG elements')
  }

  return { ...result, firstTerritory, mapGroup, onSelect, svg }
}

function touch(
  clientX: number,
  clientY = 100,
  pointerId = 1,
): Record<string, string | number> {
  return { button: 0, clientX, clientY, pointerId, pointerType: 'touch' }
}

describe('MapViewer map geometry', () => {
  it('preserves the map aspect ratio instead of stretching to the container', () => {
    const { svg } = renderMap()

    expect(svg).toHaveAttribute('preserveAspectRatio', 'xMidYMid meet')
  })
})

describe('MapViewer terrain textures', () => {
  it('lays every territory on the common paper', () => {
    const { svg } = renderMap()

    const territories = svg.querySelectorAll('[data-territory-id]')
    expect(territories.length).toBe(2)
    territories.forEach((territory) => {
      expect(territory).toHaveAttribute('fill', '#f1e6cb')
    })
  })

  it('defines one engraved symbol per terrain and reuses it per territory', () => {
    const { svg } = renderMap()

    for (const terrain of ['plain', 'forest', 'hill', 'mountain', 'swamp']) {
      expect(svg.querySelector(`symbol#terrain-symbol-${terrain}`)).toBeInTheDocument()
    }

    const textureGroup = svg.querySelector('g[aria-label="Terrain textures"]')
    expect(textureGroup).toHaveAttribute('pointer-events', 'none')
    const uses = (terrain: string) =>
      Array.from(
        textureGroup?.querySelectorAll(`[data-terrain-symbols="${terrain}"] use`) ?? [],
      )
    expect(uses('plain').length).toBeGreaterThan(0)
    expect(uses('forest').length).toBeGreaterThan(uses('plain').length)
    expect(uses('plain')[0]).toHaveAttribute('href', '#terrain-symbol-plain')
    expect(uses('forest')[0]).toHaveAttribute('href', '#terrain-symbol-forest')
  })

  it('draws the symbols in ink, shading the right side of the relief', () => {
    const { svg } = renderMap()

    const [outline, shade] = Array.from(
      svg.querySelectorAll('#terrain-symbol-mountain path'),
    )
    expect(outline).toHaveAttribute('stroke', '#30291f')
    expect(shade).toHaveAttribute('fill', '#30291f')
    expect(shade).toHaveAttribute('fill-opacity', '0.4')
  })
})

describe('MapViewer infrastructure ownership', () => {
  const ownedState: StateData = {
    ...state,
    players: [
      { id: 'P1', name: 'One', color: '#a84632' },
      { id: 'P2', name: 'Two', color: '#2d5f9e' },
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
        owner: null,
        resources: 0,
        army: null,
        infrastructures: [{ type: 'village', level: 2 }],
      },
    ],
  }

  function markerFillPath(
    svg: SVGSVGElement,
    dPrefix: string,
    fill: string,
  ): SVGPathElement | undefined {
    const livingLayer = svg.querySelector('g[aria-label="Live layer"]')
    // Each glyph renders three times (halo, owner fill, dark casing); only
    // the owner-fill layer carries the territory color.
    return Array.from(livingLayer?.querySelectorAll('path') ?? []).find(
      (path) =>
        path.getAttribute('d')?.startsWith(dPrefix) && path.getAttribute('fill') === fill,
    )
  }

  it('fills owned settlement glyphs with the owner color', () => {
    const { svg } = renderMap(vi.fn(), {}, { map, state: ownedState })

    expect(markerFillPath(svg, 'M255.95 27.11', '#a84632')).toBeDefined()
  })

  it('keeps unowned settlements on the paper tone', () => {
    const { svg } = renderMap(vi.fn(), {}, { map, state: ownedState })

    expect(markerFillPath(svg, 'M109.902 35.87', '#fbf7ee')).toBeDefined()
  })

  it('renders the village glyph from game-icons', () => {
    const { svg } = renderMap(vi.fn(), {}, { map, state: ownedState })

    expect(markerFillPath(svg, 'M109.902 35.87', '#fbf7ee')).toBeInTheDocument()
  })

  it('renders settlement glyphs at the enlarged marker size', () => {
    const { svg } = renderMap(vi.fn(), {}, { map, state: ownedState })
    const livingLayer = svg.querySelector('g[aria-label="Live layer"]')
    // 26 map units / 512 glyph grid: the inner glyph group carries this scale.
    const inner = Array.from(livingLayer?.querySelectorAll('g[transform]') ?? []).find(
      (group) => group.getAttribute('transform')?.includes('scale(0.05078125)'),
    )

    expect(inner).toBeDefined()
  })

  it('whitens terrain with snowflakes in winter', () => {
    const winterState: StateData = { ...ownedState, season: 'winter', phase: 'winter' }
    const { svg } = renderMap(vi.fn(), {}, { map, state: winterState })

    const snow = svg.querySelector('g[aria-label="Winter snow"]')
    expect(snow).toBeInTheDocument()
    expect(snow).toHaveAttribute('pointer-events', 'none')
    // Six-spoke asterisk: three crossing lines per flake, three flakes per
    // pattern variant.
    expect(svg.querySelectorAll('#winter-snow-0 line')).toHaveLength(9)
    expect(svg.querySelector('#winter-snow-0 g')).toHaveAttribute('stroke', '#f8fbff')
    expect(svg.querySelectorAll('pattern[id^="winter-snow-"]')).toHaveLength(3)

    // Sparse scatter: 30-unit tile, 2.1-unit primary flake radius.
    const referenceMeanArea = (1000 * 700) / (8 * 4 + 4 * (4 + 1))
    const s = Math.sqrt((50 * 50) / referenceMeanArea)
    const snowPattern = svg.querySelector('#winter-snow-0')
    expect(Number(snowPattern?.getAttribute('width'))).toBeCloseTo(30 * s)
    expect(Number(snowPattern?.getAttribute('height'))).toBeCloseTo(30 * s)
    const verticalSpoke = snowPattern?.querySelectorAll('line')[0]
    expect(
      Math.abs(
        Number(verticalSpoke?.getAttribute('y2')) -
          Number(verticalSpoke?.getAttribute('y1')),
      ),
    ).toBeCloseTo(4.2 * s)

    // Territories pick a stable variant from their id.
    const fills = Array.from(snow?.querySelectorAll('path') ?? []).map((path) =>
      path.getAttribute('fill'),
    )
    expect(fills).toEqual(['url(#winter-snow-1)', 'url(#winter-snow-2)'])
  })

  it('plants a shield in the controller arms on each controlled territory', () => {
    const armedState: StateData = {
      ...ownedState,
      players: [
        {
          id: 'P1',
          name: 'One',
          color: '#b3322b',
          arms: { field: 'gules', metal: 'or', charge: 'bend' },
        },
        { id: 'P2', name: 'Two', color: '#2b5c9e' },
      ],
    }
    const { svg } = renderMap(vi.fn(), {}, { map, state: armedState })
    const badge = svg.querySelector('[data-ownership-badge="P1"]')

    expect(badge?.querySelector('use')).toHaveAttribute('href', '#arms-shield-P1')
    expect(badge?.querySelector('title')?.textContent).toBe('One controls this territory')
    // The shield symbol: gules field, a bend or, an ink casing.
    const flag = svg.querySelector('symbol#arms-shield-P1')
    expect(flag?.querySelector('path[fill="#b3322b"]')).toBeInTheDocument()
    expect(flag?.querySelector('[data-charge="bend"] path')).toHaveAttribute(
      'stroke',
      '#d8ab35',
    )
    expect(flag?.querySelector('path[stroke="#30291f"]')).toBeInTheDocument()
    // A player without arms (older game) flies a plain field.
    expect(svg.querySelector('symbol#arms-shield-P2 [data-charge]')).toBeNull()
    // Neutral territories carry no shield.
    expect(svg.querySelector('[data-ownership-badge="NEUTRAL"]')).toBeNull()
  })
})

describe('MapViewer touch gestures', () => {
  it('selects a territory with a touch tap', () => {
    const { firstTerritory, onSelect, svg } = renderMap()

    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))

    expect(onSelect).toHaveBeenLastCalledWith('ROS')
  })

  it('toggles the selection with a second touch tap', () => {
    const { firstTerritory, onSelect, svg } = renderMap()

    const now = vi.spyOn(Date, 'now')
    now.mockReturnValue(1000)
    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))
    // Slower than a double tap.
    now.mockReturnValue(2000)
    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))
    now.mockRestore()

    expect(onSelect).toHaveBeenLastCalledWith(null)
  })

  it('asks for the territory details on a double tap, selecting only once', () => {
    const onInspect = vi.fn()
    const { firstTerritory, onSelect, svg } = renderMap(vi.fn(), { onInspect })
    expect(onInspect).not.toHaveBeenCalled()

    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))
    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))

    expect(onSelect).toHaveBeenCalledTimes(1)
    expect(onInspect).toHaveBeenCalledWith('ROS')
  })

  it('keeps the territory selected when a double tap lands on a selected one', () => {
    const onInspect = vi.fn()
    const { firstTerritory, onSelect, svg } = renderMap(vi.fn(), { onInspect })
    const now = vi.spyOn(Date, 'now')
    now.mockReturnValue(1000)
    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))
    expect(onSelect).toHaveBeenLastCalledWith('ROS')

    // A slow tap deselects it, then a quick second one asks for the details.
    now.mockReturnValue(3000)
    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))
    expect(onSelect).toHaveBeenLastCalledWith(null)
    now.mockReturnValue(3100)
    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerUp(svg, touch(100))
    now.mockRestore()

    expect(onSelect).toHaveBeenLastCalledWith('ROS')
    expect(onInspect).toHaveBeenCalledWith('ROS')
  })

  it('asks for the territory details on a long press, selecting it', () => {
    vi.useFakeTimers()
    try {
      const onInspect = vi.fn()
      const { firstTerritory, onSelect, svg } = renderMap(vi.fn(), { onInspect })
      fireEvent.pointerDown(firstTerritory, touch(100))
      act(() => {
        vi.advanceTimersByTime(600)
      })
      fireEvent.pointerUp(svg, touch(100))
      expect(onSelect).toHaveBeenCalledTimes(1)
      expect(onSelect).toHaveBeenCalledWith('ROS')
      expect(onInspect).toHaveBeenCalledWith('ROS')
    } finally {
      vi.useRealTimers()
    }
  })

  it('keeps touch panning without selecting', async () => {
    const { firstTerritory, onSelect, svg } = renderMap()

    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerMove(svg, { ...touch(300), buttons: 1 })
    fireEvent.pointerUp(svg, touch(300))

    expect(onSelect).not.toHaveBeenCalled()
    await waitFor(() => {
      expect(svg.querySelector('g[transform]')).not.toHaveAttribute(
        'transform',
        'translate(0 0) scale(1)',
      )
    })
  })

  it('does not select when a two-finger gesture ends without zooming', () => {
    const { firstTerritory, onSelect, svg } = renderMap()

    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerDown(svg, touch(120, 100, 2))
    fireEvent.pointerUp(svg, touch(120, 100, 2))
    fireEvent.pointerUp(svg, touch(100, 100, 1))

    expect(onSelect).not.toHaveBeenCalled()
  })

  it('zooms with a pinch spreading the fingers apart', async () => {
    const { firstTerritory, svg } = renderMap()

    fireEvent.pointerDown(firstTerritory, touch(100))
    fireEvent.pointerDown(svg, touch(200, 100, 2))
    fireEvent.pointerMove(svg, { ...touch(350, 100, 2), buttons: 3 })

    await waitFor(() => {
      const transform = svg.querySelector('g[transform]')?.getAttribute('transform')
      expect(transform).toContain('scale(2.5)')
    })
  })
})

describe('MapViewer zoom controls', () => {
  it('zooms in and out from the on-screen buttons', async () => {
    const { container } = renderMap()

    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))

    await waitFor(() => {
      const transform = container.querySelector('g[transform]')?.getAttribute('transform')
      expect(transform).toContain('scale(1.4)')
    })

    fireEvent.click(screen.getByRole('button', { name: 'Zoom out' }))

    await waitFor(() => {
      const transform = container.querySelector('g[transform]')?.getAttribute('transform')
      expect(transform).toContain('scale(1)')
    })
  })

  it('recents the view with the recenter button', async () => {
    const { container, svg } = renderMap()

    fireEvent.click(screen.getByRole('button', { name: 'Zoom in' }))
    await waitFor(() => {
      expect(svg.querySelector('g[transform]')?.getAttribute('transform')).toContain(
        'scale(1.4)',
      )
    })

    fireEvent.click(screen.getByRole('button', { name: 'Recenter the map' }))
    await waitFor(() => {
      expect(svg.querySelector('g[transform]')).toHaveAttribute(
        'transform',
        'translate(0 0) scale(1)',
      )
    })
    expect(container).toBeDefined()
  })
})

describe('MapViewer legend overlay', () => {
  it('opens the display legend on its own and forwards intention changes', () => {
    const onToggleIntentions = vi.fn()
    renderMap(vi.fn(), {
      showIntentions: true,
      displayToggles: [
        {
          id: 'intentions',
          label: 'legend.intentions',
          checked: true,
          onChange: onToggleIntentions,
        },
      ],
    })

    fireEvent.click(screen.getByRole('button', { name: 'Show legend: Display' }))
    expect(screen.getByText('Army movements overlay')).toBeInTheDocument()
    expect(screen.queryByText('Plain border')).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('checkbox'))
    expect(onToggleIntentions).toHaveBeenCalledWith(false)

    fireEvent.click(screen.getByRole('button', { name: 'Hide legend: Display' }))
    expect(screen.queryByText('Intentions overlay')).not.toBeInTheDocument()
  })

  it('opens each symbol legend separately', () => {
    renderMap()

    fireEvent.click(
      screen.getByRole('button', { name: 'Show legend: Terrain and borders' }),
    )
    expect(screen.getByText('Plain border')).toBeInTheDocument()
    expect(screen.queryByText('In the dungeon')).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Show legend: Players' }))
    expect(screen.getByText('In the dungeon')).toBeInTheDocument()
    expect(screen.getByText('Plain border')).toBeInTheDocument()
  })

  it('hides the display toggle when no display handler is provided', () => {
    renderMap()

    expect(
      screen.queryByRole('button', { name: 'Show legend: Display' }),
    ).not.toBeInTheDocument()
  })

  it('offers a Details button for the selected territory until its details are open', () => {
    const onInspect = vi.fn()
    const { rerender } = render(
      <MapViewer map={map} state={state} selectedId="ROS" onInspect={onInspect} />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Details of ROS' }))
    expect(onInspect).toHaveBeenCalledWith('ROS')

    rerender(
      <MapViewer
        map={map}
        state={state}
        selectedId="ROS"
        onInspect={onInspect}
        detailsOpen
      />,
    )
    expect(screen.queryByRole('button', { name: 'Details of ROS' })).toBeNull()
  })
})
