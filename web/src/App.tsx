import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { IconCrown, IconTrophy } from '@tabler/icons-react'

import { CombatSimulatorDialog } from '@/components/CombatSimulatorDialog'
import { GameLayout } from '@/components/GameLayout'
import { Seal } from '@/components/Seal'
import { GameMenu } from '@/components/GameMenu'
import { MeubleSprite } from '@/components/MapHeraldry'
import { MapViewer } from '@/components/MapViewer'
import { ownTerritoriesFrame } from '@/lib/map-frame'
import { useMapLinkState } from '@/lib/use-map-link-state'
import { useOrderPicker } from '@/lib/use-order-picker'
import { MapLinksProvider } from '@/components/MapLinks'
import { OrderFormProvider } from '@/components/OrderDialog'
import { SelectedTerritoryDetails } from '@/components/SelectedTerritoryDetails'
import { TerritoryCartouche } from '@/components/TerritoryCartouche'
import { OrdersPanel, SealOrders } from '@/components/OrdersPanel'
import { RealmPanel } from '@/components/RealmPanel'
import { TreasuryBar } from '@/components/TreasuryBar'
import { ReportPane, type ReportSummary } from '@/components/ReportPane'
import { GameChronicleDialog } from '@/components/GameChronicleDialog'
import { LineageDialog, lineageDataOf } from '@/components/LineageDialog'
import { Scoreboard } from '@/components/Scoreboard'
import {
  SimulationRejectedError,
  type VictorySimulationRequest,
} from '@/lib/use-victory-simulation'
import { SubmissionDots } from '@/components/SubmissionDots'
import { RulesPanel, type RulesSection } from '@/components/RulesPanel'
import { InfoPage } from '@/components/InfoPage'
import { GameDrawer, drawerPanelOf, type Panel } from '@/components/GameDrawer'
import { useIsDesktop } from '@/lib/use-media-query'
import { buildOrdersBody, type OrdersBody } from '@/lib/orders-body'
import { draftOrdersByNoble } from '@/lib/transfer-preview'
import { useOrdersPreview, type OrdersPreviewRequest } from '@/lib/use-orders-preview'
import {
  calendarTurn,
  internalYear,
  ownerName,
  totalTurns,
  turnLabel,
} from '@/lib/game-progress'
import { ApiError } from '@/lib/api'
import { combatSimulationAvailable } from '@/lib/combat-simulation'
import type { CombatSimulationCall } from '@/lib/use-combat-simulation'
import { useGameIntentions } from '@/lib/use-game-intentions'
import { useDraftedProjection } from '@/lib/use-drafted-projection'
import { useSupplyAndTransfer } from '@/lib/use-supply-and-transfer'
import { SEASON_TINT_BG } from '@/lib/season'
import { useLocalStorageText } from '@/lib/storage'
import { useIntentionLayers } from '@/lib/use-intention-layers'
import { LanguageProvider, useLanguage } from '@/i18n/LanguageContext'
import { firebaseConfigured } from '@/lib/firebase'
import { OnlineApp } from '@/online/OnlineApp'
import type { Language, Translate } from '@/i18n/messages'
import { HeaderPopover } from '@/components/ui/header-popover'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type {
  CombatSimulation,
  Chronicle,
  MapData,
  PlayerId,
  StateData,
  SupplyLine,
  TransferLine,
  VictorySimulation,
  TurnReport,
  OrdersResponse,
  OrdersPreview,
} from '@/types'
import { DEFAULT_PLAYER_COLOR } from '@/lib/map-palette'

type HotseatView = 'game' | 'rules' | 'codex' | 'faq' | 'credits'

/**
 * The hotseat runs on the development games API: the server trusts the
 * `player` query parameter, and HOTSEAT_HOST creates games and forces their
 * resolution.
 */
const HOTSEAT_HOST: PlayerId = 'P1'

function hotseatGamePath(gameId: string): string {
  return `/api/games/${encodeURIComponent(gameId)}`
}

function asPlayer(path: string, player: PlayerId, language?: Language): string {
  const query = new URLSearchParams({ player })
  if (language) query.set('lang', language)
  return `${path}${path.includes('?') ? '&' : '?'}${query.toString()}`
}

function postJSON(path: string, body: unknown): Promise<Response> {
  return fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
}

function ownerLabel(
  owner: PlayerId | null,
  state: StateData | null,
  t: Translate,
): string {
  if (!owner) return t('app.noOwner')
  return state ? ownerName(owner, state) : t('reports.unknownPlayer')
}

