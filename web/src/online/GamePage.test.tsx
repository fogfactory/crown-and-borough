import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { MapData, StateData, SupplyLine, TransferLine } from '@/types'

const authMocks = vi.hoisted(() => ({
  getIdToken: vi.fn(async () => 'test-token'),
  signOut: vi.fn(async () => undefined),
  user: { uid: 'user-1' },
}))

const subscriptionMocks = vi.hoisted(() => ({
  current: {
    summary: null,
    view: null,
    loading: false,
    error: null,
  },
}))

vi.mock('@/auth/AuthProvider', () => ({
  useAuth: () => ({
    status: 'signed-in',
    user: authMocks.user,
    profile: { displayName: 'Alice', email: 'alice@example.test' },
    profileLoading: false,
    profileError: null,
    authError: null,
    getIdToken: authMocks.getIdToken,
    signOut: authMocks.signOut,
  }),
}))

vi.mock('@/lib/subscription', () => ({
  normalizeGameSummary: (value: unknown) => ({
    id: 'GAME1',
    name: 'Online game',
    seed: 'seed',
    status: 'playing',
    players: [
      {
        id: 'P1',
        name: 'Alice',
        color: '#a84632',
        actorId: 'user-1',
        submitted: false,
      },
      { id: 'P2', name: 'Bob', color: '#2d5f9e', submitted: false },
    ],
    currentPlayer: 'P1',
    turn: 1,
    season: 'spring',
    yearCount: 10,
    revision: 1,
    ...(typeof value === 'object' && value !== null ? value : {}),
  }),
  normalizeStateData: (value: unknown) => value as StateData,
  useGameSubscription: () => subscriptionMocks.current,
}))

import { LanguageProvider } from '@/i18n/LanguageContext'
import { GamePage } from '@/online/GamePage'

const map: MapData = {
  territories: [
    {
      id: 'ROS',
      name: 'Rosemont',
      terrain: 'plain',
      village: false,
      points: [
        [0, 0],
        [50, 0],
        [50, 50],
        [0, 50],
      ],
      borders: [{ id: 'BRU', kind: 'none' }],
    },
    {
      id: 'BRU',
      name: 'Brisecote',
      terrain: 'forest',
      village: false,
      points: [
        [50, 0],
        [100, 0],
        [100, 50],
        [50, 50],
      ],
      borders: [{ id: 'ROS', kind: 'none' }],
    },
  ],
}

const state: StateData = {
  turn: 1,
  season: 'spring',
  phase: 'regular',
  players: [
    { id: 'P1', name: 'Alice', color: '#a84632' },
    { id: 'P2', name: 'Bob', color: '#2d5f9e' },
  ],
  territories: [
    {
      id: 'ROS',
      owner: 'P1',
      resources: 2,
      army: { owner: 'P1', size: 2, chain: null },
      infrastructures: [],
    },
    {
      id: 'BRU',
      owner: 'P2',
      resources: 0,
      army: null,
      infrastructures: [{ type: 'village', level: 1 }],
    },
  ],
  nobles: [
    {
      id: 'N1',
      code: 'JEA',
      name: 'Jean de Rosemont',
      owner: 'P1',
      location: 'ROS',
      status: 'free',
    },
  ],
}

const supplyLine: SupplyLine = {
  kind: 'army',
  territory: 'ROS',
  armyOwner: 'P1',
  armySize: 2,
  terrainProduction: 3,
  localProduction: 3,
  rations: 2,
  totalDemand: 2,
  demand: 0,
  source: null,
  distance: 0,
  path: [],
  reachable: ['ROS'],
  selfSupplied: true,
}

const transferLine: TransferLine = {
  kind: 'transfer',
  source: 'ROS',
  target: 'BRU',
  armyOwner: 'P1',
  path: ['ROS', 'BRU'],
  reachable: true,
  distance: 1,
  reachableTerritories: ['ROS', 'BRU'],
}

