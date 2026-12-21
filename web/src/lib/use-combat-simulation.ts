import { useCallback, useEffect, useRef, useState } from 'react'

import { ApiError } from '@/lib/api'
import type {
  CombatSimulation,
  CombatSimulationRequest,
  OrdersPreviewError,
  OrdersPreviewWarning,
  SimulatedChain,
  StateData,
} from '@/types'

export type CombatSimulationCall = (
  body: CombatSimulationRequest,
  signal: AbortSignal,
) => Promise<CombatSimulation>

export interface CombatSimulationState {
  /** Last answer that resolved something; kept until `reset`. */
  simulation: CombatSimulation | null
  loading: boolean
  /** Errors of the latest run, also when it resolved nothing. */
  errors: OrdersPreviewError[]
  warnings: OrdersPreviewWarning[]
  /** Why the latest run was refused (hypothesis, phase) or failed, if it was. */
  failure: string | null
  /** The latest run held nothing the engine could resolve (HTTP 422). */
  unresolved: boolean
  /** Resolves the body now; the latest call wins. */
  run: (body: CombatSimulationRequest) => void
  /** Forgets every answer: the map goes back to the starting state. */
  reset: () => void
}

/** The body of a 422 `nothing_to_resolve` still lists the errors and warnings. */
function unresolvedAnswer(error: unknown): CombatSimulation | null {
  if (!(error instanceof ApiError) || error.status !== 422) return null
  const payload = error.payload as Partial<CombatSimulation> | null
  return error.code === 'nothing_to_resolve' && payload
    ? {
        errors: payload.errors ?? [],
        warnings: payload.warnings ?? [],
        chains: [],
        report: null,
        state: null,
      }
    : null
}

/**
 * Runs the combat simulation of the viewer on request (a button, not an edit:
 * each call resolves a whole season on the server). Nothing is stored.
 */
export function useCombatSimulation(
  request: CombatSimulationCall | null,
): CombatSimulationState {
  const [simulation, setSimulation] = useState<CombatSimulation | null>(null)
  const [loading, setLoading] = useState(false)
  const [errors, setErrors] = useState<OrdersPreviewError[]>([])
  const [warnings, setWarnings] = useState<OrdersPreviewWarning[]>([])
  const [failure, setFailure] = useState<string | null>(null)
  const [unresolved, setUnresolved] = useState(false)
  const controller = useRef<AbortController | null>(null)

  useEffect(() => () => controller.current?.abort(), [])

  const reset = useCallback(() => {
    controller.current?.abort()
    setSimulation(null)
    setLoading(false)
    setErrors([])
    setWarnings([])
    setFailure(null)
    setUnresolved(false)
  }, [])

  const run = useCallback(
    (body: CombatSimulationRequest) => {
      if (!request) return
      controller.current?.abort()
      const current = new AbortController()
      controller.current = current
      setLoading(true)
      setFailure(null)
      setUnresolved(false)
      request(body, current.signal)
        .then((answer) => {
          if (current.signal.aborted) return
          setSimulation(answer)
          setErrors(answer.errors)
          setWarnings(answer.warnings)
          setLoading(false)
        })
        .catch((error: unknown) => {
          if (current.signal.aborted) return
          setLoading(false)
          const answer = unresolvedAnswer(error)
          if (answer) {
            setErrors(answer.errors)
            setWarnings(answer.warnings)
            setUnresolved(true)
            return
          }
          setErrors([])
          setWarnings([])
          setFailure(error instanceof Error ? error.message : String(error))
        })
    },
    [request],
  )

  return { simulation, loading, errors, warnings, failure, unresolved, run, reset }
}

/** Quiet time after the last edit before the live preview is asked. */
const COMBAT_PREVIEW_DELAY_MS = 400

/** The latest live preview, with what its lines refer to. */
export interface CombatPreviewAnswer<T> {
  chains: SimulatedChain[]
  errors: OrdersPreviewError[]
  warnings: OrdersPreviewWarning[]
  /** The state the orders run on, hypotheses applied and nothing resolved. */
  state: StateData | null
  /** What the caller passed along with the body this answer is for. */
  context: T
}

/**
 * Asks the server, once the typing paused, for the chains, errors and warnings
 * of `body` (the `preview` mode of the simulation: no report, and as state the
 * one the orders run on with the hypotheses, unresolved). A newer body aborts the call in flight; a failed call keeps the
 * previous answer, and a null body forgets it. `bodyKey`, when the caller already
 * has the body stringified, saves doing it on every render. `context` travels with the
 * answer, as it was when the body changed. While `paused`, nothing is asked and
 * the last answer stays. Nothing is stored.
 */
export function useCombatPreview<T>(
  request: CombatSimulationCall | null,
  body: CombatSimulationRequest | null,
  context: T,
  delayMs = COMBAT_PREVIEW_DELAY_MS,
  paused = false,
  bodyKey?: string,
): CombatPreviewAnswer<T> | null {
  const [answer, setAnswer] = useState<CombatPreviewAnswer<T> | null>(null)
  const latest = useRef({ body, context })
  latest.current = { body, context }
  const key = body ? (bodyKey ?? JSON.stringify(body)) : null

  useEffect(() => {
    if (paused) return
    if (!request || key === null) {
      setAnswer(null)
      return
    }
    const controller = new AbortController()
    const timer = setTimeout(() => {
      const { body: sent, context: sentContext } = latest.current
      if (!sent) return
      request({ ...sent, preview: true }, controller.signal)
        .then((result) => {
          if (controller.signal.aborted) return
          setAnswer({
            chains: result.chains,
            errors: result.errors,
            warnings: result.warnings,
            state: result.state,
            context: sentContext,
          })
        })
        .catch(() => undefined)
    }, delayMs)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [request, key, delayMs, paused])

  return answer
}
