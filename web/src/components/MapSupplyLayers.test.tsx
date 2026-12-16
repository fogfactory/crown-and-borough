import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { SupplyGridLayer } from '@/components/MapSupplyGridLayer'
import { SupplyLinesLayer } from '@/components/MapSupplyLinesLayer'
import { LanguageProvider } from '@/i18n/LanguageContext'
import { territoryCenters } from '@/lib/map-svg-geometry'
import type { ArmySupplyLine, SupplyGrid, Territory } from '@/types'

function square(id: string, x: number): Territory {
  return {
    id,
    name: id,
    terrain: 'plain',
    village: false,
    points: [
      [x, 0],
      [x + 50, 0],
      [x + 50, 50],
      [x, 50],
    ],
    borders: [],
  }
}

const territories = [square('AAA', 0), square('BBB', 50), square('CCC', 100)]
const colors = new Map([
  ['P1', '#aa0000'],
  ['P2', '#0000aa'],
])

const grid: SupplyGrid = {
  grids: [
    {
      owner: 'P1',
      nodes: ['AAA', 'BBB'],
      cells: ['AAA', 'BBB'],
      links: [{ a: 'AAA', b: 'BBB' }],
    },
    { owner: 'P2', nodes: ['CCC'], cells: ['CCC'], links: [] },
  ],
  inactive: [{ a: 'BBB', b: 'CCC' }],
  cuts: [{ owner: 'P2', node: 'BBB', by: 'P1', isNode: true, neighbors: ['CCC'] }],
  mills: [{ mill: 'AAA', destination: 'BBB' }],
  lines: [],
}

function inLanguage(node: React.ReactNode) {
  return render(
    <LanguageProvider initialLanguage="fr">
      <svg>{node}</svg>
    </LanguageProvider>,
  )
}

describe('SupplyGridLayer', () => {
  it('draws every grid in its owner colour, with node dots, mills and cuts', () => {
    const { container } = inLanguage(
      <SupplyGridLayer
        centers={territoryCenters(territories)}
        grid={grid}
        playerColors={colors}
        annotationScale={1}
      />,
    )

    const link = container.querySelector('[data-supply-link="AAA-BBB"]')
    expect(link?.querySelectorAll('path')[1]).toHaveAttribute('stroke', '#aa0000')
    // The grid layer shows no stock: the pastilles belong to the supply lines layer.
    expect(container.querySelector('[data-supply-node] text')).toBeNull()
    expect(container.querySelector('[data-supply-node="CCC"] circle')).toHaveAttribute(
      'fill',
      '#0000aa',
    )
    expect(container.querySelector('[data-supply-mill="AAA"] polygon')).not.toBeNull()
    expect(container.querySelector('[data-supply-cut="BBB"]')).not.toBeNull()
  })

  it('draws a link across uncontrolled territories through them, and a cut node with its dot', () => {
    const { container } = inLanguage(
      <SupplyGridLayer
        centers={territoryCenters(territories)}
        grid={{
          ...grid,
          grids: [
            {
              owner: 'P1',
              nodes: ['AAA', 'CCC'],
              cells: ['AAA', 'CCC'],
              links: [{ a: 'AAA', b: 'CCC', via: ['BBB'] }],
            },
          ],
        }}
        playerColors={colors}
        annotationScale={1}
      />,
    )

    // One curve through the three territories of the chain.
    const d = container
      .querySelectorAll('[data-supply-link="AAA-CCC"] path')[1]
      .getAttribute('d')
    expect(d?.startsWith('M 25 25 C ')).toBe(true)
    expect(d?.match(/ C /g)).toHaveLength(2)
    expect(d?.includes(' 75 25 C ')).toBe(true)
    expect(d?.endsWith(' 125 25')).toBe(true)
    // The node the P1 army occupies stays a node of P2.
    expect(container.querySelector('[data-supply-node="BBB"] circle')).toHaveAttribute(
      'fill',
      '#0000aa',
    )
  })

  it('draws an inactive link hollow in ink and a cut link short of the army', () => {
    const { container } = inLanguage(
      <SupplyGridLayer
        centers={territoryCenters(territories)}
        grid={grid}
        playerColors={colors}
        annotationScale={1}
      />,
    )

    const [outline, opening] = Array.from(
      container.querySelectorAll('[data-supply-inactive-link="BBB-CCC"] path'),
    )
    expect(outline).toHaveAttribute('stroke', '#30291f')
    expect(Number(opening.getAttribute('stroke-width'))).toBeLessThan(
      Number(outline.getAttribute('stroke-width')),
    )
    // The cut link from CCC (125,25) toward BBB (75,25) stops before the army on BBB.
    const cut = container.querySelector('[data-supply-cut-link="CCC-BBB"]')
    expect(cut?.querySelectorAll('path')[1]).toHaveAttribute('stroke', '#0000aa')
    const tip = Number(
      cut?.querySelectorAll('path')[1].getAttribute('d')?.split(' ').at(-2),
    )
    expect(tip).toBeGreaterThan(75)
    expect(tip).toBeLessThan(125)
    // A bar in the colour of the cutter (P1) closes the stub.
    expect(cut?.querySelector('[data-supply-stop-bar]')).toHaveAttribute(
      'stroke',
      '#aa0000',
    )
  })
})

