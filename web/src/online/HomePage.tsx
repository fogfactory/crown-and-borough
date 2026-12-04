import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import { useAuth } from '@/auth/AuthProvider'
import { ObserverMark } from '@/components/ObserverMark'
import { PageHeader } from '@/components/PageHeader'
import { RhythmFields } from '@/components/RhythmFields'
import { Seal } from '@/components/Seal'
import { Button } from '@/components/ui/button'
import { Alert } from '@/components/ui/alert'
import { Input, fieldClassName } from '@/components/ui/input'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { ApiError, apiRequest } from '@/lib/api'
import { errorText } from '@/lib/api-error'
import { PLAYER_COUNT_OPTIONS } from '@/lib/game-limits'
import {
  defaultRhythmDraft,
  rhythmPayload,
  validateRhythmDraft,
  type RhythmDraft,
} from '@/lib/rhythm'
import { normalizeGameSummary, useGameListSubscription } from '@/lib/subscription'
import { useLanguage } from '@/i18n/LanguageContext'
import type { GameSummary, Season } from '@/types'

// Refresh cadence of the game list when the live listener is unavailable.
const GAME_LIST_POLL_INTERVAL_MS = 30_000

interface Invitation {
  gameId: string
  inviteCode: string
  inviteUrl: string
}

const seasonLabels: Record<Season, string> = {
  spring: 'Spring',
  summer: 'Summer',
  autumn: 'Autumn',
  winter: 'Winter',
}

function internalYear(turn: number, finished = false, yearCount = 10): number {
  const year = Math.floor((turn - 1) / 4) + 1
  return finished && turn > yearCount * 4 ? yearCount : year
}

function remainingYears(turn: number, finished = false, yearCount = 10): number {
  if (finished) return 0
  return Math.max(0, yearCount - internalYear(turn) + 1)
}

function remainingTurns(turn: number, finished = false, yearCount = 10): number {
  if (finished) return 0
  return Math.max(0, yearCount * 4 - turn + 1)
}

async function copyText(value: string): Promise<boolean> {
  if (!navigator.clipboard) return false
  await navigator.clipboard.writeText(value)
  return true
}

function GameCard({ game }: { game: GameSummary }) {
  const { t } = useLanguage()
  return (
    <Card className="border-line">
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between gap-3">
          <div>
            <CardTitle className="font-display text-xl text-ink-900">
              {game.name} {game.spectator && <ObserverMark />}
            </CardTitle>
            <CardDescription className="mt-1 text-ink-500">
              {t('online.currentTurn', {
                turn: game.turn,
                season: seasonLabels[game.season],
              })}
            </CardDescription>
            <p className="mt-1 label-caps text-2xs font-bold text-brass-700">
              {t('app.year', {
                year:
                  1000 +
                  internalYear(game.turn, game.status === 'finished', game.yearCount),
              })}
            </p>
            <p className="mt-1 text-xs text-ink-500">
              {t('app.remainingYearsTurns', {
                years: remainingYears(
                  game.turn,
                  game.status === 'finished',
                  game.yearCount,
                ),
                turns: remainingTurns(
                  game.turn,
                  game.status === 'finished',
                  game.yearCount,
                ),
              })}
            </p>
            <p className="mt-1 font-mono text-xs text-ink-500">
              {t('home.seed')}: {game.seed || '-'}
            </p>
          </div>
          <span className="rounded-full border border-success-700/30 bg-paper-100 px-2 py-1 label-caps text-2xs font-bold text-success-700">
            {game.status === 'finished'
              ? t('home.statusFinished')
              : t('home.statusPlaying')}
          </span>
        </div>
      </CardHeader>
      <CardContent className="space-y-4">
        <ul className="grid gap-2 sm:grid-cols-2" aria-label={t('online.lobby')}>
          {game.players.map((player) => (
            <li
              key={player.id}
              className="flex items-center gap-2 rounded-md bg-paper-100 px-3 py-2 text-sm"
            >
              <span
                aria-hidden="true"
                className="size-3 shrink-0 rounded-full border border-ink-900/30"
                style={{ backgroundColor: player.color }}
              />
              <span className="min-w-0 flex-1 truncate">
                {player.name || t('online.emptySlot')}
              </span>
              <span className="shrink-0 font-semibold text-brass-700">
                {game.scores?.[player.id]?.total ?? 0}
              </span>
              <span className="label-caps shrink-0 text-2xs text-ink-500">
                {player.submitted
                  ? t('home.submitted')
                  : player.ordersStatus === 'draft'
                    ? t('home.sketched')
                    : t('home.notSubmitted')}
              </span>
            </li>
          ))}
        </ul>
        {game.winner && (
          <p className="rounded-md border border-brass-700/40 bg-brass-300/30 px-3 py-2 text-sm font-semibold text-brass-700">
            {t('online.victory')}:{' '}
            {game.players.find((player) => player.id === game.winner)?.name ??
              game.winner}
          </p>
        )}
        <Link to={`/games/${encodeURIComponent(game.id)}`}>
          <Button type="button" className="w-full">
            {t('home.openGame')}
          </Button>
        </Link>
      </CardContent>
    </Card>
  )
}

