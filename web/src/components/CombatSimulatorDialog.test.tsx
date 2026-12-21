import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { CombatSimulatorDialog } from '@/components/CombatSimulatorDialog'
import type { CombatSimulation, MapData, StateData } from '@/types'

vi.mock('@/components/MapViewer', () => ({
  MapViewer: ({
    state,
    onSelect,
    intentions = [],
    showIntentions,
  }: {
    state: StateData
    onSelect?: (id: string | null) => void
    intentions?: Array<{ type: string }>
    showIntentions?: boolean
  }) => (
    <div
      data-testid="map"
      data-turn={state.turn}
      data-intentions={intentions.map((item) => item.type).join(',')}
      data-show-intentions={String(showIntentions)}
    >
      <button type="button" onClick={() => onSelect?.('BRU')}>
        select BRU
      </button>
    </div>
  ),
}))
vi.mock('@/components/ReportPanel', () => ({
  ReportPanel: () => <div data-testid="report" />,
}))

const map = {
  territories: [
    {
      id: 'ROS',
      name: 'Rosemont',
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
      points: [
        [50, 0],
        [100, 0],
        [100, 50],
        [50, 50],
      ],
      borders: [{ id: 'ROS', kind: 'none' }],
    },
  ],
} as unknown as MapData

const state = {
  turn: 3,
  season: 'summer',
  phase: 'regular',
  players: [{ id: 'P1', name: 'Alice' }],
  nobles: [{ code: 'JEA', name: 'Jean', owner: 'P1', location: 'ROS' }],
  territories: [
    {
      id: 'ROS',
      owner: 'P1',
      infrastructures: [],
      army: { owner: 'P1', size: 3, chain: null },
    },
    { id: 'BRU', owner: null, infrastructures: [], army: null },
  ],
} as unknown as StateData

const answer = {
  errors: [
    { noble: 'JEA', line: 2, source: 'chain', code: 'bad', message: 'not adjacent' },
  ],
  warnings: [],
  report: { header: { turn: 3 }, combats: [{ territory: 'BRU' }] },
  state: { ...state, turn: 4 },
} as unknown as CombatSimulation

function renderDialog(request = vi.fn().mockResolvedValue(answer)) {
  render(
    <CombatSimulatorDialog
      open
      onOpenChange={() => undefined}
      map={map}
      state={state}
      territoryId="ROS"
      known={{ state, chainDrafts: { JEA: 'ROS A BRU' }, submission: null, player: 'P1' }}
      request={request}
    />,
  )
  return request
}

/** Makes the viewport a phone (or a desktop) for `useIsDesktop`. */
function stubViewport(desktop: boolean) {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: desktop,
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }))
}

