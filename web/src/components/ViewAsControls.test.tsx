import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { LanguageProvider } from '@/i18n/LanguageContext'

import { ViewAsBadge, ViewAsControls } from './ViewAsControls'

const houses = [
  { id: 'P1', name: 'Alpha' },
  { id: 'P2', name: 'Beta' },
]

function renderBar(props: Partial<React.ComponentProps<typeof ViewAsControls>> = {}) {
  const onHouseChange = vi.fn()
  const onWriteChange = vi.fn()
  render(
    <LanguageProvider>
      <ViewAsControls
        houses={houses}
        house={null}
        write={false}
        onHouseChange={onHouseChange}
        onWriteChange={onWriteChange}
        {...props}
      />
    </LanguageProvider>,
  )
  return { onHouseChange, onWriteChange }
}

describe('ViewAsControls', () => {
  it('offers no way to act while the observer views their own projection', () => {
    renderBar()
    expect(screen.queryByRole('button', { name: /Act as|Agir en tant que/ })).toBeNull()
  })

  it('asks for a confirmation before acting as the house', () => {
    const { onWriteChange } = renderBar({ house: 'P2' })

    fireEvent.click(
      screen.getByRole('button', { name: /Act as Beta|Agir en tant que Beta/ }),
    )
    expect(onWriteChange).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: /Act as this house|Agir pour/ }))
    expect(onWriteChange).toHaveBeenCalledWith(true)
  })

  it('goes back to read-only without confirmation', () => {
    const { onWriteChange } = renderBar({ house: 'P2', write: true })
    fireEvent.click(screen.getByRole('button', { name: /read-only|lecture seule/ }))
    expect(onWriteChange).toHaveBeenCalledWith(false)
  })
})

describe('ViewAsBadge', () => {
  it('reminds which house is viewed', () => {
    render(
      <LanguageProvider>
        <ViewAsBadge houseName="Beta" write={false} />
      </LanguageProvider>,
    )
    expect(screen.getByRole('status').textContent).toContain('Beta')
  })
})
