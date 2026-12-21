import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { SelectedTerritoryDetails } from '@/components/SelectedTerritoryDetails'
import type { MapData, StateData, SupplyLine, TransferLine } from '@/types'
import { withText } from '@/test/text'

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
  regions: [{ id: 'ROS', seed: 'ROS', territories: ['ROS'] }],
}

const state: StateData = {
  turn: 1,
  season: 'spring',
  phase: 'regular',
  players: [
    { id: 'P1', name: 'Alice', color: '#a84632', capitalTerritory: 'ROS' },
    { id: 'P2', name: 'P2', color: '#2d5f9e' },
  ],
  territories: [
    {
      id: 'ROS',
      owner: 'P2',
      resources: 3,
      army: {
        owner: 'P2',
        size: 4,
        chain: {
          noble: 'JEA',
          currentIndex: 1,
          orders: [
            { type: 'attack', position: 'ROS', targets: ['BRU'], liaison: 'single' },
            { type: 'pillage', position: 'ROS', liaison: 'loop' },
          ],
        },
      },
      infrastructures: [{ type: 'castle', level: 2 }],
    },
  ],
  nobles: [
    {
      id: 'N1',
      code: 'JEA',
      name: 'Jean de Rosemont',
      owner: 'P2',
      location: 'ROS',
      status: 'free',
    },
    {
      id: 'N2',
      code: 'ROB',
      name: 'Robert de Rosemont',
      owner: 'P1',
      location: 'ROS',
      status: 'hostage',
    },
  ],
}

const armySupply: SupplyLine = {
  kind: 'army',
  territory: 'ROS',
  armyOwner: 'P2',
  armySize: 4,
  terrainProduction: 3,
  localProduction: 3,
  rations: 5,
  totalDemand: 8,
  demand: 3,
  source: 'BRU',
  distance: 2,
  path: ['BRU', 'ROS'],
  reachable: ['ROS', 'BRU'],
  selfSupplied: false,
}

const transferLine: TransferLine = {
  kind: 'transfer',
  source: 'ROS',
  target: 'BRU',
  armyOwner: 'P2',
  path: ['ROS', 'BRU'],
  reachable: true,
  distance: 1,
  reachableTerritories: ['ROS', 'BRU'],
}

