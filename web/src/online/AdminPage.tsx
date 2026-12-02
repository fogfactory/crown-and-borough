import { useEffect, useState, type FormEvent } from 'react'
import { Navigate } from 'react-router-dom'

import { useAuth } from '@/auth/AuthProvider'
import { PageHeader } from '@/components/PageHeader'
import { Alert } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input, fieldClassName } from '@/components/ui/input'
import { useLanguage } from '@/i18n/LanguageContext'
import { apiRequest } from '@/lib/api'
import { errorText } from '@/lib/api-error'
import type { MessageKey } from '@/i18n/messages'

type AdminAction = 'add-troops' | 'add-mill' | 'add-resources' | 'disable-invitation'

interface AdminChange {
  subject: string
  field: string
  before: string
  after: string
}

interface AdminResult {
  changes: AdminChange[]
  revision: number
}

interface AdminGame {
  id: string
  name: string
  turn: number
  season: string
  players: string[]
}

interface AdminHouse {
  player: string
  name: string
  accountName?: string
  color?: string
  capital?: string
}

interface AdminParams {
  gameId: string
  action: AdminAction
  territory: string
  player: string
  troops: number
  resources: number
}

/**
 * Server-side repair of a game in progress (issue #641). The screen is only
 * routed for an `admin` token; the server checks the claim again on every
 * call and answers 404 to anyone else. Every change is previewed (dry run)
 * before it is confirmed.
 */
