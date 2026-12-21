import { useCallback, useEffect, useRef, useState } from 'react'

import { ApiError } from '@/lib/api'
import type {
  CombatSimulation,
  CombatSimulationRequest,
  OrdersPreviewError,
  OrdersPreviewWarning,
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
