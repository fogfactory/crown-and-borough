import { fireEvent, render, screen, within } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  ArmsZoneList,
  moveCard,
  zonesOf,
  type ZoneState,
} from '@/components/ArmsZoneList'
import { LanguageProvider } from '@/i18n/LanguageContext'

const CATALOG = ['a', 'b', 'c', 'd'] as const

describe('zonesOf and moveCard', () => {
  it('derives the indifferent zone from what is named nowhere', () => {
    expect(zonesOf(CATALOG, { ranked: ['c'], last: ['a', 'zzz'] })).toEqual({
      ranked: ['c'],
      last: ['a'],
      indifferent: ['b', 'd'],
    })
  })

  it('keeps a card that is last by default out of the indifferent zone', () => {
    expect(zonesOf(CATALOG, { ranked: [], last: [] }, 'd')).toEqual({
      ranked: [],
      last: ['d'],
      indifferent: ['a', 'b', 'c'],
    })
    const state: ZoneState<string> = { ranked: ['d'], last: [] }
    expect(moveCard(state, 'd', 'indifferent', undefined, 'd')).toEqual({
      ranked: [],
      last: ['d'],
    })
  })

  it('ranks at an index, or at the end, and removes a card from its old zone', () => {
    const start: ZoneState<string> = { ranked: ['a', 'b'], last: ['c'] }
    expect(moveCard(start, 'd', 'ranked', 1).ranked).toEqual(['a', 'd', 'b'])
    expect(moveCard(start, 'c', 'ranked').ranked).toEqual(['a', 'b', 'c'])
    expect(moveCard(start, 'c', 'ranked').last).toEqual([])
    expect(moveCard(start, 'a', 'last')).toEqual({ ranked: ['b'], last: ['c', 'a'] })
    expect(moveCard(start, 'a', 'ranked', 5).ranked).toEqual(['b', 'a'])
  })
})

function Harness({ lastByDefault }: { lastByDefault?: string }) {
  const [state, setState] = useState<ZoneState<string>>({ ranked: [], last: [] })
  return (
    <LanguageProvider initialLanguage="en">
      <ArmsZoneList
        legend="Letters"
        catalog={CATALOG}
        state={state}
        onChange={setState}
        label={(id) => id.toUpperCase()}
        swatch={() => null}
        lastByDefault={lastByDefault}
      />
      <div data-state>{JSON.stringify(state)}</div>
    </LanguageProvider>
  )
}

const zone = (name: string) =>
  document.querySelector(`[data-zone="${name}"]`) as HTMLElement
/** The name button of a card (its visible text, without the rank). */
const name = (container: ParentNode, text: string) =>
  Array.from(container.querySelectorAll<HTMLElement>('[data-card-main]')).find((node) =>
    new RegExp(`^\\d*${text}$`).test(node.textContent ?? ''),
  )!