function CreateGameForm({ onCreated }: { onCreated: (invitation: Invitation) => void }) {
  const { getIdToken } = useAuth()
  const { t } = useLanguage()
  const [name, setName] = useState('')
  // Empty: the players vote for the seed in the lobby. A seed typed here
  // imposes it, with no vote.
  const [seed, setSeed] = useState('')
  const [players, setPlayers] = useState(4)
  const [spectate, setSpectate] = useState(false)
  const [incognito, setIncognito] = useState(false)
  const [years, setYears] = useState(10)
  const [rhythm, setRhythm] = useState<RhythmDraft>(() => defaultRhythmDraft())
  const rhythmError = validateRhythmDraft(rhythm)
  const [creating, setCreating] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (rhythmError) return
    const rhythmBody = rhythmPayload(rhythm)
    setCreating(true)
    setError(null)
    try {
      const response = await apiRequest<Invitation & Record<string, unknown>>(
        { getIdToken },
        '/api/games',
        {
          method: 'POST',
          body: JSON.stringify({
            name: name.trim(),
            seed: seed.trim(),
            players,
            spectate,
            incognito,
            years,
            ...(rhythmBody ? { rhythm: rhythmBody } : {}),
          }),
        },
      )
      onCreated({
        gameId: response.id as string,
        inviteCode: response.inviteCode as string,
        inviteUrl: response.inviteUrl as string,
      })
    } catch (createError) {
      setError(errorText(createError, t, t('error.gameCreationFailed')))
    } finally {
      setCreating(false)
    }
  }

  return (
    <form className="space-y-4" onSubmit={(event) => void handleSubmit(event)}>
      <label className="block space-y-1.5">
        <span className="text-sm font-semibold text-ink-700">{t('home.gameName')}</span>
        <Input
          type="text"
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder={t('home.gameNamePlaceholder')}
        />
      </label>
      <div className="grid gap-4 sm:grid-cols-[1fr_auto_auto]">
        <label className="block space-y-1.5">
          <span className="text-sm font-semibold text-ink-700">{t('home.seed')}</span>
          <Input
            type="text"
            value={seed}
            onChange={(event) => setSeed(event.target.value)}
            placeholder={t('home.seedPlaceholder')}
          />
        </label>
        <label className="block space-y-1.5">
          <span className="text-sm font-semibold text-ink-700">
            {t('home.playerCount')}
          </span>
          <select
            value={players}
            onChange={(event) => setPlayers(Number(event.target.value))}
            className={fieldClassName}
          >
            {PLAYER_COUNT_OPTIONS.map((count) => (
              <option key={count} value={count}>
                {count}
              </option>
            ))}
          </select>
        </label>
        <label className="block space-y-1.5">
          <span className="text-sm font-semibold text-ink-700">
            {t('home.gameYears')}
          </span>
          <Input
            type="number"
            min={1}
            max={50}
            value={years}
            onChange={(event) => setYears(Number(event.target.value))}
            className="w-24"
          />
        </label>
      </div>
      <label
        htmlFor="observe-only"
        className="flex items-start gap-3 rounded-lg border border-line/70 bg-paper-100 px-3 py-3 text-sm"
      >
        <input
          id="observe-only"
          type="checkbox"
          checked={spectate}
          onChange={(event) => setSpectate(event.target.checked)}
          className="mt-0.5 size-4 accent-brass-700"
        />
        <span>
          <span className="block font-semibold text-ink-700">
            {t('home.observeOnly')}
          </span>
          <span className="mt-1 block text-xs text-ink-500">
            {t('home.observeOnlyDescription')}
          </span>
        </span>
      </label>
      <label
        htmlFor="incognito"
        className="flex items-start gap-3 rounded-lg border border-line/70 bg-paper-100 px-3 py-3 text-sm"
      >
        <input
          id="incognito"
          type="checkbox"
          checked={incognito}
          onChange={(event) => setIncognito(event.target.checked)}
          className="mt-0.5 size-4 accent-brass-700"
        />
        <span>
          <span className="block font-semibold text-ink-700">{t('home.incognito')}</span>
          <span className="mt-1 block text-xs text-ink-500">
            {t('home.incognitoDescription')}
          </span>
        </span>
      </label>
      <RhythmFields value={rhythm} onChange={setRhythm} error={rhythmError} />
      {error && <Alert role="alert">{error}</Alert>}
      <Button
        type="submit"
        className="w-full"
        disabled={creating || rhythmError !== null}
      >
        {creating ? t('app.creating') : t('home.createSubmit')}
      </Button>
    </form>
  )
}

