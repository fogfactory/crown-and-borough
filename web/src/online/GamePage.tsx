import { useEffect, useMemo, useCallback, useRef, useState } from 'react'
import {
  IconArrowLeft,
  IconCrown,
  IconTrophy,
  IconUsersGroup,
  IconWifi,
  IconWifiOff,
} from '@tabler/icons-react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { useAuth } from '@/auth/AuthProvider'
import { GameLayout } from '@/components/GameLayout'
import { ChatPanel, ChatUnreadBadge } from '@/components/ChatPanel'
import { GameDrawer, drawerPanelOf, type Panel } from '@/components/GameDrawer'
import { useIsDesktop } from '@/lib/use-media-query'
import { BugReportButton } from '@/components/BugReportDialog'
import { GameChronicleDialog } from '@/components/GameChronicleDialog'
import { GameMenu } from '@/components/GameMenu'
import { MapViewer } from '@/components/MapViewer'
import { ownTerritoriesFrame } from '@/lib/map-frame'
import { useMapLinkState } from '@/lib/use-map-link-state'
import { useOrderPicker } from '@/lib/use-order-picker'
import { MapLinksProvider } from '@/components/MapLinks'
import { OrderFormProvider } from '@/components/OrderDialog'
import { ObserverMark } from '@/components/ObserverMark'
import { ViewAsBadge } from '@/components/ViewAsControls'
import { SelectedTerritoryDetails } from '@/components/SelectedTerritoryDetails'
import { TerritoryCartouche } from '@/components/TerritoryCartouche'
import { GameLobby } from '@/components/GameLobby'
import { HouseNameForm } from '@/components/HouseNameForm'
import { TreasuryBar } from '@/components/TreasuryBar'
import { OrdersPanel, SealOrders } from '@/components/OrdersPanel'
import { RealmPanel } from '@/components/RealmPanel'
import { ReportPane, type ReportSummary } from '@/components/ReportPane'
import { RulesPanel, type RulesSection } from '@/components/RulesPanel'
import { DiscordIndicator } from '@/components/DiscordIndicator'
import { LineageDialog, lineageDataOf } from '@/components/LineageDialog'
import { OutOfSyncDialog } from '@/components/OutOfSyncDialog'
import { Scoreboard } from '@/components/Scoreboard'
import { SubmissionDots } from '@/components/SubmissionDots'
import { Alert, alertToneClassName } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { TurnDeadline } from '@/components/TurnDeadline'
import { HeaderPopover } from '@/components/ui/header-popover'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { ApiError, apiRequest, type TokenProvider } from '@/lib/api'
import { errorText } from '@/lib/api-error'
import { formatRhythm, parseDeadline, useDeadlinePassed } from '@/lib/rhythm'
import { stripNobleHeader } from '@/lib/order-text'
import { buildOrdersBody } from '@/lib/orders-body'
import { compareOrders, normalizeOrders, submissionBody } from '@/lib/orders-sync'
import { useUnsavedGuard } from '@/lib/use-unsaved-guard'
import { draftOrdersByNoble } from '@/lib/transfer-preview'
import {
  SimulationRejectedError,
  type VictorySimulationRequest,
} from '@/lib/use-victory-simulation'
import { useOrdersPreview, type OrdersPreviewRequest } from '@/lib/use-orders-preview'
import { CombatSimulatorDialog } from '@/components/CombatSimulatorDialog'
import { combatSimulationAvailable } from '@/lib/combat-simulation'
import type { CombatSimulationCall } from '@/lib/use-combat-simulation'
import {
  calendarTurn,
  internalYear,
  ownerName,
  totalTurns,
  turnLabel,
} from '@/lib/game-progress'
import { useGameIntentions } from '@/lib/use-game-intentions'
import { useDraftedProjection } from '@/lib/use-drafted-projection'
import { useSupplyAndTransfer } from '@/lib/use-supply-and-transfer'
import { SEASON_TINT_BG } from '@/lib/season'
import { useIntentionLayers } from '@/lib/use-intention-layers'
import {
  normalizeGameSummary,
  normalizeStateData,
  useGameSubscription,
} from '@/lib/subscription'
import { firebaseConfigured } from '@/lib/firebase'
import { useLanguage } from '@/i18n/LanguageContext'
import type {
  Chronicle,
  ArmsPreferences,
  GameSummary,
  GameViewDocument,
  MapData,
  MySubmissionResponse,
  OrdersStatus,
  OrdersResponse,
  PlayerId,
  StateData,
  SubmittedOrdersResponse,
  TurnReport,
  OrdersPreview,
  VictorySimulation,
  CombatSimulation,
} from '@/types'

interface Invitation {
  gameId: string
  inviteCode: string
  inviteUrl: string
}

/**
 * The special-card sheet saved on the server. The panel edits a single text:
 * the sheets some other client sent in several entries are joined, not dropped.
 */
// Cadence at which a game waiting for its last player checks whether it began.
const WAITING_POLL_INTERVAL_MS = 5000
// Once a turn deadline passed, the server resolves the turn by itself and the
// live listener brings the result. These are the bounded, jittered nudges (one
// plain read each, which also lets a scaled-down server resolve the turn) made
// until it does; no polling beyond them.
const DEADLINE_REFRESH_DELAYS_MS = [1500, 3000, 6000, 12_000, 24_000, 30_000, 30_000]
const DEADLINE_REFRESH_JITTER_MS = 1000

/**
 * An incognito game refuses its map and state until every player joined;
 * that refusal is not a load failure.
 */
function ignoreNotStarted(failure: unknown): null {
  if (failure instanceof ApiError && failure.code === 'game_not_started') return null
  throw failure
}

function serverSpecial(submission: MySubmissionResponse): string {
  return (submission.special ?? []).map((entry) => entry.text).join('\n')
}

function newerSummary(
  left: GameSummary | null,
  right: GameSummary | null,
): GameSummary | null {
  if (!left) return right
  if (!right) return left
  if (right.revision < left.revision) return left
  if (right.revision === left.revision) {
    if (!right.updatedAt) return left
    if (left.updatedAt && right.updatedAt < left.updatedAt) return left
  }
  return {
    ...right,
    ...(right.canInvite === undefined && left.canInvite !== undefined
      ? { canInvite: left.canInvite }
      : {}),
    ...(right.inviteAvailable === undefined && left.inviteAvailable !== undefined
      ? { inviteAvailable: left.inviteAvailable }
      : {}),
    // The Firestore summary never carries the Discord flag.
    ...(right.discordWebhook === undefined && left.discordWebhook !== undefined
      ? { discordWebhook: left.discordWebhook }
      : {}),
    ...(right.spectator === undefined && left.spectator !== undefined
      ? { spectator: left.spectator }
      : {}),
  }
}

function createView(
  gameId: string,
  uid: string,
  state: StateData,
  revision: number,
): GameViewDocument {
  return {
    gameId,
    uid,
    state,
    revision,
    turn: state.turn,
    season: state.season,
  }
}