const state = () => JSON.parse(document.querySelector('[data-state]')!.textContent!)

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ArmsZoneList', () => {
  it('shows the zones with their counts, all cards indifferent at first', () => {
    render(<Harness />)
    expect(within(zone('ranked')).getByText(/Ranked \(0\)/)).toBeInTheDocument()
    expect(within(zone('indifferent')).getByText(/Indifferent \(4\)/)).toBeInTheDocument()
    expect(within(zone('last')).getByText(/Not selected \(0\)/)).toBeInTheDocument()
    expect(within(zone('ranked')).getByText('Drop a card here')).toBeInTheDocument()
  })

  it('moves a clicked card to the end of the ranking and back', () => {
    render(<Harness />)
    fireEvent.click(name(zone('indifferent'), 'C'))
    fireEvent.click(name(zone('indifferent'), 'A'))
    expect(state().ranked).toEqual(['c', 'a'])
    expect(within(zone('indifferent')).getByText(/Indifferent \(2\)/)).toBeInTheDocument()
    // A ranked card is numbered by its rank.
    expect(within(zone('ranked')).getAllByText(/^[12]$/)).toHaveLength(2)
    fireEvent.click(name(zone('ranked'), 'C'))
    expect(state().ranked).toEqual(['a'])
  })

  it('sends a card to not selected with its cross, and takes it back with a click', () => {
    render(<Harness />)
    fireEvent.click(screen.getByRole('button', { name: 'Not selected: B' }))
    expect(state().last).toEqual(['b'])
    expect(within(zone('last')).getByText(/Not selected \(1\)/)).toBeInTheDocument()
    // No cross on a card that is already not selected.
    expect(
      within(zone('last')).queryByRole('button', { name: /^Not selected: / }),
    ).toBeNull()
    fireEvent.click(name(zone('last'), 'B'))
    expect(state()).toEqual({ ranked: [], last: [] })
  })

  it('also excludes a ranked card with its cross', () => {
    render(<Harness />)
    fireEvent.click(name(zone('indifferent'), 'A'))
    fireEvent.click(
      within(zone('ranked')).getByRole('button', { name: 'Not selected: A' }),
    )
    expect(state()).toEqual({ ranked: [], last: ['a'] })
  })

  it('labels the name button with its action and announces the new rank', () => {
    render(<Harness />)
    fireEvent.click(screen.getByRole('button', { name: 'Rank A' }))
    fireEvent.click(screen.getByRole('button', { name: 'Rank B' }))
    expect(screen.getByRole('status')).toHaveTextContent('B: ranked 2 of 2')
    expect(screen.getByRole('button', { name: 'Make B indifferent' })).toBeInTheDocument()
    expect(document.activeElement).toHaveTextContent('B')
  })

  it('reorders the ranking with the arrow keys on the grip, keeping the focus', () => {
    render(<Harness />)
    fireEvent.click(name(zone('indifferent'), 'A'))
    fireEvent.click(name(zone('indifferent'), 'B'))
    fireEvent.click(name(zone('indifferent'), 'C'))
    const grip = (text: string) =>
      screen.getByRole('button', { name: new RegExp(`^Move ${text} \\(`) })
    fireEvent.keyDown(grip('C'), { key: 'ArrowUp' })
    expect(state().ranked).toEqual(['a', 'c', 'b'])
    expect(screen.getByRole('status')).toHaveTextContent('C: ranked 2 of 3')
    expect(document.activeElement).toBe(grip('C'))
    fireEvent.keyDown(grip('C'), { key: 'ArrowLeft' })
    fireEvent.keyDown(grip('C'), { key: 'ArrowLeft' })
    expect(state().ranked).toEqual(['c', 'a', 'b'])
    fireEvent.keyDown(grip('C'), { key: 'ArrowDown' })
    expect(state().ranked).toEqual(['a', 'c', 'b'])
    // The first card cannot go earlier.
    fireEvent.keyDown(grip('A'), { key: 'ArrowRight' })
    expect(state().ranked).toEqual(['c', 'a', 'b'])
  })

  it('resets the list to everything indifferent', () => {
    render(<Harness />)
    const reset = screen.getByRole('button', { name: 'Everything indifferent' })
    expect(reset).toBeDisabled()
    fireEvent.click(name(zone('indifferent'), 'A'))
    fireEvent.click(reset)
    expect(state()).toEqual({ ranked: [], last: [] })
  })

  it('never makes the last-by-default card indifferent', () => {
    render(<Harness lastByDefault="d" />)
    expect(name(zone('last'), 'D')).toBeInTheDocument()
    fireEvent.click(name(zone('last'), 'D'))
    expect(state().ranked).toEqual(['d'])
    fireEvent.click(name(zone('ranked'), 'D'))
    expect(name(zone('last'), 'D')).toBeInTheDocument()
    expect(name(zone('indifferent'), 'D') ?? null).toBeNull()
  })

  it('drags a card from its grip into another zone and within the ranking', () => {
    render(<Harness />)
    fireEvent.click(name(zone('indifferent'), 'A'))
    fireEvent.click(name(zone('indifferent'), 'B'))
    const grip = (zoneName: string, text: string) =>
      name(zone(zoneName), text).previousElementSibling as HTMLElement
    const dropOn = (target: Element | null) => {
      document.elementFromPoint = vi.fn(() => target)
    }
    // Into the not-selected zone.
    const dragged = grip('indifferent', 'C')
    fireEvent.pointerDown(dragged, { pointerId: 1, clientX: 5, clientY: 5 })
    dropOn(zone('last'))
    fireEvent.pointerMove(dragged, { pointerId: 1, clientX: 9, clientY: 9 })
    fireEvent.pointerUp(dragged, { pointerId: 1, clientX: 9, clientY: 9 })
    expect(state().last).toEqual(['c'])
    // Before A, inside the ranking (the left half of the card).
    const second = grip('ranked', 'B')
    fireEvent.pointerDown(second, { pointerId: 2, clientX: 1, clientY: 1 })
    const cardA = name(zone('ranked'), 'A').closest('[data-card-id]')!
    cardA.getBoundingClientRect = () => ({ left: 0, width: 100 }) as DOMRect
    dropOn(cardA)
    fireEvent.pointerMove(second, { pointerId: 2, clientX: 10, clientY: 1 })
    fireEvent.pointerUp(second, { pointerId: 2, clientX: 10, clientY: 1 })
    expect(state().ranked).toEqual(['b', 'a'])
  })
})
