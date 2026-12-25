import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { NeighborOrdersLayer } from '@/components/MapNeighborOrdersLayer'
import type { Point } from '@/types'

describe('NeighborOrdersLayer', () => {
  it('draws one badge of letters per neighbour with centre', () => {
    const centers = new Map<string, Point>([
      ['AAA', [100, 0]],
      ['BBB', [0, 100]],
    ])
    const orders = new Map([
      ['AAA', ['A', 'S', 'M']],
      ['BBB', ['M']],
      ['ZZZ', ['M']],
    ])
    const { container } = render(
      <svg>
        <NeighborOrdersLayer
          origin={[0, 0]}
          centers={centers}
          orders={orders}
          annotationScale={1}
        />
      </svg>,
    )
    const badges = container.querySelectorAll('[data-neighbor-orders-to]')
    expect(badges).toHaveLength(2)
    expect(container.querySelector('[data-neighbor-orders-to="AAA"]')?.textContent).toBe(
      'A/S/M',
    )
    expect(container.querySelector('[data-neighbor-orders-to="BBB"]')?.textContent).toBe(
      'M',
    )
  })

  it('centres the badge of a neighbour across a point lake on that point', () => {
    const centers = new Map<string, Point>([['AAA', [100, 0]]])
    const { container } = render(
      <svg>
        <NeighborOrdersLayer
          origin={[0, 0]}
          centers={centers}
          orders={new Map([['AAA', ['M']]])}
          lakePoints={new Map<string, Point>([['AAA', [40, 10]]])}
          annotationScale={1}
        />
      </svg>,
    )
    const rect = container.querySelector('[data-neighbor-orders-to="AAA"] rect')
    const text = container.querySelector('[data-neighbor-orders-to="AAA"] text')
    expect(text).toHaveAttribute('x', '40')
    expect(text).toHaveAttribute('y', '10')
    expect(
      Number(rect?.getAttribute('x')) + Number(rect?.getAttribute('width')) / 2,
    ).toBe(40)
  })
})
