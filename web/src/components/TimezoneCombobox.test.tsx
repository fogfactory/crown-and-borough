import { fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { describe, expect, it } from 'vitest'

import { TimezoneCombobox } from '@/components/TimezoneCombobox'
import { LanguageProvider } from '@/i18n/LanguageContext'

function Harness({ initial = 'Europe/Paris' }: { initial?: string }) {
  const [zone, setZone] = useState(initial)
  return (
    <LanguageProvider>
      <TimezoneCombobox value={zone} onChange={setZone} />
      <output data-testid="zone">{zone}</output>
    </LanguageProvider>
  )
}

describe('TimezoneCombobox', () => {
  it('shows the current zone and opens the whole list on focus', () => {
    render(<Harness />)
    const input = screen.getByRole('combobox')
    expect(input).toHaveValue('Europe/Paris')
    expect(input).toHaveAttribute('aria-expanded', 'false')
    fireEvent.focus(input)
    expect(input).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByRole('option', { name: 'Europe/Paris' })).toHaveAttribute(
      'aria-selected',
      'true',
    )
    expect(screen.getAllByRole('option').length).toBeGreaterThan(20)
  })

  it('filters while typing', () => {
    render(<Harness />)
    const input = screen.getByRole('combobox')
    fireEvent.change(input, { target: { value: 'new_york' } })
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      'America/New_York',
    ])
    fireEvent.change(input, { target: { value: 'zzzz' } })
    expect(screen.queryByRole('option')).toBeNull()
    expect(screen.getByText('No matching time zone')).toBeInTheDocument()
  })

  it('picks with the keyboard', () => {
    render(<Harness />)
    const input = screen.getByRole('combobox')
    fireEvent.change(input, { target: { value: 'tokyo' } })
    expect(input.getAttribute('aria-activedescendant')).toBe(
      screen.getByRole('option', { name: 'Asia/Tokyo' }).id,
    )
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(screen.getByTestId('zone')).toHaveTextContent('Asia/Tokyo')
    expect(input).toHaveAttribute('aria-expanded', 'false')
  })

  it('moves with the arrows and closes with Escape', () => {
    render(<Harness initial="" />)
    const input = screen.getByRole('combobox')
    fireEvent.focus(input)
    const options = screen.getAllByRole('option')
    fireEvent.keyDown(input, { key: 'ArrowDown' })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[1].id)
    fireEvent.keyDown(input, { key: 'ArrowUp' })
    expect(input.getAttribute('aria-activedescendant')).toBe(options[0].id)
    fireEvent.keyDown(input, { key: 'Escape' })
    expect(input).toHaveAttribute('aria-expanded', 'false')
  })

  it('picks with the mouse', () => {
    render(<Harness />)
    fireEvent.focus(screen.getByRole('combobox'))
    fireEvent.click(screen.getByRole('option', { name: 'UTC' }))
    expect(screen.getByTestId('zone')).toHaveTextContent('UTC')
  })
})