describe('SupplyLinesLayer', () => {
  const armyPoints = new Map<string, [number, number]>([['CCC', [140, 40]]])
  function drawLines(
    lines: ArmySupplyLine[],
    part: 'main' | 'secondary' | 'pastilles' = 'main',
  ) {
    return inLanguage(
      <SupplyLinesLayer
        part={part}
        centers={territoryCenters(territories)}
        armyPoints={armyPoints}
        lines={lines}
        playerColors={colors}
        annotationScale={1}
      />,
    )
  }
  const fed: ArmySupplyLine = {
    owner: 'P1',
    army: 'CCC',
    need: 5,
    missing: 0,
    draws: [{ source: 'AAA', amount: 5, path: ['AAA', 'BBB', 'CCC'] }],
    cuts: [],
  }

  it('draws a fed line in filled dots of its owner, ending on the army icon, with X/Y under it', () => {
    const { container } = drawLines([fed])

    const draw = container.querySelector('[data-supply-draw="CCC<-AAA"]')
    expect(draw).toHaveAttribute('data-supply-state', 'fed')
    const line = draw?.querySelectorAll('path')[1]
    expect(line).toHaveAttribute('stroke', '#aa0000')
    expect(line).toHaveAttribute('stroke-linecap', 'round')
    // A curve from the node on AAA through BBB to the middle of the army icon, not the centre of CCC.
    const d = line?.getAttribute('d') ?? ''
    expect(d.startsWith('M 25 25 C ')).toBe(true)
    expect(d.match(/ C /g)).toHaveLength(2)
    expect(d.includes(' 75 25 C ')).toBe(true)
    expect(d.endsWith(' 140 40')).toBe(true)
    // Filled dots: no paper centre.
    expect(draw?.querySelectorAll('path[stroke="#fff8e7"]')).toHaveLength(0)

    const pastilles = drawLines([fed], 'pastilles').container
    const receipt = pastilles.querySelector('[data-supply-receipt="5/5"]')
    expect(receipt?.querySelector('text')?.textContent).toBe('5/5')
    expect(receipt).toHaveAttribute('data-supply-short', 'false')
    expect(receipt?.querySelector('text')).toHaveAttribute('fill', '#30291f')
    expect(Number(receipt?.querySelector('rect')?.getAttribute('y'))).toBeGreaterThan(40)
    expect(container.querySelector('[data-supply-receipt]')).toBeNull()
  })

  it('draws a short line in the same dots, hollow, with X/Y in red and the struck loaf', () => {
    const short: ArmySupplyLine = { ...fed, need: 8, missing: 3 }
    const { container } = drawLines([short])

    const draw = container.querySelector('[data-supply-draw="CCC<-AAA"]')
    expect(draw).toHaveAttribute('data-supply-state', 'short')
    const [outline, centre] = Array.from(draw?.querySelectorAll('path') ?? [])
    const fedDots = drawLines([fed]).container.querySelectorAll('path')[1]
    expect(outline).toHaveAttribute('stroke', '#aa0000')
    expect(outline.getAttribute('stroke-width')).toBe(
      fedDots.getAttribute('stroke-width'),
    )
    // Ring dots: a paper centre smaller than the outline.
    expect(Number(centre.getAttribute('stroke-width'))).toBeLessThan(
      Number(outline.getAttribute('stroke-width')),
    )

    const receipt = drawLines([short], 'pastilles').container.querySelector(
      '[data-supply-receipt="5/8"]',
    )
    expect(receipt).toHaveAttribute('data-supply-short', 'true')
    expect(receipt?.querySelector('text')).toHaveAttribute('fill', '#b3261e')
    expect(receipt?.querySelector('rect')).toHaveAttribute('stroke', '#b3261e')
    expect(receipt?.querySelector('[data-struck-bread]')).not.toBeNull()
  })

  it('draws a line with no need in fine grey dots and an empty pastille', () => {
    const free: ArmySupplyLine = {
      ...fed,
      need: 0,
      draws: [{ source: 'AAA', amount: 0, path: ['AAA', 'BBB', 'CCC'] }],
    }
    const { container } = drawLines([free])

    const draw = container.querySelector('[data-supply-draw="CCC<-AAA"]')
    expect(draw).toHaveAttribute('data-supply-state', 'free')
    // Neutral grey, whatever the house, with no casing.
    expect(draw?.querySelectorAll('path')).toHaveLength(1)
    expect(draw?.querySelector('path')).toHaveAttribute('stroke', '#74644d')
    const pastilles = drawLines([free], 'pastilles').container
    expect(pastilles.querySelector('[data-supply-free-mark]')).toHaveAttribute(
      'stroke',
      '#74644d',
    )
  })

  it('shows under each node what the armies draw from that very node, signed', () => {
    // Two armies, each drawing 2 from FAR and 2 from BFL (here AAA and BBB): -4 and -4,
    // never a total over the nodes.
    const two = (army: string): ArmySupplyLine => ({
      ...fed,
      army,
      draws: [
        { source: 'AAA', amount: 2, path: ['AAA', army] },
        { source: 'BBB', amount: 2, path: ['BBB', army] },
      ],
    })
    const { container } = drawLines(
      [two('CCC'), { ...two('CCC'), owner: 'P2' }],
      'pastilles',
    )
    expect(container.querySelector('[data-supply-taken="AAA"] text')?.textContent).toBe(
      '-4',
    )
    expect(container.querySelector('[data-supply-taken="BBB"] text')?.textContent).toBe(
      '-4',
    )

    const single = drawLines([two('CCC')], 'pastilles').container
    expect(single.querySelector('[data-supply-taken="AAA"] text')?.textContent).toBe('-2')
    expect(single.querySelector('[data-supply-taken="BBB"] text')?.textContent).toBe('-2')
    // Just below the icon of the node (25,25), above its name.
    const badge = single.querySelector('[data-supply-taken="AAA"] rect')
    expect(Number(badge?.getAttribute('y'))).toBeGreaterThan(25)
    // The main part carries no pastille.
    expect(
      drawLines([two('CCC')]).container.querySelector('[data-supply-taken]'),
    ).toBeNull()
  })

  it('draws the other stocks an army draws on as finer lighter dots, in the secondary part', () => {
    const two: ArmySupplyLine = {
      ...fed,
      draws: [
        { source: 'AAA', amount: 3, path: ['AAA', 'BBB', 'CCC'] },
        { source: 'BBB', amount: 2, path: ['BBB', 'CCC'] },
      ],
    }
    const main = drawLines([two]).container
    expect(main.querySelector('[data-supply-secondary]')).toBeNull()
    expect(main.querySelector('[data-supply-draw="CCC<-BBB"]')).toBeNull()
    const secondary = drawLines([two], 'secondary').container
    const dots = secondary.querySelector('[data-supply-secondary="CCC<-BBB"] path')
    expect(dots).toHaveAttribute('stroke', '#aa0000')
    expect(dots).toHaveAttribute('stroke-opacity')
    expect(secondary.querySelector('[data-supply-draw]')).toBeNull()
  })

  it('interrupts a cut line on both sides of the cell held by the cutter, with a bar of its colour', () => {
    const { container } = drawLines([
      {
        ...fed,
        draws: [],
        cuts: [{ source: 'AAA', at: 'BBB', by: 'P2', path: ['AAA', 'BBB', 'CCC'] }],
      },
    ])

    const cut = container.querySelector('[data-supply-line-cut="BBB"]')
    const sides = Array.from(cut?.querySelectorAll('path[stroke-dasharray]') ?? [])
    // A curve from the stock on AAA (25,25) to short of BBB (75,25), then from the army icon back to short of BBB.
    const first = sides[1].getAttribute('d') ?? ''
    expect(first.startsWith('M 25 25 C ')).toBe(true)
    expect(Number(first.split(' ').at(-2))).toBeLessThan(75)
    const second = sides[3].getAttribute('d') ?? ''
    expect(second.startsWith('M 140 40 C ')).toBe(true)
    const bars = cut?.querySelectorAll('[data-supply-stop-bar]')
    expect(bars).toHaveLength(2)
    expect(bars?.[0]).toHaveAttribute('stroke', '#0000aa')
  })

  it('draws the bars of a line cut by a neutral army in neutral grey', () => {
    const { container } = drawLines([
      {
        ...fed,
        draws: [],
        cuts: [{ source: 'AAA', at: 'BBB', by: 'NEUTRAL', path: ['AAA', 'BBB', 'CCC'] }],
      },
    ])
    expect(container.querySelector('[data-supply-stop-bar]')).toHaveAttribute(
      'stroke',
      '#74644d',
    )
  })
})