function Lobby({
  summary,
  uid,
  currentPlayer,
  invitation,
  onInvite,
  inviting,
}: {
  summary: GameSummary
  uid: string
  currentPlayer?: PlayerId
  invitation: Invitation | null
  onInvite: () => void
  inviting: boolean
}) {
  const { t } = useLanguage()
  return (
    <Card className="border-line bg-paper-50">
      <CardHeader className="pb-3">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <CardTitle className="font-display text-2xl text-ink-900">
              {t('online.lobby')}
            </CardTitle>
            <CardDescription className="mt-1 text-ink-500">
              {summary.players.length} {t('app.players').toLowerCase()}
            </CardDescription>
            {summary.rhythm && (
              <p data-rhythm className="mt-1 text-sm font-semibold text-ink-700">
                {t('rhythm.label', { rhythm: formatRhythm(summary.rhythm, t) })}
              </p>
            )}
          </div>
          {summary.canInvite && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={inviting || summary.inviteAvailable === false}
              onClick={onInvite}
            >
              {inviting ? t('online.inviteLoading') : t('online.invite')}
            </Button>
          )}
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        <ul className="grid gap-2 sm:grid-cols-2">
          {summary.players.map((player) => (
            <li key={player.id} className="rounded-md bg-paper-100 px-3 py-2 text-sm">
              <div className="flex items-center gap-2">
                <span className="min-w-0 flex-1 truncate">
                  {player.name || t('online.emptySlot')}
                  {player.accountName && player.accountName !== player.name && (
                    <span className="text-ink-500"> ({player.accountName})</span>
                  )}
                </span>
                {(player.actorId === uid || player.id === currentPlayer) && (
                  <span className="shrink-0 label-caps text-2xs font-bold text-brass-700">
                    {t('online.you')}
                  </span>
                )}
              </div>
              <p className="mt-1 label-caps text-2xs font-medium text-ink-500">
                {player.submitted
                  ? t('online.submitted')
                  : player.ordersStatus === 'draft'
                    ? t('online.sketched')
                    : t('online.waiting')}
              </p>
            </li>
          ))}
        </ul>
        {invitation && (
          <Alert tone="info" size="banner">
            <p className="font-semibold">
              {t('home.invitationCode')}: {invitation.inviteCode}
            </p>
            <p className="mt-1 break-all text-xs text-ink-500">{invitation.inviteUrl}</p>
          </Alert>
        )}
      </CardContent>
    </Card>
  )
}

