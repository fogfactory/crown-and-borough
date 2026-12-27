import type { MessageKey } from '@/i18n/messages'
import { useLocalStorageState } from '@/lib/storage'
import type { StateData, TurnPhase } from '@/types'

/** One checkbox of the legend's "Display" section: a map layer the player can hide. */
export interface DisplayToggle {
  id: string
  label: MessageKey
  /** Explanatory lines under the label; a toggle without any is a plain checkbox row. */
  hints?: MessageKey[]
  checked: boolean
  onChange: (show: boolean) => void
  /** Winter-blue row, for the layers of the shared regions. */
  tone?: 'winter'
  /** Offered only in the turns where this holds (default: always). */
  when?: (state: StateData) => boolean
}

/** Winter orders only exist in winter. */
const inWinterSeason = (state: StateData) => state.season === 'winter'
/** The grid exists in every turn the projection carries one, winter included. */
const hasSupplyGrid = (state: StateData) => !!state.supplyGrid
/** The supply lines belong to the action turns: nothing is supplied in winter. */
const inSupplyTurn = (state: StateData) => state.phase !== 'winter' && !!state.supplyGrid

/**
 * Settings of the display layers of the map. Army movements are remembered apart in
 * winter (opt-in there) and in the other seasons. Adding a layer is one state, one
 * `show*` flag for the drawing and one entry of `displayToggles` for the legend.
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
  const [showSupplyGrid, setShowSupplyGrid] = useLocalStorageState(
    'cb.supplyGridOverlay',
    false,
  )
  const [showSupplyLines, setShowSupplyLines] = useLocalStorageState(
    'cb.supplyLinesOverlay',
    false,
  )
  const [showSelectedSupplyOnly, setShowSelectedSupplyOnly] = useLocalStorageState(
    'cb.selectedSupplyOnlyOverlay',
    false,
  )
  const [showTerritoryColors, setShowTerritoryColors] = useLocalStorageState(
    'cb.territoryColorsOverlay',
    false,
  )
  const [showRegions, setShowRegions] = useLocalStorageState('cb.regionsOverlay', true)
  const [showCalamities, setShowCalamities] = useLocalStorageState(
    'cb.calamitiesOverlay',
    true,
  )
  const [showCards, setShowCards] = useLocalStorageState('cb.cardsOverlay', true)
  return {
    /** Props of `MapViewer` for the layers, for the given kind of turn. */
    forPhase: (phase: TurnPhase | undefined) => {
      const winter = phase === 'winter'
      const showIntentions = winter ? showWinterMovements : showMovements
      const setShowIntentions = winter ? setShowWinterMovements : setShowMovements
      const displayToggles: DisplayToggle[] = [
        {
          id: 'intentions',
          label: 'legend.intentions',
          hints: ['legend.intentionsHint', 'legend.intentionsDraft'],
          checked: showIntentions,
          onChange: setShowIntentions,
        },
        {
          id: 'winterOrders',
          label: 'legend.winterOrders',
          hints: ['legend.winterOrdersHint', 'legend.intentionsDraft'],
          checked: showWinterOrders,
          onChange: setShowWinterOrders,
          when: inWinterSeason,
        },
        {
          id: 'supplyGrid',
          label: 'legend.supplyGrid',
          hints: ['legend.supplyGridHint'],
          checked: showSupplyGrid,
          onChange: setShowSupplyGrid,
          when: hasSupplyGrid,
        },
        {
          id: 'supplyLines',
          label: 'legend.supplyLines',
          hints: ['legend.supplyLinesHint'],
          checked: showSupplyLines,
          onChange: setShowSupplyLines,
          when: inSupplyTurn,
        },
        {
          id: 'selectedSupplyOnly',
          label: 'legend.selectedSupplyOnly',
          hints: ['legend.selectedSupplyOnlyHint'],
          checked: showSelectedSupplyOnly,
          onChange: setShowSelectedSupplyOnly,
          when: inSupplyTurn,
        },
        {
          id: 'territoryColors',
          label: 'legend.territoryColors',
          checked: showTerritoryColors,
          onChange: setShowTerritoryColors,
        },
        {
          id: 'regions',
          label: 'legend.regions',
          checked: showRegions,
          onChange: setShowRegions,
          tone: 'winter',
        },
        {
          id: 'calamities',
          label: 'legend.calamities',
          checked: showCalamities,
          onChange: setShowCalamities,
        },
        {
          id: 'cards',
          label: 'legend.cards',
          checked: showCards,
          onChange: setShowCards,
        },
      ]
      return {
        showIntentions,
        showWinterOrders,
        showSupplyGrid,
        showSupplyLines,
        showSelectedSupplyOnly,
        showTerritoryColors,
        showRegions,
        showCalamities,
        showCards,
        displayToggles,
      }
    },
  }
}
