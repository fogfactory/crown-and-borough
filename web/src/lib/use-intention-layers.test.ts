import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'

import { useIntentionLayers } from '@/lib/use-intention-layers'
import type { StateData } from '@/types'

type Layers = ReturnType<ReturnType<typeof useIntentionLayers>['forPhase']>
const toggleOf = (layers: Layers, id: string) => {
  const found = layers.displayToggles.find((toggle) => toggle.id === id)
  if (!found) throw new Error(`no ${id} toggle`)
  return found
}

beforeEach(() => {
  window.localStorage.clear()
})

describe('useIntentionLayers', () => {
  it('shows winter orders but not army movements by default in winter', () => {
    const { result } = renderHook(() => useIntentionLayers())

    expect(result.current.forPhase('winter')).toMatchObject({
      showIntentions: false,
      showWinterOrders: true,
    })
    expect(result.current.forPhase('regular').showIntentions).toBe(true)
  })

  it('remembers army movements apart in winter and in the other seasons', () => {
    const { result } = renderHook(() => useIntentionLayers())

    act(() => toggleOf(result.current.forPhase('winter'), 'intentions').onChange(true))
    expect(result.current.forPhase('winter').showIntentions).toBe(true)
    expect(result.current.forPhase('regular').showIntentions).toBe(true)

    act(() => toggleOf(result.current.forPhase('regular'), 'intentions').onChange(false))
    expect(result.current.forPhase('regular').showIntentions).toBe(false)
    expect(result.current.forPhase('winter').showIntentions).toBe(true)
    expect(window.localStorage.getItem('cb.winterMovementsOverlay')).toBe('true')
    expect(window.localStorage.getItem('cb.intentionsOverlay')).toBe('false')
  })

  it('hides the supply layers until they are turned on, and remembers them', () => {
    const { result } = renderHook(() => useIntentionLayers())

    expect(result.current.forPhase('regular')).toMatchObject({
      showSupplyGrid: false,
      showSupplyLines: false,
      showSelectedSupplyOnly: false,
    })
    act(() => toggleOf(result.current.forPhase('regular'), 'supplyGrid').onChange(true))
    expect(result.current.forPhase('regular').showSupplyGrid).toBe(true)
    expect(window.localStorage.getItem('cb.supplyGridOverlay')).toBe('true')
  })

  it('lists the display toggles in legend order, with their own storage keys', () => {
    const { result } = renderHook(() => useIntentionLayers())
    const layers = result.current.forPhase('regular')

    expect(layers.displayToggles.map((toggle) => toggle.id)).toEqual([
      'intentions',
      'winterOrders',
      'supplyGrid',
      'supplyLines',
      'selectedSupplyOnly',
      'territoryColors',
      'regions',
      'calamities',
      'cards',
    ])
    act(() => toggleOf(layers, 'territoryColors').onChange(true))
    act(() => toggleOf(result.current.forPhase('regular'), 'cards').onChange(false))
    expect(window.localStorage.getItem('cb.territoryColorsOverlay')).toBe('true')
    expect(window.localStorage.getItem('cb.cardsOverlay')).toBe('false')
    expect(result.current.forPhase('regular')).toMatchObject({
      showTerritoryColors: true,
      showCards: false,
    })
  })

  it('offers winter orders in winter only, the grid in every turn and the supply lines on action turns', () => {
    const { result } = renderHook(() => useIntentionLayers())
    const layers = result.current.forPhase('regular')
    const offered = (state: Partial<StateData>) =>
      layers.displayToggles
        .filter((toggle) => toggle.when?.(state as StateData) ?? true)
        .map((toggle) => toggle.id)

    const grid = {} as StateData['supplyGrid']
    expect(offered({ season: 'spring', phase: 'regular', supplyGrid: grid })).toEqual([
      'intentions',
      'supplyGrid',
      'supplyLines',
      'selectedSupplyOnly',
      'territoryColors',
      'regions',
      'calamities',
      'cards',
    ])
    expect(offered({ season: 'winter', phase: 'winter', supplyGrid: grid })).toEqual([
      'intentions',
      'winterOrders',
      'supplyGrid',
      'territoryColors',
      'regions',
      'calamities',
      'cards',
    ])
    expect(offered({ season: 'spring', phase: 'regular' })).not.toContain('supplyGrid')
  })
})