describe('SelectedTerritoryDetails', () => {
  it('offers the combat simulator only when it is given', () => {
    const props = {
      state,
      selectedTerritory: map.territories[0],
      selectedState: state.territories[0],
      selectedSupplyLine: null,
      sourceTerritory: null,
      supplyLoading: false,
      supplyError: null,
    }
    const { rerender } = render(<SelectedTerritoryDetails {...props} />)
    expect(screen.queryByRole('button', { name: 'Simulate' })).not.toBeInTheDocument()

    const onSimulate = vi.fn()
    rerender(<SelectedTerritoryDetails {...props} onSimulate={onSimulate} />)
    fireEvent.click(screen.getByRole('button', { name: 'Simulate' }))
    expect(onSimulate).toHaveBeenCalledTimes(1)
  })

  it('breaks the local production down with famine and regional bonus rations', () => {
    render(
      <SelectedTerritoryDetails
        state={state}
        selectedTerritory={map.territories[0]}
        selectedState={state.territories[0]}
        selectedSupplyLine={{
          ...armySupply,
          famineRations: 1,
          bonusRations: 1,
          localProduction: 3,
        }}
        sourceTerritory={map.territories[1]}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(
      screen.getByText(/\(Plain 3 − bad harvest 1 \+ regional bonus 1\)/),
    ).toBeInTheDocument()
  })

  it('describes a level-0 village as in ruins and a leveled one by its level', () => {
    const renderVillage = (level: number) =>
      render(
        <SelectedTerritoryDetails
          state={state}
          selectedTerritory={map.territories[0]}
          selectedState={{
            ...state.territories[0],
            army: null,
            infrastructures: [{ type: 'village', level, ruined: level === 0 }],
          }}
          selectedSupplyLine={null}
          sourceTerritory={null}
          supplyLoading={false}
          supplyError={null}
        />,
      )

    const ruined = renderVillage(0)
    expect(screen.getByText('Village · In ruins')).toBeInTheDocument()
    ruined.unmount()
    renderVillage(2)
    expect(screen.getByText('Village 2')).toBeInTheDocument()
  })

  it('renders nobles, complete army details, supply, and infrastructure using preferred names', () => {
    render(
      <SelectedTerritoryDetails
        state={state}
        selectedTerritory={map.territories[0]}
        selectedState={state.territories[0]}
        selectedRegion={map.regions?.[0]}
        preferredPlayers={[
          { id: 'P1', name: 'Alice' },
          { id: 'P2', name: 'Bob' },
        ]}
        selectedSupplyLine={armySupply}
        sourceTerritory={map.territories[1]}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.getByText('Capital of Alice')).toBeInTheDocument()
    expect(screen.getByText(/^Plain · /)).toBeInTheDocument()
    expect(screen.getByText('Region')).toBeInTheDocument()
    expect(screen.getByText('regional seat / card target: ROS')).toBeInTheDocument()
    expect(screen.getAllByText('Bob').length).toBeGreaterThan(0)
    expect(screen.getByText(/4 troops/)).toBeInTheDocument()
    expect(screen.getByText(/Source:/)).toBeInTheDocument()
    expect(screen.getByText(withText(/Brisecote \(BRU\)/))).toBeInTheDocument()
    expect(screen.getByText('Distance: 2 territories')).toBeInTheDocument()
    expect(screen.getByText('Local production')).toBeInTheDocument()
    expect(screen.getByText('Demand')).toBeInTheDocument()
    expect(screen.getByText('To cover')).toBeInTheDocument()
    expect(screen.getByText(/\(Plain 3\)/)).toBeInTheDocument()
    expect(screen.getByText('Demand').nextElementSibling).toHaveTextContent('8')
    const toCover = screen.getByText('To cover').nextElementSibling
    expect(toCover).toHaveTextContent('3')
    expect(toCover).toHaveClass('text-vermilion-700')
    expect(screen.getByText(/^Castle \d/)).toBeInTheDocument()

    // Nobles present show as pawns; each opens its detail in a popover.
    expect(
      screen.getByRole('button', { name: 'Jean de Rosemont (JEA)' }),
    ).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Robert de Rosemont (ROB)' }))
    const detail = screen.getByRole('dialog')
    expect(within(detail).getByText('Owner')).toBeInTheDocument()
    expect(detail).toHaveTextContent('Bob')
    expect(within(detail).getByText('held by Bob')).toBeInTheDocument()
    expect(within(detail).queryByText('P2')).not.toBeInTheDocument()
  })

  it('links a commissioner to its victim in the command post only when the state carries it', () => {
    const withLink: StateData = {
      ...state,
      nobles: [{ ...state.nobles[0], commissioned: ['VIC'] }, state.nobles[1]],
      deceased: [
        { code: 'VIC', name: 'Victor', owner: 'P1', cause: 'assassination', turn: 1 },
      ],
    }
    const renderWith = (current: StateData) =>
      render(
        <SelectedTerritoryDetails
          state={current}
          selectedTerritory={map.territories[0]}
          selectedState={current.territories[0]}
          selectedSupplyLine={null}
          sourceTerritory={null}
          supplyLoading={false}
          supplyError={null}
        />,
      )
    const { unmount } = renderWith(withLink)
    fireEvent.click(screen.getByRole('button', { name: /\(JEA\)/ }))
    expect(screen.getByText('Commissioned the killing of')).toBeInTheDocument()
    expect(screen.getByTestId('assassination-victim')).toHaveTextContent('Victor (VIC)')
    unmount()
    renderWith(state)
    fireEvent.click(screen.getByRole('button', { name: /\(JEA\)/ }))
    expect(screen.queryByText('Commissioned the killing of')).not.toBeInTheDocument()
  })

  it('renders the supply zone for an army-less territory', () => {
    const sourceState: StateData = {
      ...state,
      season: 'spring',
      territories: [
        {
          ...state.territories[0],
          owner: 'P1',
          army: null,
          infrastructures: [{ type: 'village', level: 1 }],
        },
      ],
      nobles: [],
    }
    const sourceSupply: SupplyLine = {
      ...armySupply,
      kind: 'source',
      territory: 'ROS',
      armySize: 0,
      terrainProduction: 3,
      localProduction: 3,
      rations: 0,
      totalDemand: 0,
      demand: 0,
      source: 'ROS',
      distance: 0,
      path: [],
      reachable: ['ROS', 'BRU'],
    }

    render(
      <SelectedTerritoryDetails
        state={sourceState}
        selectedTerritory={map.territories[0]}
        selectedState={sourceState.territories[0]}
        selectedSupplyLine={sourceSupply}
        sourceTerritory={map.territories[0]}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.getByText('Supply zone')).toBeInTheDocument()
    expect(screen.getByText('2 territories reachable.')).toBeInTheDocument()
    expect(screen.getByText(/^Village \d/)).toBeInTheDocument()
    expect(
      screen.queryByText('There is no supply phase in winter.'),
    ).not.toBeInTheDocument()
  })

  it('renders and changes the transfer route preview for an action draft', () => {
    const onTransferTargetChange = vi.fn()

    render(
      <SelectedTerritoryDetails
        state={state}
        selectedTerritory={map.territories[0]}
        selectedState={state.territories[0]}
        mapTerritories={map.territories}
        selectedSupplyLine={armySupply}
        sourceTerritory={map.territories[1]}
        supplyLoading={false}
        supplyError={null}
        transferTargets={['BRU', 'ROS']}
        selectedTransferTarget="BRU"
        onTransferTargetChange={onTransferTargetChange}
        transferLine={transferLine}
        transferLoading={false}
        transferError={null}
      />,
    )

    expect(screen.getByText('Transfer preview')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent(
      'The transfer route is reachable.',
    )
    expect(
      screen.getByText(withText('Rosemont (ROS) -> Brisecote (BRU)')),
    ).toBeInTheDocument()

    fireEvent.change(screen.getByRole('combobox', { name: 'Destination' }), {
      target: { value: 'ROS' },
    })
    expect(onTransferTargetChange).toHaveBeenCalledWith('ROS')
  })

  it('renders a blocked transfer route', () => {
    render(
      <SelectedTerritoryDetails
        state={state}
        selectedTerritory={map.territories[0]}
        selectedState={state.territories[0]}
        mapTerritories={map.territories}
        selectedSupplyLine={armySupply}
        sourceTerritory={map.territories[1]}
        supplyLoading={false}
        supplyError={null}
        transferTargets={['BRU']}
        selectedTransferTarget="BRU"
        transferLine={{ ...transferLine, reachable: false, path: [] }}
        transferLoading={false}
        transferError={null}
      />,
    )

    expect(screen.getByRole('status')).toHaveTextContent(
      'The destination is out of range of the supply grid.',
    )
    expect(
      screen.queryByText(withText(/Rosemont \(ROS\) -> Brisecote/)),
    ).not.toBeInTheDocument()
  })

  it('renders active effects for the selected region', () => {
    const effectState: StateData = {
      ...state,
      activeRegionEffects: [
        { kind: 'fair_weather', regionSeed: 'ROS', season: 'spring', year: 1 },
        { kind: 'famine', regionSeed: 'ROS', season: 'spring', year: 1 },
      ],
    }
    render(
      <SelectedTerritoryDetails
        state={effectState}
        selectedTerritory={map.territories[0]}
        selectedState={effectState.territories[0]}
        selectedRegion={map.regions?.[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.getByText('Active regional effects')).toBeInTheDocument()
    expect(screen.getByText('Fair weather (FW)')).toBeInTheDocument()
    expect(screen.getByText('Bad harvest (BH)')).toBeInTheDocument()

    const badHarvestLabel = screen.getByText('Bad harvest (BH)')
    expect(badHarvestLabel).toHaveClass('font-bold')
  })

  it('renders the hidden-chain message without exposing its order stack', () => {
    const hiddenState: StateData = {
      ...state,
      season: 'winter',
      territories: [
        {
          ...state.territories[0],
          army: {
            ...state.territories[0].army!,
            chain: { visibility: 'hidden' },
          },
        },
      ],
      nobles: [],
    }

    render(
      <SelectedTerritoryDetails
        state={hiddenState}
        selectedTerritory={map.territories[0]}
        selectedState={hiddenState.territories[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
        transferTargets={['BRU']}
        selectedTransferTarget="BRU"
        transferLine={transferLine}
      />,
    )

    expect(
      screen.getByText('This chain is hidden from the selected player.'),
    ).toBeInTheDocument()
    expect(screen.getByText('There is no supply phase in winter.')).toBeInTheDocument()
    expect(screen.queryByText('Order stack')).not.toBeInTheDocument()
  })

  it('shows the projected territory income and its destination', () => {
    const incomeState: StateData = {
      ...state,
      territories: [
        { ...state.territories[0], projectedIncome: 2, incomeDestination: 'BRU' },
      ],
    }

    render(
      <SelectedTerritoryDetails
        state={incomeState}
        selectedTerritory={map.territories[0]}
        selectedState={incomeState.territories[0]}
        mapTerritories={map.territories}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    // Resources and income share one line.
    expect(document.querySelector('[data-territory-income]')).toHaveTextContent(
      /^\d+ R · \+2 R \/ turn → Brisecote \(BRU\)$/,
    )
  })

  it('shows the territory income as lost when it has no destination', () => {
    const lostState: StateData = {
      ...state,
      territories: [
        { ...state.territories[0], projectedIncome: 1, incomeDestination: undefined },
      ],
    }

    render(
      <SelectedTerritoryDetails
        state={lostState}
        selectedTerritory={map.territories[0]}
        selectedState={lostState.territories[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(
      screen.getByText('Income lost: no capital, castle, or village to receive it'),
    ).toBeInTheDocument()
  })

  it('shows the city badge and fief titulaire on a fief capital', () => {
    const fiefState: StateData = {
      ...state,
      fiefs: [
        {
          capital: 'ROS',
          title: 'barony',
          territories: ['ROS', 'BRU'],
          owner: 'P2',
          holder: 'JEA',
        },
      ],
    }

    render(
      <SelectedTerritoryDetails
        state={fiefState}
        selectedTerritory={map.territories[0]}
        selectedState={fiefState.territories[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.getByText(/City \(\+2 defense\)/)).toBeInTheDocument()
    expect(screen.getByText(withText('Barony of ROS'))).toBeInTheDocument()
    expect(
      screen.getAllByText(withText('Jean de Rosemont (JEA)')).length,
    ).toBeGreaterThan(0)
  })

  it('shows the projected fief income next to the titulaire', () => {
    const fiefState: StateData = {
      ...state,
      fiefs: [
        {
          capital: 'ROS',
          title: 'barony',
          territories: ['ROS', 'BRU'],
          owner: 'P2',
          holder: 'JEA',
          projectedIncome: 5,
        },
      ],
    }

    render(
      <SelectedTerritoryDetails
        state={fiefState}
        selectedTerritory={map.territories[0]}
        selectedState={fiefState.territories[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.getByText('Fief projected income')).toBeInTheDocument()
    expect(screen.getByText('+5 R per action turn')).toBeInTheDocument()
  })

  it('shows an occupied badge when an enemy army sits on a controlled territory', () => {
    const occupiedState: StateData = {
      ...state,
      territories: [
        {
          ...state.territories[0],
          owner: 'P1',
          army: { owner: 'P2', size: 4, chain: null },
        },
      ],
    }

    render(
      <SelectedTerritoryDetails
        state={occupiedState}
        selectedTerritory={map.territories[0]}
        selectedState={occupiedState.territories[0]}
        preferredPlayers={[
          { id: 'P1', name: 'Alice' },
          { id: 'P2', name: 'Bob' },
        ]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.getByText(/Occupied by Bob/)).toBeInTheDocument()
    expect(
      screen.getByText(
        'Only Bob, who occupies it, can consume this stock; Alice cannot.',
      ),
    ).toHaveAttribute('data-stock-consumer', 'P2')
  })

  it('omits the occupied badge when the controller owns the army present', () => {
    render(
      <SelectedTerritoryDetails
        state={state}
        selectedTerritory={map.territories[0]}
        selectedState={state.territories[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.queryByText(/Occupied by/)).not.toBeInTheDocument()
    expect(screen.queryByText(/can consume this stock/)).not.toBeInTheDocument()
  })

  it('shows a vacant fief titulaire without a badge on a non-capital territory', () => {
    const fiefState: StateData = {
      ...state,
      fiefs: [
        { capital: 'BRU', title: 'barony', territories: ['BRU', 'ROS'], owner: 'P2' },
      ],
    }

    render(
      <SelectedTerritoryDetails
        state={fiefState}
        selectedTerritory={map.territories[0]}
        selectedState={fiefState.territories[0]}
        selectedSupplyLine={null}
        sourceTerritory={null}
        supplyLoading={false}
        supplyError={null}
      />,
    )

    expect(screen.queryByText('City (+2 defense)')).not.toBeInTheDocument()
    expect(screen.getByText('Vacant')).toBeInTheDocument()
  })

  it('offers to fill the active order field only when one waits', () => {
    const props = {
      state,
      selectedTerritory: map.territories[0],
      selectedState: state.territories[0],
      selectedSupplyLine: null,
      sourceTerritory: undefined,
      supplyLoading: false,
      supplyError: null,
    }
    const onUseForOrder = vi.fn()
    const { rerender } = render(<SelectedTerritoryDetails {...props} />)
    expect(screen.queryByRole('button', { name: 'Use for the order' })).toBeNull()

    rerender(<SelectedTerritoryDetails {...props} onUseForOrder={onUseForOrder} />)
    fireEvent.click(screen.getByRole('button', { name: 'Use for the order' }))
    expect(onUseForOrder).toHaveBeenCalledOnce()
  })
})
