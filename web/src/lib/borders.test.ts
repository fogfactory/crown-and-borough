import { describe, expect, it } from 'vitest'
import { ordersTowardsNeighbors } from '@/lib/borders'
import type { Territory } from '@/types'

describe('ordersTowardsNeighbors', () => {
  it('reads the orders each border kind lets through', () => {
    const territory = {
      borders: [
        { id: 'PLN', kind: 'none' },
        { id: 'MRS', kind: 'marsh' },
        { id: 'LAK', kind: 'lake' },
        { id: 'MTN', kind: 'mountains' },
      ],
    } as unknown as Territory
    const orders = ordersTowardsNeighbors(territory)
    expect(orders.get('PLN')).toEqual(['A', 'S', 'M'])
    expect(orders.get('MRS')).toEqual(['S', 'M'])
    expect(orders.get('LAK')).toEqual(['M'])
    expect(orders.has('MTN')).toBe(false)
  })
})
