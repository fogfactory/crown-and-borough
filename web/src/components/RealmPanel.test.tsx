import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { RealmPanel } from '@/components/RealmPanel'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { Noble, StateData, Territory } from '@/types'

const noble = (
  code: string,
  name: string,
  owner: string,
  status: Noble['status'] = 'free',
): Noble => ({
  id: code,
  code,
  name,
  owner,
  location: 'AAA',
  status,
})

const state: StateData = {
  turn: 4,
  season: 'spring',
  phase: 'regular',
  players: [
    { id: 'P1', name: 'One', color: '#a84632' },
    { id: 'P2', name: 'Two', color: '#315a75' },
  ],
  territories: [],
  nobles: [
    noble('KIN', 'Louis', 'P1', 'dungeon'),
    noble('QUE', 'Aliénor', 'P2'),
    noble('PAP', 'Innocent', 'P1'),
    noble('BIS', 'Anselme', 'P2'),
  ],
  king: 'KIN',
  queen: 'QUE',
  fiefs: [
    {
      capital: 'FFF',
      title: 'barony',
      territories: ['FFF', 'GGG'],
      owner: 'P1',
      crown: true,
    },
  ],
  pope: 'PAP',
  cardinals: [],
  bishoprics: [
    { region: 'R1', name: 'Alpilles', territories: [], bishop: 'BIS' },
    { region: 'R2', name: 'Brisecote', territories: [] },
  ],
}

const territories = [{ id: 'FFF', name: 'Rochevent' }] as Territory[]

const renderPanel = (s: StateData, onOpenLineage?: () => void, viewerId?: string) =>
  render(
    <LanguageProvider initialLanguage="fr">
      <RealmPanel
        state={s}
        territories={territories}
        onOpenLineage={onOpenLineage}
        viewerId={viewerId}
      />
    </LanguageProvider>,
  )

