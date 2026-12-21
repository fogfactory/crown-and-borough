import { useMemo } from 'react'

import { withAttackCards } from '@/lib/combat-simulation'
import { assignSupportSlots, buildIntentions, type Intention } from '@/lib/intent-overlay'
import { draftOrdersByNoble } from '@/lib/transfer-preview'
import { buildWinterIntentions, type WinterIntention } from '@/lib/winter-overlay'
import type {
  MapData,
  OrdersPreview,
  PlayerId,
  StateData,
  SubmittedOrdersResponse,
} from '@/types'
import { PLAYER_RED } from '@/lib/map-palette'

const DEFAULT_INTENTIONS_COLOR = PLAYER_RED

export interface UseGameIntentionsOptions {
  state: StateData | null
  map: MapData | null
  /** Player whose drafts are edited; hotseat passes the selected player. */
  playerID: PlayerId | null
  /** Server dry run of the active player's drafts. */
  preview: OrdersPreview | null
  /** Winter sheet sent in the preview request, used to label winter markers. */
  winterText: string
  /** Online spectator: shows installed chains for everyone plus submissions. */
  spectator: boolean
  /** Online spectator only: other players' submitted orders and their preview. */
  submittedOrders?: SubmittedOrdersResponse | null
  /**
   * The active player's orders are sealed and the drafts shown are exactly the
   * sealed ones: they are drawn at full opacity. A sketch, saved or not, or
   * unsaved changes over sealed orders stay translucent.
   */
  ownOrdersSealed?: boolean
  /** The active player's special-orders draft: its attack cards tag their intents. */
  specialDraft?: string
}

export interface GameIntentions {
  intentions: Intention[]
  winterIntentions: WinterIntention[]
  intentionsColor: string
  /** Troops the drafted winter sheet would still demobilize, by army territory. */
  troopMarks?: { player: string; marked: Record<string, number> }
}

/** Tags the player's own drafted attacks with their cards, not the installed chains. */
function withDraftCards(intentions: Intention[], special: string): Intention[] {
  return intentions.map((intention) =>
    intention.source === 'chain' ? intention : withAttackCards([intention], special)[0],
  )
}

/**
 * Shared intent-overlay state for the hotseat and online game screens. The
 * active player sees their own drafts plus installed chains; an online
 * spectator additionally sees every submitted chain and winter investment,
 * colored per player. Drafts are drawn from the server preview, so the client
 * never parses or simulates orders itself.
 */
export function useGameIntentions({
  state,
  map,
  playerID,
  preview,
  winterText,
  spectator,
  submittedOrders = null,
  ownOrdersSealed = false,
  specialDraft = '',
}: UseGameIntentionsOptions): GameIntentions {
  const playerColor = (player: PlayerId) =>
    state?.players.find((candidate) => candidate.id === player)?.color

  const submittedIntentions = useMemo(() => {
    if (!spectator || !state || !map || state.season === 'winter') return []
    return (submittedOrders?.submissions ?? []).flatMap((submission) =>
      buildIntentions(
        map,
        state,
        submission.player,
        draftOrdersByNoble(submission.preview?.chains),
        {
          includeInstalled: false,
          source: 'submitted',
          color: state.players.find((player) => player.id === submission.player)?.color,
        },
      ),
    )
  }, [map, spectator, state, submittedOrders])

  const installedIntentions = useMemo(() => {
    if (!spectator || !state || !map) return []
    return state.players.flatMap((player) =>
      buildIntentions(
        map,
        state,
        player.id,
        {},
        {
          color: player.color,
          includeInstalledInWinter: state.season === 'winter',
        },
      ),
    )
  }, [map, spectator, state])

  const intentions = useMemo(
    () =>
      spectator
        ? assignSupportSlots([...installedIntentions, ...submittedIntentions])
        : state && playerID
          ? withDraftCards(
              buildIntentions(
                map ?? { territories: [] },
                state,
                playerID,
                draftOrdersByNoble(preview?.chains),
                {
                  includeInstalledInWinter: state.season === 'winter',
                  includeKnownForeign: true,
                  color: state.players.find((player) => player.id === playerID)?.color,
                  source: ownOrdersSealed ? 'submitted' : 'draft',
                },
              ),
              specialDraft,
            )
          : [],
    [
      installedIntentions,
      map,
      ownOrdersSealed,
      playerID,
      preview,
      spectator,
      specialDraft,
      state,
      submittedIntentions,
    ],
  )

  const winterIntentions = useMemo(() => {
    if (!state || state.season !== 'winter') return []
    if (spectator) {
      return (submittedOrders?.submissions ?? []).flatMap((submission) =>
        buildWinterIntentions(
          submission.preview?.winter ?? [],
          submission.winter?.lines ?? '',
          {
            source: 'submitted',
            color: state.players.find((player) => player.id === submission.player)?.color,
            player: submission.player,
          },
        ),
      )
    }
    if (!playerID) return []
    return buildWinterIntentions(preview?.winter ?? [], winterText, {
      color: state.players.find((player) => player.id === playerID)?.color,
      player: playerID,
      source: ownOrdersSealed ? 'submitted' : 'draft',
    })
  }, [ownOrdersSealed, playerID, preview, spectator, state, submittedOrders, winterText])

  // Troops that would vanish if the drafted sheet were resolved now, by army
  // territory: the map shows them in place of the start-of-winter marks.
  const troopMarks = useMemo(
    () =>
      state?.season === 'winter' &&
      !spectator &&
      !ownOrdersSealed &&
      playerID &&
      preview?.troopCap
        ? { player: playerID, marked: preview.troopCap.marked ?? {} }
        : undefined,
    [ownOrdersSealed, playerID, preview, spectator, state?.season],
  )

  const intentionsColor =
    (playerID ? playerColor(playerID) : undefined) ?? DEFAULT_INTENTIONS_COLOR

  return { intentions, winterIntentions, intentionsColor, troopMarks }
}
