import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

const firestoreHarness = vi.hoisted(() => ({
  services: { firestore: {} },
  snapshots: [] as Array<{
    next: (snapshot: unknown) => void
    error: (error: { code: string; message: string }) => void
  }>,
  unsubscribes: [] as Array<ReturnType<typeof vi.fn>>,
}))

vi.mock('@/lib/firebase', () => ({
  getFirebaseServices: () => firestoreHarness.services,
}))

vi.mock('firebase/firestore', () => ({
  collection: vi.fn((...path: string[]) => ({ path })),
  doc: vi.fn((...path: string[]) => ({ path })),
  onSnapshot: vi.fn(
    (
      _reference: unknown,
      _options: unknown,
      next: (snapshot: unknown) => void,
      error: (error: { code: string; message: string }) => void,
    ) => {
      firestoreHarness.snapshots.push({ next, error })
      const unsubscribe = vi.fn()
      firestoreHarness.unsubscribes.push(unsubscribe)
      return unsubscribe
    },
  ),
  orderBy: vi.fn((field: string, direction: string) => ({ field, direction })),
  query: vi.fn((...parts: unknown[]) => ({ parts })),
  where: vi.fn((field: string, operator: string, value: string) => ({
    field,
    operator,
    value,
  })),
}))

import {
  normalizeGameSummary,
  normalizeStateData,
  useGameListSubscription,
  useGameSubscription,
} from '@/lib/subscription'

afterEach(() => {
  firestoreHarness.snapshots.length = 0
  firestoreHarness.unsubscribes.length = 0
})

const state = {
  turn: 1,
  season: 'spring',
  players: [{ id: 'P1', name: 'Alice', color: '#a84632' }],
  territories: [],
  nobles: [],
}

