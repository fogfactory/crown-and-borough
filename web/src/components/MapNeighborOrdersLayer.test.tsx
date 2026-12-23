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
        <NeighborOrdersLayer origin={[0, 0]} centers={centers} orders={orders} annotationScale={1} />
      </svg>,
    )
    const badges = container.querySelectorAll('[data-neighbor-orders-to]')
    expect(badges).toHaveLength(2)
    expect(container.querySelector('[data-neighbor-orders-to="AAA"]')?.textContent).toBe('ASM')
    expect(container.querySelector('[data-neighbor-orders-to="BBB"]')?.textContent).toBe('M')
  })
})
