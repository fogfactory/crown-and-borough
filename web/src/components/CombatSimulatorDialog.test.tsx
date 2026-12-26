import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { CombatSimulatorDialog } from '@/components/CombatSimulatorDialog'
import type {
  CombatSimulation,
  CombatSimulationRequest,
  MapData,
  StateData,
} from '@/types'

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
    { noble: 'ROS', line: 2, source: 'chain', code: 'bad', message: 'not adjacent' },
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

/** Adds a territory card to the hypotheses tab, typing its code. */
function addTerritory(code: string) {
  fireEvent.click(screen.getByRole('tab', { name: /Hypotheses/ }))
  fireEvent.change(screen.getByLabelText('Territory code'), { target: { value: code } })
  fireEvent.click(screen.getByRole('button', { name: 'Add a territory' }))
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
    expect(screen.getByLabelText('Orders to simulate')).toHaveValue('ROS A BRU')
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '3')
    expect(screen.queryByTestId('report')).not.toBeInTheDocument()
  })

  it('simulates, shows the resolved map, report and the error on its line, then restarts', async () => {
    const request = renderDialog()
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: 'JEA\nROS A BRU' },
    })
    addTerritory('ros')
    fireEvent.click(screen.getByRole('button', { name: 'Decrease: Troops' }))
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))

    await waitFor(() => expect(screen.getByTestId('report')).toBeInTheDocument())
    expect(request.mock.calls[0][0]).toEqual({
      chains: [{ player: 'P1', noble: 'ROS', text: 'ROS A BRU' }],
      special: '',
      hypotheses: [{ territory: 'ROS', nobles: 0, troops: -1 }],
    })
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '4')
    expect(screen.getByText('Line 2: not adjacent')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '3')
    expect(screen.queryByTestId('report')).not.toBeInTheDocument()
    expect(screen.queryByText('Line 2: not adjacent')).not.toBeInTheDocument()
  })

  it('asks to ignore the calamities of the turn when the box is ticked', async () => {
    const request = renderDialog()
    fireEvent.click(screen.getByRole('tab', { name: 'Hypotheses' }))
    fireEvent.click(screen.getByRole('checkbox', { name: 'Ignore the calamities of the turn' }))
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))

    await waitFor(() => expect(request).toHaveBeenCalled())
    expect(request.mock.calls[0][0]).toMatchObject({ ignoreCalamities: true })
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

  it('accepts orders without a noble header: arrows and errors live while typing', async () => {
    const lineError = {
      noble: 'ROS',
      line: 2,
      source: 'chain',
      code: 'bad',
      message: 'not adjacent',
    }
    const request = vi.fn(
      (body: CombatSimulationRequest) =>
        Promise.resolve({
          ...answer,
          errors: [lineError],
          chains: [
            {
              player: 'P1',
              noble: 'ROS',
              orders: [
                { type: 'attack', position: 'ROS', targets: ['BRU'], liaison: 'single' },
              ],
            },
          ],
          ...(body.preview ? { report: null, state: null } : {}),
        }) as unknown as Promise<CombatSimulation>,
    )
    render(
      <CombatSimulatorDialog
        open
        onOpenChange={() => undefined}
        map={map}
        state={state}
        territoryId="ROS"
        known={{ state, chainDrafts: {}, submission: null, player: 'P1' }}
        request={request}
      />,
    )
    expect(screen.getByTestId('map')).toHaveAttribute('data-intentions', '')
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: '# first\nROS A BRU 1' },
    })

    await waitFor(() =>
      expect(screen.getByTestId('map')).toHaveAttribute('data-intentions', 'attack'),
    )
    expect(request.mock.calls[0][0]).toEqual({
      chains: [{ player: 'P1', noble: 'ROS', text: 'ROS A BRU 1' }],
      special: '',
      hypotheses: [],
      preview: true,
    })
    expect(screen.getByTestId('map')).toHaveAttribute('data-show-intentions', 'true')
    // The error of the server sits on its line before anything was simulated.
    expect(screen.getByText('Line 2: not adjacent')).toBeInTheDocument()
    expect(screen.queryByTestId('report')).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(screen.getByTestId('report')).toBeInTheDocument())
    const run = request.mock.calls.find(([body]) => !body.preview)
    expect(run?.[0].chains).toEqual([{ player: 'P1', noble: 'ROS', text: 'ROS A BRU 1' }])
  })

  it('orders an army that no noble commands, keyed by its territory', async () => {
    const request = renderDialog()
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: 'BRU A ROS' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(request).toHaveBeenCalled())
    expect(request.mock.calls[0][0].chains).toEqual([
      { player: 'P1', noble: 'BRU', text: 'BRU A ROS' },
    ])
    expect(screen.queryByText(/No noble/)).not.toBeInTheDocument()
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

  it('starts the hypotheses empty and adds a territory card by its code', () => {
    renderDialog()
    fireEvent.click(screen.getByRole('tab', { name: 'Hypotheses' }))
    expect(document.querySelector('[data-hypothesis]')).toBeNull()
    const options = [...document.querySelectorAll('datalist option')].map(
      (option) => option.textContent,
    )
    expect(options).toEqual(['ROS — Rosemont', 'BRU — Brisecote'])

    fireEvent.change(screen.getByLabelText('Territory code'), {
      target: { value: 'zzz' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Add a territory' }))
    expect(document.querySelector('[data-hypothesis]')).toBeNull()

    fireEvent.change(screen.getByLabelText('Territory code'), {
      target: { value: 'bru' },
    })
    fireEvent.submit(screen.getByLabelText('Territory code'))
    const card = document.querySelector('[data-hypothesis="BRU"]') as HTMLElement
    expect(card).not.toBeNull()
    expect(card).toHaveTextContent('Brisecote (BRU) · no army')
    expect(screen.getByLabelText('Territory code')).toHaveValue('')
    // Already added: ignored.
    addTerritory('BRU')
    expect(document.querySelectorAll('[data-hypothesis]')).toHaveLength(1)

    addTerritory('ROS')
    expect(document.querySelector('[data-hypothesis="ROS"]')).toHaveTextContent(
      'army of Alice (3 troops)',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Remove Brisecote' }))
    expect(document.querySelector('[data-hypothesis="BRU"]')).toBeNull()
  })

  it('sends the steppers as signed deltas, with the house of a new army', async () => {
    const request = renderDialog()
    addTerritory('BRU')
    const card = document.querySelector('[data-hypothesis="BRU"]') as HTMLElement
    const press = (name: string, times = 1) => {
      for (let i = 0; i < times; i += 1) {
        fireEvent.click(within(card).getByRole('button', { name }))
      }
    }
    press('Increase: Noble')
    press('Decrease: Attack bonus', 2)
    press('Increase: Support bonus')
    expect(within(card).getByRole('group', { name: 'Attack bonus' })).toHaveTextContent(
      '-2',
    )
    // A house is asked for only once troops are added to an empty cell.
    expect(within(card).queryByLabelText('House of the new army')).toBeNull()
    press('Increase: Troops', 2)
    fireEvent.change(within(card).getByLabelText('House of the new army'), {
      target: { value: 'P1' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(request).toHaveBeenCalled())
    expect(request.mock.calls[0][0].hypotheses).toEqual([
      {
        territory: 'BRU',
        owner: 'P1',
        nobles: 1,
        troops: 2,
        attackModifier: -2,
        supportModifier: 1,
      },
    ])
  })

  it('creates no hypothesis card by itself: on open, on another territory, after a restart', () => {
    const { unmount } = render(
      <CombatSimulatorDialog
        open
        onOpenChange={() => undefined}
        map={map}
        state={state}
        territoryId="BRU"
        known={{ state, chainDrafts: {}, submission: null, player: 'P1' }}
        request={vi.fn()}
      />,
    )
    expect(document.querySelector('[data-hypothesis]')).toBeNull()
    unmount()

    renderDialog()
    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    fireEvent.click(screen.getByRole('tab', { name: /Hypotheses/ }))
    expect(document.querySelector('[data-hypothesis]')).toBeNull()
  })

  it('shows the state of the hypotheses on the map as soon as they are set, before Simulate', async () => {
    const request = vi.fn((body: CombatSimulationRequest) =>
      Promise.resolve({
        errors: [],
        warnings: [],
        chains: [],
        report: body.preview ? null : { header: { turn: 3 }, combats: [] },
        state: { ...state, turn: body.preview ? 7 : 8 },
      } as unknown as CombatSimulation),
    )
    render(
      <CombatSimulatorDialog
        open
        onOpenChange={() => undefined}
        map={map}
        state={state}
        territoryId="ROS"
        known={{ state, chainDrafts: {}, submission: null, player: 'P1' }}
        request={request}
      />,
    )
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '3')
    // A card with no delta is no hypothesis: nothing is asked.
    addTerritory('BRU')
    expect(request).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: 'Increase: Troops' }))
    await waitFor(() =>
      expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '7'),
    )
    expect(request).toHaveBeenCalledTimes(1)
    expect(request.mock.calls[0][0]).toMatchObject({
      preview: true,
      chains: [],
      special: '',
      hypotheses: [{ territory: 'BRU', nobles: 0, troops: 1 }],
    })

    // The Simulate answer takes over while it holds...
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() =>
      expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '8'),
    )
    // ...and the hypotheses are frozen until Restart, which keeps them and
    // hands the map back to the preview.
    fireEvent.click(screen.getByRole('tab', { name: /Hypotheses/ }))
    expect(screen.getByRole('button', { name: 'Increase: Troops' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(3))
    await waitFor(() =>
      expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '7'),
    )
  })

  it('adds and removes a card line next to each typed attack with the BO, EM and SO buttons', () => {
    renderDialog()
    expect(screen.getByLabelText('Attacks of the typed orders')).toHaveTextContent(
      'Rosemont (ROS) → Brisecote (BRU)',
    )
    const box = screen.getByLabelText('Orders to simulate')
    const button = (card: string) =>
      document.querySelector(`[data-attack-card="${card}"]`) as HTMLButtonElement
    fireEvent.click(button('BO'))
    fireEvent.click(button('SO'))
    expect(box).toHaveValue('ROS A BRU\nP BO ROS BRU\nP SO ROS - BRU')
    expect(button('BO')).toHaveAttribute('aria-pressed', 'true')
    expect(button('EM')).toHaveAttribute('aria-pressed', 'false')
    expect(button('BO')).toHaveAccessibleName(
      'Play a slaughter card on the attack Rosemont to Brisecote',
    )
    // A second click takes the line away again, and only that one.
    fireEvent.click(button('BO'))
    expect(box).toHaveValue('ROS A BRU\nP SO ROS - BRU')

    // Rows follow the text: no attack, no row.
    fireEvent.change(box, { target: { value: 'JEA' } })
    expect(screen.queryByLabelText('Attacks of the typed orders')).toBeNull()
  })

  it('locks the editing once the turn is played, until Restart', async () => {
    const request = renderDialog()
    addTerritory('BRU')
    fireEvent.click(screen.getByRole('button', { name: 'Increase: Troops' }))
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(screen.getByTestId('report')).toBeInTheDocument())
    const calls = request.mock.calls.length

    expect(screen.getByRole('button', { name: 'Simulate' })).toBeDisabled()
    expect(screen.getByLabelText('Orders to simulate')).toBeDisabled()
    expect(document.querySelector('[data-attack-card="BO"]')).toBeDisabled()
    expect(screen.getByLabelText('Territory code')).toBeDisabled()
    expect(
      screen.getByRole('button', { name: 'Add a territory', hidden: true }),
    ).toBeDisabled()
    expect(
      screen.getByRole('button', { name: 'Decrease: Troops', hidden: true }),
    ).toBeDisabled()
    expect(screen.getByRole('button', { name: /^Remove /, hidden: true })).toBeDisabled()
    // Nothing is asked of the server while locked, and the answer stays.
    await new Promise((resolve) => setTimeout(resolve, 600))
    expect(request).toHaveBeenCalledTimes(calls)
    expect(screen.getByTestId('map')).toHaveAttribute('data-turn', '4')

    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    expect(screen.getByRole('button', { name: 'Simulate' })).toBeEnabled()
    expect(screen.getByLabelText('Orders to simulate')).toBeEnabled()
    expect(
      screen.getByRole('button', { name: 'Decrease: Troops', hidden: true }),
    ).toBeEnabled()
  })

  it('restarts on the text the Simulate button was given, not on the opening orders', async () => {
    renderDialog()
    const field = screen.getByLabelText('Orders to simulate') as HTMLTextAreaElement
    fireEvent.change(field, { target: { value: 'ROS A CHA' } })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(screen.getByTestId('report')).toBeInTheDocument())

    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    expect(
      (screen.getByLabelText('Orders to simulate') as HTMLTextAreaElement).value,
    ).toBe('ROS A CHA')
  })

  it('lets no more troops or nobles be taken away than there are, and counts quick clicks', () => {
    renderDialog()
    addTerritory('BRU')
    const less = (name: string) =>
      screen.getByRole('button', { name: `Decrease: ${name}` })
    const more = (name: string) =>
      screen.getByRole('button', { name: `Increase: ${name}` })
    // BRU holds no army in the fixture: nothing to take away.
    expect(less('Troops')).toBeDisabled()
    fireEvent.click(more('Troops'))
    fireEvent.click(more('Troops'))
    expect(screen.getAllByText('+2').length).toBeGreaterThan(0)
    expect(less('Troops')).toBeEnabled()
  })

  it('does not lock when nothing could be resolved or the run failed', async () => {
    const { ApiError } = await import('@/lib/api')
    const request = vi
      .fn()
      .mockRejectedValueOnce(
        new ApiError(422, 'nothing_to_resolve', 'nothing', { errors: [], warnings: [] }),
      )
      .mockRejectedValueOnce(new Error('boom'))
    renderDialog(request)
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(await screen.findByText(/Nothing could be resolved/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Simulate' })).toBeEnabled()
    expect(screen.getByLabelText('Orders to simulate')).toBeEnabled()

    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(await screen.findByText(/boom/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Simulate' })).toBeEnabled()
  })

  it('marks the hypotheses tab once a delta is set, and keeps the cards through a restart', () => {
    renderDialog()
    expect(document.querySelector('[data-hypotheses-badge]')).toBeNull()
    addTerritory('ROS')
    // A card with every delta at zero is no hypothesis.
    expect(document.querySelector('[data-hypotheses-badge]')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Increase: Troops' }))
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
    expect(screen.getByRole('tab', { name: /Orders/ })).toHaveAttribute(
      'aria-selected',
      'true',
    )
    expect(document.querySelector('[data-hypotheses-badge]')).not.toBeNull()
    expect(
      within(document.querySelector('[data-hypothesis="ROS"]') as HTMLElement).getByRole(
        'group',
        { name: 'Troops', hidden: true },
      ),
    ).toHaveTextContent('+1')
  })

  it('sends the card lines as the special text and keeps them out of the chains', async () => {
    const request = renderDialog()
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: 'P BO ROS BRU\nROS A BRU 1\nD C XYZ\n\nBRU A ROS' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    await waitFor(() => expect(request).toHaveBeenCalled())
    expect(request.mock.calls[0][0]).toEqual({
      chains: [
        { player: 'P1', noble: 'ROS', text: 'ROS A BRU 1' },
        { player: 'P1', noble: 'BRU', text: 'BRU A ROS' },
      ],
      special: 'P BO ROS BRU\n\nD C XYZ',
      hypotheses: [],
    })
    // A card line is no stray order.
    expect(screen.queryByText(/An order starts with/)).not.toBeInTheDocument()
  })

  it('previews a card line alone and shows its error on that line of the box', async () => {
    const request = vi.fn((body: CombatSimulationRequest) =>
      Promise.resolve({
        ...answer,
        errors: [
          { line: 2, source: 'special', code: 'card_missing', message: 'no card' },
        ],
        ...(body.preview ? { report: null, state: null } : {}),
      } as unknown as CombatSimulation),
    )
    renderDialog(request)
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: '# note\nP BO ROS BRU' },
    })
    expect(await screen.findByText('Line 2: no card')).toBeInTheDocument()
    expect(request.mock.calls[0][0]).toEqual({
      chains: [],
      special: '\nP BO ROS BRU',
      hypotheses: [],
      preview: true,
    })
    // The line goes once the text moves on.
    fireEvent.change(screen.getByLabelText('Orders to simulate'), {
      target: { value: '# note\nP BO ROS BRU\n' },
    })
    expect(screen.queryByText('Line 2: no card')).not.toBeInTheDocument()
  })

  it('shows the message of a refused hypothesis', async () => {
    const request = vi
      .fn()
      .mockRejectedValue(new Error('cards: justice cannot be assumed'))
    renderDialog(request)
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(await screen.findByText(/justice cannot be assumed/)).toBeInTheDocument()
  })

  it.each([true, false])(
    'opens the report tab once the simulation answers (desktop: %s), restart goes back to the orders',
    async (desktop) => {
      stubViewport(desktop)
      renderDialog()
      expect(screen.getByRole('tab', { name: 'Simulated report' })).toHaveAttribute(
        'aria-selected',
        'false',
      )
      fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
      await waitFor(() =>
        expect(screen.getByRole('tab', { name: 'Simulated report' })).toHaveAttribute(
          'aria-selected',
          'true',
        ),
      )
      expect(screen.getByTestId('report')).toBeVisible()
      expect(document.querySelector('[data-simulator-report-pane]')).toBeNull()
      fireEvent.click(screen.getByRole('button', { name: 'Restart' }))
      expect(screen.getByRole('tab', { name: /Orders/ })).toHaveAttribute(
        'aria-selected',
        'true',
      )
    },
  )

  it('writes the territory selected on the map into the orders', () => {
    renderDialog()
    fireEvent.click(screen.getByRole('button', { name: 'select BRU' }))
    fireEvent.click(screen.getByRole('button', { name: 'Use for the order' }))
    expect(screen.getByLabelText('Orders to simulate')).toHaveValue('ROS A BRU BRU')
  })
})