function InvitationCard({ invitation }: { invitation: Invitation }) {
  const { t } = useLanguage()
  const [copied, setCopied] = useState<string | null>(null)
  const copy = async (kind: 'code' | 'url') => {
    const value = kind === 'code' ? invitation.inviteCode : invitation.inviteUrl
    if (await copyText(value)) setCopied(kind)
  }

  return (
    <Card className="border-brass-700/50">
      <CardHeader>
        <CardTitle className="font-display text-2xl text-ink-900">
          {t('home.invitationTitle')}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <div>
          <p className="label-caps text-2xs font-bold text-ink-500">
            {t('home.invitationCode')}
          </p>
          <div className="mt-1 flex items-center gap-2">
            <code className="flex-1 rounded-md bg-paper-100 px-3 py-2 font-mono text-lg tracking-[0.2em]">
              {invitation.inviteCode}
            </code>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => void copy('code')}
            >
              {copied === 'code' ? t('home.copied') : t('home.copy')}
            </Button>
          </div>
        </div>
        <div>
          <p className="label-caps text-2xs font-bold text-ink-500">
            {t('home.invitationLink')}
          </p>
          <div className="mt-1 flex items-center gap-2">
            <input
              readOnly
              value={invitation.inviteUrl}
              aria-label={t('home.invitationLink')}
              className="min-w-0 flex-1 rounded-md border border-line bg-paper-100 px-3 py-2 text-xs"
            />
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => void copy('url')}
            >
              {copied === 'url' ? t('home.copied') : t('home.copy')}
            </Button>
          </div>
        </div>
        <Link to={`/games/${encodeURIComponent(invitation.gameId)}`}>
          <Button type="button" className="w-full">
            {t('home.openGame')}
          </Button>
        </Link>
      </CardContent>
    </Card>
  )
}

