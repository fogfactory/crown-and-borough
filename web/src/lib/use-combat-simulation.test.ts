import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api'
import { useCombatPreview, useCombatSimulation } from '@/lib/use-combat-simulation'
import type { CombatSimulation, CombatSimulationRequest } from '@/types'

const body: CombatSimulationRequest = { chains: [], special: '', hypotheses: [] }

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

describe('useCombatPreview', () => {
  const typed: CombatSimulationRequest = {
    chains: [{ noble: 'ROS', text: 'ROS A BRU' }],
    special: '',
    hypotheses: [],
  }
  const live = {
    errors: [],
    warnings: [],
    chains: [{ player: 'P2', noble: 'BRU', orders: [] }],
    report: null,
    state: { turn: 5 },
  } as unknown as CombatSimulation

  afterEach(() => vi.useRealTimers())

  it('asks once the typing paused, in preview mode, and forgets a null body', async () => {
    vi.useFakeTimers()
    const request = vi.fn().mockResolvedValue(live)
    const { result, rerender } = renderHook(
      ({ draft }: { draft: CombatSimulationRequest | null }) =>
        useCombatPreview(request, draft, 'ctx', 400),
      { initialProps: { draft: typed as CombatSimulationRequest | null } },
    )
    await act(() => vi.advanceTimersByTimeAsync(399))
    expect(request).not.toHaveBeenCalled()

    // A new edit restarts the wait: only the last body is sent.
    const edited = { ...typed, chains: [{ noble: 'ROS', text: 'ROS A BRU 1' }] }
    rerender({ draft: edited })
    await act(() => vi.advanceTimersByTimeAsync(399))
    expect(request).not.toHaveBeenCalled()
    await act(() => vi.advanceTimersByTimeAsync(1))
    expect(request).toHaveBeenCalledTimes(1)
    expect(request).toHaveBeenCalledWith(
      { ...edited, preview: true },
      expect.any(AbortSignal),
    )
    expect(result.current?.chains).toHaveLength(1)
    expect(result.current?.context).toBe('ctx')
    expect(result.current?.state).toEqual({ turn: 5 })

    rerender({ draft: null })
    expect(result.current).toBeNull()
  })

  it('aborts the call in flight when the body changes, and keeps the previous answer on failure', async () => {
    vi.useFakeTimers()
    const signals: AbortSignal[] = []
    const request = vi
      .fn()
      .mockResolvedValueOnce(live)
      .mockImplementationOnce((_body: unknown, signal: AbortSignal) => {
        signals.push(signal)
        return new Promise(() => undefined)
      })
      .mockRejectedValueOnce(new Error('rate limited'))
    const { result, rerender } = renderHook(
      ({ draft }: { draft: CombatSimulationRequest }) =>
        useCombatPreview(request, draft, null, 400),
      { initialProps: { draft: typed } },
    )
    await act(() => vi.advanceTimersByTimeAsync(400))
    const first = result.current

    rerender({
      draft: {
        ...typed,
        hypotheses: [{ territory: 'ROS', nobles: 0, troops: 1 }],
      },
    })
    await act(() => vi.advanceTimersByTimeAsync(400))
    expect(signals[0].aborted).toBe(false)
    rerender({
      draft: {
        ...typed,
        hypotheses: [{ territory: 'ROS', nobles: 0, troops: 2 }],
      },
    })
    expect(signals[0].aborted).toBe(true)

    await act(() => vi.advanceTimersByTimeAsync(400))
    expect(request).toHaveBeenCalledTimes(3)
    expect(result.current).toBe(first)
  })

  it('does not call without a request', async () => {
    vi.useFakeTimers()
    const { result } = renderHook(() => useCombatPreview(null, typed, null, 400))
    await act(() => vi.advanceTimersByTimeAsync(1000))
    expect(result.current).toBeNull()
  })
})
