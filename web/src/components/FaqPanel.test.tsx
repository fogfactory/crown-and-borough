import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { FaqPanel } from '@/components/FaqPanel'
import { LanguageProvider } from '@/i18n/LanguageContext'

describe('FaqPanel', () => {
  it('renders the complete French tactical FAQ', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="fr">
        <FaqPanel />
      </LanguageProvider>,
    )

    expect(screen.getByRole('heading', { name: 'FAQ tactique' })).toBeInTheDocument()
    expect(
      screen.getByText('Pourquoi regrouper ses armées avant d’attaquer ?', {
        exact: true,
      }),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/Où vont les troupes, les nobles et la chaîne/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/Comment éviter qu’une armée battue soit détruite/),
    ).toBeInTheDocument()
    expect(screen.getByText(/Comment préparer une élection/)).toBeInTheDocument()
    expect(container.querySelectorAll('details')).toHaveLength(14)
  })

  it('renders the English tactical FAQ', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <FaqPanel />
      </LanguageProvider>,
    )

    expect(screen.getByRole('heading', { name: 'Tactical FAQ' })).toBeInTheDocument()
    expect(
      screen.getByText('Why gather armies before attacking?', { exact: true }),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/Where do the troops, nobles and chain go/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/How do I keep a beaten army from being destroyed/),
    ).toBeInTheDocument()
    expect(screen.getByText(/How do I prepare an election/)).toBeInTheDocument()
    expect(container.querySelectorAll('details')).toHaveLength(14)
  })
})