export function HomePage() {
  const { user, getIdToken, signOut } = useAuth()
  const { t } = useLanguage()
  const navigate = useNavigate()
  const realtime = useGameListSubscription(user?.uid)
  const [apiGames, setApiGames] = useState<GameSummary[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [invitation, setInvitation] = useState<Invitation | null>(null)

  const fetchGames = useCallback(
    () =>
      apiRequest<unknown[]>({ getIdToken }, '/api/games').then((payload) =>
        Array.isArray(payload)
          ? payload.map((game) => normalizeGameSummary(game as Record<string, unknown>))
          : [],
      ),
    [getIdToken],
  )
  const redirectIfSignedOut = useCallback(
    (loadError: unknown): boolean => {
      if (!(loadError instanceof ApiError) || loadError.status !== 401) return false
      void signOut().catch(() => undefined)
      navigate('/signin', { replace: true })
      return true
    },
    [navigate, signOut],
  )

  // The API list is the first paint, shown until the live listener answers.
  useEffect(() => {
    let active = true
    void fetchGames()
      .then((loaded) => {
        if (!active) return
        setApiGames(loaded)
        setLoading(false)
      })
      .catch((loadError: unknown) => {
        if (!active || redirectIfSignedOut(loadError)) return
        setError(errorText(loadError, t, t('error.serverUnavailable')))
        setLoading(false)
      })
    return () => {
      active = false
    }
  }, [fetchGames, redirectIfSignedOut, t])

  // When the live listener fails, the list stays current by polling the API
  // under a discreet notice; a failed refresh keeps the list on screen.
  const realtimeFailed = realtime.error !== null
  useEffect(() => {
    if (!realtimeFailed) return
    let active = true
    let inFlight = false
    const refresh = () => {
      if (inFlight || document.visibilityState !== 'visible') return
      inFlight = true
      void fetchGames()
        .then((loaded) => {
          if (!active) return
          setApiGames(loaded)
          setError(null)
        })
        .catch((loadError: unknown) => {
          if (active) redirectIfSignedOut(loadError)
        })
        .finally(() => {
          inFlight = false
        })
    }
    const timer = window.setInterval(refresh, GAME_LIST_POLL_INTERVAL_MS)
    // A tab that comes back to the foreground catches up at once.
    document.addEventListener('visibilitychange', refresh)
    return () => {
      active = false
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', refresh)
    }
  }, [fetchGames, realtimeFailed, redirectIfSignedOut])

  // Once the listener feeds the list, a failed API load no longer matters.
  const live = realtime.enabled && !realtime.loading && !realtimeFailed

  // The stored summary scores are only written at creation and on turn
  // resolution, so they can lag the state; the API derives them from it. While
  // the listener feeds the list, refresh the API copy when a game's revision
  // changes (the first live key is already covered by the initial load) and
  // show its scores.
  const revisionKey = realtime.games.map((g) => `${g.id}:${g.revision}`).join(',')
  const coveredKey = useRef<string | null>(null)
  useEffect(() => {
    if (!live) return
    if (coveredKey.current === null || coveredKey.current === revisionKey) {
      coveredKey.current = revisionKey
      return
    }
    coveredKey.current = revisionKey
    let active = true
    void fetchGames()
      .then((loaded) => {
        if (active) setApiGames(loaded)
      })
      // Best effort: the listener data stays on screen if the refresh fails.
      .catch(() => undefined)
    return () => {
      active = false
    }
  }, [fetchGames, live, revisionKey])
  const games = live
    ? realtime.games.map((game) => {
        const derived = apiGames.find((candidate) => candidate.id === game.id)
        return derived && derived.revision >= game.revision
          ? { ...game, scores: derived.scores }
          : game
      })
    : apiGames

  return (
    <div className="space-y-6">
      <PageHeader
        size="landing"
        title={t('home.title')}
        leading={<Seal variant="full" className="size-32" />}
        actions={
          <Button
            type="button"
            onClick={() => {
              setInvitation(null)
              setShowCreate((current) => !current)
            }}
          >
            {t('home.create')}
          </Button>
        }
      />

      {showCreate && (
        <Card className="border-line">
          <CardHeader>
            <CardTitle className="font-display text-2xl">{t('home.create')}</CardTitle>
          </CardHeader>
          <CardContent>
            {invitation ? (
              <InvitationCard invitation={invitation} />
            ) : (
              <CreateGameForm
                onCreated={(created) => {
                  setInvitation(created)
                  setShowCreate(true)
                }}
              />
            )}
          </CardContent>
        </Card>
      )}

      {realtimeFailed && (
        <Alert tone="info" role="status">
          {t('online.realtimeError')}
        </Alert>
      )}
      {error && !live && <Alert role="alert">{error}</Alert>}
      {loading && games.length === 0 ? (
        <p className="py-16 text-center font-display text-lg italic text-ink-500">
          {t('online.loading')}
        </p>
      ) : games.length === 0 ? (
        <div className="rounded-xl border border-dashed border-line bg-paper-100 px-6 py-16 text-center">
          <p className="font-display text-lg italic text-ink-500">{t('home.empty')}</p>
        </div>
      ) : (
        <section
          className="grid gap-4 md:grid-cols-2 xl:grid-cols-3"
          aria-label={t('home.title')}
        >
          {games.map((game) => (
            <GameCard key={game.id} game={game} />
          ))}
        </section>
      )}
    </div>
  )
}
