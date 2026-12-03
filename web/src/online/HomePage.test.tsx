import { act, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

const getIdToken = vi.fn(async () => 'alice-token')
const signOut = vi.fn(async () => undefined)

vi.mock('@/auth/AuthProvider', () => ({
  useAuth: () => ({
    user: { uid: 'alice-uid' },
    getIdToken,
    signOut,
  }),
}))

const realtime = vi.hoisted(() => ({
  current: {
    games: [] as unknown[],
    enabled: false,
    loading: false,
    error: null as { code: string; message: string } | null,
  },
}))

vi.mock('@/lib/subscription', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/subscription')>()),
  useGameListSubscription: () => realtime.current,
}))

import { LanguageProvider } from '@/i18n/LanguageContext'
import { HomePage } from '@/online/HomePage'

afterEach(() => {
  vi.useRealTimers()
  realtime.current = { games: [], enabled: false, loading: false, error: null }
  vi.unstubAllGlobals()
  getIdToken.mockClear()
})

function gameListResponse(name: string) {
  return new Response(
    JSON.stringify([
      {
        id: 'game-1',
        name,
        status: 'playing',
        turn: 1,
        season: 'spring',
        revision: 1,
        players: [],
      },
    ]),
    { status: 200, headers: { 'Content-Type': 'application/json' } },
  )
}

function renderHome() {
  return render(
    <LanguageProvider initialLanguage="en">
      <MemoryRouter>
        <HomePage />
      </MemoryRouter>
    </LanguageProvider>,
  )
}

