import { useCallback, useEffect, useRef, useState } from 'react'

import type { Chronicle } from '@/types'

export type ChronicleLoader = (signal: AbortSignal) => Promise<Chronicle>

export type ChronicleState =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'error' }
  | { status: 'ready'; chronicle: Chronicle }

/**
 * Reads the chronicle of the game when the dialog opens. The result is kept
 * while the dialog stays open (switching tabs does not read it again) and
 * dropped on close, so the next opening reads a fresh chronicle. Without a
 * loader nothing is fetched.
 */
export function useChronicle(
  open: boolean,
  load: ChronicleLoader | undefined,
): ChronicleState & { retry: () => void } {
  const [state, setState] = useState<ChronicleState>({ status: 'idle' })
  const [attempt, setAttempt] = useState(0)
  const loadRef = useRef(load)
  useEffect(() => {
    loadRef.current = load
  })
  const enabled = open && load !== undefined

  useEffect(() => {
    const loader = loadRef.current
    if (!enabled || !loader) {
      setState({ status: 'idle' })
      return
    }
    const controller = new AbortController()
    setState({ status: 'loading' })
    loader(controller.signal)
      .then((chronicle) => {
        if (!controller.signal.aborted) setState({ status: 'ready', chronicle })
      })
      .catch(() => {
        if (!controller.signal.aborted) setState({ status: 'error' })
      })
    return () => controller.abort()
  }, [enabled, attempt])

  const retry = useCallback(() => setAttempt((value) => value + 1), [])
  return { ...state, retry }
}
