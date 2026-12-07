import { useLocalStorageState } from '@/lib/storage'
import type { TurnPhase } from '@/types'

/**
 * Settings of the two intention layers of the map. Army movements are
 * remembered apart in winter (opt-in there) and in the other seasons; winter
 * orders are only drawn, and only offered, in winter.
 */
export function useIntentionLayers() {
  const [showMovements, setShowMovements] = useLocalStorageState(
    'cb.intentionsOverlay',
    true,
  )
  const [showWinterMovements, setShowWinterMovements] = useLocalStorageState(
    'cb.winterMovementsOverlay',
    false,
  )
  const [showWinterOrders, setShowWinterOrders] = useLocalStorageState(
    'cb.winterOrdersOverlay',
    true,
  )
  return {
    /** Props of `MapViewer` for the layers, for the given kind of turn. */
    forPhase: (phase: TurnPhase | undefined) => ({
      showIntentions: phase === 'winter' ? showWinterMovements : showMovements,
      onToggleIntentions: phase === 'winter' ? setShowWinterMovements : setShowMovements,
      showWinterOrders,
      onToggleWinterOrders: setShowWinterOrders,
    }),
  }
}
