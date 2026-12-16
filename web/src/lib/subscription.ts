import {
  collection,
  doc,
  onSnapshot,
  orderBy,
  query,
  where,
  type DocumentData,
  type FirestoreError,
} from 'firebase/firestore'
import { useEffect, useRef, useState } from 'react'

import { getFirebaseServices } from '@/lib/firebase'
import {
  CHARGE_CHOICES,
  COLOUR_CHOICES,
  DEFAULT_HAND_LIMIT,
  MEUBLE_CHOICES,
  TINCTURES,
} from '@/types'
import type {
  ArmsPreferences,
  Charge,
  GameLobby,
  GameRhythm,
  GameSlot,
  GameSummary,
  GameViewDocument,
  Meuble,
  Metal,
  OrdersStatus,
  ScoreBreakdown,
  Season,
  StateData,
  Tincture,
  TurnPhase,
} from '@/types'
import { DEFAULT_PLAYER_COLOR } from '@/lib/map-palette'

export interface SubscriptionError {
  code: string
  message: string
}

export interface GameSubscriptionState {
  summary: GameSummary | null
  view: GameViewDocument | null
  loading: boolean
  error: SubscriptionError | null
}

export interface GameListSubscriptionState {
  games: GameSummary[]
  enabled: boolean
  loading: boolean
  error: SubscriptionError | null
}

function timestampToISO(value: unknown): string | undefined {
  if (typeof value === 'string') return value
  if (value instanceof Date) return value.toISOString()
  if (typeof value === 'object' && value !== null) {
    const timestamp = value as { toDate?: () => Date; seconds?: number }
    if (timestamp.toDate) return timestamp.toDate().toISOString()
    if (typeof timestamp.seconds === 'number') {
      return new Date(timestamp.seconds * 1000).toISOString()
    }
  }
  return undefined
}

function stringValue(value: unknown, fallback = ''): string {
  return typeof value === 'string' ? value : fallback
}

function numberValue(value: unknown, fallback = 0): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : fallback
}

function scoreBreakdown(value: unknown): ScoreBreakdown {
  const source =
    typeof value === 'object' && value !== null ? (value as DocumentData) : {}
  return {
    titles: numberValue(source.titles),
    total: numberValue(source.total),
  }
}

function scoresFromData(value: unknown): Record<string, ScoreBreakdown> {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) return {}
  const scores: Record<string, ScoreBreakdown> = {}
  for (const [playerID, score] of Object.entries(value)) {
    scores[playerID] = scoreBreakdown(score)
  }
  return scores
}

function seasonValue(value: unknown): Season {
  return value === 'spring' ||
    value === 'summer' ||
    value === 'autumn' ||
    value === 'winter'
    ? value
    : 'spring'
}

function isTurnPhase(value: unknown): value is TurnPhase {
  return value === 'regular' || value === 'candidacy' || value === 'winter'
}

function slotsFromData(data: DocumentData, currentUID?: string): GameSlot[] {
  const submittedUIDs = new Set(
    Array.isArray(data.submittedUids)
      ? data.submittedUids.filter((value): value is string => typeof value === 'string')
      : [],
  )
  const draftUIDs = new Set(
    Array.isArray(data.draftUids)
      ? data.draftUids.filter((value): value is string => typeof value === 'string')
      : [],
  )
  const submittedPlayerIDs = new Set(
    Array.isArray(data.submitted)
      ? data.submitted.filter((value): value is string => typeof value === 'string')
      : [],
  )
  // requiredUids is absent on documents written before this field existed;
  // treat that as "required" (the prior, safe default) rather than hiding a
  // player who may genuinely still be awaited.
  const requiredUIDs = Array.isArray(data.requiredUids)
    ? new Set(
        data.requiredUids.filter((value): value is string => typeof value === 'string'),
      )
    : null
  if (!Array.isArray(data.players)) return []

  return data.players.flatMap((value): GameSlot[] => {
    if (typeof value !== 'object' || value === null) return []
    const player = value as DocumentData
    const id = stringValue(player.id)
    if (!id) return []
    const actorId = stringValue(player.actorId) || undefined
    const currentActorId = actorId && actorId === currentUID ? actorId : undefined
    const submitted =
      player.submitted === true ||
      submittedUIDs.has(actorId ?? '') ||
      submittedPlayerIDs.has(id)
    const ordersStatus: OrdersStatus = submitted
      ? 'submitted'
      : player.ordersStatus === 'draft' || draftUIDs.has(actorId ?? '')
        ? 'draft'
        : 'pending'
    return [
      {
        id,
        name: stringValue(player.name, id),
        color: stringValue(player.color, DEFAULT_PLAYER_COLOR),
        actorId: currentActorId,
        submitted,
        ordersStatus,
        ...(player.nameLocked === true ? { nameLocked: true } : {}),
        ...(stringValue(player.accountName)
          ? { accountName: stringValue(player.accountName) }
          : {}),
        required:
          typeof player.required === 'boolean'
            ? player.required
            : (requiredUIDs?.has(actorId ?? '') ?? true),
      },
    ]
  })
}