function jsonResponse(body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderGame(language: 'en' | 'fr' = 'en') {
  return render(
    <LanguageProvider initialLanguage={language}>
      <MemoryRouter initialEntries={['/games/GAME1']}>
        <Routes>
          <Route path="/games/:gameId" element={<GamePage />} />
        </Routes>
      </MemoryRouter>
    </LanguageProvider>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
  authMocks.getIdToken.mockClear()
  authMocks.signOut.mockClear()
  subscriptionMocks.current = {
    summary: null,
    view: null,
    loading: false,
    error: null,
  }
})

describe('GamePage transfer preview', () => {
  it('requests the online transfer overlay for a drafted action transfer', async () => {
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
      }
      if (url.includes('/orders/preview')) {
        return Promise.resolve(
          jsonResponse({
            errors: [],
            chains: [
              {
                noble: 'JEA',
                orders: [
                  {
                    type: 'transfer',
                    position: 'ROS',
                    targets: ['BRU'],
                    amount: 1,
                    liaison: 'single',
                  },
                ],
              },
            ],
            winter: [],
          }),
        )
      }
      if (url.includes('target=BRU')) return Promise.resolve(jsonResponse(transferLine))
      if (url.includes('/supply?territory=ROS'))
        return Promise.resolve(jsonResponse(supplyLine))
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const { container } = renderGame()

    await screen.findByText('Online game')
    const territory = await waitFor(() => {
      const element = container.querySelector('[data-territory-id="ROS"]')
      if (!element) throw new Error('territory did not render')
      return element
    })
    fireEvent.keyDown(territory, { key: 'Enter', code: 'Enter' })
    fireEvent.change(await screen.findByLabelText('Chain for JEA'), {
      target: { value: 'ROS T BRU 1' },
    })

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        '/api/games/GAME1/supply?territory=ROS&target=BRU',
        expect.objectContaining({
          headers: expect.any(Headers),
          signal: expect.anything(),
        }),
      )
    })
    expect(await screen.findByText('Transfer preview')).toBeInTheDocument()
    expect(
      await screen.findByText('The transfer route is reachable.'),
    ).toBeInTheDocument()
  })
})

