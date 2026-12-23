import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { WinterOrdersOverlay } from '@/components/MapWinterOrdersOverlay'
import { LanguageProvider } from '@/i18n/LanguageContext'
import { DRAFT_INTENTION_OPACITY } from '@/lib/map-palette'
import type { WinterIntention } from '@/lib/winter-overlay'
import type { Territory } from '@/types'

function squareTerritory(id: string, x: number): Territory {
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

const territories: Territory[] = [
  squareTerritory('AAA', 0),
  squareTerritory('BBB', 50),
  squareTerritory('CCC', 100),
]

function renderOverlay(
  winterIntentions: WinterIntention[],
  stocks?: Map<string, number>,
  lightedLines?: number[],
) {
  return render(
    <LanguageProvider>
      <svg>
        <WinterOrdersOverlay
          territories={territories}
          winterIntentions={winterIntentions}
          annotationScale={1}
          stocks={stocks}
          lightedLines={lightedLines}
        />
      </svg>
    </LanguageProvider>,
  )
}

describe('WinterOrdersOverlay found_fief group', () => {
  const foundFief: WinterIntention = {
    kind: 'fief_found',
    line: 1,
    valid: true,
    source: 'draft',
    color: '#a84632',
    territory: 'AAA',
    territories: ['AAA', 'BBB', 'CCC'],
    label: 'T F HUG AAA BBB CCC',
  }

  it('plants a faded shield, marked with the capital, on each non-capital member', () => {
    const { container } = renderOverlay([{ ...foundFief, player: 'P1' }])

    const members = container.querySelectorAll('[data-fief-group-member]')
    expect(
      Array.from(members).map((member) => member.getAttribute('data-fief-group-member')),
    ).toEqual(['BBB', 'CCC'])
    for (const member of members) {
      expect(member.querySelector('use')).toHaveAttribute('href', '#arms-shield-P1')
      expect(member.querySelector('[data-fief-attachment]')?.textContent).toBe('AAA')
      // Lighter than a settled shield since this is only a draft.
      expect(member.getAttribute('opacity')).toBe('0.6')
    }
  })

  it('draws a drafted marker lighter than a sealed one', () => {
    const badge: WinterIntention = {
      kind: 'recruit_troop',
      line: 1,
      valid: true,
      source: 'draft',
      color: '#a84632',
      territory: 'AAA',
      amount: 2,
      label: 'R T AAA 2',
    }
    const { container } = renderOverlay([
      badge,
      { ...badge, line: 2, source: 'submitted', territory: 'BBB' },
    ])

    const groups = container.querySelectorAll('[data-winter-orders-overlay] > g > g')
    expect(Array.from(groups).map((group) => group.getAttribute('opacity'))).toEqual([
      String(DRAFT_INTENTION_OPACITY),
      '1',
    ])
    expect(container.querySelectorAll('[data-intent-draft]')).toHaveLength(1)
  })

  it('draws one connecting line per member from the capital, colored per player', () => {
    const { container } = renderOverlay([foundFief])

    const lines = container.querySelectorAll('line[data-fief-group-line]')
    expect(lines).toHaveLength(2)
    for (const line of lines) {
      expect(line.getAttribute('stroke')).toBe('#a84632')
    }
  })
})

describe('WinterOrdersOverlay spending layer', () => {
  const recruit = (line: number, debits: WinterIntention['debits']): WinterIntention => ({
    kind: 'recruit_troop',
    line,
    valid: true,
    source: 'draft',
    territory: 'AAA',
    debits,
    label: `R AAA ${line}`,
  })

  it('draws -X (line) on each debited stock and the stock left', () => {
    const { container } = renderOverlay(
      [
        recruit(2, [{ territory: 'BBB', amount: 2 }]),
        recruit(5, [
          { territory: 'BBB', amount: 1 },
          { territory: 'CCC', amount: 1 },
        ]),
      ],
      new Map([
        ['BBB', 5],
        ['CCC', 1],
      ]),
    )

    const debitsOf = (id: string) =>
      Array.from(
        container.querySelectorAll(`[data-winter-spending="${id}"] [data-winter-debit]`),
      ).map((tag) => tag.querySelector('text')?.textContent)
    expect(debitsOf('BBB')).toEqual(['-2 (2)', '-1 (5)'])
    expect(debitsOf('CCC')).toEqual(['-1 (5)'])
    expect(
      container.querySelector('[data-winter-spending="BBB"] [data-winter-remaining]'),
    ).toHaveTextContent('2')
    expect(
      container.querySelector('[data-winter-spending="CCC"] [data-winter-remaining]'),
    ).toHaveTextContent('0')
    expect(container.querySelector('[data-winter-spending="AAA"]')).toBeNull()
  })

  it('draws the payment lines of the hovered line and emphasizes its -X (line) icons only', () => {
    const intentions = [
      recruit(2, [{ territory: 'BBB', amount: 2 }]),
      recruit(5, [
        { territory: 'BBB', amount: 1 },
        { territory: 'CCC', amount: 1 },
      ]),
    ]
    const stocks = new Map([
      ['BBB', 5],
      ['CCC', 1],
    ])
    expect(
      renderOverlay(intentions, stocks).container.querySelector(
        '[data-winter-payment-line]',
      ),
    ).toBeNull()

    const { container } = renderOverlay(intentions, stocks, [5])
    // From each paying stock to the target, in dots along a curve.
    const lines = Array.from(container.querySelectorAll('[data-winter-payment-line]'))
    expect(lines.map((line) => line.getAttribute('data-winter-payment-line'))).toEqual([
      'BBB>AAA',
      'CCC>AAA',
    ])
    expect(lines[0].querySelector('path')?.getAttribute('d')).toMatch(/^M [\d. -]+ C /)
    expect(lines[0].querySelector('path')).toHaveAttribute('stroke-dasharray')
    // Only the icons of that line are emphasized.
    const lit = Array.from(container.querySelectorAll('[data-winter-debit-lit]'))
    expect(lit.map((tag) => tag.querySelector('text')?.textContent)).toEqual([
      '-1 (5)',
      '-1 (5)',
    ])
    expect(container.querySelectorAll('[data-winter-debit]')).toHaveLength(3)
  })
})

describe('WinterOrdersOverlay troop variation', () => {
  const line = (n: number, kind: WinterIntention['kind']): WinterIntention => ({
    kind,
    line: n,
    valid: true,
    source: 'draft',
    territory: 'AAA',
    label: `line ${n}`,
  })

  it('draws one net badge for all the recruitments and dismissals of a territory', () => {
    const { container } = renderOverlay([
      line(1, 'recruit_troop'),
      line(2, 'demobilize_troop'),
      line(3, 'demobilize_troop'),
    ])
    expect(container.textContent).toContain('−1')
    expect(container.querySelectorAll('[data-winter-badge]').length).toBeLessThanOrEqual(1)
  })

  it('writes +X when recruitments outnumber dismissals', () => {
    const { container } = renderOverlay([
      line(1, 'recruit_troop'),
      line(2, 'recruit_troop'),
      line(3, 'demobilize_troop'),
    ])
    expect(container.textContent).toContain('+1')
  })
})