describe('CombatSimulatorDialog', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('pre-fills the known orders and starts on the current state', () => {
    renderDialog()
    expect(screen.getByLabelText('Orders to simulate')).toHaveValue('JEA\nROS A BRU')
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '3')
    expect(screen.queryByTestId('report')).not.toBeInTheDocument()
  })

  it('simulates, shows the resolved map, report and the error on its line, then restarts', async () => {
    const request = renderDialog()
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: 'JEA\nROS A BRU' },
    })
    fireEvent.change(screen.getAllByPlaceholderText('0')[0], { target: { value: '-1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))

    await waitFor(() => expect(screen.getByTestId('report')).toBeInTheDocument())
    expect(request.mock.calls[0][0]).toEqual({
      chains: [{ player: 'P1', noble: 'JEA', text: 'JEA\nROS A BRU' }],
      special: [],
      hypotheses: [{ territory: 'ROS', nobles: { add: [], remove: [] }, troops: -1 }],
    })
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '4')
    expect(screen.getByText('Line 2: not adjacent')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '3')
    expect(screen.queryByTestId('report')).not.toBeInTheDocument()
    expect(screen.queryByText('Line 2: not adjacent')).not.toBeInTheDocument()
  })

  it('keeps drawing the attacks and supports of every house over the resolved map', async () => {
    const twoHouses = {
      ...state,
      players: [
        { id: 'P1', name: 'Alice', color: '#a84632' },
        { id: 'P2', name: 'Bob', color: '#2f5d8a' },
      ],
      nobles: [
        { code: 'JEA', name: 'Jean', owner: 'P1', location: 'ROS', status: 'free' },
        { code: 'GUY', name: 'Guy', owner: 'P2', location: 'BRU', status: 'free' },
      ],
      territories: [
        state.territories[0],
        {
          id: 'BRU',
          owner: 'P2',
          infrastructures: [],
          army: { owner: 'P2', size: 2, chain: null },
        },
      ],
    } as unknown as StateData
    const chains = [
      {
        player: 'P1',
        noble: 'JEA',
        orders: [
          { type: 'attack', position: 'ROS', targets: ['BRU'], liaison: 'single' },
        ],
      },
      {
        player: 'P2',
        noble: 'GUY',
        orders: [
          { type: 'attack', position: 'BRU', targets: ['ROS'], liaison: 'single' },
        ],
      },
    ]
    const request = vi
      .fn()
      .mockResolvedValue({ ...answer, errors: [], chains } as unknown as CombatSimulation)
    render(
      <CombatSimulatorDialog
        open
        onOpenChange={() => undefined}
        map={map}
        state={twoHouses}
        territoryId="ROS"
        known={{
          state: twoHouses,
          chainDrafts: { JEA: 'ROS A BRU' },
          submission: null,
          player: 'P1',
        }}
        request={request}
      />,
    )
    expect(screen.getByTestId('map')).toHaveAttribute('data-intentions', '')

    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() =>
      expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '4'),
    )

    expect(screen.getByTestId('map')).toHaveAttribute('data-intentions', 'attack,attack')
    expect(screen.getByTestId('map')).not.toHaveAttribute('data-show-intentions', 'false')
  })

  it('accepts orders without a noble header: arrows live while typing, errors on the typed lines', async () => {
    const previewRequest = vi.fn().mockResolvedValue({
      errors: [],
      winter: [],
      chains: [
        {
          noble: 'JEA',
          orders: [
            { type: 'attack', position: 'ROS', targets: ['BRU'], liaison: 'single' },
          ],
        },
      ],
    })
    const request = vi.fn().mockResolvedValue({
      ...answer,
      errors: [
        { noble: 'JEA', line: 2, source: 'chain', code: 'bad', message: 'not adjacent' },
      ],
    } as unknown as CombatSimulation)
    render(
      <CombatSimulatorDialog
        open
        onOpenChange={() => undefined}
        map={map}
        state={state}
        territoryId="ROS"
        known={{ state, chainDrafts: {}, submission: null, player: 'P1' }}
        request={request}
        previewRequest={previewRequest}
      />,
    )
    expect(screen.getByTestId('map')).toHaveAttribute('data-intentions', '')
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: '# first\nROS A BRU 1' },
    })

    await waitFor(() =>
      expect(screen.getByTestId('map')).toHaveAttribute('data-intentions', 'attack'),
    )
    expect(previewRequest.mock.calls[0][0].chains).toEqual([
      { noble: 'JEA', text: 'JEA\nROS A BRU 1' },
    ])
    expect(screen.getByTestId('map')).toHaveAttribute('data-show-intentions', 'true')

    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() =>
      expect(screen.getByText('Line 2: not adjacent')).toBeInTheDocument(),
    )
    expect(request.mock.calls[0][0].chains).toEqual([
      { player: 'P1', noble: 'JEA', text: 'JEA\nROS A BRU 1' },
    ])
  })

  it('says that no noble stands on the origin of the first order', () => {
    renderDialog()
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: 'BRU A ROS' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(screen.getByText('Line 1: No noble on this territory.')).toBeInTheDocument()
  })

  it('shows a short message when the report holds no combat', async () => {
    const quiet = {
      ...answer,
      errors: [],
      report: {
        header: { turn: 3 },
        combats: [],
        orders: [],
        movements: [],
        moves: [],
        nobles: [],
        seasonEffects: [],
        cards: [],
      },
    } as unknown as CombatSimulation
    renderDialog(vi.fn().mockResolvedValue(quiet))
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() =>
      expect(screen.getByText('No combat: nothing came to blows.')).toBeInTheDocument(),
    )
    expect(screen.queryByTestId('report')).not.toBeInTheDocument()
  })

  it('marks the hypotheses tab once one is typed and keeps it through a restart', async () => {
    renderDialog()
    expect(document.querySelector('[data-hypotheses-badge]')).toBeNull()
    fireEvent.click(screen.getByRole('tab', { name: 'Hypotheses' }))
    fireEvent.change(screen.getAllByPlaceholderText('0')[0], { target: { value: '2' } })
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    // The restart goes back to the orders, but the hypothesis stays.
    expect(screen.getByRole('tab', { name: /Orders/ })).toHaveAttribute(
      'aria-selected',
      'true',
    )
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()
    expect(screen.getAllByPlaceholderText('0')[0]).toHaveValue(2)
  })

  it('sends the assumed cards and the typed card orders, marks the tab and keeps them through a restart', async () => {
    const request = renderDialog()
    expect(document.querySelector('[data-hypotheses-badge]')).toBeNull()
    fireEvent.click(screen.getByRole('tab', { name: 'Hypotheses' }))
    fireEvent.change(screen.getByLabelText('Card'), { target: { value: 'ambush' } })
    fireEvent.change(screen.getByLabelText('Count'), { target: { value: '2' } })
    fireEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()
    fireEvent.change(screen.getByLabelText('Card orders of Alice'), {
      target: { value: 'P AM ROS BRU' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(request).toHaveBeenCalled())
    expect(request.mock.calls[0][0]).toMatchObject({
      special: [{ player: 'P1', text: 'P AM ROS BRU' }],
      cards: [{ player: 'P1', kind: 'ambush', count: 2 }],
    })

    fireEvent.click(await screen.findByRole('button', { name: 'Restart' }))
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()
    fireEvent.click(screen.getByRole('tab', { name: /Hypotheses/ }))
    expect(screen.getByLabelText('Card orders of Alice')).toHaveValue('P AM ROS BRU')
    expect(document.querySelector('[data-assumed-card="P1:ambush"]')).not.toBeNull()
  })

  it('lights the tab for card orders alone and shows their errors on the house', async () => {
    const request = vi.fn().mockResolvedValue({
      ...answer,
      errors: [
        {
          player: 'P1',
          line: 1,
          source: 'special',
          code: 'card_missing',
          message: 'no card',
        },
      ],
    })
    renderDialog(request)
    fireEvent.click(screen.getByRole('tab', { name: 'Hypotheses' }))
    fireEvent.change(screen.getByLabelText('Card orders of Alice'), {
      target: { value: 'P BO ROS BRU' },
    })
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(await screen.findByText('Line 1: no card')).toBeInTheDocument()
    expect(request.mock.calls[0][0].cards).toBeUndefined()
  })

  it('shows the message of a refused hypothesis', async () => {
    const request = vi
      .fn()
      .mockRejectedValue(new Error('cards: justice cannot be assumed'))
    renderDialog(request)
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(await screen.findByText(/justice cannot be assumed/)).toBeInTheDocument()
  })

  it('shows the report next to the orders on a desktop', async () => {
    stubViewport(true)
    renderDialog()
    expect(screen.queryByRole('tab', { name: 'Simulated report' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(screen.getByTestId('report')).toBeInTheDocument())
    expect(screen.getByRole('tab', { name: /Orders/ })).toHaveAttribute(
      'aria-selected',
      'true',
    )
  })

  it('opens the report tab of a phone once the simulation answers', async () => {
    stubViewport(false)
    renderDialog()
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() =>
      expect(screen.getByRole('tab', { name: 'Simulated report' })).toHaveAttribute(
        'aria-selected',
        'true',
      ),
    )
    expect(screen.getByTestId('report')).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    expect(screen.getByRole('tab', { name: /Orders/ })).toHaveAttribute(
      'aria-selected',
      'true',
    )
  })

  it('writes the territory selected on the map into the orders', () => {
    renderDialog()
    fireEvent.click(screen.getByRole('button', { name: 'select BRU' }))
    fireEvent.click(screen.getByRole('button', { name: 'Use for the order' }))
    expect(screen.getByLabelText('Orders to simulate')).toHaveValue('JEA\nROS A BRU BRU')
  })
})
