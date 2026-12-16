import { render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'

import { CreditsPanel } from '@/components/CreditsPanel'
import { InfoPage } from '@/components/InfoPage'
import { LanguageProvider } from '@/i18n/LanguageContext'
import {
  CARD_CREDITS,
  CC_BY_URL,
  CREDIT_AUTHORS,
  MARKER_CREDITS,
  MEUBLE_CREDITS,
  iconUrl,
} from '@/lib/credits'
import { GAME_ICON_GLYPHS } from '@/lib/game-icon-glyphs'
import { MEUBLES } from '@/types'

function renderPanel(language: 'en' | 'fr' = 'en') {
  return render(
    <LanguageProvider initialLanguage={language}>
      <MemoryRouter>
        <CreditsPanel />
      </MemoryRouter>
    </LanguageProvider>,
  )
}

describe('credits inventory', () => {
  it('credits every meuble, with a known author', () => {
    expect(Object.keys(MEUBLE_CREDITS).sort()).toEqual([...MEUBLES].sort())
    for (const credit of Object.values(MEUBLE_CREDITS)) {
      expect(CREDIT_AUTHORS[credit.author].name).not.toBe('')
      expect(credit.slug).toMatch(/^[a-z-]+$/)
    }
  })

  it('credits every game-icons glyph embedded in the app', () => {
    const credited = new Set(
      [...MARKER_CREDITS, ...CARD_CREDITS].map((credit) => credit.slug),
    )
    for (const name of Object.keys(GAME_ICON_GLYPHS)) expect(credited).toContain(name)
    expect(MARKER_CREDITS.map((credit) => credit.slug)).toEqual([
      'castle',
      'village',
      'windmill',
      'barn',
      'defensive-wall',
      'peaks',
    ])
  })

  it('links an icon to its page on its author', () => {
    expect(iconUrl(MEUBLE_CREDITS.bat)).toBe('https://game-icons.net/1x1/skoll/bat.html')
    expect(iconUrl(MARKER_CREDITS[4])).toBe(
      'https://game-icons.net/1x1/heavenly-dog/defensive-wall.html',
    )
  })
})

describe('CreditsPanel', () => {
  it('lists every icon by group with its author and a link', () => {
    const { container } = renderPanel()
    for (const id of MEUBLES) {
      const credit = MEUBLE_CREDITS[id]
      const item = container.querySelector(
        `[data-credits-group="houses"] [data-credit="${credit.slug}"]`,
      )!
      expect(item).toBeInTheDocument()
      expect(
        within(item as HTMLElement).getByRole('link', { name: credit.name }),
      ).toHaveAttribute('href', iconUrl(credit))
      expect(item).toHaveTextContent(`by ${CREDIT_AUTHORS[credit.author].name}`)
    }
    expect(container.querySelectorAll('[data-credits-group="markers"] li')).toHaveLength(
      6,
    )
    expect(container.querySelectorAll('[data-credits-group="cards"] li')).toHaveLength(6)
    expect(container.querySelectorAll('li svg')).toHaveLength(6 + 6 + MEUBLES.length)
  })

  it('names the licence and thanks game-icons.net', () => {
    renderPanel()
    expect(screen.getByRole('link', { name: 'CC BY 3.0' })).toHaveAttribute(
      'href',
      CC_BY_URL,
    )
    expect(screen.getByRole('link', { name: 'game-icons.net' })).toHaveAttribute(
      'href',
      'https://game-icons.net',
    )
  })

  it('is a page of its own, in French too', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <MemoryRouter>
          <InfoPage kind="credits" />
        </MemoryRouter>
      </LanguageProvider>,
    )
    expect(screen.getByRole('heading', { name: 'Crédits' })).toBeInTheDocument()
    expect(screen.getAllByText(/par Lorc/).length).toBeGreaterThan(0)
  })
})
