import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { ArmsField, HeraldryDefs } from '@/components/MapHeraldry'
import { SHIELD_BOX, SHIELD_PATH, type ResolvedArms } from '@/lib/heraldry'
import { MAP_INK } from '@/lib/map-palette'

function draw(
  arms: ResolvedArms,
  options: { furnished?: boolean; box?: [number, number, number, number] } = {},
) {
  const { container } = render(
    <svg>
      <ArmsField
        arms={arms}
        outline={SHIELD_PATH}
        clipId="clip"
        box={options.box ?? SHIELD_BOX}
        furnished={options.furnished ?? true}
      />
    </svg>,
  )
  return container
}

const lion = { kind: 'lion' as const, metal: '#d8ab35' }

describe('ArmsField meuble', () => {
  it('draws no charge and no meuble on a plain field', () => {
    const container = draw({ field: '#14285a', charge: null })
    expect(container.querySelector('[data-charge]')).toBeNull()
    expect(container.querySelector('[data-meuble]')).toBeNull()
  })

  it('draws the meuble centred, in its metal, with an ink liseré behind the fill', () => {
    const container = draw({ field: '#14285a', charge: null, meuble: lion })
    const meuble = container.querySelector('[data-meuble="lion"]')
    expect(meuble).toHaveAttribute('fill', '#d8ab35')
    expect(meuble).toHaveAttribute('stroke', MAP_INK)
    expect(meuble).toHaveAttribute('paint-order', 'stroke')
    expect(meuble).toHaveAttribute('stroke-width', String(512 * 0.04))
    expect(meuble).toHaveAttribute('transform', 'translate(-4.2 -4.96) scale(0.016406)')
    expect(container.querySelector('[data-charge]')).toBeNull()
  })

  it('places the meuble the same way over any charge, and the charge keeps its color', () => {
    for (const kind of ['pile', 'bend'] as const) {
      const container = draw({
        field: '#14285a',
        charge: { kind, metal: '#c24a86' },
        meuble: lion,
      })
      expect(container.querySelector('[data-meuble="lion"]')).toHaveAttribute(
        'transform',
        'translate(-4.2 -4.96) scale(0.016406)',
      )
      expect(container.querySelector(`[data-charge="${kind}"] path`)).toBeTruthy()
    }
  })

  it('leaves the meuble off tunics, flags and shields under 8 units wide', () => {
    const arms = { field: '#14285a', charge: null, meuble: lion }
    expect(draw(arms, { furnished: false }).querySelector('[data-meuble]')).toBeNull()
    expect(draw(arms, { box: [0, 0, 7.9, 10] }).querySelector('[data-meuble]')).toBeNull()
    expect(
      draw(arms, { box: [0, 0, 8, 10] }).querySelector('[data-meuble]'),
    ).not.toBeNull()
  })
})

describe('HeraldryDefs meubles', () => {
  it('defines each meuble once and has every shield draw it with <use>', () => {
    const wolf = { kind: 'wolf' as const, metal: '#f1ede3' }
    const arms = new Map<string, ResolvedArms>([
      ['P1', { field: '#14285a', charge: null, meuble: lion }],
      ['P2', { field: '#b3322b', charge: null, meuble: lion }],
      ['P3', { field: '#3f7d3c', charge: null, meuble: wolf }],
      ['P4', { field: '#6e3f8f', charge: null }],
    ])
    const { container } = render(
      <svg>
        <defs>
          <HeraldryDefs
            armsByOwner={arms}
            armyOwners={new Set()}
            occupiedOwners={new Set(['P1', 'P2'])}
          />
        </defs>
      </svg>,
    )
    expect(container.querySelectorAll('path#arms-meuble-lion')).toHaveLength(1)
    expect(container.querySelectorAll('path#arms-meuble-wolf')).toHaveLength(1)
    expect(container.querySelectorAll('path[id^="arms-meuble-"]')).toHaveLength(2)
    // Two houses and their two grey shields, plus the wolf: five uses, no inline glyph.
    const uses = container.querySelectorAll('use[data-meuble]')
    expect(uses).toHaveLength(5)
    expect(uses[0]).toHaveAttribute('href', '#arms-meuble-lion')
    expect(uses[0]).toHaveAttribute('fill', '#d8ab35')
  })

  it('defines the glyph once inside a standalone drawing', () => {
    const container = draw({ field: '#14285a', charge: null, meuble: lion })
    expect(container.querySelectorAll('defs path')).toHaveLength(1)
    expect(container.querySelector('use[data-meuble]')).toHaveAttribute(
      'href',
      '#clip-meuble',
    )
  })
})