describe('GamePage submission rehydration and divergence', () => {
  it('rehydrates submitted chain orders into empty textareas on load', async () => {
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({
            turn: 1,
            season: 'spring',
            status: 'submitted',
            chains: [{ noble: 'JEA', text: 'JEA\nROS A BRU' }],
          }),
        )
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderGame()

    await screen.findByText('Online game')
    const textarea = await screen.findByLabelText('Chain for JEA')
    await waitFor(() => {
      expect(textarea).toHaveValue('ROS A BRU')
    })
    expect(screen.queryByText('Differs from the server version')).not.toBeInTheDocument()

    // Modify local draft -> divergence note appears
    fireEvent.change(textarea, { target: { value: 'ROS H' } })
    expect(await screen.findByText('Differs from the server version')).toBeInTheDocument()
    const restoreBtn = screen.getByRole('button', { name: 'Restore from server' })
    expect(restoreBtn).toBeInTheDocument()

    // Restore from server -> textarea returns to server version and warning disappears
    fireEvent.click(restoreBtn)
    expect(textarea).toHaveValue('ROS A BRU')
    expect(screen.queryByText('Differs from the server version')).not.toBeInTheDocument()
  })

  it('rehydrates the card orders saved with the special orders outside winter and shows divergence', async () => {
    const handState = {
      ...state,
      nobleHand: [{ id: '1', kind: 'noble', code: 'TST', name: 'Test' }],
    } as unknown as StateData
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...handState, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({
            turn: 1,
            season: 'spring',
            status: 'submitted',
            chains: [],
            special: [{ text: 'R N TST ROS' }],
          }),
        )
      }
      if (url.includes('/orders/preview')) {
        return Promise.resolve(jsonResponse({ errors: [], chains: [], winter: [] }))
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderGame()

    await screen.findByText('Online game')
    const textarea = await screen.findByLabelText('Special card orders')
    await waitFor(() => {
      expect(textarea).toHaveValue('R N TST ROS')
    })
    expect(screen.queryByText('Differs from the server version')).not.toBeInTheDocument()

    fireEvent.change(textarea, { target: { value: '' } })
    expect(await screen.findByText('Differs from the server version')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Restore from server' }))
    expect(textarea).toHaveValue('R N TST ROS')
  })

  it('rehydrates the saved special orders outside winter and shows divergence', async () => {
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({
            turn: 1,
            season: 'spring',
            status: 'submitted',
            chains: [],
            special: [{ text: 'P RA ROS' }],
          }),
        )
      }
      if (url.includes('/orders/preview')) {
        return Promise.resolve(jsonResponse({ errors: [], chains: [], winter: [] }))
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderGame()

    await screen.findByText('Online game')
    const textarea = await screen.findByLabelText('Special card orders')
    await waitFor(() => {
      expect(textarea).toHaveValue('P RA ROS')
    })
    expect(screen.queryByText('Differs from the server version')).not.toBeInTheDocument()

    fireEvent.change(textarea, { target: { value: '' } })
    expect(await screen.findByText('Differs from the server version')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Restore from server' }))
    expect(textarea).toHaveValue('P RA ROS')
  })

  describe('orders status', () => {
    interface Posted {
      url: string
      body: Record<string, unknown>
    }

    function stubOrdersApi(
      submission: Record<string, unknown>,
      posted: Posted[],
      responseStatus: 'draft' | 'pending' = 'draft',
    ) {
      const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
        if (url.endsWith('/api/games/GAME1/map'))
          return Promise.resolve(jsonResponse(map))
        if (url.endsWith('/api/games/GAME1/state')) {
          return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
        }
        if (url.endsWith('/api/games/GAME1/my-submission')) {
          return Promise.resolve(
            jsonResponse({ turn: 1, season: 'spring', chains: [], ...submission }),
          )
        }
        if (url.includes('/orders/preview')) {
          return Promise.resolve(jsonResponse({ errors: [], chains: [], winter: [] }))
        }
        if (url.includes('/api/games/GAME1/orders?')) {
          posted.push({ url, body: JSON.parse(String(init?.body)) })
          return Promise.resolve(
            jsonResponse({
              status: responseStatus,
              submitted: responseStatus === 'pending' ? ['P1'] : [],
              remaining: responseStatus === 'pending' ? ['P2'] : ['P1', 'P2'],
              state,
              revision: 2,
            }),
          )
        }
        throw new Error(`unexpected request: ${url}`)
      })
      vi.stubGlobal('fetch', fetchMock)
    }

    const statusLine = () => document.querySelector('[data-orders-status]')

    it('shows pending and tells apart a local edit from the empty server version', async () => {
      stubOrdersApi({ status: 'pending' }, [])
      renderGame()

      const textarea = await screen.findByLabelText('Chain for JEA')
      expect(statusLine()).toHaveAttribute('data-orders-status', 'pending')
      expect(statusLine()).toHaveTextContent('Pending')
      expect(screen.queryByText(/Unsaved changes/)).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Save sketch' })).toBeDisabled()
      expect(
        screen.queryByRole('button', { name: 'Break the seal' }),
      ).not.toBeInTheDocument()

      fireEvent.change(textarea, { target: { value: 'ROS H' } })
      expect(await screen.findByText(/Unsaved changes/)).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Save sketch' })).toBeEnabled()

      // Back to the (empty) server version: nothing differs any more.
      fireEvent.change(textarea, { target: { value: '  ' } })
      await waitFor(() => {
        expect(screen.queryByText(/Unsaved changes/)).not.toBeInTheDocument()
      })
    })

    it('saves a sketch without sealing, then shows it as sketched and saved', async () => {
      const posted: Posted[] = []
      stubOrdersApi({ status: 'pending' }, posted)
      renderGame()

      const textarea = await screen.findByLabelText('Chain for JEA')
      fireEvent.change(textarea, { target: { value: 'ROS H' } })
      fireEvent.click(await screen.findByRole('button', { name: 'Save sketch' }))

      await waitFor(() => {
        expect(statusLine()).toHaveAttribute('data-orders-status', 'draft')
      })
      expect(posted).toHaveLength(1)
      expect(posted[0].body).toMatchObject({ status: 'draft', revision: 1 })
      expect(statusLine()).toHaveTextContent('Sketched')
      expect(screen.queryByText(/Unsaved changes/)).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Save sketch' })).toBeDisabled()

      // A change after the save differs from the saved sketch again.
      fireEvent.change(textarea, { target: { value: 'ROS A BRU' } })
      expect(await screen.findByText(/Unsaved changes/)).toBeInTheDocument()
      expect(screen.getByText('Differs from the server version')).toBeInTheDocument()
    })

    it('reloads a saved sketch on opening the game and compares against it', async () => {
      stubOrdersApi(
        { status: 'draft', chains: [{ noble: 'JEA', text: 'JEA\nROS H' }] },
        [],
      )
      renderGame()

      const textarea = await screen.findByLabelText('Chain for JEA')
      await waitFor(() => expect(textarea).toHaveValue('ROS H'))
      expect(statusLine()).toHaveAttribute('data-orders-status', 'draft')
      expect(screen.queryByText(/Unsaved changes/)).not.toBeInTheDocument()
      expect(
        screen.queryByRole('button', { name: 'Break the seal' }),
      ).not.toBeInTheDocument()

      fireEvent.change(textarea, { target: { value: 'ROS A BRU' } })
      expect(await screen.findByText(/Unsaved changes/)).toBeInTheDocument()
    })

    it('seals the orders, then breaks the seal back to a sketch with the same content', async () => {
      const posted: Posted[] = []
      stubOrdersApi(
        { status: 'submitted', chains: [{ noble: 'JEA', text: 'JEA\nROS H' }] },
        posted,
      )
      renderGame()

      const textarea = await screen.findByLabelText('Chain for JEA')
      await waitFor(() => expect(textarea).toHaveValue('ROS H'))
      expect(statusLine()).toHaveAttribute('data-orders-status', 'submitted')
      expect(statusLine()).toHaveTextContent('Sealed')
      // Nothing to reseal while the sealed orders are what is shown.
      expect(screen.getByRole('button', { name: 'Reseal orders' })).toBeDisabled()

      fireEvent.change(textarea, { target: { value: 'ROS A BRU' } })
      expect(await screen.findByText(/Unsaved changes/)).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Reseal orders' })).toBeEnabled()

      // Breaking the seal sends the sealed content, not the local edit.
      fireEvent.click(screen.getByRole('button', { name: 'Break the seal' }))
      await waitFor(() => {
        expect(statusLine()).toHaveAttribute('data-orders-status', 'draft')
      })
      expect(posted).toHaveLength(1)
      expect(posted[0].body).toMatchObject({
        status: 'draft',
        chains: [{ noble: 'JEA', text: 'JEA\nROS H' }],
      })
      expect(
        screen.queryByRole('button', { name: 'Break the seal' }),
      ).not.toBeInTheDocument()
    })

    it('seals with the submitted status', async () => {
      const posted: Posted[] = []
      stubOrdersApi(
        { status: 'draft', chains: [{ noble: 'JEA', text: 'JEA\nROS H' }] },
        posted,
        'pending',
      )
      renderGame()

      const textarea = await screen.findByLabelText('Chain for JEA')
      await waitFor(() => expect(textarea).toHaveValue('ROS H'))
      fireEvent.click(screen.getByRole('button', { name: 'Seal orders' }))

      await waitFor(() => {
        expect(statusLine()).toHaveAttribute('data-orders-status', 'submitted')
      })
      expect(posted[0].body).toMatchObject({ status: 'submitted' })
      expect(
        await screen.findByRole('button', { name: 'Break the seal' }),
      ).toBeInTheDocument()
    })

    it('warns before leaving the page while orders are unsaved', async () => {
      stubOrdersApi({ status: 'pending' }, [])
      renderGame()

      const textarea = await screen.findByLabelText('Chain for JEA')
      const clean = new Event('beforeunload', { cancelable: true })
      window.dispatchEvent(clean)
      expect(clean.defaultPrevented).toBe(false)

      fireEvent.change(textarea, { target: { value: 'ROS H' } })
      await screen.findByText(/Unsaved changes/)
      const dirty = new Event('beforeunload', { cancelable: true })
      window.dispatchEvent(dirty)
      expect(dirty.defaultPrevented).toBe(true)
    })
  })

  it('sends its build version with the orders and asks for a reload when refused', async () => {
    vi.stubEnv('VITE_APP_VERSION', 'v1.0.0')
    let ordersHeaders: Headers | undefined
    const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({ turn: 1, season: 'spring', status: 'pending', chains: [] }),
        )
      }
      if (url.includes('/orders/preview')) {
        return Promise.resolve(jsonResponse({ errors: [], chains: [], winter: [] }))
      }
      if (url.includes('/api/games/GAME1/orders?')) {
        ordersHeaders = new Headers(init?.headers)
        return Promise.resolve(
          new Response(
            JSON.stringify({ error: 'client_outdated', message: 'outdated' }),
            {
              status: 409,
              headers: { 'Content-Type': 'application/json' },
            },
          ),
        )
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderGame()

    await screen.findByText('Online game')
    fireEvent.click(await screen.findByRole('button', { name: 'Seal orders' }))

    expect(
      (await screen.findAllByText(/A new version of the game is available/)).length,
    ).toBeGreaterThan(0)
    expect(ordersHeaders?.get('X-Client-Version')).toBe('v1.0.0')
  })

  it('rehydrates winter orders and shows divergence when modified', async () => {
    const winterState: StateData = {
      ...state,
      turn: 4,
      season: 'winter',
      phase: 'winter',
    }
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...winterState, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({
            turn: 4,
            season: 'winter',
            phase: 'winter',
            status: 'submitted',
            chains: [],
            winter: { lines: 'R T ROS' },
          }),
        )
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderGame('fr')

    await screen.findByText('Online game')
    const textarea = await screen.findByLabelText("Ordres d'hiver de Alice")
    await waitFor(() => {
      expect(textarea).toHaveValue('R T ROS')
    })
    expect(
      screen.queryByText('Différent de la version du serveur'),
    ).not.toBeInTheDocument()

    // Edit winter draft -> divergence note in French appears
    fireEvent.change(textarea, { target: { value: 'R T BRU' } })
    expect(
      await screen.findByText('Différent de la version du serveur'),
    ).toBeInTheDocument()
    const restoreBtn = screen.getByRole('button', { name: 'Restaurer depuis le serveur' })
    fireEvent.click(restoreBtn)
    expect(textarea).toHaveValue('R T ROS')
    expect(
      screen.queryByText('Différent de la version du serveur'),
    ).not.toBeInTheDocument()
  })

  it('renders submitted winter orders for an observer host', async () => {
    const winterState: StateData = {
      ...state,
      turn: 4,
      season: 'winter',
      phase: 'winter',
    }
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) {
        return Promise.resolve(jsonResponse({ spectator: true }))
      }
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...winterState, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/submitted-orders')) {
        return Promise.resolve(
          jsonResponse({
            turn: 4,
            season: 'winter',
            phase: 'winter',
            submissions: [
              {
                player: 'P1',
                chains: [],
                winter: { lines: 'C C ROS' },
                preview: {
                  errors: [],
                  chains: [],
                  winter: [
                    {
                      line: 1,
                      status: 'applied',
                      type: 'build',
                      territory: 'ROS',
                      infrastructure: 'castle',
                    },
                  ],
                },
              },
            ],
          }),
        )
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const { container } = renderGame()

    await screen.findByText('Online game')
    await waitFor(() => {
      expect(
        container.querySelector('[data-winter-orders-overlay="true"]'),
      ).toBeInTheDocument()
    })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/games/GAME1/submitted-orders',
      expect.objectContaining({
        headers: expect.any(Headers),
      }),
    )
  })

  it('renders installed action chains in the intentions layer during winter', async () => {
    window.localStorage.setItem('cb.winterMovementsOverlay', 'true')
    const winterState: StateData = {
      ...state,
      turn: 4,
      season: 'winter',
      phase: 'winter',
      territories: state.territories.map((territory, index) =>
        index === 0
          ? {
              ...territory,
              army: {
                owner: 'P1',
                size: 2,
                chain: {
                  visibility: 'known',
                  currentIndex: 0,
                  orders: [
                    {
                      type: 'attack',
                      position: 'ROS',
                      targets: ['BRU'],
                      liaison: 'single',
                    },
                  ],
                },
              },
            }
          : territory,
      ),
    }
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...winterState, revision: 1 }))
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const { container } = renderGame()

    await screen.findByText('Online game')
    await waitFor(() => {
      const overlay = container.querySelector('g[aria-label="Intentions overlay"]')
      expect(overlay).toBeInTheDocument()
      expect(overlay?.textContent).toContain('A')
    })
  })

  it('renders installed chains and winter investments together for a winter player', async () => {
    window.localStorage.setItem('cb.winterMovementsOverlay', 'true')
    const winterState: StateData = {
      ...state,
      turn: 4,
      season: 'winter',
      phase: 'winter',
      territories: state.territories.map((territory, index) =>
        index === 0
          ? {
              ...territory,
              infrastructures: [{ type: 'village' as const, level: 1 }],
              army: {
                owner: 'P1',
                size: 2,
                chain: {
                  visibility: 'known',
                  currentIndex: 0,
                  orders: [
                    {
                      type: 'attack',
                      position: 'ROS',
                      targets: ['BRU'],
                      liaison: 'single',
                    },
                  ],
                },
              },
            }
          : territory,
      ),
    }
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse({}))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...winterState, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({
            turn: 4,
            season: 'winter',
            phase: 'winter',
            status: 'submitted',
            chains: [],
            winter: { lines: 'C C ROS' },
          }),
        )
      }
      if (url.includes('/orders/preview')) {
        return Promise.resolve(
          jsonResponse({
            errors: [],
            chains: [],
            winter: [
              {
                line: 1,
                status: 'applied',
                type: 'build',
                territory: 'ROS',
                infrastructure: 'castle',
              },
            ],
            winterCost: { spent: 10, available: 3, conserved: 0 },
          }),
        )
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const { container } = renderGame()

    await screen.findByText('Online game')
    await waitFor(() => {
      const actionOverlay = container.querySelector('g[aria-label="Intentions overlay"]')
      const winterOverlay = container.querySelector('[data-winter-orders-overlay="true"]')
      expect(actionOverlay).toBeInTheDocument()
      expect(actionOverlay?.textContent).toContain('A')
      expect(winterOverlay).toBeInTheDocument()
      expect(
        winterOverlay?.querySelector('g[data-winter-ghost="true"]'),
      ).toBeInTheDocument()
    })
  })
})