/** The rhythm of a game document or REST view; undefined when absent or unreadable. */
export function rhythmFromData(value: unknown): GameRhythm | undefined {
  if (typeof value !== 'object' || value === null) return undefined
  const source = value as DocumentData
  if (source.mode === 'sliding' && typeof source.maxHours === 'number') {
    return { mode: 'sliding', maxHours: source.maxHours }
  }
  if (source.mode === 'daily') {
    return {
      mode: 'daily',
      everyDays: numberValue(source.everyDays, 1),
      timeOfDay: stringValue(source.timeOfDay),
      timezone: stringValue(source.timezone),
    }
  }
  return undefined
}

function armsPreferencesFromData(value: unknown): ArmsPreferences {
  const source = (
    typeof value === 'object' && value !== null ? value : {}
  ) as DocumentData
  // Known ids only, each once, and none already taken by an earlier list.
  const list = <T extends string>(
    entry: unknown,
    allowed: readonly string[],
    taken: readonly string[] = [],
  ): T[] =>
    Array.isArray(entry)
      ? entry.filter(
          (item, index): item is T =>
            typeof item === 'string' &&
            allowed.includes(item) &&
            !taken.includes(item) &&
            entry.indexOf(item) === index,
        )
      : []
  const single = <T extends string>(
    entry: unknown,
    allowed: readonly string[],
  ): T | '' => (typeof entry === 'string' && allowed.includes(entry) ? (entry as T) : '')
  const tinctures = list<Tincture>(source.tinctures, TINCTURES)
  const charges = list<Charge | 'none'>(source.charges, CHARGE_CHOICES)
  return {
    tinctures,
    tincturesLast: list<Tincture>(source.tincturesLast, TINCTURES, tinctures),
    charges,
    chargesLast: list<Charge | 'none'>(source.chargesLast, CHARGE_CHOICES, charges),
    chargeColor: single<Metal | Tincture>(source.chargeColor, COLOUR_CHOICES),
    meuble: single<Meuble | 'none'>(source.meuble, MEUBLE_CHOICES),
    meubleColor: single<Metal | Tincture>(source.meubleColor, COLOUR_CHOICES),
  }
}

function lobbyFromData(value: unknown): GameLobby | undefined {
  if (typeof value !== 'object' || value === null) return undefined
  const lobby = value as DocumentData
  if (!Array.isArray(lobby.seedCandidates)) return undefined
  return {
    seedCandidates: lobby.seedCandidates.flatMap((candidate: unknown) => {
      const entry = candidate as DocumentData | null
      return entry && typeof entry.index === 'number' && typeof entry.seed === 'string'
        ? [{ index: entry.index, seed: entry.seed }]
        : []
    }),
    seedRanking: Array.isArray(lobby.seedRanking)
      ? lobby.seedRanking.filter(
          (index: unknown): index is number => typeof index === 'number',
        )
      : [],
    houseName: stringValue(lobby.houseName),
    armsPreferences: armsPreferencesFromData(lobby.armsPreferences),
    awaitingCreator: lobby.awaitingCreator === true,
  }
}