async function responseError(response: Response, t: Translate): Promise<string> {
  const payload = (await response.json().catch(() => null)) as {
    message?: string
    errors?: Array<{ line?: number; message?: string }>
  } | null
  const first = payload?.errors?.[0]
  if (first?.line) {
    return t('error.line', {
      line: first.line,
      message: first.message ?? t('error.invalidOrder'),
    })
  }
  return payload?.message ?? t('error.requestFailed', { status: response.status })
}

function AppContent() {
  const { language, t } = useLanguage()
  const desktop = useIsDesktop()
  const [selectedId, setSelectedId] = useState<string | null>(null)
  // Territory the combat simulator is open on.
  const [simulatedId, setSimulatedId] = useState<string | null>(null)
  const [selectedPlayer, setSelectedPlayer] = useState<PlayerId>('P1')
  const [gameId, setGameId] = useLocalStorageText('cb.hotseatGame')
  const [gameReady, setGameReady] = useState(false)
  const [map, setMap] = useState<MapData | null>(null)
  const [state, setState] = useState<StateData | null>(null)
  const requiredPlayers = state?.required ?? []
  const [report, setReport] = useState<TurnReport | null>(null)

  const [chainDrafts, setChainDrafts] = useState<
    Record<PlayerId, Record<string, string>>
  >({})
  const [winterDrafts, setWinterDrafts] = useState<Record<PlayerId, string>>({})
  const [specialDrafts, setSpecialDrafts] = useState<Record<PlayerId, string>>({})
  const [submittedPlayers, setSubmittedPlayers] = useState<PlayerId[]>([])
  // The body each house sealed, to tell sealed orders from edits made since.
  const [sealedBodies, setSealedBodies] = useState<Record<string, string>>({})
  const [loadError, setLoadError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [resolving, setResolving] = useState(false)
  const [creating, setCreating] = useState(false)
  const [playerCount, setPlayerCount] = useState(4)
  const [years, setYears] = useState(10)
  const [seed, setSeed] = useState('')
  const [view, setView] = useState<HotseatView>('game')
  const [activePanel, setActivePanel] = useState<Panel>(desktop ? 'orders' : 'map')
  const [viewedReportTurn, setViewedReportTurn] = useState<number | null>(null)
  const [lineageOpen, setLineageOpen] = useState(false)
  const [chronicleOpen, setChronicleOpen] = useState(false)
  // The game whose chronicle opened by itself: once per page load.
  const chronicleAutoOpenedRef = useRef<string | null>(null)
  const [reportSummaries, setReportSummaries] = useState<ReportSummary[]>([])
  const [rulesNavigation, setRulesNavigation] = useState<{
    section: RulesSection
    key: number
  } | null>(null)
  const intentionLayers = useIntentionLayers()

  useEffect(() => {
    const controller = new AbortController()
    const selectGame = async () => {
      try {
        const response = await fetch(asPlayer('/api/games', HOTSEAT_HOST), {
          signal: controller.signal,
        })
        if (!response.ok) {
          throw new Error(`${t('error.loadGameFailed')} (${response.status})`)
        }
        const games = (await response.json()) as Array<{ id: string }>
        if (controller.signal.aborted) return
        if (!games.some((game) => game.id === gameId)) {
          const fallback = games[0]?.id ?? null
          if (fallback === null) {
            throw new Error(t('error.loadGameFailed'))
          }
          setGameId(fallback)
        }
        setGameReady(true)
      } catch (error) {
        if (!controller.signal.aborted) {
          setLoadError(error instanceof Error ? error.message : t('error.loadGameFailed'))
        }
      }
    }
    void selectGame()
    return () => controller.abort()
    // The remembered game is only validated once, when the hotseat opens.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [t])

  useEffect(() => {
    if (!gameReady || !gameId) return
    const controller = new AbortController()
    const loadMap = async () => {
      try {
        const mapResponse = await fetch(
          asPlayer(`${hotseatGamePath(gameId)}/map`, HOTSEAT_HOST),
          { signal: controller.signal },
        )
        if (!mapResponse.ok) {
          throw new Error(`${t('error.loadGameFailed')} (${mapResponse.status})`)
        }
        const mapData = (await mapResponse.json()) as MapData
        if (!controller.signal.aborted) {
          setMap(mapData)
        }
      } catch (error) {
        if (!controller.signal.aborted) {
          setLoadError(error instanceof Error ? error.message : t('error.loadGameFailed'))
        }
      }
    }
    void loadMap()
    return () => controller.abort()
  }, [gameId, gameReady, t])

  useEffect(() => {
    if (!gameReady || !gameId) return
    const controller = new AbortController()
    const loadPrivateState = async () => {
      try {
        const response = await fetch(
          asPlayer(`${hotseatGamePath(gameId)}/state`, selectedPlayer),
          { signal: controller.signal },
        )
        if (!response.ok) {
          throw new Error(`${t('error.loadGameFailed')} (${response.status})`)
        }
        const stateData = (await response.json()) as StateData
        if (!controller.signal.aborted) {
          setState(stateData)
        }
      } catch (error) {
        if (!controller.signal.aborted) {
          setLoadError(error instanceof Error ? error.message : t('error.loadGameFailed'))
        }
      }
    }
    setReport(null)
    void loadPrivateState()
    return () => controller.abort()
  }, [gameId, gameReady, selectedPlayer, t])

  useEffect(() => {
    if (state && !state.players.some((player) => player.id === selectedPlayer)) {
      setSelectedPlayer(state.players[0]?.id ?? 'P1')
    }
  }, [selectedPlayer, state])

  const finished = state?.finished === true
  useEffect(() => {
    if (!gameId || !finished || chronicleAutoOpenedRef.current === gameId) return
    chronicleAutoOpenedRef.current = gameId
    setChronicleOpen(true)
  }, [gameId, finished])

  // The turn reports of the game, for the history picker and the chronicle.
  const turnForReports = state?.turn
  useEffect(() => {
    if (!gameReady || !gameId || turnForReports === undefined) return
    const controller = new AbortController()
    void fetch(asPlayer(`${hotseatGamePath(gameId)}/reports`, selectedPlayer), {
      signal: controller.signal,
    })
      .then((response) => (response.ok ? response.json() : []))
      .then((summaries: unknown) => {
        if (!controller.signal.aborted) setReportSummaries(summaries as ReportSummary[])
      })
      .catch(() => undefined)
    return () => controller.abort()
  }, [gameId, gameReady, selectedPlayer, turnForReports, finished])

  const loadReport = async (index: number) => {
    if (!gameId) return
    try {
      const response = await fetch(
        asPlayer(`${hotseatGamePath(gameId)}/reports/${index}`, selectedPlayer, language),
      )
      if (!response.ok) throw new Error(await responseError(response, t))
      setReport((await response.json()) as TurnReport)
      setActivePanel('report')
    } catch (error) {
      setActionError(error instanceof Error ? error.message : t('error.loadGameFailed'))
    }
  }

  useEffect(() => {
    if (activePanel === 'report' && report) {
      setViewedReportTurn(report.header.turn)
    }
  }, [activePanel, report])

  const selectedTerritory = map?.territories.find(
    (territory) => territory.id === selectedId,
  )
  const selectedState = state?.territories.find(
    (territory) => territory.id === selectedId,
  )
  const selectedRegion = map?.regions?.find((region) =>
    region.territories.includes(selectedId ?? ''),
  )

  const simulationRequest = useMemo<VictorySimulationRequest | null>(() => {
    if (!gameId) return null
    const path = asPlayer(`${hotseatGamePath(gameId)}/victory/simulate`, selectedPlayer)
    return async (actions, signal) => {
      const response = await fetch(path, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ actions }),
        signal,
      })
      if (response.status === 422) {
        const payload = (await response.json().catch(() => null)) as {
          message?: string
        } | null
        throw new SimulationRejectedError(payload?.message ?? 'rejected')
      }
      if (!response.ok) throw new Error(`simulation failed (${response.status})`)
      return (await response.json()) as VictorySimulation
    }
  }, [gameId, selectedPlayer])

  const combatSimulationRequest = useMemo<CombatSimulationCall | null>(() => {
    if (!gameId) return null
    const path = asPlayer(
      `${hotseatGamePath(gameId)}/combat/simulate`,
      selectedPlayer,
      language,
    )
    return async (body, signal) => {
      const response = await fetch(path, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
        signal,
      })
      const payload = (await response.json().catch(() => null)) as {
        error?: string
        code?: string
        message?: string
      } | null
      if (!response.ok) {
        throw new ApiError(
          response.status,
          payload?.error ?? payload?.code ?? 'request_failed',
          payload?.message ?? `request failed (${response.status})`,
          payload,
        )
      }
      return payload as unknown as CombatSimulation
    }
  }, [gameId, selectedPlayer, language])

  const supplyFetcher = useCallback(
    async <T,>(path: string, signal: AbortSignal): Promise<T> => {
      const response = await fetch(asPlayer(path, selectedPlayer), { signal })
      if (!response.ok) {
        throw new Error(t('error.requestFailed', { status: response.status }))
      }
      const payload = (await response.json()) as T
      if (path.includes('target=')) {
        const transfer = payload as unknown as TransferLine
        if (
          transfer.kind !== 'transfer' ||
          !Array.isArray(transfer.path) ||
          !Array.isArray(transfer.reachableTerritories)
        ) {
          throw new Error('Invalid transfer response')
        }
      } else if (!path.includes('/projection?')) {
        const supply = payload as unknown as SupplyLine
        if (!Array.isArray(supply.reachable)) {
          throw new Error('Invalid supply response')
        }
      }
      return payload
    },
    [selectedPlayer, t],
  )

  const ordersBody = useMemo(
    () =>
      state
        ? buildOrdersBody(state, selectedPlayer, {
            chainDrafts: chainDrafts[selectedPlayer] ?? {},
            winterDraft: winterDrafts[selectedPlayer] ?? '',
            specialDraft: specialDrafts[selectedPlayer] ?? '',
          })
        : null,
    [chainDrafts, selectedPlayer, specialDrafts, state, winterDrafts],
  )
  const previewRequest = useMemo<OrdersPreviewRequest | null>(() => {
    if (!gameId) return null
    const path = asPlayer(
      `${hotseatGamePath(gameId)}/orders/preview`,
      selectedPlayer,
      language,
    )
    return async (body, signal) => {
      const response = await fetch(path, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
        signal,
      })
      if (!response.ok)
        throw new Error(t('error.requestFailed', { status: response.status }))
      return (await response.json()) as OrdersPreview
    }
  }, [gameId, language, selectedPlayer, t])
  const { preview, body: previewedBody } = useOrdersPreview(
    ordersBody,
    previewRequest,
    { previewEmpty: state?.phase === 'winter' },
  )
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
    ownerId: selectedPlayer,
    specialDraft: specialDrafts[selectedPlayer] ?? '',
    basePath: gameId ? hotseatGamePath(gameId) : '/api',
    fetcher: supplyFetcher,
    networkErrorMessage: t('error.requestFailed', { status: 500 }),
  })
  const treasuryState = useDraftedProjection({
    state,
    playerId: selectedPlayer,
    specialDraft: specialDrafts[selectedPlayer] ?? '',
    basePath: gameId ? hotseatGamePath(gameId) : '/api',
    fetcher: supplyFetcher,
  })
  const supplySourceTerritory = sourceTerritoryId
    ? (map?.territories.find((territory) => territory.id === sourceTerritoryId) ?? null)
    : null

  const ownOrdersSealed = useMemo(
    () =>
      submittedPlayers.includes(selectedPlayer) &&
      sealedBodies[selectedPlayer] === JSON.stringify(ordersBody),
    [ordersBody, sealedBodies, selectedPlayer, submittedPlayers],
  )
  // The winter sheet sealed for the viewed house: what the balance does not
  // count as a draft. Nothing is saved before the seal.
  const sealedWinter = useMemo(() => {
    const sealed = sealedBodies[selectedPlayer]
    if (!submittedPlayers.includes(selectedPlayer) || !sealed) return ''
    return ((JSON.parse(sealed) as OrdersBody).winter ?? [])
      .map((entry) => entry.lines)
      .join('\n')
  }, [sealedBodies, selectedPlayer, submittedPlayers])
  const { intentions, winterIntentions, intentionsColor, troopMarks } = useGameIntentions(
    {
      state,
      map,
      playerID: selectedPlayer,
      preview,
      winterText: ordersBody?.winter[0]?.lines ?? '',
      spectator: false,
      // Orders sealed and not edited since are validated, not a sketch.
      ownOrdersSealed,
      specialDraft: specialDrafts[selectedPlayer] ?? '',
    },
  )
  /**
   * Card intentions are private: only the drafting player's own map shows
   * them, so the hotseat view exposes the selected player's draft only.
   */
  const specialOrders = useMemo(() => {
    const text = specialDrafts[selectedPlayer] ?? ''
    return text.trim() !== '' ? [{ player: selectedPlayer, text }] : []
  }, [specialDrafts, selectedPlayer])

  const updateChainDraft = (noble: string, text: string) => {
    setChainDrafts((drafts) => ({
      ...drafts,
      [selectedPlayer]: { ...(drafts[selectedPlayer] ?? {}), [noble]: text },
    }))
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
  // The territory whose detail card is open: asked for by a double click or a
  // long press, and only while it stays the selected one.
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
    desktop || !state
      ? undefined
      : ownTerritoriesFrame(state, selectedPlayer, `${gameId}:${selectedPlayer}`)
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
  // On the phone map view the details show in a card over the map instead.
  const detailsOpen = Boolean(selectedTerritory) && detailsId === selectedTerritory?.id
  const detailsOnMap = !desktop && activePanel === 'map' && detailsOpen

  const updateWinterDraft = (text: string) => {
    setWinterDrafts((drafts) => ({ ...drafts, [selectedPlayer]: text }))
  }

  const updateSpecialDraft = (text: string) => {
    setSpecialDrafts((drafts) => ({ ...drafts, [selectedPlayer]: text }))
  }

  const openRules = (section: RulesSection) => {
    setRulesNavigation((current) => ({
      section,
      key: (current?.key ?? 0) + 1,
    }))
    setActivePanel('rules')
  }

  const renderMap = () => {
    if (loadError) {
      return (
        <div
          role="alert"
          className="flex h-full items-center justify-center px-6 text-center"
        >
          <p className="font-display text-lg text-brass-700">
            {t('app.mapLoadFailed', { message: loadError })}
          </p>
        </div>
      )
    }
    if (map && state) {
      return (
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
          specialOrders={specialOrders}
        />
      )
    }
    return (
      <div className="flex h-full items-center justify-center px-6 text-center">
        <p className="font-display text-lg italic text-ink-500">{t('app.mapLoading')}</p>
      </div>
    )
  }

  /**
   * Reloads the selected player's state and latest report after a forced
   * resolution, which the server answers from the host's point of view.
   */
  const reloadForSelectedPlayer = async (currentGameId: string) => {
    const base = hotseatGamePath(currentGameId)
    const [stateResponse, reportsResponse] = await Promise.all([
      fetch(asPlayer(`${base}/state`, selectedPlayer)),
      fetch(asPlayer(`${base}/reports`, selectedPlayer)),
    ])
    if (!stateResponse.ok) throw new Error(await responseError(stateResponse, t))
    if (!reportsResponse.ok) throw new Error(await responseError(reportsResponse, t))
    const nextState = (await stateResponse.json()) as StateData
    const reports = (await reportsResponse.json()) as Array<{ index: number }>
    const latest = reports.at(-1)
    let nextReport: TurnReport | null = null
    if (latest) {
      const reportResponse = await fetch(
        asPlayer(`${base}/reports/${latest.index}`, selectedPlayer, language),
      )
      if (!reportResponse.ok) throw new Error(await responseError(reportResponse, t))
      nextReport = (await reportResponse.json()) as TurnReport
    }
    return { state: nextState, report: nextReport }
  }

  const submitOrders = async (force = false) => {
    if (!state || !gameId) return
    setResolving(true)
    setActionError(null)
    const base = hotseatGamePath(gameId)
    try {
      const body = buildOrdersBody(state, selectedPlayer, {
        chainDrafts: chainDrafts[selectedPlayer] ?? {},
        winterDraft: winterDrafts[selectedPlayer] ?? '',
        specialDraft: specialDrafts[selectedPlayer] ?? '',
      })
      const response = await postJSON(
        asPlayer(`${base}/orders`, selectedPlayer, language),
        body,
      )
      if (!response.ok) throw new Error(await responseError(response, t))
      setSealedBodies((sealed) => ({ ...sealed, [selectedPlayer]: JSON.stringify(body) }))
      let payload = (await response.json()) as OrdersResponse
      let resolvedReport = payload.report ?? null
      if (force && payload.status === 'pending') {
        const forced = await postJSON(
          asPlayer(`${base}/resolve`, HOTSEAT_HOST, language),
          {},
        )
        if (!forced.ok) throw new Error(await responseError(forced, t))
        payload = (await forced.json()) as OrdersResponse
        const reloaded = await reloadForSelectedPlayer(gameId)
        payload = { ...payload, state: reloaded.state }
        resolvedReport = reloaded.report
      }
      setState({ ...payload.state, required: payload.required })
      setSubmittedPlayers(payload.submitted)
      if (payload.status === 'resolved' && resolvedReport) {
        setReport(resolvedReport)
        setActivePanel('report')
        setChainDrafts({})
        setWinterDrafts({})
        setSpecialDrafts({})
        setSubmittedPlayers([])
        setSealedBodies({})
      }
    } catch (error) {
      setActionError(error instanceof Error ? error.message : t('error.resolutionFailed'))
    } finally {
      setResolving(false)
    }
  }

  const startNewGame = async () => {
    if (!state) return
    setCreating(true)
    setCreateError(null)
    try {
      const response = await postJSON(asPlayer('/api/games', HOTSEAT_HOST, language), {
        name: 'Hotseat',
        seed: seed.trim(),
        players: playerCount,
        years,
      })
      if (!response.ok) throw new Error(await responseError(response, t))
      const created = (await response.json()) as { id: string }
      setMap(null)
      setState(null)
      setGameId(created.id)
      setReport(null)
      setChainDrafts({})
      setWinterDrafts({})
      setSpecialDrafts({})
      setSubmittedPlayers([])
      setSealedBodies({})
      setSelectedId(null)
      setSelectedPlayer(HOTSEAT_HOST)
      setView('game')
      setActivePanel(desktop ? 'orders' : 'map')
    } catch (error) {
      setCreateError(
        error instanceof Error ? error.message : t('error.gameCreationFailed'),
      )
    } finally {
      setCreating(false)
    }
  }

  // The simulator is for the house in play, in a regular season.
  const simulatorOffered =
    combatSimulationRequest !== null &&
    combatSimulationAvailable(state, {
      gameOver: false,
      player: selectedPlayer,
      spectator: false,
    })
  // The desktop cartouche carries its own close cross in its grip bar.
  const renderTerritoryDetails = (closable: boolean) => (
    <SelectedTerritoryDetails
      state={state}
      selectedTerritory={selectedTerritory}
      selectedState={selectedState}
      mapTerritories={map?.territories ?? []}
      selectedRegion={selectedRegion}
      selectedSupplyLine={selectedSupplyLine}
      sourceTerritory={supplySourceTerritory}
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

  const playerPicker = (
    <div className="flex items-center gap-1.5">
      <span
        role="img"
        className="size-3 shrink-0 rounded-full border border-ink-900/30 shadow-inner"
        style={{
          backgroundColor:
            state?.players.find((player) => player.id === selectedPlayer)?.color ??
            DEFAULT_PLAYER_COLOR,
        }}
        aria-label={t('app.colorOf', {
          player: ownerLabel(selectedPlayer, state, t),
        })}
      />
      <label htmlFor="player-view" className="sr-only">
        {t('app.activePlayer')}
      </label>
      <Select value={selectedPlayer} onValueChange={setSelectedPlayer}>
        <SelectTrigger
          id="player-view"
          className="h-8 w-28 border-line bg-paper-50 text-ink-900 sm:w-40"
        >
          <SelectValue placeholder={t('app.choosePlayer')} />
        </SelectTrigger>
        <SelectContent>
          {state?.players.map((player) => (
            <SelectItem key={player.id} value={player.id}>
              {ownerName(player.id, state)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )

  const hotseatNav = (['game', 'rules', 'codex', 'faq', 'credits'] as const).map((nextView) => (
    <button
      key={nextView}
      type="button"
      aria-current={view === nextView ? 'page' : undefined}
      className={`rounded-md px-2 py-1 text-sm font-semibold transition ${view === nextView ? 'bg-paper-100 text-brass-700' : 'text-ink-500 hover:bg-paper-100 hover:text-ink-900'}`}
      onClick={() => setView(nextView)}
    >
      {t(`nav.${nextView}`)}
    </button>
  ))

  return (
    <div
      lang={language}
      className={`flex flex-col bg-paper-200 text-ink-900 ${
        view === 'game' ? 'h-dvh overflow-hidden' : 'min-h-screen'
      }`}
    >
      <MeubleSprite />
      <header className="z-30 shrink-0 bg-paper-50">
        <div
          className={`flex items-center gap-2 px-3 sm:gap-3 sm:px-4 ${desktop ? 'h-12' : 'h-14'}`}
        >
          <div className="flex shrink-0 items-center gap-2">
            <Seal className="size-8" />
            <h1 className="hidden font-display text-base font-semibold tracking-tight lg:block">
              Crown &amp; Borough
            </h1>
          </div>
          <p
            data-game-progress
            className="min-w-0 truncate text-sm font-semibold text-ink-900"
          >
            {state
              ? t(desktop ? 'app.progress' : 'app.progressShort', {
                  season: turnLabel(state, t),
                  year: 1000 + internalYear(state),
                  turn: calendarTurn(state),
                  total: totalTurns(state),
                })
              : t('app.loading')}
          </p>

          <div className="ml-auto flex shrink-0 items-center gap-2">
            {state && (
              <>
                <HeaderPopover
                  label={t('app.scores')}
                  icon={<IconTrophy aria-hidden="true" className="size-4" />}
                  hint={String(
                    Math.max(
                      0,
                      ...Object.values(state.scores ?? {}).map(
                        (score) => score.total ?? 0,
                      ),
                    ),
                  )}
                >
                  <Scoreboard
                    players={state.players}
                    scores={state.scores}
                    victory={state.victory}
                    finished={state.finished}
                    winners={state.winners}
                    minorWinner={state.minorWinner}
                    activePlayer={selectedPlayer}
                  />
                </HeaderPopover>
                {/* On phones the lineage opens from the Realm tab only. */}
                <span className={desktop ? 'contents' : 'hidden'}>
                  <LineageDialog
                    open={lineageOpen}
                    onOpenChange={setLineageOpen}
                    players={state.players}
                    {...lineageDataOf(state)}
                    defaultFocus={selectedPlayer}
                    scores={state.scores}
                    victory={state.victory}
                    simulationRequest={simulationRequest}
                    simulationKey={`${state.turn}-${state.season}`}
                  />
                </span>
              </>
            )}
            {desktop && (
              <SubmissionDots
                players={(state?.players ?? []).map((player) => ({
                  id: player.id,
                  name: player.name || player.id,
                  color: player.color,
                  submitted: submittedPlayers.includes(player.id),
                  required: requiredPlayers.includes(player.id),
                  isYou: player.id === selectedPlayer,
                }))}
              />
            )}
            {desktop && playerPicker}
            {desktop && (
              <nav aria-label={t('nav.primary')} className="flex items-center gap-1">
                {hotseatNav}
              </nav>
            )}
            <GameMenu
              language
              compact={
                <>
                  <nav aria-label={t('nav.primary')} className="flex gap-1">
                    {hotseatNav}
                  </nav>
                  {playerPicker}
                </>
              }
              resolution={{
                disabled: resolving || !state,
                onResolve: () => submitOrders(true),
              }}
              creation={{
                playerCount,
                years,
                seed,
                creating,
                error: createError,
                canCreate: Boolean(state) && seed.trim() !== '',
                onPlayerCountChange: setPlayerCount,
                onYearsChange: setYears,
                onSeedChange: setSeed,
                onCreate: startNewGame,
              }}
            />
          </div>
        </div>
        {state ? (
          <div
            aria-hidden="true"
            data-season-rule={state.season}
            className={`h-[3px] ${SEASON_TINT_BG[state.season]}`}
          />
        ) : (
          <div aria-hidden="true" className="h-px bg-line" />
        )}
      </header>

      {view === 'game' && state?.finished && (
        <div className="flex shrink-0 items-center justify-center gap-3 border-b border-brass-700/50 bg-brass-300/30 px-4 py-1.5 text-center text-sm font-semibold text-brass-700">
          <span>
            {state.winner
              ? `${t('online.victory')}: ${ownerLabel(state.winner, state, t)}`
              : t('app.finished')}
          </span>
          <button
            type="button"
            onClick={() => setChronicleOpen(true)}
            className="inline-flex items-center gap-1 rounded-md border border-brass-700/50 bg-paper-50 px-2 py-0.5 text-xs hover:bg-paper-100"
          >
            <IconCrown aria-hidden="true" className="size-3.5" />
            {t('chronicle.open')}
          </button>
        </div>
      )}
      {state?.finished && (
        <GameChronicleDialog
          state={state}
          winner={state.winner}
          cacheKey={`${gameId}:${selectedPlayer}`}
          open={chronicleOpen}
          onOpenChange={setChronicleOpen}
          latestReportIndex={reportSummaries.at(-1)?.index ?? null}
          viewer={selectedPlayer}
          loadChronicle={async (signal) => {
            const response = await fetch(
              asPlayer(`${hotseatGamePath(gameId ?? '')}/chronicle`, selectedPlayer),
              { signal },
            )
            if (!response.ok) throw new Error(`chronicle ${response.status}`)
            return (await response.json()) as Chronicle
          }}
          territoryName={(id) => map?.territories.find((item) => item.id === id)?.name}
          onShowMap={() => {
            setSelectedId(null)
            setActivePanel(desktop ? 'orders' : 'map')
          }}
          onShowReport={(index) => void loadReport(index)}
        />
      )}

      {view === 'game' ? (
        <main className="flex min-h-0 w-full flex-1 flex-col">
          <MapLinksProvider value={linkState.links}>
            <OrderFormProvider onPickerChange={onPickerChange}>
              <GameLayout
                map={renderMap()}
                view={activePanel}
                mapOverlay={detailsOnMap ? renderTerritoryDetails(true) : undefined}
              >
                <GameDrawer
                  activePanel={activePanel}
                  onPanelChange={setActivePanel}
                  season={state?.season}
                  reportLabelExtra={
                    report && viewedReportTurn !== report.header.turn ? (
                      <span className="rounded-full bg-paper-50 px-1.5 py-0.5 text-2xs text-brass-700">
                        {t('app.reportNew')}
                      </span>
                    ) : null
                  }
                  footer={
                    state ? (
                      <SealOrders
                        state={state}
                        player={selectedPlayer}
                        winterDraft={winterDrafts[selectedPlayer] ?? ''}
                        specialDraft={specialDrafts[selectedPlayer] ?? ''}
                        status={
                          submittedPlayers.includes(selectedPlayer)
                            ? 'submitted'
                            : 'pending'
                        }
                        submitting={resolving ? 'seal' : null}
                        error={actionError}
                        required={
                          requiredPlayers.length === 0 ||
                          requiredPlayers.includes(selectedPlayer)
                        }
                        onSeal={() => void submitOrders()}
                      />
                    ) : null
                  }
                  panels={{
                    orders: (
                      <>
                        <TreasuryBar
                          state={treasuryState}
                          playerId={selectedPlayer}
                          specialDraft={specialDrafts[selectedPlayer]}
                        />
                        {state && (
                          <OrdersPanel
                            regions={map?.regions}
                            mapTerritories={map?.territories}
                            state={state}
                            player={selectedPlayer}
                            chainDrafts={chainDrafts[selectedPlayer] ?? {}}
                            winterDraft={winterDrafts[selectedPlayer] ?? ''}
                            preview={preview}
                            savedWinter={sealedWinter}
                            sheetStatus={
                              submittedPlayers.includes(selectedPlayer)
                                ? 'submitted'
                                : 'pending'
                            }
                            ordersBody={ordersBody}
                            previewedBody={previewedBody}
                            specialDraft={specialDrafts[selectedPlayer] ?? ''}
                            onChainChange={updateChainDraft}
                            onWinterChange={updateWinterDraft}
                            onSpecialChange={updateSpecialDraft}
                            onOpenRules={openRules}
                          />
                        )}
                      </>
                    ),
                    report: (
                      <ReportPane
                        report={report}
                        map={map}
                        players={state?.players ?? []}
                        viewerId={selectedPlayer}
                        summaries={reportSummaries}
                        onSelectReport={(index) => void loadReport(index)}
                      />
                    ),
                    realm: state ? (
                      <RealmPanel
                        state={state}
                        territories={map?.territories}
                        onOpenLineage={() => setLineageOpen(true)}
                        viewerId={selectedPlayer}
                      />
                    ) : null,
                    rules: (
                      <RulesPanel
                        targetSection={rulesNavigation?.section}
                        navigationKey={rulesNavigation?.key}
                      />
                    ),
                  }}
                />
              </GameLayout>
            </OrderFormProvider>
          </MapLinksProvider>
        </main>
      ) : (
        <main className="mx-auto w-full max-w-[1200px] flex-1 p-4 sm:p-6">
          <InfoPage kind={view} />
        </main>
      )}
      {simulatedId !== null && simulatorOffered && state && map && (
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
            chainDrafts: chainDrafts[selectedPlayer] ?? {},
            submission: null,
            player: selectedPlayer,
          }}
          request={combatSimulationRequest}
          regions={map.regions}
        />
      )}
    </div>
  )
}

function App({ initialLanguage }: { initialLanguage?: Language }) {
  return (
    <LanguageProvider initialLanguage={initialLanguage}>
      {firebaseConfigured ? <OnlineApp /> : <AppContent />}
    </LanguageProvider>
  )
}

export default App
