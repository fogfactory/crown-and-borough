import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { NoblePawn } from '@/components/MapHeraldry'
import type { NobleAttributes } from '@/lib/noble-attributes'
import type { NobleStatus } from '@/types'

const NONE: NobleAttributes = { crosier: false, excommunicated: false }
const ARMS = { field: '#b3322b', charge: { kind: 'bend' as const, metal: '#f1ede3' } }

function pawn(
  attributes: Partial<NobleAttributes> = {},
  extra: { status?: NobleStatus; captorColor?: string } = {},
) {
  const { container } = render(
    <svg>
      <NoblePawn
        color="#b3322b"
        arms={ARMS}
        attributes={{ ...NONE, ...attributes }}
        {...extra}
      />
    </svg>,
  )
  return container
}

describe('NoblePawn attire', () => {
  it('dresses a bishop in its bishopric tint', () => {
    const svg = pawn({ crosier: true, bishopricColor: '#5f7d8c' })

    expect(svg.querySelector('[data-attribute="chasuble"] path')).toHaveAttribute(
      'fill',
      '#5f7d8c',
    )
    expect(svg.querySelector('[data-attribute="mitre"] path')).toHaveAttribute(
      'fill',
      '#5f7d8c',
    )
    expect(svg.querySelector('[data-attribute="crosier-veil"]')).toHaveAttribute(
      'fill',
      '#5f7d8c',
    )
  })

  it("veils a cardinal's crosier in the house tincture", () => {
    const svg = pawn({ crosier: true, robe: 'cardinal', bishopricColor: '#5f7d8c' })

    expect(svg.querySelector('[data-attribute="crosier-veil"]')).toHaveAttribute(
      'fill',
      '#b3322b',
    )
    expect(svg.querySelector('[data-attribute="cardinal-hat"]')).not.toBeNull()
    expect(svg.querySelector('[data-attribute="mitre"]')).toBeNull()
  })

  it('puts a fief-holding bishop in a short chasuble over the surcoat, crowned', () => {
    const svg = pawn({ crosier: true, crown: 'duchy' })

    expect(svg.querySelector('[data-attribute="surcoat"]')).not.toBeNull()
    expect(svg.querySelector('[data-attribute="chasuble"]')).not.toBeNull()
    expect(svg.querySelector('[data-attribute="mitre"]')).toBeNull()
    expect(svg.querySelector('[data-attribute="crown"]')).not.toBeNull()
  })

  it('keeps the color of a fief-holding bishop or cardinal inside its crown', () => {
    const bishop = pawn({ crosier: true, crown: 'duchy', bishopricColor: '#5f7d8c' })
    const cardinal = pawn({ crosier: true, robe: 'cardinal', crown: 'duchy' })

    expect(bishop.querySelector('[data-attribute="crown-cap"]')).toHaveAttribute(
      'fill',
      '#5f7d8c',
    )
    expect(cardinal.querySelector('[data-attribute="crown-cap"]')).toHaveAttribute(
      'fill',
      '#a8183f',
    )
    expect(
      pawn({ crown: 'duchy' }).querySelector('[data-attribute="crown-cap"]'),
    ).toBeNull()
  })

  it('lets any crown, courtesy ones included, replace the mitre or the hat', () => {
    const bishop = pawn({ crosier: true, courtesyCrown: 'county' })
    const cardinal = pawn({ crosier: true, robe: 'cardinal', courtesyCrown: 'county' })

    for (const svg of [bishop, cardinal]) {
      expect(svg.querySelector('[data-attribute="courtesy-crown"]')).not.toBeNull()
      expect(svg.querySelector('[data-attribute="mitre"]')).toBeNull()
      expect(svg.querySelector('[data-attribute="cardinal-hat"]')).toBeNull()
    }
  })

  it('gives the pope a ferula and no bishopric veil, a crown ringing the tiara', () => {
    const svg = pawn({ crosier: true, robe: 'pope', crown: 'duchy' })

    expect(svg.querySelector('[data-attribute="ferula"]')).not.toBeNull()
    expect(svg.querySelector('[data-attribute="crosier-veil"]')).toBeNull()
    expect(
      svg.querySelector('[data-attribute="tiara"] [data-attribute="crown"]'),
    ).not.toBeNull()
  })

  it('gives the king a sceptre and the crown of a king', () => {
    const svg = pawn({ crown: 'king' })

    expect(svg.querySelector('[data-attribute="sceptre"]')).not.toBeNull()
    expect(svg.querySelector('[data-crown="king"]')).not.toBeNull()
    expect(svg.querySelector('[data-attribute="surcoat"]')).not.toBeNull()
  })

  it('keeps a noble without a fief in plain tincture', () => {
    const svg = pawn()

    expect(svg.querySelector('[data-attribute="surcoat"]')).toBeNull()
    expect(svg.querySelector('[data-part="body"]')).toHaveAttribute('fill', '#b3322b')
  })

  it("sashes a hostage in its captor's color and keeps its tincture", () => {
    const svg = pawn({}, { status: 'hostage', captorColor: '#2b5c9e' })

    expect(svg.querySelector('[data-attribute="hostage-sash"]')).toHaveAttribute(
      'fill',
      '#2b5c9e',
    )
    expect(svg.querySelector('[data-part="base"]')).toHaveAttribute('fill', '#b3322b')
  })

  it('stands a prisoner in a niche with a ball and chain, in full color', () => {
    const svg = pawn({ crown: 'king' }, { status: 'dungeon' })

    expect(svg.querySelector('path[data-attribute="dungeon"]')).not.toBeNull()
    expect(svg.querySelector('[data-attribute="ball-and-chain"]')).not.toBeNull()
    expect(svg.querySelector('[data-part="base"]')).toHaveAttribute('fill', '#b3322b')
  })
})