export function normalizeGameSummary(
  data: DocumentData,
  fallbackID = '',
  currentUID?: string,
): GameSummary {
  const updatedAt = timestampToISO(data.updatedAt)
  const winner = stringValue(data.winner ?? data.winnerUid) || null
  const status = data.status === 'finished' ? 'finished' : 'playing'
  const currentPlayer =
    stringValue(data.currentPlayer) ||
    (Array.isArray(data.players)
      ? stringValue(
          data.players.find(
            (player: unknown) =>
              typeof player === 'object' &&
              player !== null &&
              (player as DocumentData).actorId === currentUID,
          )?.id,
        )
      : '')
  const players = slotsFromData(data, currentUID)
  const incognito = data.incognito === true
  const seated =
    typeof data.seated === 'number'
      ? data.seated
      : Array.isArray(data.players)
        ? data.players.filter((player: unknown) => {
            const actor = stringValue((player as DocumentData | null)?.actorId)
            return actor !== '' && !actor.startsWith('slot:')
          }).length
        : 0
  // The game has a board unless its lobby is open (`phase` on the Firestore
  // document, `started` in the REST views).
  const started: boolean | undefined =
    typeof data.started === 'boolean'
      ? data.started
      : data.phase === 'lobby'
        ? false
        : data.phase === 'started'
          ? true
          : undefined
  const lobby = lobbyFromData(data.lobby)
  const canInvite = data.canInvite === true || stringValue(data.ownerUid) === currentUID
  const inviteAvailable =
    typeof data.inviteAvailable === 'boolean' ? data.inviteAvailable : undefined
  const rhythm = rhythmFromData(data.rhythm)
  // REST views carry `turnDeadline`, the Firestore document `deadlineAt`.
  const turnDeadline = timestampToISO(data.turnDeadline ?? data.deadlineAt)
  const discordWebhook =
    typeof data.discordWebhook === 'boolean' ? data.discordWebhook : undefined
  return {
    id: stringValue(data.id, fallbackID),
    name: stringValue(data.name, 'Crown & Borough'),
    seed: stringValue(data.seed),
    status,
    winner,
    ...(currentPlayer ? { currentPlayer } : {}),
    ...(canInvite ? { canInvite } : {}),
    ...(inviteAvailable !== undefined ? { inviteAvailable } : {}),
    ...(discordWebhook !== undefined ? { discordWebhook } : {}),
    ...(data.spectator === true || stringValue(data.spectatorUid) === currentUID
      ? { spectator: true }
      : {}),
    ...(incognito ? { incognito } : {}),
    ...(started === false || incognito ? { seated } : {}),
    ...(started !== undefined ? { started } : {}),
    ...(lobby ? { lobby } : {}),
    ...(rhythm ? { rhythm } : {}),
    ...(rhythm && turnDeadline ? { turnDeadline } : {}),
    players,
    turn: numberValue(data.turn, 1),
    ...(typeof data.year === 'number' ? { year: data.year } : {}),
    season: seasonValue(data.season),
    // `phase` is the lifecycle phase on the Firestore document: the turn phase
    // has its own key there, and `phase` in the REST views.
    ...(isTurnPhase(data.turnPhase ?? data.phase)
      ? { phase: (data.turnPhase ?? data.phase) as TurnPhase }
      : {}),
    yearCount: numberValue(data.yearCount, 10),
    scores: scoresFromData(data.scores),
    revision: numberValue(data.revision),
    ...(updatedAt ? { updatedAt } : {}),
  }
}

export function normalizeStateData(value: unknown): StateData | null {
  if (typeof value !== 'object' || value === null) return null
  const state = value as Partial<StateData>
  if (
    typeof state.turn !== 'number' ||
    !Array.isArray(state.players) ||
    !Array.isArray(state.territories) ||
    !Array.isArray(state.nobles)
  ) {
    return null
  }
  // Every projected field is forwarded as the server sent it (winter aids,
  // fiefs, titles, elections…); only the fields below get a type check or a
  // default, so a field added to the projection reaches the UI without an
  // entry here.
  const { victory, ...projected } = state
  return {
    ...projected,
    turn: state.turn,
    season: seasonValue(state.season),
    phase: isTurnPhase(state.phase) ? state.phase : 'regular',
    year: numberValue(state.year, 1),
    yearCount: numberValue(state.yearCount, 10),
    scores: scoresFromData(state.scores),
    ...(victory && typeof victory === 'object' ? { victory } : {}),
    finished: state.finished === true,
    winner: typeof state.winner === 'string' ? state.winner : null,
    players: state.players,
    territories: state.territories,
    nobles: state.nobles,
    specialHand: Array.isArray(state.specialHand) ? state.specialHand : [],
    nobleHand: Array.isArray(state.nobleHand) ? state.nobleHand : [],
    nobleDeckSize: numberValue(state.nobleDeckSize, 0),
    specialDeckSize: numberValue(state.specialDeckSize, 0),
    specialDeckCards: Array.isArray(state.specialDeckCards) ? state.specialDeckCards : [],
    nobleDeckCards: Array.isArray(state.nobleDeckCards) ? state.nobleDeckCards : [],
    handLimit: numberValue(state.handLimit, DEFAULT_HAND_LIMIT),
    activeRegionEffects: Array.isArray(state.activeRegionEffects)
      ? state.activeRegionEffects
      : [],
    forecastEffects: Array.isArray(state.forecastEffects) ? state.forecastEffects : [],
    announcements: Array.isArray(state.announcements) ? state.announcements : [],
  }
}

