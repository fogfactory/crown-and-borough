import { useCallback, useEffect, useRef, useState } from 'react'

import type { Chronicle } from '@/types'

export type ChronicleLoader = (signal: AbortSignal) => Promise<Chronicle>

export type ChronicleState =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'error' }
  | { status: 'ready'; chronicle: Chronicle }

/**
 * Reads the chronicle of the game when the dialog opens. A running game's
 * chronicle moves on with each turn: the result is kept while the dialog stays
 * open (switching tabs does not read it again) and dropped on close, so the
 * next opening reads a fresh one. A finished game's chronicle never changes:
 * the caller then passes a `cacheKey` (the game and the reader), and the
 * chronicle loaded under it is kept across closings and openings, until the key
 * changes. An error is not kept, and `retry` reads again. Without a loader
 * nothing is fetched.
 */
export function useChronicle(
  open: boolean,
  load: ChronicleLoader | undefined,
  cacheKey?: string,
): ChronicleState & { retry: () => void } {
  const [state, setState] = useState<ChronicleState>({ status: 'idle' })
  const [kept, setKept] = useState<{ key: string; chronicle: Chronicle } | null>(null)
  const [attempt, setAttempt] = useState(0)
  const loadRef = useRef(load)
  useEffect(() => {
    loadRef.current = load
  })
  const enabled = open && load !== undefined
  const keptChronicle = cacheKey !== undefined && kept?.key === cacheKey ? kept.chronicle : null

  useEffect(() => {
    const loader = loadRef.current
    if (!enabled || !loader || keptChronicle) {
      setState({ status: 'idle' })
      return
    }
    const controller = new AbortController()
    setState({ status: 'loading' })
    loader(controller.signal)
      .then((chronicle) => {
        if (controller.signal.aborted) return
        setState({ status: 'ready', chronicle })
        if (cacheKey !== undefined) setKept({ key: cacheKey, chronicle })
      })
      .catch(() => {
        if (!controller.signal.aborted) setState({ status: 'error' })
      })
    return () => controller.abort()
  }, [enabled, attempt, cacheKey, keptChronicle])

  const retry = useCallback(() => setAttempt((value) => value + 1), [])
  if (enabled && keptChronicle) {
    return { status: 'ready', chronicle: keptChronicle, retry }
  }
  return { ...state, retry }
}