describe('Firestore game subscriptions', () => {
  it('forwards every projected state field, winter aids and titles included', () => {
    const winterAids = {
      excommunicable: [],
      liftable: [],
      buyableCardinals: [],
      cardinalCost: 4,
      inquirers: [],
      inquiryCosts: {},
      trialJudges: [],
      fiefSites: [
        {
          territories: ['AAA', 'BBB', 'CCC'],
          castles: ['AAA'],
          edges: [
            { from: 'AAA', to: 'BBB' },
            { from: 'BBB', to: 'CCC' },
          ],
        },
      ],
      fiefCostPerTerritory: 2,
      rituals: [],
    }
    const fiefs = [
      {
        capital: 'AAA',
        title: 'barony',
        territories: ['AAA', 'BBB', 'CCC'],
        owner: 'P1',
      },
    ]
    const normalized = normalizeStateData({
      ...state,
      season: 'winter',
      winterAids,
      fiefs,
      king: 'KNG',
      pope: 'POP',
      cardinals: ['CAR'],
      victory: 'malformed',
    })
    expect(normalized).toMatchObject({
      season: 'winter',
      winterAids,
      fiefs,
      king: 'KNG',
      pope: 'POP',
      cardinals: ['CAR'],
    })
    // Fields with a type check still get it: a malformed one is dropped or defaulted.
    expect(normalized).not.toHaveProperty('victory')
    expect(normalized?.specialHand).toEqual([])
  })

  it('reads the public orders status of every house, without any content', () => {
    const summary = normalizeGameSummary(
      {
        id: 'game-1',
        ownerUid: 'alice-uid',
        players: [
          { id: 'P1', name: 'Alice', color: '#a84632', actorId: 'alice-uid' },
          { id: 'P2', name: 'Bob', color: '#2d5f9e', actorId: 'bob-uid' },
          { id: 'P3', name: 'Cid', color: '#376341', actorId: 'cid-uid' },
        ],
        submittedUids: ['alice-uid'],
        draftUids: ['bob-uid'],
      },
      'game-1',
      'alice-uid',
    )

    expect(
      summary.players.map(({ id, submitted, ordersStatus }) => [
        id,
        submitted,
        ordersStatus,
      ]),
    ).toEqual([
      ['P1', true, 'submitted'],
      ['P2', false, 'draft'],
      ['P3', false, 'pending'],
    ])
  })

  it('normalizes the public summary without exposing raw document concerns to the UI', () => {
    expect(
      normalizeGameSummary(
        {
          id: 'game-1',
          ownerUid: 'alice-uid',
          memberUids: ['alice-uid'],
          players: [{ id: 'P1', name: 'Alice', color: '#a84632', actorId: 'alice-uid' }],
          submittedUids: ['alice-uid'],
          revision: 4,
          turn: 2,
          season: 'summer',
          status: 'playing',
        },
        'game-1',
        'alice-uid',
      ),
    ).toEqual({
      id: 'game-1',
      name: 'Crown & Borough',
      seed: '',
      currentPlayer: 'P1',
      canInvite: true,
      status: 'playing',
      winner: null,
      players: [
        {
          id: 'P1',
          name: 'Alice',
          color: '#a84632',
          actorId: 'alice-uid',
          submitted: true,
          ordersStatus: 'submitted',
          required: true,
        },
      ],
      turn: 2,
      season: 'summer',
      yearCount: 10,
      scores: {},
      revision: 4,
    })
  })

  it('reports a game as waiting while its lobby is open', () => {
    const data = {
      id: 'game-1',
      incognito: true,
      phase: 'lobby',
      players: [
        { id: 'P1', name: 'P1', color: '#a84632', actorId: 'alice-uid' },
        { id: 'P2', name: 'P2', color: '#2d5f9e', actorId: 'slot:P2', nameLocked: true },
      ],
    }
    expect(normalizeGameSummary(data, 'game-1')).toMatchObject({
      incognito: true,
      started: false,
      seated: 1,
    })
    const started = normalizeGameSummary(
      {
        ...data,
        phase: 'started',
        players: [
          { ...data.players[0], accountName: 'Alice' },
          { ...data.players[1], actorId: 'bob-uid' },
        ],
      },
      'game-1',
    )
    expect(started).toMatchObject({ started: true, seated: 2 })
    expect(started.players[1]).toMatchObject({ nameLocked: true })
    expect(started.players[0]).toMatchObject({ accountName: 'Alice' })
    expect(normalizeGameSummary({ id: 'g', players: [] }, 'g').started).toBeUndefined()
  })

  it('reads the REST lobby of the caller', () => {
    const summary = normalizeGameSummary(
      {
        id: 'game-1',
        started: false,
        seated: 1,
        lobby: {
          seedCandidates: [
            { index: 0, seed: 'aa' },
            { index: 1, seed: 'bb' },
          ],
          seedRanking: [1, 0],
          houseName: 'House Stark',
          armsPreferences: {
            tinctures: ['pers', 'bogus', 'pers', 'rose'],
            tincturesLast: ['rose', 'sable', 'sable', 'pers'],
            charges: ['none'],
            chargesLast: ['none', 'bend', 'nope'],
            chargeColor: 'rose',
            meuble: 'unicorn',
            meubleColor: 'gold',
          },
        },
        players: [],
      },
      'game-1',
    )
    expect(summary.lobby).toEqual({
      seedCandidates: [
        { index: 0, seed: 'aa' },
        { index: 1, seed: 'bb' },
      ],
      seedRanking: [1, 0],
      houseName: 'House Stark',
      armsPreferences: {
        tinctures: ['pers', 'rose'],
        tincturesLast: ['sable'],
        charges: ['none'],
        chargesLast: ['bend'],
        chargeColor: 'rose',
        meuble: 'unicorn',
        meubleColor: '',
      },
      awaitingCreator: false,
    })
  })

  it('marks a player absent from requiredUids as having nothing to submit', () => {
    const summary = normalizeGameSummary(
      {
        id: 'game-1',
        players: [
          { id: 'P1', name: 'Alice', color: '#a84632', actorId: 'alice-uid' },
          { id: 'P2', name: 'Bob', color: '#2d5f9e', actorId: 'bob-uid' },
        ],
        submittedUids: [],
        requiredUids: ['alice-uid'],
        revision: 1,
        turn: 3,
        season: 'summer',
        status: 'playing',
      },
      'game-1',
    )
    expect(summary.players).toEqual([
      expect.objectContaining({ id: 'P1', required: true }),
      expect.objectContaining({ id: 'P2', required: false }),
    ])
  })

  it('subscribes to the public summary and only the current UID private view', async () => {
    const { result, unmount } = renderHook(() =>
      useGameSubscription('game-1', 'alice-uid'),
    )
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(2))

    act(() => {
      firestoreHarness.snapshots[0]?.next({
        exists: () => true,
        data: () => ({
          id: 'game-1',
          memberUids: ['alice-uid'],
          players: [{ id: 'P1', name: 'Alice', color: '#a84632', actorId: 'alice-uid' }],
          revision: 1,
          turn: 1,
          season: 'spring',
          status: 'playing',
        }),
      })
      firestoreHarness.snapshots[1]?.next({
        exists: () => true,
        data: () => ({
          gameId: 'game-1',
          uid: 'alice-uid',
          revision: 1,
          turn: 1,
          season: 'spring',
          state,
        }),
      })
    })

    await waitFor(() => {
      expect(result.current.summary?.id).toBe('game-1')
      expect(result.current.view?.uid).toBe('alice-uid')
    })
    unmount()
    expect(firestoreHarness.unsubscribes[0]).toHaveBeenCalledOnce()
    expect(firestoreHarness.unsubscribes[1]).toHaveBeenCalledOnce()
  })

  it('ignores snapshots older than a REST response revision', async () => {
    const { result } = renderHook(() => useGameSubscription('game-1', 'alice-uid', 4))
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(2))

    act(() => {
      firestoreHarness.snapshots[0]?.next({
        exists: () => true,
        data: () => ({
          id: 'game-1',
          memberUids: ['alice-uid'],
          players: [],
          revision: 3,
          turn: 2,
          season: 'summer',
          status: 'playing',
        }),
      })
      firestoreHarness.snapshots[1]?.next({
        exists: () => true,
        data: () => ({ gameId: 'game-1', uid: 'alice-uid', revision: 3, state }),
      })
    })

    expect(result.current.summary).toBeNull()
    expect(result.current.view).toBeNull()
  })

  it('cleans both listeners when Firestore denies access', async () => {
    const { result } = renderHook(() => useGameSubscription('game-1', 'alice-uid'))
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(2))

    act(() => {
      firestoreHarness.snapshots[0]?.error({
        code: 'permission-denied',
        message: 'denied',
      })
    })

    await waitFor(() => expect(result.current.error?.code).toBe('permission-denied'))
    expect(firestoreHarness.unsubscribes[0]).toHaveBeenCalledOnce()
    expect(firestoreHarness.unsubscribes[1]).toHaveBeenCalledOnce()
  })

  it('switches a non-playing creator from the player view to the observer view', async () => {
    const { result, unmount } = renderHook(() =>
      useGameSubscription('game-1', 'host-uid'),
    )
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(2))

    act(() => {
      firestoreHarness.snapshots[0]?.next({
        exists: () => true,
        data: () => ({
          id: 'game-1',
          memberUids: ['host-uid'],
          spectatorUid: 'host-uid',
          players: [],
          revision: 1,
          turn: 1,
          season: 'spring',
          status: 'playing',
        }),
      })
    })
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(3))

    act(() => {
      firestoreHarness.snapshots[2]?.next({
        exists: () => true,
        data: () => ({
          gameId: 'game-1',
          uid: 'host-uid',
          revision: 1,
          turn: 1,
          season: 'spring',
          state,
        }),
      })
    })

    await waitFor(() => {
      expect(result.current.summary?.spectator).toBe(true)
      expect(result.current.view?.uid).toBe('host-uid')
    })
    unmount()
    expect(firestoreHarness.unsubscribes[1]).toHaveBeenCalledTimes(2)
    expect(firestoreHarness.unsubscribes[2]).toHaveBeenCalledOnce()
  })

  it('keeps two game subscriptions isolated from each other', async () => {
    const first = renderHook(() => useGameSubscription('game-1', 'alice-uid'))
    const second = renderHook(() => useGameSubscription('game-2', 'alice-uid'))
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(4))

    act(() => {
      firestoreHarness.snapshots[0]?.next({
        exists: () => true,
        data: () => ({
          id: 'game-1',
          memberUids: ['alice-uid'],
          players: [],
          revision: 1,
        }),
      })
      firestoreHarness.snapshots[1]?.next({
        exists: () => true,
        data: () => ({ gameId: 'game-1', uid: 'alice-uid', revision: 1, state }),
      })
      firestoreHarness.snapshots[2]?.next({
        exists: () => true,
        data: () => ({
          id: 'game-2',
          memberUids: ['alice-uid'],
          players: [],
          revision: 2,
        }),
      })
      firestoreHarness.snapshots[3]?.next({
        exists: () => true,
        data: () => ({ gameId: 'game-2', uid: 'alice-uid', revision: 2, state }),
      })
    })

    await waitFor(() => {
      expect(first.result.current.summary?.id).toBe('game-1')
      expect(second.result.current.summary?.id).toBe('game-2')
      expect(first.result.current.view?.gameId).toBe('game-1')
      expect(second.result.current.view?.gameId).toBe('game-2')
    })
    first.unmount()
    second.unmount()
  })

  it('uses the membership query for the home list and stops it on permission errors', async () => {
    const { result } = renderHook(() => useGameListSubscription('alice-uid'))
    await waitFor(() => expect(firestoreHarness.snapshots).toHaveLength(1))

    act(() => {
      firestoreHarness.snapshots[0]?.next({
        docs: [
          {
            id: 'game-1',
            data: () => ({ id: 'game-1', name: 'First game', players: [], revision: 1 }),
          },
        ],
      })
    })
    await waitFor(() => expect(result.current.games[0]?.id).toBe('game-1'))

    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    act(() => {
      firestoreHarness.snapshots[0]?.error({
        code: 'permission-denied',
        message: 'denied',
      })
    })
    await waitFor(() => expect(result.current.error?.code).toBe('permission-denied'))
    expect(firestoreHarness.unsubscribes[0]).toHaveBeenCalledOnce()
    expect(warn).toHaveBeenCalledWith('game list listener failed: permission-denied')
    warn.mockRestore()
  })
})