function normalizeView(
  data: DocumentData,
  fallbackID: string,
  fallbackUID: string,
): GameViewDocument | null {
  const state = normalizeStateData(data.state ?? data)
  if (!state) return null
  return {
    gameId: stringValue(data.gameId, fallbackID),
    uid: stringValue(data.uid, fallbackUID),
    revision: numberValue(data.revision),
    turn: numberValue(data.turn, state.turn),
    season: seasonValue(data.season ?? state.season),
    state,
    updatedAt: timestampToISO(data.updatedAt),
  }
}

function mapFirestoreError(error: FirestoreError): SubscriptionError {
  const code = error.code || 'unknown'
  if (code === 'permission-denied') {
    return { code, message: 'permission denied' }
  }
  if (code === 'unauthenticated') {
    return { code, message: 'authentication is required' }
  }
  if (code === 'not-found') {
    return { code, message: 'the game projection was not found' }
  }
  return { code, message: error.message || 'real-time connection failed' }
}

export function useGameSubscription(
  gameId: string | undefined,
  uid: string | undefined,
  minimumRevision = 0,
): GameSubscriptionState {
  const services = getFirebaseServices()
  const subscriptionKey = `${gameId ?? ''}:${uid ?? ''}`
  const minimumRevisionRef = useRef({ key: subscriptionKey, revision: minimumRevision })
  if (minimumRevisionRef.current.key !== subscriptionKey) {
    minimumRevisionRef.current = { key: subscriptionKey, revision: minimumRevision }
  } else if (minimumRevision > minimumRevisionRef.current.revision) {
    minimumRevisionRef.current.revision = minimumRevision
  }
  const [state, setState] = useState<GameSubscriptionState>({
    summary: null,
    view: null,
    loading: Boolean(gameId && uid),
    error: null,
  })

  useEffect(() => {
    if (!services || !gameId || !uid) {
      setState({ summary: null, view: null, loading: false, error: null })
      return
    }

    let active = true
    let unsubscribeGame: () => void = () => undefined
    let unsubscribeView: () => void = () => undefined
    let unsubscribeObserver: () => void = () => undefined
    let projectionKind: 'player' | 'observer' = 'player'
    let playerProjectionMissing = false

    const stop = (error: SubscriptionError) => {
      if (!active) return
      active = false
      unsubscribeGame()
      unsubscribeView()
      unsubscribeObserver()
      setState((current) => ({ ...current, loading: false, error }))
    }

    const handleProjection = (
      kind: 'player' | 'observer',
      snapshot: { exists: () => boolean; data: () => DocumentData | undefined },
    ) => {
      if (!active || projectionKind !== kind) return
      const spectator = kind === 'observer'
      if (!snapshot.exists()) {
        if (!spectator) {
          playerProjectionMissing = true
          return
        }
        stop({
          code: 'not-found',
          message: spectator
            ? 'the observer game view was not found'
            : 'the private game view was not found',
        })
        return
      }
      const view = normalizeView(snapshot.data() ?? {}, gameId, uid)
      if (!view) {
        stop({ code: 'invalid-data', message: 'the game view is invalid' })
        return
      }
      if (view.gameId !== gameId || view.uid !== uid) {
        stop({
          code: 'invalid-data',
          message: 'the game view identity is invalid',
        })
        return
      }
      if (view.revision < minimumRevisionRef.current.revision) return
      setState((current) => ({
        ...current,
        view,
        loading: current.summary === null,
        error: null,
      }))
    }

    const subscribePlayerProjection = () => {
      unsubscribeView = onSnapshot(
        doc(services.firestore, 'games', gameId, 'views', uid),
        { includeMetadataChanges: true },
        (snapshot) => {
          handleProjection('player', snapshot)
        },
        (error) => {
          if (projectionKind === 'player') stop(mapFirestoreError(error))
        },
      )
    }

    const subscribeObserverProjection = () => {
      projectionKind = 'observer'
      unsubscribeView()
      unsubscribeObserver = onSnapshot(
        doc(services.firestore, 'games', gameId, 'observer', uid),
        { includeMetadataChanges: true },
        (snapshot) => {
          handleProjection('observer', snapshot)
        },
        (error) => {
          if (projectionKind === 'observer') stop(mapFirestoreError(error))
        },
      )
    }

    setState({ summary: null, view: null, loading: true, error: null })
    try {
      unsubscribeGame = onSnapshot(
        doc(services.firestore, 'games', gameId),
        { includeMetadataChanges: true },
        (snapshot) => {
          if (!active) return
          if (!snapshot.exists()) {
            stop({ code: 'not-found', message: 'the game was not found' })
            return
          }
          const data = snapshot.data()
          if (Array.isArray(data.memberUids) && !data.memberUids.includes(uid)) {
            stop({
              code: 'not-member',
              message: 'the account is not a member of this game',
            })
            return
          }
          if (stringValue(data.spectatorUid) === uid && projectionKind !== 'observer') {
            subscribeObserverProjection()
          } else if (playerProjectionMissing) {
            stop({ code: 'not-found', message: 'the private game view was not found' })
            return
          }
          const summary = normalizeGameSummary(data, gameId, uid)
          if (summary.revision < minimumRevisionRef.current.revision) return
          setState((current) => ({
            ...current,
            summary,
            loading: current.view === null,
            error: null,
          }))
        },
        (error) => stop(mapFirestoreError(error)),
      )
      subscribePlayerProjection()
    } catch (error) {
      stop({
        code: 'listener-failed',
        message: error instanceof Error ? error.message : 'real-time connection failed',
      })
    }

    return () => {
      active = false
      unsubscribeGame()
      unsubscribeView()
      unsubscribeObserver()
    }
  }, [gameId, services, uid])

  return state
}