export function AdminPage() {
  const { getIdToken, isAdmin, status } = useAuth()
  const { t } = useLanguage()
  const [params, setParams] = useState<AdminParams>({
    gameId: '',
    action: 'add-troops',
    territory: '',
    player: '',
    troops: 1,
    resources: 1,
  })
  const [preview, setPreview] = useState<{
    params: AdminParams
    result: AdminResult
  } | null>(null)
  const [message, setMessage] = useState<{ kind: 'ok' | 'error'; text: string } | null>(
    null,
  )
  const [busy, setBusy] = useState(false)
  const [games, setGames] = useState<AdminGame[]>([])
  const [houses, setHouses] = useState<AdminHouse[]>([])
  const gameId = params.gameId.trim()

  // The games in progress, for the game picker.
  useEffect(() => {
    let active = true
    if (!isAdmin) return
    void apiRequest<{ games: AdminGame[] }>({ getIdToken }, '/api/admin/games')
      .then((response) => {
        if (active) setGames(response.games ?? [])
      })
      .catch(() => {
        if (active) setGames([])
      })
    return () => {
      active = false
    }
  }, [getIdToken, isAdmin])

  // The houses and their capitals, for the house picker.
  useEffect(() => {
    let active = true
    // Never offer the houses of the previously chosen game.
    setHouses((current) => (current.length ? [] : current))
    // Only the troops form picks a house.
    if (!isAdmin || !gameId || params.action !== 'add-troops') return
    void apiRequest<{ houses: AdminHouse[] }>(
      { getIdToken },
      `/api/admin/games/${encodeURIComponent(gameId)}/houses`,
    )
      .then((response) => {
        if (active) setHouses(response.houses ?? [])
      })
      .catch(() => {
        if (active) setHouses([])
      })
    return () => {
      active = false
    }
  }, [gameId, getIdToken, isAdmin, params.action])

  if (status === 'signed-in' && isAdmin === null) return null
  if (status !== 'signed-in' || !isAdmin) return <Navigate to="/" replace />

  const call = async (request: AdminParams, dryRun: boolean): Promise<AdminResult> => {
    const body: Record<string, unknown> = { dryRun }
    if (request.action !== 'disable-invitation')
      body.territory = request.territory.trim().toUpperCase()
    if (request.action === 'add-troops') {
      body.player = request.player.trim()
      body.troops = request.troops
    }
    if (request.action === 'add-resources') body.resources = request.resources
    return apiRequest<AdminResult>(
      { getIdToken },
      `/api/admin/games/${encodeURIComponent(request.gameId.trim())}/${request.action}`,
      { method: 'POST', body: JSON.stringify(body) },
    )
  }

  const fail = (error: unknown) =>
    setMessage({
      kind: 'error',
      text: `${t('admin.refused')} ${errorText(error, t, '')}`,
    })

  const submitPreview = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setMessage(null)
    setPreview(null)
    try {
      setPreview({ params, result: await call(params, true) })
    } catch (error) {
      fail(error)
    } finally {
      setBusy(false)
    }
  }

  const confirm = async () => {
    if (!preview) return
    setBusy(true)
    try {
      // The confirmed parameters are those previewed, not the form's.
      const result = await call(preview.params, false)
      setMessage({ kind: 'ok', text: t('admin.applied', { revision: result.revision }) })
      setPreview(null)
    } catch (error) {
      fail(error)
    } finally {
      setBusy(false)
    }
  }

  // Picking a house also proposes its capital as the territory.
  const pickHouse = (player: string) => {
    const house = houses.find((candidate) => candidate.player === player)
    update({ player, territory: params.territory || house?.capital || '' })
  }

  const update = (patch: Partial<AdminParams>) => {
    setParams((current) => ({ ...current, ...patch }))
    setPreview(null)
  }

  return (
    <div className="mx-auto w-full max-w-2xl space-y-4">
      <PageHeader title={t('admin.title')} />
      <p className="text-sm text-ink-500">{t('admin.intro')}</p>
      <form className="space-y-3" onSubmit={(event) => void submitPreview(event)}>
        <label className="block text-sm font-medium">
          {t('admin.game')}
          <select
            required
            className={`${fieldClassName} w-full`}
            value={params.gameId}
            onChange={(event) =>
              update({ gameId: event.target.value, player: '', territory: '' })
            }
          >
            <option value="">
              {games.length ? t('admin.pickGame') : t('admin.noGame')}
            </option>
            {games.map((game) => (
              <option key={game.id} value={game.id}>
                {game.name || game.id} · {t(`season.${game.season}` as MessageKey)} ·{' '}
                {game.players.join(', ')}
              </option>
            ))}
          </select>
        </label>
        <label className="block text-sm font-medium">
          {t('admin.action')}
          <select
            className={`${fieldClassName} w-full`}
            value={params.action}
            onChange={(event) => update({ action: event.target.value as AdminAction })}
          >
            <option value="add-troops">{t('admin.addTroops')}</option>
            <option value="add-mill">{t('admin.addMill')}</option>
            <option value="add-resources">{t('admin.addResources')}</option>
            <option value="disable-invitation">{t('admin.disableInvitation')}</option>
          </select>
        </label>
        {params.action !== 'disable-invitation' && (
          <label className="block text-sm font-medium">
            {t('admin.territory')}
            <Input
              required
              value={params.territory}
              onChange={(event) => update({ territory: event.target.value })}
            />
          </label>
        )}
        {params.action === 'add-troops' && (
          <>
            <label className="block text-sm font-medium">
              {t('admin.player')}
              <select
                required
                className={`${fieldClassName} w-full`}
                value={params.player}
                onChange={(event) => pickHouse(event.target.value)}
              >
                <option value="">{t('admin.pickHouse')}</option>
                <option value="NEUTRAL">{t('admin.neutral')}</option>
                {houses.map((house) => (
                  <option key={house.player} value={house.player}>
                    {house.name} ({house.player})
                    {house.accountName ? ` · ${house.accountName}` : ''}
                    {house.capital ? ` · ${t('admin.capital')} ${house.capital}` : ''}
                  </option>
                ))}
              </select>
            </label>
            <label className="block text-sm font-medium">
              {t('admin.troops')}
              <Input
                required
                type="number"
                min={1}
                value={params.troops}
                onChange={(event) => update({ troops: Number(event.target.value) })}
              />
            </label>
          </>
        )}
        {params.action === 'add-resources' && (
          <label className="block text-sm font-medium">
            {t('admin.resources')}
            <Input
              required
              type="number"
              min={1}
              value={params.resources}
              onChange={(event) => update({ resources: Number(event.target.value) })}
            />
          </label>
        )}
        <Button type="submit" disabled={busy}>
          {busy && !preview ? t('admin.previewing') : t('admin.preview')}
        </Button>
      </form>
      {message && (
        <Alert role={message.kind === 'error' ? 'alert' : 'status'}>{message.text}</Alert>
      )}
      {preview && (
        <section
          aria-label={t('admin.diff')}
          className="space-y-3 rounded-lg border border-line p-3"
        >
          <h2 className="font-display text-lg font-semibold">{t('admin.diff')}</h2>
          <ul className="space-y-1 text-sm">
            {preview.result.changes.map((change) => (
              <li key={`${change.subject}/${change.field}`}>
                <strong>{change.subject}</strong> · {change.field}: {change.before} →{' '}
                {change.after}
              </li>
            ))}
          </ul>
          <div className="flex gap-2">
            <Button type="button" disabled={busy} onClick={() => void confirm()}>
              {busy ? t('admin.applying') : t('admin.confirm')}
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={busy}
              onClick={() => setPreview(null)}
            >
              {t('admin.cancel')}
            </Button>
          </div>
        </section>
      )}
    </div>
  )
}
