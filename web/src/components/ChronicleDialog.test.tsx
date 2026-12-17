import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ChronicleDialog, type ChronicleDialogProps } from '@/components/ChronicleDialog'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { VictoryStatus } from '@/types'

const victory: VictoryStatus = {
  soloThreshold: 20,
  allianceThreshold: 30,
  players: {
    P1: { mode: 'solo', required: 20 },
    P2: { mode: 'alliance', required: 30, partner: 'P3' },
    P3: { mode: 'alliance', required: 30, partner: 'P2' },
  },
}

function renderChronicle(overrides: Partial<ChronicleDialogProps> = {}) {
  const props: ChronicleDialogProps = {
    open: true,
    onOpenChange: vi.fn(),
    players: [
      { id: 'P1', name: 'Alice', color: '#a84632' },
      { id: 'P2', name: 'Bob', color: '#2f6f9f' },
      { id: 'P3', name: 'Carl', color: '#3f7f4f' },
    ],
    crowned: ['P1'],
    finished: true,
    winners: ['P1'],
    minorWinner: 'P2',
    victory,
    scores: {
      P1: { titles: 20, hostages: 2, total: 22 },
      P2: { titles: 9, alliance: 3, ally: 4, total: 16 },
      P3: { titles: 10, total: 10 },
    },
    latestReportIndex: 7,
    onViewMap: vi.fn(),
    onOpenReport: vi.fn(),
    ...overrides,
  }
  render(
    <LanguageProvider initialLanguage="en">
      <ChronicleDialog {...props} />
    </LanguageProvider>,
  )
  return props
}

describe('ChronicleDialog', () => {
  it('crowns the winner and ranks the houses', () => {
    renderChronicle()
    const dialog = screen.getByRole('dialog', { name: 'Chronicle of the realm' })
    const crown = dialog.querySelector('[data-chronicle-crown]') as HTMLElement
    expect(within(crown).getByText('Alice')).toBeInTheDocument()
    expect(crown.querySelector('svg')).not.toBeNull()

    const houses = Array.from(dialog.querySelectorAll('[data-chronicle-house]')).map(
      (item) => item.getAttribute('data-chronicle-house'),
    )
    expect(houses).toEqual(['P1', 'P2', 'P3'])
    expect(screen.getByTestId('chronicle-outcome-P1')).toHaveTextContent('Major victory')
    expect(screen.getByTestId('chronicle-outcome-P2')).toHaveTextContent('Minor victory')
    expect(screen.getByTestId('chronicle-outcome-P3')).toHaveTextContent('Defeat')
    expect(screen.getByText('Ally (Carl)')).toBeInTheDocument()
    expect(screen.getByText('Hostages')).toBeInTheDocument()
  })

  it('says when no house is crowned', () => {
    renderChronicle({ crowned: [], winners: [], minorWinner: null })
    expect(screen.getByText('No house wins the crown.')).toBeInTheDocument()
  })

  it('offers the final map and the turn reports', () => {
    const props = renderChronicle()
    fireEvent.click(screen.getByRole('button', { name: 'View the final map' }))
    expect(props.onViewMap).toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Turn reports' }))
    expect(props.onOpenReport).toHaveBeenCalledWith(7)
  })

  it('hides the reports action without a report', () => {
    renderChronicle({ latestReportIndex: null })
    expect(screen.queryByRole('button', { name: 'Turn reports' })).toBeNull()
  })
})

describe('ChronicleDialog lineage tab', () => {
  const lineage = {
    nobles: [
      {
        id: 'JEA',
        code: 'JEA',
        name: 'Duc Jean',
        owner: 'P1',
        location: 'ROS',
        status: 'free' as const,
      },
      {
        id: 'ANN',
        code: 'ANN',
        name: 'Duchesse Anne',
        owner: 'P2',
        location: 'ROS',
        status: 'free' as const,
      },
    ],
    deceased: [
      {
        code: 'OLD',
        name: 'Vieux Hugon',
        owner: 'P1',
        cause: 'execution' as const,
        turn: 2,
      },
    ],
  }

  it('has no lineage tab without the final state', () => {
    renderChronicle()
    expect(screen.queryByRole('tab', { name: 'Lineage' })).toBeNull()
  })

  it('draws the final tree focused on the viewer and switches back to the ranking', () => {
    renderChronicle({ lineage, viewer: 'P1' })
    fireEvent.click(screen.getByRole('tab', { name: 'Lineage' }))
    expect(screen.getByRole('tab', { name: 'Lineage' })).toHaveAttribute(
      'aria-selected',
      'true',
    )
    expect(screen.getByLabelText('Focus')).toHaveValue('P1')
    const codes = [...document.querySelectorAll('[data-noble]')].map((el) =>
      el.getAttribute('data-noble'),
    )
    expect(codes).toContain('JEA')
    expect(codes).toContain('OLD')
    expect(codes).not.toContain('ANN')
    expect(document.querySelector('[data-chronicle-house]')).toBeNull()

    fireEvent.click(screen.getByRole('tab', { name: 'Ranking' }))
    expect(document.querySelector('[data-chronicle-house]')).not.toBeNull()
    expect(document.querySelector('[data-noble]')).toBeNull()
  })
})