describe('rhythm and deadline of a game', () => {
  const rhythm = { mode: 'sliding', maxHours: 48 }

  it('reads the deadline of a REST view (ISO string)', () => {
    const summary = normalizeGameSummary(
      { id: 'g', rhythm, turnDeadline: '2030-01-01T10:00:00Z' },
      'g',
    )
    expect(summary.rhythm).toEqual(rhythm)
    expect(summary.turnDeadline).toBe('2030-01-01T10:00:00Z')
  })

  it('reads the deadline of the Firestore document (timestamp)', () => {
    const summary = normalizeGameSummary(
      {
        rhythm: {
          mode: 'daily',
          everyDays: 2,
          timeOfDay: '18:00',
          timezone: 'Europe/Paris',
        },
        deadlineAt: { toDate: () => new Date('2030-01-01T17:00:00Z') },
      },
      'g',
    )
    expect(summary.rhythm).toMatchObject({ mode: 'daily', everyDays: 2 })
    expect(summary.turnDeadline).toBe('2030-01-01T17:00:00.000Z')
  })

  it('carries nothing without a rhythm', () => {
    const summary = normalizeGameSummary({ id: 'g' }, 'g')
    expect(summary).not.toHaveProperty('rhythm')
    expect(summary).not.toHaveProperty('turnDeadline')
  })
})