describe('online home', () => {
  it('loads only the authenticated player games', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(
            JSON.stringify([
              {
                id: 'game-1',
                name: 'Northern Marches',
                seed: 'adelaide-de-beaufort',
                status: 'playing',
                turn: 1,
                season: 'spring',
                revision: 1,
                players: [
                  { id: 'P1', name: 'Alice', color: '#a84632', submitted: false },
                ],
              },
            ]),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
      ),
    )

    renderHome()

    expect(await screen.findByText('Northern Marches')).toBeInTheDocument()
    expect(screen.getByText('Year 1001')).toBeInTheDocument()
    expect(screen.getByText('10 years / 40 turns remaining')).toBeInTheDocument()
    expect(screen.getByText('Seed: adelaide-de-beaufort')).toBeInTheDocument()
    expect(screen.queryByText('another player game')).not.toBeInTheDocument()
    expect(getIdToken).toHaveBeenCalled()
  })

  it('polls the API under a discreet notice when the live listener fails', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    realtime.current = {
      games: [],
      enabled: true,
      loading: false,
      error: { code: 'permission-denied', message: 'permission denied' },
    }
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(gameListResponse('Northern Marches'))
      .mockResolvedValueOnce(gameListResponse('Southern Reach'))
    vi.stubGlobal('fetch', fetchMock)

    renderHome()

    expect(await screen.findByText('Northern Marches')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Live updates are paused.')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    act(() => {
      vi.advanceTimersByTime(30_000)
    })
    expect(await screen.findByText('Southern Reach')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('pauses the fallback polling while the tab is hidden and catches up after', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    realtime.current = {
      games: [],
      enabled: true,
      loading: false,
      error: { code: 'unavailable', message: 'unavailable' },
    }
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(gameListResponse('Northern Marches'))
      .mockResolvedValueOnce(gameListResponse('Southern Reach'))
    vi.stubGlobal('fetch', fetchMock)
    const visibility = vi.spyOn(document, 'visibilityState', 'get')

    renderHome()
    expect(await screen.findByText('Northern Marches')).toBeInTheDocument()

    visibility.mockReturnValue('hidden')
    act(() => {
      vi.advanceTimersByTime(60_000)
    })
    expect(fetchMock).toHaveBeenCalledTimes(1)

    visibility.mockReturnValue('visible')
    act(() => {
      document.dispatchEvent(new Event('visibilitychange'))
      // The refresh in flight absorbs the tick that follows it.
      vi.advanceTimersByTime(30_000)
    })
    expect(await screen.findByText('Southern Reach')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
    visibility.mockRestore()
  })

  it('hides a failed API load once the live listener feeds the list', async () => {
    realtime.current = {
      games: [
        {
          id: 'game-1',
          name: 'Northern Marches',
          seed: '',
          status: 'playing',
          winner: null,
          players: [],
          turn: 1,
          season: 'spring',
          yearCount: 10,
          scores: {},
          revision: 1,
        },
      ],
      enabled: true,
      loading: false,
      error: null,
    }
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response('{}', { status: 503 })),
    )

    renderHome()

    expect(await screen.findByText('Northern Marches')).toBeInTheDocument()
    // Let the failed load settle before asserting that it stays quiet.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 20))
    })
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows the scores derived by the API over the stale live summary', async () => {
    const player = {
      id: 'P1',
      name: 'Anne',
      color: '#fff',
      submitted: false,
      required: true,
    }
    realtime.current = {
      games: [
        {
          id: 'game-1',
          name: 'Northern Marches',
          seed: '',
          status: 'playing',
          winner: null,
          players: [player],
          turn: 3,
          season: 'spring',
          yearCount: 10,
          scores: { P1: { titles: 0, alliance: 0, ally: 0, total: 0 } },
          revision: 1,
        },
      ],
      enabled: true,
      loading: false,
      error: null,
    }
    vi.stubGlobal(
      'fetch',
      vi.fn(
        async () =>
          new Response(
            JSON.stringify([
              {
                id: 'game-1',
                name: 'Northern Marches',
                status: 'playing',
                turn: 3,
                season: 'spring',
                revision: 1,
                players: [player],
                scores: { P1: { titles: 4, alliance: 0, ally: 0, total: 4 } },
              },
            ]),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
      ),
    )

    renderHome()

    expect(await screen.findByText('4')).toBeInTheDocument()
  })

  it('creates a game and keeps the invitation visible without sending a player identity', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return new Response(
          JSON.stringify({
            id: 'game-2',
            inviteCode: 'AB12CD',
            inviteUrl: 'https://example.test/join?gameId=game-2&inviteCode=AB12CD',
          }),
          { status: 201, headers: { 'Content-Type': 'application/json' } },
        )
      }
      return new Response('[]', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    })
    vi.stubGlobal('fetch', fetchMock)

    renderHome()
    fireEvent.click(await screen.findByRole('button', { name: 'Create a game' }))
    expect(screen.getByLabelText('Seed')).toHaveValue('')
    fireEvent.change(screen.getByLabelText('Game name'), {
      target: { value: 'Second game' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Create and invite' }))

    expect(await screen.findByText('AB12CD')).toBeInTheDocument()
    const postCall = fetchMock.mock.calls.find((call) => call[1]?.method === 'POST')
    expect(postCall).toBeDefined()
    const body = JSON.parse(String(postCall?.[1]?.body)) as Record<string, unknown>
    expect(body).not.toHaveProperty('player')
    expect(body.seed).toBe('')
    expect(body.players).toBe(4)
    expect(body.spectate).toBe(false)
    expect(body.years).toBe(10)
  })

  describe('rhythm of a new game', () => {
    function stubCreation() {
      const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
        if (init?.method === 'POST') {
          return new Response(
            JSON.stringify({
              id: 'g',
              inviteCode: 'AB12CD',
              inviteUrl: 'https://x/join',
            }),
            { status: 201, headers: { 'Content-Type': 'application/json' } },
          )
        }
        return new Response('[]', { status: 200 })
      })
      vi.stubGlobal('fetch', fetchMock)
      return () => {
        const call = fetchMock.mock.calls.find((entry) => entry[1]?.method === 'POST')
        return call
          ? (JSON.parse(String(call[1]?.body)) as Record<string, unknown>)
          : null
      }
    }

    async function openForm() {
      renderHome()
      fireEvent.click(await screen.findByRole('button', { name: 'Create a game' }))
    }

    it('sends no rhythm by default', async () => {
      const posted = stubCreation()
      await openForm()
      expect(screen.getByLabelText(/No deadline/)).toBeChecked()
      fireEvent.click(screen.getByRole('button', { name: 'Create and invite' }))
      await screen.findByText('AB12CD')
      expect(posted()).not.toHaveProperty('rhythm')
    })

    it('sends a daily rhythm with the browser time zone', async () => {
      const posted = stubCreation()
      await openForm()
      fireEvent.click(screen.getByLabelText(/fixed time of day/))
      fireEvent.change(screen.getByLabelText('Every (days)'), { target: { value: '2' } })
      fireEvent.change(screen.getByLabelText('Hour'), { target: { value: '20' } })
      fireEvent.change(screen.getByLabelText('Minute'), { target: { value: '15' } })
      expect(screen.getByLabelText('Time zone')).toHaveValue(
        Intl.DateTimeFormat().resolvedOptions().timeZone,
      )
      fireEvent.change(screen.getByLabelText('Time zone'), {
        target: { value: 'Europe/Pari' },
      })
      expect(screen.getByRole('alert')).toHaveTextContent('Unknown time zone')
      expect(screen.getByRole('button', { name: 'Create and invite' })).toBeDisabled()
      fireEvent.click(screen.getByRole('option', { name: 'Europe/Paris' }))
      expect(screen.getByLabelText('Time zone')).toHaveValue('Europe/Paris')
      fireEvent.click(screen.getByRole('button', { name: 'Create and invite' }))
      await screen.findByText('AB12CD')
      expect(posted()?.rhythm).toEqual({
        mode: 'daily',
        everyDays: 2,
        timeOfDay: '20:15',
        timezone: 'Europe/Paris',
      })
    })

    it('sends a sliding rhythm in hours, converting days', async () => {
      const posted = stubCreation()
      await openForm()
      fireEvent.click(screen.getByLabelText(/maximum duration/))
      fireEvent.change(screen.getByLabelText('Duration'), { target: { value: '3' } })
      fireEvent.change(screen.getByLabelText('Unit'), { target: { value: 'days' } })
      fireEvent.click(screen.getByRole('button', { name: 'Create and invite' }))
      await screen.findByText('AB12CD')
      expect(posted()?.rhythm).toEqual({ mode: 'sliding', maxHours: 72 })
    })

    it('blocks an invalid rhythm and explains why', async () => {
      const posted = stubCreation()
      await openForm()
      fireEvent.click(screen.getByLabelText(/maximum duration/))
      fireEvent.change(screen.getByLabelText('Duration'), { target: { value: '721' } })
      expect(screen.getByRole('alert')).toHaveTextContent('between 1 and 720 hours')
      expect(screen.getByRole('button', { name: 'Create and invite' })).toBeDisabled()
      expect(posted()).toBeNull()
    })
  })

  it('can create a game as a non-playing spectator host', async () => {
    const fetchMock = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return new Response(
          JSON.stringify({
            id: 'observed-game',
            inviteCode: 'OBS123',
            inviteUrl: 'https://example.test/join?gameId=observed-game&inviteCode=OBS123',
          }),
          { status: 201, headers: { 'Content-Type': 'application/json' } },
        )
      }
      return new Response('[]', { status: 200 })
    })
    vi.stubGlobal('fetch', fetchMock)

    renderHome()
    fireEvent.click(await screen.findByRole('button', { name: 'Create a game' }))
    fireEvent.click(screen.getByRole('checkbox', { name: /Observe without playing/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Create and invite' }))

    expect(await screen.findByText('OBS123')).toBeInTheDocument()
    const postCall = fetchMock.mock.calls.find((call) => call[1]?.method === 'POST')
    const body = JSON.parse(String(postCall?.[1]?.body)) as Record<string, unknown>
    expect(body.spectate).toBe(true)
  })
})