describe('GamePage notices', () => {
  it('announces a load failure as an alert', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response('boom', { status: 500 })),
    )
    renderGame()
    expect(await screen.findByRole('alert')).toBeInTheDocument()
  })

  it('shows no banner or alert for the observer', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/api/games/GAME1')) {
          return Promise.resolve(jsonResponse({ spectator: true }))
        }
        if (url.endsWith('/api/games/GAME1/map'))
          return Promise.resolve(jsonResponse(map))
        if (url.endsWith('/api/games/GAME1/state')) {
          return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
        }
        return Promise.resolve(jsonResponse({}))
      }),
    )
    renderGame()
    await screen.findByRole('button', { name: 'Players' })
    expect(screen.queryByText(/observing|observateur/i)).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('keeps scores out of the players panel', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/api/games/GAME1/map'))
          return Promise.resolve(jsonResponse(map))
        if (url.endsWith('/api/games/GAME1/state')) {
          return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
        }
        return Promise.resolve(jsonResponse({ spectator: true }))
      }),
    )
    renderGame()
    fireEvent.click(await screen.findByRole('button', { name: 'Players' }))
    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).queryByText(/scores/i)).not.toBeInTheDocument()
  })

  it('does not request the map, state or submission of a game that has not started', async () => {
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) {
        return Promise.resolve(jsonResponse({ started: false, spectator: true }))
      }
      return Promise.resolve(
        new Response(JSON.stringify({ code: 'game_not_started' }), { status: 409 }),
      )
    })
    vi.stubGlobal('fetch', fetchMock)
    renderGame()
    await screen.findByText(/The game starts once every player has joined/)
    const urls = fetchMock.mock.calls.map(([input]) => String(input))
    expect(urls.some((url) => /\/(map|state|my-submission)$/.test(url))).toBe(false)
  })
})

