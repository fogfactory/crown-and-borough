import { act, renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { useChronicle } from '@/lib/use-chronicle'
import type { Chronicle } from '@/types'

const chronicle = {
  finished: true,
  players: [],
  turns: [],
  highlights: [],
  stats: [],
  awards: [],
} as Chronicle

describe('useChronicle', () => {
  it('stays idle without a loader or while closed', () => {
    const load = vi.fn(() => Promise.resolve(chronicle))
    const closed = renderHook(() => useChronicle(false, load))
    const loaderless = renderHook(() => useChronicle(true, undefined))
    expect(closed.result.current.status).toBe('idle')
    expect(loaderless.result.current.status).toBe('idle')
    expect(load).not.toHaveBeenCalled()
  })

  it('loads on opening, keeps the result while open and reloads on the next opening', async () => {
    const load = vi.fn(() => Promise.resolve(chronicle))
    const { result, rerender } = renderHook(({ open }) => useChronicle(open, load), {
      initialProps: { open: true },
    })
    expect(result.current.status).toBe('loading')
    await waitFor(() => expect(result.current.status).toBe('ready'))
    rerender({ open: true })
    expect(load).toHaveBeenCalledTimes(1)

    rerender({ open: false })
    expect(result.current.status).toBe('idle')
    rerender({ open: true })
    await waitFor(() => expect(result.current.status).toBe('ready'))
    expect(load).toHaveBeenCalledTimes(2)
  })

  it('keeps the chronicle read under a cache key across closings and openings', async () => {
    const load = vi.fn(() => Promise.resolve(chronicle))
    const { result, rerender } = renderHook(
      ({ open }) => useChronicle(open, load, 'game:P1'),
      { initialProps: { open: true } },
    )
    await waitFor(() => expect(result.current.status).toBe('ready'))

    rerender({ open: false })
    expect(result.current.status).toBe('idle')
    rerender({ open: true })
    expect(result.current.status).toBe('ready')
    expect(load).toHaveBeenCalledTimes(1)
  })

  it('reads again when the cache key changes', async () => {
    const load = vi.fn(() => Promise.resolve(chronicle))
    const { result, rerender } = renderHook(
      ({ cacheKey }) => useChronicle(true, load, cacheKey),
      { initialProps: { cacheKey: 'game:P1' } },
    )
    await waitFor(() => expect(result.current.status).toBe('ready'))
    rerender({ cacheKey: 'game:P2' })
    await waitFor(() => expect(load).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(result.current.status).toBe('ready'))
    expect(load).toHaveBeenCalledTimes(2)
  })

  it('reads again after a failure even under a cache key', async () => {
    const load = vi
      .fn<() => Promise<Chronicle>>()
      .mockRejectedValueOnce(new Error('boom'))
      .mockResolvedValue(chronicle)
    const { result, rerender } = renderHook(
      ({ open }) => useChronicle(open, load, 'game:P1'),
      { initialProps: { open: true } },
    )
    await waitFor(() => expect(result.current.status).toBe('error'))
    rerender({ open: false })
    rerender({ open: true })
    await waitFor(() => expect(result.current.status).toBe('ready'))
    expect(load).toHaveBeenCalledTimes(2)
  })

  it('does not keep a chronicle read without a cache key', async () => {
    const load = vi.fn(() => Promise.resolve(chronicle))
    const { result, rerender } = renderHook(
      ({ cacheKey }: { cacheKey?: string }) => useChronicle(true, load, cacheKey),
      { initialProps: {} as { cacheKey?: string } },
    )
    await waitFor(() => expect(result.current.status).toBe('ready'))
    rerender({ cacheKey: 'game:P1' })
    await waitFor(() => expect(load).toHaveBeenCalledTimes(2))
  })

  it('reports a failure and retries', async () => {
    const load = vi
      .fn<() => Promise<Chronicle>>()
      .mockRejectedValueOnce(new Error('boom'))
      .mockResolvedValue(chronicle)
    const { result } = renderHook(() => useChronicle(true, load))
    await waitFor(() => expect(result.current.status).toBe('error'))
    act(() => result.current.retry())
    await waitFor(() => expect(result.current.status).toBe('ready'))
  })

  it('aborts the request when the dialog closes', async () => {
    let signal: AbortSignal | undefined
    const load = vi.fn((received: AbortSignal) => {
      signal = received
      return new Promise<Chronicle>(() => undefined)
    })
    const { rerender } = renderHook(({ open }) => useChronicle(open, load), {
      initialProps: { open: true },
    })
    rerender({ open: false })
    expect(signal?.aborted).toBe(true)
  })
})