export function GamePage() {
  const { gameId } = useParams<{ gameId: string }>()
  const { user, getIdToken: authIdToken, signOut } = useAuth()
  const { language, t } = useLanguage()
  const navigate = useNavigate()
  const [summaryFromAPI, setSummaryFromAPI] = useState<GameSummary | null>(null)
  const [restView, setRestView] = useState<GameViewDocument | null>(null)
  const [map, setMap] = useState<MapData | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [selectedId, setSelectedId] = useState<string | null>(null)

  const [chainDrafts, setChainDrafts] = useState<Record<string, string>>({})
  const [winterDraft, setWinterDraft] = useState('')
  const [serverSubmission, setServerSubmission] = useState<MySubmissionResponse | null>(
    null,
  )
  const [submittedOrders, setSubmittedOrders] = useState<SubmittedOrdersResponse | null>(
    null,
  )
  const [specialDraft, setSpecialDraft] = useState('')
  const [actionError, setActionError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState<
    'resolve' | 'seal' | 'sketch' | 'unseal' | null
  >(null)
  const [lineageOpen, setLineageOpen] = useState(false)
  // Territory the combat simulator is open on.
  const [simulatedId, setSimulatedId] = useState<string | null>(null)
  const [chronicleOpen, setChronicleOpen] = useState(false)
  // The game whose chronicle opened by itself: once per page load, so it stays
  // closed after the viewer dismisses it, even when the game ends live.
  const chronicleAutoOpenedRef = useRef<string | null>(null)
  const [chatUnread, setChatUnread] = useState(0)
  const [chatUnanswered, setChatUnanswered] = useState(0)
  const desktop = useIsDesktop()
  const [activePanel, setActivePanel] = useState<Panel>(desktop ? 'orders' : 'map')
  const [rulesNavigation, setRulesNavigation] = useState<{
    section: RulesSection
    key: number
  } | null>(null)
  const [invitation, setInvitation] = useState<Invitation | null>(null)
  const [inviting, setInviting] = useState(false)
  const [report, setReport] = useState<TurnReport | null>(null)
  const [reportSummaries, setReportSummaries] = useState<ReportSummary[]>([])
  const [reportLoading, setReportLoading] = useState(false)
  const [reportError, setReportError] = useState<string | null>(null)
  const [offline, setOffline] = useState(!window.navigator.onLine)
  // Bumped to reload the game: once an incognito game starts, after a rename.
  const [reloadKey, setReloadKey] = useState(0)
  const intentionLayers = useIntentionLayers()
  const lastTurn = useRef<number | null>(null)
  const hydratedTurnRef = useRef<number | null>(null)
  const submittedOrdersContextRef = useRef<string | null>(null)
  // Game revision at which `serverSubmission` was last read or written.
  const submissionRevisionRef = useRef(0)
  // Latest render values the asynchronous reload of the submission reads.
  const stateTurnRef = useRef<number | null>(null)
  const hasUnsavedChangesRef = useRef(false)
  const applyServerOrdersRef = useRef<(submission: MySubmissionResponse) => void>(
    () => undefined,
  )
  // The observer host can view the game as a house (read-only), or act as it.
  const [viewAs, setViewAs] = useState<{ house: string; write: boolean } | null>(null)
  const viewAsHouse = viewAs?.house ?? null
  const viewAsWrite = viewAs?.write ?? false
  // The mode is read at each request: toggling it does not reload the game.
  const viewAsWriteRef = useRef(false)
  useEffect(() => {
    viewAsWriteRef.current = viewAsWrite
  }, [viewAsWrite])
  const tokenProvider = useMemo<TokenProvider>(
    () => ({
      getIdToken: authIdToken,
      ...(viewAsHouse
        ? {
            headers: () => ({
              'X-View-As': viewAsHouse,
              'X-View-As-Mode': viewAsWriteRef.current ? 'write' : 'read',
            }),
          }
        : {}),
    }),
    [authIdToken, viewAsHouse],
  )

  const subscription = useGameSubscription(gameId, user?.uid, restView?.revision ?? 0)

  useEffect(() => {
    if (!gameId || !user) return
    const controller = new AbortController()
    const encodedID = encodeURIComponent(gameId)
    setSummaryFromAPI(null)
    setRestView(null)
    setMap(null)
    setSelectedId(null)
    setServerSubmission(null)
    setSubmittedOrders(null)
    setReport(null)
    setReportSummaries([])
    setReportError(null)
    setLoadError(null)
    // The detail comes first: a game that waits for its last player refuses
    // its map, state and submission, so they are only requested once it started.
    void apiRequest<unknown>(tokenProvider, `/api/games/${encodedID}`)
      .then(async (detail) => {
        if (controller.signal.aborted) return
        const summary = normalizeGameSummary(
          detail as Record<string, unknown>,
          gameId,
          user.uid,
        )
        if (summary.started === false) {
          // An incognito game waits for its last player: no placement yet.
          setSummaryFromAPI(summary)
          return
        }
        const [mapData, stateResponse, mySubmission] = await Promise.all([
          apiRequest<MapData>(tokenProvider, `/api/games/${encodedID}/map`).catch(
            ignoreNotStarted,
          ),
          apiRequest<StateData & { revision: number }>(
            tokenProvider,
            `/api/games/${encodedID}/state`,
          ).catch(ignoreNotStarted),
          apiRequest<MySubmissionResponse>(
            tokenProvider,
            `/api/games/${encodedID}/my-submission`,
          ).catch(() => null),
        ])
        if (controller.signal.aborted) return
        if (mapData === null || stateResponse === null) {
          // The game has not started after all (it was still filling up).
          setSummaryFromAPI(summary)
          return
        }
        const state = normalizeStateData(stateResponse)
        if (!state) throw new Error('the private state is invalid')
        setSummaryFromAPI(summary)
        setMap(mapData)
        setRestView(createView(gameId, user.uid, state, stateResponse.revision))
        submissionRevisionRef.current = stateResponse.revision
        if (mySubmission) {
          setServerSubmission(mySubmission)
        }
      })
      .catch((loadFailure: unknown) => {
        if (controller.signal.aborted) return
        if (loadFailure instanceof ApiError && loadFailure.status === 401) {
          void signOut().catch(() => undefined)
          navigate('/signin', { replace: true })
          return
        }
        setLoadError(errorText(loadFailure, t, t('error.serverUnavailable')))
      })
    return () => controller.abort()
  }, [gameId, tokenProvider, navigate, signOut, t, user, reloadKey])

  useEffect(() => {
    const handleOnline = () => setOffline(false)
    const handleOffline = () => setOffline(true)
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
    return () => {
      window.removeEventListener('online', handleOnline)
      window.removeEventListener('offline', handleOffline)
    }
  }, [])

  // Whether the account is the observer host comes from the live game document,
  // never from the REST detail, which is projected for the house viewed.
  const observerHost =
    subscription.summary?.spectator === true || summaryFromAPI?.spectator === true
  const mergedSummary = newerSummary(summaryFromAPI, subscription.summary)
  const summary =
    viewAsHouse && mergedSummary
      ? // The host controls (invitation, Discord, resolution) are not available
        // as a house: the API refuses them while viewing as one.
        { ...mergedSummary, canInvite: false, currentPlayer: viewAsHouse }
      : mergedSummary
  const summaryRevision = summary?.revision
  const hasSummary = Boolean(summary)
  // While viewing as a house, the live observer projection must never show:
  // it holds what the house does not know. The house projection comes over REST.
  const view =
    !viewAsHouse &&
    subscription.view &&
    (!restView || subscription.view.revision >= restView.revision)
      ? subscription.view
      : restView
  const state = view?.state ?? null
  const currentSlot = summary?.players.find(
    (player) =>
      player.actorId === user?.uid ||
      (summary.currentPlayer !== undefined && player.id === summary.currentPlayer),
  )
  const playerID = currentSlot?.id ?? null
  const spectator = observerHost && !viewAsHouse
  const viewAsReadOnly = Boolean(viewAsHouse) && !viewAsWrite
  // A started game has all its houses played by a member.
  const viewAsHouses = (
    mergedSummary?.started === false ? [] : (mergedSummary?.players ?? [])
  ).map((player) => ({ id: player.id, name: player.name }))

  // The live projection is not the house's: follow the game revision over REST.
  const liveRevision = subscription.summary?.revision
  useEffect(() => {
    if (!gameId || !user || !viewAsHouse || liveRevision === undefined) return
    let active = true
    void apiRequest<StateData & { revision: number }>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/state`,
    )
      .then((response) => {
        const next = normalizeStateData(response)
        if (!active || !next) return
        setRestView((current) =>
          current && current.revision >= response.revision
            ? current
            : createView(gameId, user.uid, next, response.revision),
        )
      })
      .catch(() => undefined)
    return () => {
      active = false
    }
  }, [gameId, liveRevision, tokenProvider, user, viewAsHouse])
  const waitingForMap = Boolean(
    summary && summary.started !== undefined && !map && !loadError,
  )
  // The turn whose orders the server refused as `resolution_engaged`: the
  // deadline passed there even if this clock says otherwise.
  const [engagedTurn, setEngagedTurn] = useState<number | null>(null)
  const deadlineReached = useDeadlinePassed(summary?.turnDeadline)
  const gameOver = summary?.status === 'finished' || state?.finished === true
  useEffect(() => {
    if (!gameId || !gameOver || !state || chronicleAutoOpenedRef.current === gameId)
      return
    chronicleAutoOpenedRef.current = gameId
    setChronicleOpen(true)
  }, [gameId, gameOver, state])
  const deadlinePassed =
    !gameOver && (deadlineReached || (state !== null && engagedTurn === state.turn))
  const stateTurnForDeadline = state?.turn

  // An incognito game that has not loaded its map is waiting for its last
  // player: poll until the game has started, then load it.
  useEffect(() => {
    if (!gameId || !user || !waitingForMap) return
    let active = true
    const timer = window.setInterval(() => {
      void apiRequest<unknown>(tokenProvider, `/api/games/${encodeURIComponent(gameId)}`)
        .then((detail) => {
          if (!active) return
          const next = normalizeGameSummary(
            detail as Record<string, unknown>,
            gameId,
            user.uid,
          )
          if (next.started) setReloadKey((key) => key + 1)
          else setSummaryFromAPI(next)
        })
        .catch(() => undefined)
    }, WAITING_POLL_INTERVAL_MS)
    return () => {
      active = false
      window.clearInterval(timer)
    }
  }, [gameId, tokenProvider, user, waitingForMap])
  useEffect(() => {
    if (!deadlinePassed || !gameId || !user || stateTurnForDeadline === undefined) return
    let active = true
    let timer: ReturnType<typeof setTimeout> | undefined
    let attempt = 0
    const schedule = () => {
      const delay = DEADLINE_REFRESH_DELAYS_MS[attempt]
      if (delay === undefined) return
      attempt += 1
      timer = setTimeout(
        () => void refresh(),
        delay + Math.random() * DEADLINE_REFRESH_JITTER_MS,
      )
    }
    const refresh = async () => {
      try {
        const detail = await apiRequest<Record<string, unknown>>(
          tokenProvider,
          `/api/games/${encodeURIComponent(gameId)}`,
        )
        if (!active) return
        const next = normalizeGameSummary(detail, gameId, user.uid)
        setSummaryFromAPI(next)
        if (next.turn !== stateTurnForDeadline || next.status === 'finished') {
          // The turn was resolved: load the new one whole.
          setReloadKey((key) => key + 1)
          return
        }
      } catch {
        // Offline or failing: the next attempt tries again.
      }
      if (active) schedule()
    }
    schedule()
    return () => {
      active = false
      clearTimeout(timer)
    }
  }, [deadlinePassed, gameId, tokenProvider, stateTurnForDeadline, user])
  const stateTurn = state?.turn
  const stateSeason = state?.season

  useEffect(() => {
    if (!gameId || !spectator || stateTurn === undefined || stateSeason === undefined) {
      if (!spectator) {
        submittedOrdersContextRef.current = null
        setSubmittedOrders(null)
      }
      return
    }
    const contextKey = `${gameId}:${stateTurn}:${stateSeason}`
    if (submittedOrdersContextRef.current !== contextKey) {
      submittedOrdersContextRef.current = contextKey
      setSubmittedOrders(null)
    }
    let active = true
    const encodedID = encodeURIComponent(gameId)
    void apiRequest<SubmittedOrdersResponse>(
      tokenProvider,
      `/api/games/${encodedID}/submitted-orders`,
    )
      .then((response) => {
        if (active && response.turn === stateTurn && response.season === stateSeason) {
          setSubmittedOrders(response)
        }
      })
      .catch((submissionFailure: unknown) => {
        if (!active) return
        if (submissionFailure instanceof ApiError && submissionFailure.status === 401) {
          void signOut().catch(() => undefined)
          navigate('/signin', { replace: true })
        }
      })
    return () => {
      active = false
    }
  }, [
    gameId,
    tokenProvider,
    navigate,
    signOut,
    spectator,
    stateSeason,
    stateTurn,
    summaryRevision,
  ])

  // A newer revision of the game may carry orders saved from another device:
  // read them again. The editors follow them only when nothing local is unsaved.
  const reloadSubmission = Boolean(gameId && playerID && !spectator && map)
  useEffect(() => {
    if (!gameId || !reloadSubmission || summaryRevision === undefined) return
    if (summaryRevision <= submissionRevisionRef.current) return
    const requestedRevision = summaryRevision
    let active = true
    void apiRequest<MySubmissionResponse>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/my-submission`,
    )
      .then((fresh) => {
        if (!active || stateTurnRef.current !== fresh.turn) return
        submissionRevisionRef.current = Math.max(
          submissionRevisionRef.current,
          requestedRevision,
        )
        const unsaved = hasUnsavedChangesRef.current
        setServerSubmission(fresh)
        if (!unsaved) applyServerOrdersRef.current(fresh)
      })
      .catch(() => undefined)
    return () => {
      active = false
    }
  }, [gameId, tokenProvider, reloadSubmission, summaryRevision])

  // The server version of the player's orders for this turn: empty while pending.
  const serverOrders = useMemo(
    () =>
      normalizeOrders(
        serverSubmission && state && serverSubmission.turn === state.turn
          ? submissionBody(serverSubmission)
          : {},
      ),
    [serverSubmission, state],
  )
  const serverStatus: OrdersStatus =
    serverSubmission && state && serverSubmission.turn === state.turn
      ? serverSubmission.status
      : 'pending'

  // Fills the editors with the server version: the saved sketch or the sealed orders.
  const applyServerOrders = useCallback((submission: MySubmissionResponse) => {
    // The winter sheet exists in winter only: outside it, the card orders of
    // the noble deck (R N / C N / D N) travel with the special orders.
    if (submission.season === 'winter') {
      setWinterDraft(submission.winter?.lines ?? '')
    } else {
      setSpecialDraft(serverSpecial(submission))
      const chains: Record<string, string> = {}
      for (const chain of submission.chains) {
        chains[chain.noble] = stripNobleHeader(chain.noble, chain.text)
      }
      setChainDrafts(chains)
    }
  }, [])

  useEffect(() => {
    if (!serverSubmission || !state || serverSubmission.turn !== state.turn) return
    if (hydratedTurnRef.current === state.turn) return
    hydratedTurnRef.current = state.turn

    if (serverSubmission.status !== 'pending') {
      if (serverSubmission.season === 'winter') {
        setWinterDraft((current) =>
          current.trim() === '' ? (serverSubmission.winter?.lines ?? '') : current,
        )
      } else {
        setSpecialDraft((current) =>
          current.trim() === '' ? serverSpecial(serverSubmission) : current,
        )
        setChainDrafts((current) => {
          const next = { ...current }
          for (const chain of serverSubmission.chains) {
            if ((next[chain.noble] ?? '').trim() === '') {
              next[chain.noble] = stripNobleHeader(chain.noble, chain.text)
            }
          }
          return next
        })
      }
    }
  }, [serverSubmission, state])

  // What the local drafts would send, compared with the server version.
  const localOrders = useMemo(
    () =>
      state && playerID
        ? normalizeOrders(
            buildOrdersBody(state, playerID, { chainDrafts, winterDraft, specialDraft }),
          )
        : null,
    [chainDrafts, playerID, specialDraft, state, winterDraft],
  )
  const ordersDifference = useMemo(
    () => (localOrders ? compareOrders(localOrders, serverOrders) : null),
    [localOrders, serverOrders],
  )
  const hasUnsavedChanges = ordersDifference?.any === true
  hasUnsavedChangesRef.current = hasUnsavedChanges
  stateTurnRef.current = state?.turn ?? null
  applyServerOrdersRef.current = applyServerOrders
  useUnsavedGuard(hasUnsavedChanges && !spectator, t('orders.unsavedLeave'))

  // Per-sheet notes only make sense once the server holds something to go back to.
  const draftDiffers = useMemo(() => {
    if (!ordersDifference || !state || serverStatus === 'pending') return undefined
    return {
      chains:
        state.season !== 'winter' && Object.keys(ordersDifference.chains).length > 0
          ? ordersDifference.chains
          : undefined,
      winter: state.season === 'winter' ? ordersDifference.winter : undefined,
      special: state.season !== 'winter' ? ordersDifference.special : undefined,
    }
  }, [ordersDifference, serverStatus, state])

  const restoreFromServer = (target?: string) => {
    if (!state) return
    const submission = serverSubmission
    if (!submission) return
    if (target === 'winter' || state.season === 'winter') {
      setWinterDraft(submission.winter?.lines ?? '')
      return
    }
    if (target === 'special') {
      setSpecialDraft(serverSpecial(submission))
      return
    }
    if (target) {
      const serverChain = submission.chains.find((chain) => chain.noble === target)
      const serverText = serverChain
        ? stripNobleHeader(serverChain.noble, serverChain.text)
        : ''
      setChainDrafts((current) => ({
        ...current,
        [target]: serverText,
      }))
      return
    }
    applyServerOrders(submission)
  }

  useEffect(() => {
    const turn = state?.turn ?? null
    if (turn === null || lastTurn.current === null) {
      lastTurn.current = turn
      return
    }
    if (turn !== lastTurn.current) {
      setChainDrafts({})
      setWinterDraft('')
      setServerSubmission(null)
      setSubmittedOrders(null)
      setSpecialDraft('')
      setActionError(null)
      lastTurn.current = turn
    }
  }, [state?.turn])

  const selectedTerritory = map?.territories.find(
    (territory) => territory.id === selectedId,
  )
  const selectedState =
    state?.territories.find((territory) => territory.id === selectedId) ?? null
  const selectedRegion = map?.regions?.find((region) =>
    region.territories.includes(selectedId ?? ''),
  )

  const handleAuthError = useCallback(() => {
    void signOut().catch(() => undefined)
    navigate('/signin', { replace: true })
  }, [navigate, signOut])

  const supplyFetcher = useCallback(
    <T,>(path: string, signal: AbortSignal) =>
      apiRequest<T>(tokenProvider, path, { signal }),
    [tokenProvider],
  )

  const ordersBody = useMemo(
    () =>
      state && playerID
        ? buildOrdersBody(state, playerID, { chainDrafts, winterDraft, specialDraft })
        : null,
    [chainDrafts, playerID, specialDraft, state, winterDraft],
  )
  const previewRequest = useMemo<OrdersPreviewRequest | null>(() => {
    if (!gameId || !playerID) return null
    const path = `/api/games/${encodeURIComponent(gameId)}/orders/preview?lang=${language}`
    return (body, signal) =>
      apiRequest<OrdersPreview>(tokenProvider, path, {
        method: 'POST',
        body: JSON.stringify(body),
        signal,
      })
  }, [gameId, tokenProvider, language, playerID])
  const { preview, body: previewedBody } = useOrdersPreview(
    ordersBody,
    previewRequest,
    { previewEmpty: state?.phase === 'winter' },
  )
  const simulationRequest = useMemo<VictorySimulationRequest | null>(() => {
    if (!gameId || !playerID) return null
    const path = `/api/games/${encodeURIComponent(gameId)}/victory/simulate`
    return (actions, signal) =>
      apiRequest<VictorySimulation>(tokenProvider, path, {
        method: 'POST',
        body: JSON.stringify({ actions }),
        signal,
      }).catch((error: unknown) => {
        throw error instanceof ApiError && error.status === 422
          ? new SimulationRejectedError(error.message)
          : error
      })
  }, [gameId, tokenProvider, playerID])
  const combatSimulationRequest = useMemo<CombatSimulationCall | null>(() => {
    if (!gameId || !playerID) return null
    const path = `/api/games/${encodeURIComponent(gameId)}/combat/simulate?lang=${language}`
    return (body, signal) =>
      apiRequest<CombatSimulation>(tokenProvider, path, {
        method: 'POST',
        body: JSON.stringify(body),
        signal,
      })
  }, [gameId, tokenProvider, language, playerID])
  const draftOrders = useMemo(() => draftOrdersByNoble(preview?.chains), [preview])

  const {
    selectedSupplyLine,
    sourceTerritoryId,
    supplyLoading,
    supplyError,
    transferLine,
    transferLoading,
    transferError,
    transferTargets,
    transferTarget,
    setTransferTarget: setSelectedTransferTarget,
  } = useSupplyAndTransfer({
    selectedId,
    state,
    selectedState,
    draftOrders,
    ownerId: playerID,
    specialDraft,
    basePath: gameId ? `/api/games/${encodeURIComponent(gameId)}` : '/api',
    fetcher: supplyFetcher,
    networkErrorMessage: t('error.network'),
    onAuthError: handleAuthError,
  })
  const treasuryState = useDraftedProjection({
    state,
    playerId: playerID,
    specialDraft,
    basePath: gameId ? `/api/games/${encodeURIComponent(gameId)}` : '/api',
    fetcher: supplyFetcher,
  })
  const sourceTerritory = sourceTerritoryId
    ? (map?.territories.find((territory) => territory.id === sourceTerritoryId) ?? null)
    : null

  const { intentions, winterIntentions, intentionsColor, troopMarks } = useGameIntentions(
    {
      state,
      map,
      playerID,
      preview,
      winterText: ordersBody?.winter[0]?.lines ?? '',
      spectator,
      submittedOrders,
      ownOrdersSealed: serverStatus === 'submitted' && !hasUnsavedChanges,
      specialDraft,
    },
  )

  useEffect(() => {
    if (!gameId || !hasSummary || !user) return
    let active = true
    setReportLoading(true)
    void apiRequest<ReportSummary[]>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/reports`,
    )
      .then(async (summaries) => {
        if (!active) return
        setReportSummaries(summaries)
        const latest = summaries.at(-1)
        if (!latest) {
          setReport(null)
          return
        }
        const latestReport = await apiRequest<TurnReport>(
          tokenProvider,
          `/api/games/${encodeURIComponent(gameId)}/reports/${latest.index}?lang=${language}`,
        )
        if (active) setReport(latestReport)
      })
      .catch((reportFailure: unknown) => {
        if (!active) return
        if (reportFailure instanceof ApiError && reportFailure.status === 401) {
          void signOut().catch(() => undefined)
          navigate('/signin', { replace: true })
          return
        }
        setReportError(errorText(reportFailure, t, t('error.network')))
      })
      .finally(() => {
        if (active) setReportLoading(false)
      })
    return () => {
      active = false
    }
  }, [
    gameId,
    tokenProvider,
    hasSummary,
    language,
    navigate,
    signOut,
    summaryRevision,
    t,
    user,
  ])

  const loadReport = async (index: number) => {
    if (!gameId) return
    setReportLoading(true)
    setReportError(null)
    try {
      const nextReport = await apiRequest<TurnReport>(
        tokenProvider,
        `/api/games/${encodeURIComponent(gameId)}/reports/${index}?lang=${language}`,
      )
      setReport(nextReport)
      setActivePanel('report')
    } catch (reportFailure) {
      if (reportFailure instanceof ApiError && reportFailure.status === 401) {
        await signOut().catch(() => undefined)
        navigate('/signin', { replace: true })
        return
      }
      setReportError(errorText(reportFailure, t, t('error.network')))
    } finally {
      setReportLoading(false)
    }
  }

  const applyOrdersResponse = (response: OrdersResponse) => {
    if (!gameId || !user) return
    const nextState = normalizeStateData(response.state)
    if (!nextState) throw new Error('the server returned an invalid private state')
    submissionRevisionRef.current = response.revision ?? submissionRevisionRef.current
    setRestView(
      createView(gameId, user.uid, nextState, response.revision ?? view?.revision ?? 0),
    )
    setSummaryFromAPI((current) => {
      if (!current) return current
      const submitted = new Set(response.submitted)
      const remaining = new Set(response.remaining)
      return {
        ...current,
        turn: nextState.turn,
        season: nextState.season,
        status: nextState.finished ? 'finished' : current.status,
        winner: nextState.finished ? (nextState.winner ?? null) : current.winner,
        revision: response.revision ?? current.revision,
        ...(response.rhythm ? { rhythm: response.rhythm } : {}),
        turnDeadline: response.turnDeadline,
        scores: nextState.scores ?? current.scores,
        players: current.players.map((player) => ({
          ...player,
          submitted: submitted.has(player.id),
          ordersStatus: submitted.has(player.id)
            ? ('submitted' as const)
            : response.status === 'resolved' || response.resolved
              ? ('pending' as const)
              : player.id === playerID && response.status === 'draft'
                ? ('draft' as const)
                : player.ordersStatus === 'submitted'
                  ? ('pending' as const)
                  : player.ordersStatus,
          // A player absent from both lists has nothing left to submit this
          // turn (see turn.Progress on the server).
          required: submitted.has(player.id) || remaining.has(player.id),
        })),
      }
    })
    if (response.report) {
      setReport(response.report)
      setActivePanel('report')
    }
    if (response.status === 'resolved' || response.resolved) {
      setChainDrafts({})
      setWinterDraft('')
      setServerSubmission(null)
      setSpecialDraft('')
      if (!response.report) {
        setReport(null)
        setActivePanel('report')
      }
    }
  }

  /**
   * Sends the player's orders (`seal`, `sketch`), takes the sealed ones back
   * to a sketch (`unseal`, same content, nothing local is sent) or resolves
   * the turn at the host's request (`resolve`).
   */
  const submitOrders = async (mode: 'resolve' | 'seal' | 'sketch' | 'unseal') => {
    const force = mode === 'resolve'
    if (
      !gameId ||
      !state ||
      (!playerID && !force) ||
      state.finished ||
      summary?.status === 'finished'
    )
      return
    setSubmitting(mode)
    setActionError(null)
    try {
      let response: OrdersResponse
      if (force) {
        response = await apiRequest<OrdersResponse>(
          tokenProvider,
          `/api/games/${encodeURIComponent(gameId)}/resolve?lang=${language}`,
          { method: 'POST' },
        )
      } else {
        const body =
          mode === 'unseal'
            ? submissionBody(serverSubmission)
            : buildOrdersBody(state, playerID!, {
                chainDrafts,
                winterDraft,
                specialDraft,
              })
        const status = mode === 'seal' ? 'submitted' : 'draft'
        response = await apiRequest<OrdersResponse>(
          tokenProvider,
          `/api/games/${encodeURIComponent(gameId)}/orders?lang=${language}`,
          {
            method: 'POST',
            body: JSON.stringify({
              ...body,
              status,
              revision: summary?.revision ?? view?.revision ?? 0,
            }),
          },
        )
        // The server version is now what was just sent: nothing differs from it.
        setServerSubmission({
          turn: state.turn,
          season: state.season,
          status: status === 'draft' ? 'draft' : 'submitted',
          chains: body.chains,
          winter: body.winter[0],
          special: body.special,
        })
      }
      applyOrdersResponse(response)
    } catch (submitFailure) {
      if (submitFailure instanceof ApiError && submitFailure.status === 401) {
        await signOut().catch(() => undefined)
        navigate('/signin', { replace: true })
        return
      } else {
        if (
          submitFailure instanceof ApiError &&
          submitFailure.code === 'resolution_engaged'
        ) {
          // The deadline passed: lock the orders and fetch the resolved turn.
          setEngagedTurn(state.turn)
        }
        setActionError(errorText(submitFailure, t, t('error.resolutionFailed')))
      }
    } finally {
      setSubmitting(null)
    }
  }

  const createInvitation = async () => {
    if (!gameId) return
    setInviting(true)
    try {
      const nextInvitation = await apiRequest<Invitation>(
        tokenProvider,
        `/api/games/${encodeURIComponent(gameId)}/invite`,
      )
      setInvitation(nextInvitation)
    } catch (inviteFailure) {
      if (inviteFailure instanceof ApiError && inviteFailure.status === 401) {
        void signOut().catch(() => undefined)
        navigate('/signin', { replace: true })
        return
      }
      setActionError(errorText(inviteFailure, t, t('error.serverUnavailable')))
    } finally {
      setInviting(false)
    }
  }

  const renameHouse = async (name: string) => {
    if (!gameId) return
    const detail = await apiRequest<Record<string, unknown>>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/house-name`,
      { method: 'POST', body: JSON.stringify({ name }) },
    )
    if (detail.started === false && user) {
      // In the lobby the name is only recorded: the summary carries it back.
      setSummaryFromAPI(normalizeGameSummary(detail, gameId, user.uid))
      return
    }
    // Names live in the state and the summary: reload both.
    setReloadKey((key) => key + 1)
  }

  const voteForSeed = async (ranking: number[]) => {
    if (!gameId || !user) return
    const detail = await apiRequest<Record<string, unknown>>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/seed-vote`,
      { method: 'PUT', body: JSON.stringify({ ranking }) },
    )
    setSummaryFromAPI(normalizeGameSummary(detail, gameId, user.uid))
  }

  const saveArmsPreferences = async (preferences: ArmsPreferences) => {
    if (!gameId || !user) return
    const detail = await apiRequest<Record<string, unknown>>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/arms-preferences`,
      { method: 'PUT', body: JSON.stringify(preferences) },
    )
    setSummaryFromAPI(normalizeGameSummary(detail, gameId, user.uid))
  }

  // The creator's confirmation may start the game: reload it then.
  const confirmLobby = async () => {
    if (!gameId || !user) return
    const detail = await apiRequest<Record<string, unknown>>(
      tokenProvider,
      `/api/games/${encodeURIComponent(gameId)}/confirm`,
      { method: 'POST' },
    )
    if (detail.started === true) {
      setReloadKey((key) => key + 1)
      return
    }
    setSummaryFromAPI(normalizeGameSummary(detail, gameId, user.uid))
  }

  const openRules = (section: RulesSection) => {
    setRulesNavigation((current) => ({ section, key: (current?.key ?? 0) + 1 }))
    setActivePanel('rules')
  }

  const ordersShown = desktop
    ? drawerPanelOf(activePanel) === 'orders'
    : activePanel === 'orders'
  const { onPickerChange, pickOnMap, fillWithSelection } = useOrderPicker({
    desktop,
    ordersShown,
    showOrders: () => setActivePanel('orders'),
    selectedId,
  })
  // The territory whose detail card is open: asked for by a double click, a
  // long press or the Details button, and only while it stays the selected one.
  const [detailsId, setDetailsId] = useState<string | null>(null)
  // Asking for the details brings a phone back to the map, where their card shows.
  const openDetails = (id: string) => {
    setDetailsId(id)
    if (!desktop) setActivePanel('map')
  }
  const handleTerritorySelect = (id: string | null) => {
    setSelectedId(id)
    setDetailsId(null)
  }

  const mapFrame =
    desktop || !playerID || !state
      ? undefined
      : ownTerritoriesFrame(state, playerID, `${gameId}:${playerID}`)
  const linkState = useMapLinkState({
    map,
    state,
    selectedId,
    baseFrame: mapFrame,
    onSelect: handleTerritorySelect,
    // Phones show a linked territory or event on the map tab (charte
    // § Identifiants); a code typed in an order keeps the Orders tab.
    onShowMap: () => {
      if (!desktop) setActivePanel('map')
    },
  })

  if (loadError) {
    return (
      <div className="space-y-4">
        <Link
          to="/"
          className="inline-flex items-center gap-2 text-sm font-semibold text-brass-700"
        >
          <IconArrowLeft aria-hidden="true" className="size-4" /> {t('online.backHome')}
        </Link>
        <Alert role="alert" size="banner">
          {loadError}
        </Alert>
      </div>
    )
  }

  if (
    subscription.error?.code === 'permission-denied' ||
    subscription.error?.code === 'not-member'
  ) {
    return (
      <div className="space-y-4">
        <Link
          to="/"
          className="inline-flex items-center gap-2 text-sm font-semibold text-brass-700"
        >
          <IconArrowLeft aria-hidden="true" className="size-4" /> {t('online.backHome')}
        </Link>
        <Alert role="alert" size="banner">
          {t('online.accessRevoked')}
        </Alert>
      </div>
    )
  }

  if (summary && summary.started === false && (!map || !state)) {
    // The lobby only knows the REST view of the caller's own entry: the
    // Firestore summary does not carry it.
    const lobby = summaryFromAPI?.lobby
    return (
      <div className="relative mx-auto min-h-0 w-full max-w-5xl flex-1 space-y-4 overflow-y-auto py-8">
        <Link
          to="/"
          className="inline-flex items-center gap-2 text-sm font-semibold text-brass-700"
        >
          <IconArrowLeft aria-hidden="true" className="size-4" /> {t('online.backHome')}
        </Link>
        <h1 className="font-display text-2xl font-semibold text-ink-900">
          {summary.name} {observerHost && <ObserverMark />}
        </h1>
        <Alert tone="info" size="banner">
          <p className="font-semibold">
            {t('online.waitingForPlayers', {
              seated: summary.seated ?? 0,
              total: summary.players.length,
            })}
          </p>
          <p className="mt-1 text-xs text-ink-500">
            {t('online.waitingForPlayersDescription')}
          </p>
          {summary.rhythm && (
            <p data-rhythm className="mt-2 text-sm font-semibold text-ink-700">
              {t('rhythm.label', { rhythm: formatRhythm(summary.rhythm, t) })}
            </p>
          )}
        </Alert>
        {summary.canInvite && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={inviting || summary.inviteAvailable === false}
            onClick={() => void createInvitation()}
          >
            {inviting ? t('online.inviteLoading') : t('online.invite')}
          </Button>
        )}
        {invitation && (
          <Alert tone="info" size="banner">
            <p className="font-semibold">
              {t('home.invitationCode')}: {invitation.inviteCode}
            </p>
            <p className="mt-1 break-all text-xs text-ink-500">{invitation.inviteUrl}</p>
          </Alert>
        )}
        {lobby && gameId && !spectator && (
          <GameLobby
            gameId={gameId}
            tokenProvider={tokenProvider}
            lobby={lobby}
            houseName={lobby.houseName}
            onRename={renameHouse}
            onVote={voteForSeed}
            onArmsPreferences={saveArmsPreferences}
            onConfirm={summary.canInvite ? confirmLobby : undefined}
          />
        )}
        {actionError && <Alert role="alert">{actionError}</Alert>}
      </div>
    )
  }

  if (!summary || !map || !state) {
    return (
      <p className="py-20 text-center font-display text-lg italic text-ink-500">
        {t('online.loading')}
      </p>
    )
  }

  // On the phone map view the details show in a card over the map instead.
  const detailsOpen = Boolean(selectedTerritory) && detailsId === selectedTerritory?.id
  const detailsOnMap = !desktop && activePanel === 'map' && detailsOpen
  // The simulator is for a viewer who plays a house, in a regular season.
  const simulatorOffered =
    combatSimulationRequest !== null &&
    combatSimulationAvailable(state, { gameOver, player: playerID, spectator })
  // The desktop cartouche carries its own close cross in its grip bar.
  const renderTerritoryDetails = (closable: boolean) => (
    <SelectedTerritoryDetails
      state={state}
      selectedTerritory={selectedTerritory}
      selectedState={selectedState}
      selectedRegion={selectedRegion}
      preferredPlayers={summary.players}
      mapTerritories={map.territories}
      selectedSupplyLine={selectedSupplyLine}
      sourceTerritory={sourceTerritory}
      supplyLoading={supplyLoading}
      supplyError={supplyError}
      transferTargets={transferTargets}
      selectedTransferTarget={transferTarget}
      onTransferTargetChange={setSelectedTransferTarget}
      transferLine={transferLine}
      transferLoading={transferLoading}
      transferError={transferError}
      onClose={closable ? () => handleTerritorySelect(null) : undefined}
      onUseForOrder={fillWithSelection}
      onSimulate={
        simulatorOffered && selectedTerritory
          ? () => setSimulatedId(selectedTerritory.id)
          : undefined
      }
    />
  )
  // One element per page render, so that the cartouche following a pan or zoom
  // frame does not rebuild the sheet.
  const cartoucheDetails =
    desktop && detailsOpen ? renderTerritoryDetails(false) : null

  // Shown to every player and observer of a game with a rhythm, nothing else.
  const turnDeadline = parseDeadline(summary.turnDeadline)
  const deadlineBanner =
    turnDeadline && !gameOver ? (
      <TurnDeadline deadline={turnDeadline} passed={deadlinePassed} />
    ) : null

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div
        className={`flex shrink-0 items-center gap-x-3 gap-y-1 bg-paper-50 px-3 sm:px-4 ${desktop ? 'flex-wrap py-1.5' : 'h-14 gap-x-2'}`}
      >
        <Link
          to="/"
          aria-label={t('online.backHome')}
          className={`inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-brass-700 ${desktop ? '' : 'size-11 justify-center'}`}
        >
          <IconArrowLeft aria-hidden="true" className="size-4" />
          {desktop && <span>{t('online.backHome')}</span>}
        </Link>
        {desktop && (
          <h1 className="flex min-w-0 items-center gap-2 font-display text-2xl font-semibold text-ink-900">
            <span className="truncate">{summary.name}</span>
            {observerHost && <ObserverMark />}
          </h1>
        )}
        <p
          data-game-progress
          className="min-w-0 truncate text-sm font-semibold text-ink-900"
        >
          {t(desktop ? 'app.progress' : 'app.progressShort', {
            season: turnLabel(state, t),
            year: 1000 + internalYear(state),
            turn: calendarTurn(state),
            total: totalTurns(state, summary.yearCount),
          })}
        </p>
        {desktop && deadlineBanner}
        <div className="ml-auto flex shrink-0 items-center gap-2">
          <HeaderPopover
            label={t('app.scores')}
            icon={<IconTrophy aria-hidden="true" className="size-4" />}
            hint={String(
              Math.max(
                0,
                ...Object.values(state.scores ?? summary.scores ?? {}).map(
                  (score) => score.total ?? 0,
                ),
              ),
            )}
          >
            <Scoreboard
              players={state.players}
              scores={state.scores ?? summary.scores}
              victory={state.victory}
              finished={state.finished}
              winners={state.winners}
              minorWinner={state.minorWinner}
              activePlayer={playerID}
            />
          </HeaderPopover>
          {/* On phones the lineage opens from the Realm tab only. */}
          <span className={desktop ? 'contents' : 'hidden'}>
            <LineageDialog
              open={lineageOpen}
              onOpenChange={setLineageOpen}
              players={state.players}
              {...lineageDataOf(state)}
              defaultFocus={playerID}
              scores={state.scores ?? summary.scores}
              victory={state.victory}
              simulationRequest={simulationRequest}
              simulationKey={`${state.turn}-${state.season}`}
            />
          </span>
          <HeaderPopover
            label={t('online.lobby')}
            icon={<IconUsersGroup aria-hidden="true" className="size-4" />}
            hint={`${summary.players.filter((player) => player.required && player.submitted).length}/${summary.players.filter((player) => player.required).length}`}
          >
            <Lobby
              summary={summary}
              uid={user?.uid ?? ''}
              currentPlayer={summary.currentPlayer}
              invitation={invitation}
              onInvite={() => void createInvitation()}
              inviting={inviting}
            />
          </HeaderPopover>
          {desktop && (
            <SubmissionDots
              players={summary.players.map((player) => ({
                id: player.id,
                name: player.name || player.id,
                color: player.color,
                submitted: player.submitted,
                ordersStatus: player.ordersStatus,
                required: player.required,
                isYou: player.id === playerID,
              }))}
            />
          )}
          {summary.discordWebhook && <DiscordIndicator />}
          {(desktop || offline) && (
            <span
              className={`inline-flex items-center gap-1.5 rounded-full border px-2 py-1 text-xs font-semibold ${offline ? alertToneClassName.error : alertToneClassName.success}`}
            >
              {offline ? (
                <IconWifiOff aria-hidden="true" className="size-3.5" />
              ) : (
                <IconWifi aria-hidden="true" className="size-3.5" />
              )}
              {offline ? t('online.networkOffline') : t('online.realtime')}
            </span>
          )}
          {desktop && gameOver && (
            <button
              type="button"
              onClick={() => setChronicleOpen(true)}
              className={`inline-flex items-center gap-1.5 rounded-full border px-2 py-1 text-xs font-semibold transition hover:bg-paper-100 ${alertToneClassName.info}`}
            >
              <IconCrown aria-hidden="true" className="size-3.5" />
              {t('chronicle.open')}
            </button>
          )}
          {viewAsHouse && (
            <ViewAsBadge
              houseName={
                viewAsHouses.find((house) => house.id === viewAsHouse)?.name ??
                viewAsHouse
              }
              write={viewAsWrite}
            />
          )}
          {!desktop && <BugReportButton />}
          {(!desktop ||
            observerHost ||
            (summary.status !== 'finished' && summary.canInvite)) && (
            <GameMenu
              chronicle={
                !desktop && gameOver
                  ? { onOpen: () => setChronicleOpen(true) }
                  : undefined
              }
              language={!desktop}
              viewAs={
                observerHost && viewAsHouses.length > 0
                  ? {
                      houses: viewAsHouses,
                      house: viewAsHouse,
                      write: viewAsWrite,
                      onHouseChange: (house) =>
                        setViewAs(house ? { house, write: false } : null),
                      onWriteChange: (write) =>
                        setViewAs((current) => current && { ...current, write }),
                    }
                  : undefined
              }
              discord={
                summary.status !== 'finished' && summary.canInvite && gameId
                  ? {
                      gameId,
                      tokenProvider,
                      onActiveChange: (active) =>
                        setSummaryFromAPI((current) =>
                          current ? { ...current, discordWebhook: active } : current,
                        ),
                    }
                  : undefined
              }
              resolution={
                summary.status !== 'finished' && summary.canInvite
                  ? {
                      disabled: submitting !== null,
                      confirm: true,
                      onResolve: () => submitOrders('resolve'),
                    }
                  : undefined
              }
            />
          )}
        </div>
      </div>
      {!desktop && deadlineBanner && (
        <div className="shrink-0 bg-paper-50 px-3 pb-1.5">{deadlineBanner}</div>
      )}
      <div
        aria-hidden="true"
        data-season-rule={state.season}
        className={`h-[3px] shrink-0 ${SEASON_TINT_BG[state.season]}`}
      />
      <OutOfSyncDialog
        // The spectator projection is not rewritten on every submission, so its
        // revision legitimately trails the game document.
        serverRevision={spectator ? undefined : summary.revision}
        displayedRevision={view?.revision}
        connectionLost={subscription.error !== null}
      />
      <div className="shrink-0 space-y-2 px-3 pt-2 empty:hidden sm:px-4">
        {subscription.error &&
          subscription.error.code !== 'permission-denied' &&
          subscription.error.code !== 'not-member' && (
            <Alert tone="info" role="status">
              {t('online.realtimeError')}
            </Alert>
          )}
        {actionError && <Alert role="alert">{actionError}</Alert>}
        {summary.winner && (
          <Alert tone="info" size="banner" className="text-center font-semibold">
            {t('online.victory')}: {ownerName(summary.winner, state, summary.players)}
          </Alert>
        )}
      </div>
      {gameOver && (
        <GameChronicleDialog
          state={state}
          winner={summary.winner}
          summaryScores={summary.scores}
          cacheKey={`${gameId}:${playerID}`}
          open={chronicleOpen}
          onOpenChange={setChronicleOpen}
          latestReportIndex={reportSummaries.at(-1)?.index ?? null}
          viewer={playerID}
          loadChronicle={(signal) =>
            apiRequest<Chronicle>(
              tokenProvider,
              `/api/games/${encodeURIComponent(gameId ?? '')}/chronicle`,
              { signal },
            )
          }
          territoryName={(id) => map?.territories.find((item) => item.id === id)?.name}
          onShowMap={() => {
            setSelectedId(null)
            setActivePanel(desktop ? 'orders' : 'map')
          }}
          onShowReport={(index) => void loadReport(index)}
        />
      )}

      <MapLinksProvider value={linkState.links}>
        <OrderFormProvider onPickerChange={onPickerChange}>
          <GameLayout
            view={activePanel}
            mapOverlay={detailsOnMap ? renderTerritoryDetails(true) : undefined}
            map={
              <MapViewer
                map={map}
                state={state}
                supply={selectedSupplyLine}
                onSelect={handleTerritorySelect}
                onInspect={openDetails}
                detailsOpen={detailsOpen}
                onPick={pickOnMap}
                selectionOverlay={
                  desktop && selectedTerritory && detailsOpen
                    ? (anchor, size) => (
                        <TerritoryCartouche
                          territoryId={selectedTerritory.id}
                          label={`${selectedTerritory.name} (${selectedTerritory.id})`}
                          anchor={anchor}
                          size={size}
                          onClose={() => handleTerritorySelect(null)}
                          onUseForOrder={fillWithSelection}
                        >
                          {cartoucheDetails}
                        </TerritoryCartouche>
                      )
                    : undefined
                }
                selectedId={selectedId}
                frame={linkState.frame}
                highlighted={linkState.highlighted}
                selectedNoble={linkState.selectedNoble}
                eventMarks={linkState.eventMarks}
                intentions={intentions}
                winterIntentions={winterIntentions}
                troopMarks={troopMarks}
                intentionsColor={intentionsColor}
                {...intentionLayers.forPhase(state.phase)}
                transferLine={transferLine}
                specialOrders={
                  specialDraft.trim() !== '' && playerID
                    ? [{ player: playerID, text: specialDraft }]
                    : []
                }
              />
            }
          >
            <GameDrawer
              activePanel={activePanel}
              onPanelChange={setActivePanel}
              season={state.season}
              chatLabelExtra={
                <ChatUnreadBadge count={chatUnread} unanswered={chatUnanswered} />
              }
              reportLabelExtra={
                report ? (
                  <span className="text-ink-500">
                    ·{' '}
                    {report.header.phase === 'candidacy'
                      ? turnLabel(report.header, t)
                      : calendarTurn(report.header)}
                  </span>
                ) : null
              }
              footer={
                playerID && !viewAsReadOnly ? (
                  <SealOrders
                    state={state}
                    player={playerID}
                    winterDraft={winterDraft}
                    specialDraft={specialDraft}
                    status={serverStatus}
                    hasUnsavedChanges={hasUnsavedChanges}
                    submitting={submitting}
                    error={actionError}
                    locked={deadlinePassed}
                    required={
                      summary.players.find((player) => player.id === playerID)
                        ?.required ?? true
                    }
                    onSketch={() => void submitOrders('sketch')}
                    onSeal={() => void submitOrders('seal')}
                    onBreakSeal={() => void submitOrders('unseal')}
                  />
                ) : null
              }
              panels={{
                orders: (
                  <>
                    {currentSlot &&
                      !currentSlot.nameLocked &&
                      !spectator &&
                      !viewAsHouse &&
                      summary.status !== 'finished' && (
                        <HouseNameForm
                          key={currentSlot.name}
                          currentName={currentSlot.name}
                          onRename={renameHouse}
                        />
                      )}
                    <TreasuryBar
                      state={treasuryState}
                      playerId={playerID}
                      specialDraft={specialDraft}
                    />
                    {playerID ? (
                      <div inert={viewAsReadOnly}>
                        <OrdersPanel
                          regions={map?.regions}
                          mapTerritories={map?.territories}
                          state={state}
                          player={playerID}
                          chainDrafts={chainDrafts}
                          winterDraft={winterDraft}
                          specialDraft={specialDraft}
                          preview={preview}
                          savedWinter={
                            serverStatus === 'pending'
                              ? ''
                              : (serverSubmission?.winter?.lines ?? '')
                          }
                          sheetStatus={serverStatus}
                          ordersBody={ordersBody}
                          previewedBody={previewedBody}
                          draftDiffers={draftDiffers}
                          onChainChange={(noble, text) =>
                            setChainDrafts((current) => ({ ...current, [noble]: text }))
                          }
                          onWinterChange={setWinterDraft}
                          onSpecialChange={setSpecialDraft}
                          onOpenRules={openRules}
                          onRestoreFromServer={restoreFromServer}
                        />
                      </div>
                    ) : spectator ? (
                      <Alert tone="info">{t('online.spectatorReadOnly')}</Alert>
                    ) : (
                      <Alert role="alert">{t('online.accessRevoked')}</Alert>
                    )}
                  </>
                ),
                report: (
                  <ReportPane
                    report={report}
                    map={map}
                    players={state.players}
                    viewerId={playerID ?? undefined}
                    summaries={reportSummaries}
                    loading={reportLoading}
                    error={reportError}
                    onSelectReport={(index) => void loadReport(index)}
                  />
                ),
                realm: (
                  <RealmPanel
                    state={state}
                    territories={map.territories}
                    onOpenLineage={() => setLineageOpen(true)}
                    viewerId={playerID ?? undefined}
                  />
                ),
                chat:
                  firebaseConfigured && user && gameId ? (
                    <ChatPanel
                      gameId={gameId}
                      uid={user.uid}
                      tokenProvider={tokenProvider}
                      state={state}
                      map={map}
                      observer={observerHost}
                      house={observerHost ? null : playerID}
                      actAs={observerHost && viewAsWrite ? playerID : null}
                      visible={activePanel === 'chat'}
                      onUnreadChange={setChatUnread}
                      onUnansweredChange={setChatUnanswered}
                    />
                  ) : undefined,
                rules: (
                  <RulesPanel
                    gameId={gameId}
                    tokenProvider={tokenProvider}
                    targetSection={rulesNavigation?.section}
                    navigationKey={rulesNavigation?.key}
                  />
                ),
              }}
            />
          </GameLayout>
        </OrderFormProvider>
      </MapLinksProvider>
      {simulatedId !== null && simulatorOffered && playerID && (
        <CombatSimulatorDialog
          key={simulatedId}
          open
          onOpenChange={(next) => {
            if (!next) setSimulatedId(null)
          }}
          map={map}
          state={state}
          territoryId={simulatedId}
          known={{
            state,
            chainDrafts,
            submission: serverSubmission,
            player: playerID,
          }}
          request={combatSimulationRequest}
          regions={map.regions}
        />
      )}
    </div>
  )
}
