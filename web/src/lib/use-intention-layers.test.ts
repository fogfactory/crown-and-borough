import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'

import { useIntentionLayers } from '@/lib/use-intention-layers'

beforeEach(() => {
  window.localStorage.clear()
})

describe('useIntentionLayers', () => {
  it('shows winter orders but not army movements by default in winter', () => {
    const { result } = renderHook(() => useIntentionLayers())

    expect(result.current.forSeason('winter')).toMatchObject({
      showIntentions: false,
      showWinterOrders: true,
    })
    expect(result.current.forSeason('spring').showIntentions).toBe(true)
  })

  it('remembers army movements apart in winter and in the other seasons', () => {
    const { result } = renderHook(() => useIntentionLayers())

    act(() => result.current.forSeason('winter').onToggleIntentions(true))
    expect(result.current.forSeason('winter').showIntentions).toBe(true)
    expect(result.current.forSeason('spring').showIntentions).toBe(true)

    act(() => result.current.forSeason('spring').onToggleIntentions(false))
    expect(result.current.forSeason('spring').showIntentions).toBe(false)
    expect(result.current.forSeason('winter').showIntentions).toBe(true)
    expect(window.localStorage.getItem('cb.winterMovementsOverlay')).toBe('true')
    expect(window.localStorage.getItem('cb.intentionsOverlay')).toBe('false')
  })
})