describe('GamePage chronicle', () => {
  function stubFinishedGame() {
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/api/games/GAME1')) {
          return Promise.resolve(
            jsonResponse({ status: 'finished', winner: 'P1', winners: ['P1'] }),
          )
        }
        if (url.endsWith('/api/games/GAME1/map'))
          return Promise.resolve(jsonResponse(map))
        if (url.endsWith('/api/games/GAME1/state')) {
          return Promise.resolve(
            jsonResponse({
              ...state,
              finished: true,
              winner: 'P1',
              winners: ['P1'],
              scores: { P1: { total: 21 }, P2: { total: 5 } },
              revision: 1,
            }),
          )
        }
        if (url.endsWith('/reports')) return Promise.resolve(jsonResponse([]))
        return Promise.resolve(jsonResponse({}))
      }),
    )
  }

  it('opens on arrival, stays closed once dismissed and reopens from the header', async () => {
    stubFinishedGame()
    renderGame()
    expect(
      await screen.findByRole('dialog', { name: 'Chronicle of the realm' }),
    ).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'View the final map' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    fireEvent.click(await screen.findByRole('button', { name: 'Chronicle' }))
    expect(
      await screen.findByRole('dialog', { name: 'Chronicle of the realm' }),
    ).toBeInTheDocument()
  })

  it('does not open for a game in progress', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/api/games/GAME1/map'))
          return Promise.resolve(jsonResponse(map))
        if (url.endsWith('/api/games/GAME1/state')) {
          return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
        }
        return Promise.resolve(jsonResponse({}))
      }),
    )
    renderGame()
    await screen.findByRole('button', { name: 'Players' })
    expect(screen.queryByRole('dialog', { name: 'Chronicle of the realm' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Chronicle' })).toBeNull()
  })
})