describe('RealmPanel', () => {
  it('shows the crown: king, queen, regent and crown fiefs in full', () => {
    const { container } = renderPanel(state)

    expect(screen.getByRole('heading', { name: 'Couronne' })).toBeInTheDocument()
    const crown = within(container.querySelector('[data-realm-crown]') as HTMLElement)
    expect(crown.getByText('Louis')).toBeInTheDocument()
    expect(crown.getByText('(KIN)')).toBeInTheDocument()
    expect(crown.getByText('· au cachot')).toBeInTheDocument()
    expect(crown.getByText('Reine')).toBeInTheDocument()
    expect(container.querySelector('[data-crown-regent]')).not.toBeNull()
    expect(container.querySelector('[data-crown-fief="FFF"]')).toHaveTextContent(
      'Baronnie de Rochevent (FFF) · 2 territoires',
    )
  })

  it('writes each holder with the tincture of its player', () => {
    const { container } = renderPanel(state)

    const pastille = container.querySelector('[data-owner-pastille="P1"]')
    expect(pastille).toHaveAttribute('title', 'One')
    expect(pastille).toHaveStyle({ backgroundColor: '#a84632' })
  })

  it('shows the Church: pope, bishops and vacant seats', () => {
    const { container } = renderPanel(state)

    expect(screen.getByRole('heading', { name: 'Église' })).toBeInTheDocument()
    expect(
      within(container.querySelector('[data-realm-church]') as HTMLElement).getByText(
        'Innocent',
      ),
    ).toBeInTheDocument()
    expect(container.querySelector('[data-bishopric="R1"]')).toHaveTextContent(
      'Alpilles : Anselme (BIS)',
    )
    expect(container.querySelector('[data-bishopric="R2"]')).toHaveTextContent('vacant')
  })

  it('names the abbesses of a bishopric', () => {
    renderPanel({
      ...state,
      bishoprics: [
        { region: 'R2', name: 'Brisecote', territories: [], abbesses: ['PAP'] },
      ],
    })
    const row = document.querySelector('[data-bishopric="R2"] [data-abbess="PAP"]')
    expect(row).not.toBeNull()
    expect(row?.textContent).toContain('abbesse')
  })

  it('shows a dowager queen as regent of a vacant throne', () => {
    const { container } = renderPanel({
      ...state,
      king: undefined,
      queenDowager: true,
      fiefs: [],
    })

    expect(screen.getByText('Reine douairière')).toBeInTheDocument()
    expect(container.querySelector('[data-crown-regent]')).not.toBeNull()
  })

  it('shows no regent while the king rules', () => {
    const { container } = renderPanel({
      ...state,
      nobles: state.nobles.map((item) => ({ ...item, status: 'free' as const })),
    })

    expect(container.querySelector('[data-crown-regent]')).toBeNull()
  })

  it('says so when the kingdom has neither crown nor church', () => {
    const { container } = renderPanel({
      ...state,
      king: undefined,
      queen: undefined,
      fiefs: [],
      pope: undefined,
      bishoprics: [],
    })

    expect(container.querySelector('[data-realm-crown]')).toBeNull()
    expect(container.querySelector('[data-realm-church]')).toBeNull()
    expect(screen.getByText(/ni couronne ni Église/)).toBeInTheDocument()
  })

  it('opens the lineage from its footer button', () => {
    const onOpenLineage = vi.fn()
    renderPanel(state, onOpenLineage)

    fireEvent.click(
      screen.getByRole('button', { name: 'Ouvrir la lignée et les alliances' }),
    )
    expect(onOpenLineage).toHaveBeenCalledOnce()
  })

  it('puts the lineage button first, then the crown, the Church and the houses', () => {
    const { container } = renderPanel(state, vi.fn())

    const order = Array.from(container.querySelectorAll('button, section')).map(
      (element) =>
        element.tagName === 'BUTTON'
          ? 'lineage'
          : (element.getAttribute('data-realm-crown') !== null && 'crown') ||
            (element.getAttribute('data-realm-church') !== null && 'church') ||
            'houses',
    )
    expect(order).toEqual(['lineage', 'crown', 'church', 'houses'])
  })

  it('lists the heirs of the crown, the prince before the princess', () => {
    const { container } = renderPanel({
      ...state,
      nobles: [
        ...state.nobles,
        { ...noble('HUG', 'Hugues', 'P1'), sex: 'male' },
        { ...noble('ISA', 'Isabelle', 'P2'), sex: 'female' },
      ],
      claims: [
        { heir: 'ISA', target: 'QUE', spouse: 'QUE', turn: 2, rank: 2 },
        { heir: 'HUG', target: 'KIN', spouse: 'QUE', turn: 1, rank: 1 },
        { heir: 'ISA', target: 'PAP', spouse: 'QUE', turn: 1, rank: 1 },
        { heir: 'BIS', target: 'KIN', spouse: 'QUE', turn: 1, rank: 3, ended: true },
      ],
    })

    const crown = within(container.querySelector('[data-realm-crown]') as HTMLElement)
    const labels = crown.getAllByText(/^(Prince|Princesse)$/).map((el) => el.textContent)
    expect(labels).toEqual(['Prince', 'Princesse'])
    expect(crown.getByText('Hugues')).toBeInTheDocument()
    expect(crown.getByText('Isabelle')).toBeInTheDocument()
    expect(crown.queryByText('Anselme')).toBeNull()
  })

  it('lists the houses: the viewer, their ally, then the others by score', () => {
    const { container } = renderPanel(
      {
        ...state,
        players: [
          { id: 'P1', name: 'One', color: '#a84632' },
          { id: 'P2', name: 'Two', color: '#315a75' },
          { id: 'P3', name: 'Three', color: '#222222' },
          { id: 'P4', name: 'Four', color: '#444444' },
        ],
        scores: {
          P1: { total: 1 },
          P2: { total: 2 },
          P3: { total: 9 },
          P4: { total: 5 },
        },
        victory: {
          soloThreshold: 10,
          allianceThreshold: 12,
          players: {
            P1: { mode: 'solo', required: 10 },
            P2: { mode: 'alliance', required: 12, partner: 'P4' },
            P3: { mode: 'solo', required: 10 },
            P4: { mode: 'alliance', required: 12, partner: 'P2' },
          },
        },
      },
      undefined,
      'P2',
    )

    const houses = Array.from(container.querySelectorAll('[data-house]')).map((el) =>
      el.getAttribute('data-house'),
    )
    // P2 is the viewer; its partner is P4.
    expect(houses).toEqual(['P2', 'P4', 'P3', 'P1'])
  })
})