export function useGameListSubscription(
  uid: string | undefined,
): GameListSubscriptionState {
  const services = getFirebaseServices()
  const [state, setState] = useState<GameListSubscriptionState>({
    games: [],
    enabled: Boolean(services && uid),
    loading: Boolean(uid),
    error: null,
  })

  useEffect(() => {
    if (!services || !uid) {
      setState({ games: [], enabled: false, loading: false, error: null })
      return
    }

    let active = true
    let unsubscribe: () => void = () => undefined
    setState({ games: [], enabled: true, loading: true, error: null })
    try {
      const gamesQuery = query(
        collection(services.firestore, 'games'),
        where('memberUids', 'array-contains', uid),
        orderBy('updatedAt', 'desc'),
      )
      unsubscribe = onSnapshot(
        gamesQuery,
        { includeMetadataChanges: true },
        (snapshot) => {
          if (!active) return
          setState({
            games: snapshot.docs.map((document) =>
              normalizeGameSummary(document.data(), document.id, uid),
            ),
            enabled: true,
            loading: false,
            error: null,
          })
        },
        (error) => {
          if (!active) return
          // The mapped error drops the SDK detail: keep the code traceable.
          console.warn(`game list listener failed: ${error.code}`)
          setState((current) => ({
            ...current,
            enabled: true,
            loading: false,
            error: mapFirestoreError(error),
          }))
          if (error.code === 'permission-denied' || error.code === 'unauthenticated') {
            unsubscribe()
          }
        },
      )
    } catch (error) {
      console.warn('game list listener failed: listener-failed')
      setState({
        games: [],
        enabled: true,
        loading: false,
        error: {
          code: 'listener-failed',
          message: error instanceof Error ? error.message : 'real-time connection failed',
        },
      })
    }

    return () => {
      active = false
      unsubscribe()
    }
  }, [services, uid])

  return state
}
