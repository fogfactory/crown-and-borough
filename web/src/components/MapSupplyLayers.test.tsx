import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { SupplyGridLayer } from '@/components/MapSupplyGridLayer'
import { SupplyLinesLayer } from '@/components/MapSupplyLinesLayer'
import { LanguageProvider } from '@/i18n/LanguageContext'
import { territoryCenters } from '@/lib/map-svg-geometry'
import type { SupplyGrid, Territory } from '@/types'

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
    { owner: 'P1', nodes: ['AAA', 'BBB'], links: [{ a: 'AAA', b: 'BBB' }] },
    { owner: 'P2', nodes: ['CCC'], links: [] },
  ],
  cuts: [{ owner: 'P2', node: 'BBB', by: 'P1' }],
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
  it('draws every grid in its owner colour, with stocks, mills and cuts', () => {
    const { container } = inLanguage(
      <SupplyGridLayer
        centers={territoryCenters(territories)}
        grid={grid}
        stocks={new Map([['AAA', 12]])}
        playerColors={colors}
        annotationScale={1}
      />,
    )

    const link = container.querySelector('[data-supply-link="AAA-BBB"]')
    expect(link?.querySelectorAll('line')[1]).toHaveAttribute('stroke', '#aa0000')
    expect(container.querySelector('[data-supply-node="AAA"] text')?.textContent).toBe(
      '12',
    )
    expect(container.querySelector('[data-supply-node="CCC"] text')?.textContent).toBe(
      '0',
    )
    expect(container.querySelector('[data-supply-node="CCC"] circle')).toHaveAttribute(
      'fill',
      '#0000aa',
    )
    expect(container.querySelector('[data-supply-mill="AAA"] polygon')).not.toBeNull()
    expect(container.querySelector('[data-supply-cut="BBB"]')).not.toBeNull()
  })
})

describe('SupplyLinesLayer', () => {
  it('draws a labelled line per draw and a red dashed line to each cut', () => {
    const { container } = inLanguage(
      <SupplyLinesLayer
        centers={territoryCenters(territories)}
        lines={[
          {
            owner: 'P1',
            army: 'CCC',
            draws: [{ source: 'AAA', amount: 5, path: ['AAA', 'BBB', 'CCC'] }],
            cuts: [{ source: 'AAA', at: 'BBB', path: ['AAA', 'BBB', 'CCC'] }],
          },
        ]}
        playerColors={colors}
        annotationScale={1}
      />,
    )

    const draw = container.querySelector('[data-supply-draw="CCC<-AAA"]')
    expect(draw?.querySelector('text')?.textContent).toBe('5')
    expect(draw?.querySelectorAll('polyline')[1]).toHaveAttribute('stroke', '#aa0000')
    const cut = container.querySelector('[data-supply-line-cut="BBB"] polyline')
    expect(cut).toHaveAttribute('stroke-dasharray')
    // Stops at the blocking cell: AAA and BBB centres only.
    expect(cut).toHaveAttribute('points', '25,25 75,25')
  })
})
