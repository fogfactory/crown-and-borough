import { act, renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api'
import { useCombatSimulation } from '@/lib/use-combat-simulation'
import type { CombatSimulation, CombatSimulationRequest } from '@/types'

const body: CombatSimulationRequest = { chains: [], special: [], hypotheses: [] }

const answer = {
  errors: [],
  warnings: [{ code: 'w', message: 'maybe', source: 'chain', level: 'note' }],
  report: { header: { turn: 1 } },
  state: { turn: 1 },
} as unknown as CombatSimulation

describe('useCombatSimulation', () => {
  it('does nothing until run, then keeps the answer until reset', async () => {
    const request = vi.fn().mockResolvedValue(answer)
    const { result } = renderHook(() => useCombatSimulation(request))
    expect(request).not.toHaveBeenCalled()
    expect(result.current.simulation).toBeNull()

    act(() => result.current.run(body))
    expect(result.current.loading).toBe(true)
    await waitFor(() => expect(result.current.simulation).toBe(answer))
    expect(request).toHaveBeenCalledWith(body, expect.any(AbortSignal))
    expect(result.current.warnings).toHaveLength(1)
    expect(result.current.loading).toBe(false)

    act(() => result.current.reset())
    expect(result.current.simulation).toBeNull()
    expect(result.current.warnings).toEqual([])
  })

  it('reads the errors of a 422 that resolved nothing, keeping the previous answer', async () => {
    const request = vi
      .fn()
      .mockResolvedValueOnce(answer)
      .mockRejectedValueOnce(
        new ApiError(422, 'nothing_to_resolve', 'too invalid', {
          error: 'nothing_to_resolve',
          errors: [{ code: 'bad', message: 'unknown noble', source: 'chain' }],
          warnings: [],
        }),
      )
    const { result } = renderHook(() => useCombatSimulation(request))
    act(() => result.current.run(body))
    await waitFor(() => expect(result.current.simulation).toBe(answer))
    act(() => result.current.run(body))
    await waitFor(() => expect(result.current.unresolved).toBe(true))
    expect(result.current.errors).toHaveLength(1)
    expect(result.current.simulation).toBe(answer)
    expect(result.current.failure).toBeNull()
  })

  it('reports a refused hypothesis as a failure', async () => {
    const request = vi
      .fn()
      .mockRejectedValue(new ApiError(422, 'invalid_hypothesis', 'unknown noble ZZZ'))
    const { result } = renderHook(() => useCombatSimulation(request))
    act(() => result.current.run(body))
    await waitFor(() => expect(result.current.failure).toBe('unknown noble ZZZ'))
    expect(result.current.unresolved).toBe(false)
  })

  it('ignores a call without a request', () => {
    const { result } = renderHook(() => useCombatSimulation(null))
    act(() => result.current.run(body))
    expect(result.current.loading).toBe(false)
  })
})