describe('GamePage Discord notice', () => {
  function renderWithDetail(detail: Record<string, unknown>) {
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL) => {
        const url = String(input)
        if (url.endsWith('/api/games/GAME1/map'))
          return Promise.resolve(jsonResponse(map))
        if (url.endsWith('/api/games/GAME1/state')) {
          return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
        }
        return Promise.resolve(jsonResponse(detail))
      }),
    )
    renderGame()
  }

  it('tells every player that a Discord webhook is active, with a discreet icon', async () => {
    renderWithDetail({ spectator: true, discordWebhook: true })
    expect(
      await screen.findByRole('img', { name: /announces to a Discord webhook/ }),
    ).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says nothing without a webhook', async () => {
    renderWithDetail({ spectator: true, discordWebhook: false })
    await screen.findByRole('button', { name: 'Players' })
    expect(screen.queryByRole('img', { name: /Discord webhook/ })).not.toBeInTheDocument()
  })
})

describe('GamePage turn deadline', () => {
  const rhythm = { mode: 'sliding', maxHours: 24 }

  function stubGame(detail: Record<string, unknown>, orders?: () => Response) {
    const fetchMock = vi.fn((input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/api/games/GAME1')) return Promise.resolve(jsonResponse(detail))
      if (url.endsWith('/api/games/GAME1/map')) return Promise.resolve(jsonResponse(map))
      if (url.endsWith('/api/games/GAME1/state')) {
        return Promise.resolve(jsonResponse({ ...state, revision: 1 }))
      }
      if (url.endsWith('/api/games/GAME1/my-submission')) {
        return Promise.resolve(
          jsonResponse({ turn: 1, season: 'spring', status: 'pending', chains: [] }),
        )
      }
      if (url.includes('/orders/preview')) {
        return Promise.resolve(jsonResponse({ errors: [], chains: [], winter: [] }))
      }
      if (orders && url.includes('/api/games/GAME1/orders?')) {
        return Promise.resolve(orders())
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)
    return fetchMock
  }

  it('shows the next deadline with a countdown to every player', async () => {
    const deadline = new Date(Date.now() + 3 * 3_600_000 + 5 * 60_000).toISOString()
    stubGame({ rhythm, turnDeadline: deadline })
    renderGame()

    const banner = await waitFor(() => {
      const found = document.querySelector('[data-turn-deadline]')
      expect(found).not.toBeNull()
      return found as Element
    })
    expect(banner).toHaveAttribute('data-turn-deadline', 'pending')
    expect(banner).toHaveTextContent(/Next deadline:.*3 h/)
    expect(screen.getByRole('button', { name: 'Seal orders' })).toBeEnabled()
  })

  it('shows nothing without a rhythm', async () => {
    stubGame({})
    renderGame()
    await screen.findByText('Online game')
    expect(document.querySelector('[data-turn-deadline]')).toBeNull()
  })

  it('says the automatic resolution is engaged and locks the orders once the deadline passed', async () => {
    stubGame({ rhythm, turnDeadline: new Date(Date.now() - 60_000).toISOString() })
    renderGame()

    expect(await screen.findByText('Automatic resolution engaged')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Seal orders' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Save sketch' })).toBeDisabled()
  })

  it('answers resolution_engaged with a clear message, locks the orders and reads the game again', async () => {
    const deadline = new Date(Date.now() + 3_600_000).toISOString()
    const fetchMock = stubGame(
      { rhythm, turnDeadline: deadline },
      () =>
        new Response(
          JSON.stringify({ error: 'resolution_engaged', message: 'engaged' }),
          { status: 409, headers: { 'Content-Type': 'application/json' } },
        ),
    )
    renderGame()

    fireEvent.click(await screen.findByRole('button', { name: 'Seal orders' }))

    expect(
      (await screen.findAllByText(/the automatic resolution is engaged/)).length,
    ).toBeGreaterThan(0)
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Seal orders' })).toBeDisabled(),
    )
    expect(await screen.findByText('Automatic resolution engaged')).toBeInTheDocument()
    // A nudge reads the game again (the first one is the initial load).
    const detailReads = () =>
      fetchMock.mock.calls.filter((call) => String(call[0]).endsWith('/api/games/GAME1'))
        .length
    expect(detailReads()).toBe(1)
    await waitFor(() => expect(detailReads()).toBeGreaterThan(1), { timeout: 4000 })
  })

  it('sends the game revision with the orders', async () => {
    const posted: RequestInit[] = []
    stubGame({ revision: 7 }, () =>
      jsonResponse({
        status: 'draft',
        submitted: [],
        remaining: ['P1', 'P2'],
        state,
        revision: 8,
      }),
    )
    const inner = globalThis.fetch
    vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
      if (String(input).includes('/orders?') && init) posted.push(init)
      return inner(input, init)
    })
    renderGame()
    fireEvent.click(await screen.findByRole('button', { name: 'Seal orders' }))
    await waitFor(() => expect(posted).toHaveLength(1))
    expect(JSON.parse(String(posted[0].body))).toMatchObject({ revision: 7 })
  })
})
