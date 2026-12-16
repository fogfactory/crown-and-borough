import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { RulesPanel } from '@/components/RulesPanel'
import { LanguageProvider } from '@/i18n/LanguageContext'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('RulesPanel', () => {
  it('loads and renders the French Markdown rules document', async () => {
    const fetchMock = vi.fn(() =>
      Promise.resolve({
        ok: true,
        text: async () => '# Règles du jeu\n\nUne règle **importante**.\n',
      } as Response),
    )
    vi.stubGlobal('fetch', fetchMock)

    render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel />
      </LanguageProvider>,
    )

    expect(screen.getByText('Chargement des règles...')).toBeInTheDocument()
    expect(
      await screen.findByRole('heading', { name: 'Règles du jeu' }),
    ).toBeInTheDocument()
    expect(screen.getByText('importante')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/api/rules?lang=fr', {
      signal: expect.anything(),
    })
  })

  it('lists the sections and subsections in a collapsible table of contents', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: true,
          text: async () =>
            '# Règles\n\n## 1. Le monde\n\n### Les régions\n\nTexte.\n\n## 2. Commander\n',
        } as Response),
      ),
    )

    render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel />
      </LanguageProvider>,
    )

    const toc = await screen.findByRole('navigation', { name: 'Table des matières' })
    expect(toc.closest('details')).not.toHaveAttribute('open')
    expect(within(toc).getByRole('link', { name: '1. Le monde' })).toBeInTheDocument()
    expect(within(toc).getByRole('link', { name: 'Les régions' })).toBeInTheDocument()
    expect(within(toc).getByRole('link', { name: '2. Commander' })).toBeInTheDocument()
  })

  it('scrolls to the heading a table of contents link points to', async () => {
    const originalScrollIntoView = HTMLElement.prototype.scrollIntoView
    const scrollIntoView = vi.fn()
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
      configurable: true,
      value: scrollIntoView,
    })
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: true,
          text: async () =>
            '# Règles\n\n## 1. Le monde\n\n```\n## pas un titre\n```\n\n### Les régions\n\nTexte.\n',
        } as Response),
      ),
    )

    render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel />
      </LanguageProvider>,
    )

    const toc = await screen.findByRole('navigation', { name: 'Table des matières' })
    expect(within(toc).getAllByRole('link')).toHaveLength(2)
    const link = within(toc).getByRole('link', { name: 'Les régions' })
    const heading = screen.getByRole('heading', { name: 'Les régions' })
    expect(heading.id).toBe(link.getAttribute('href')?.slice(1))
    fireEvent.click(link)
    expect(scrollIntoView).toHaveBeenCalled()
    expect(scrollIntoView.mock.instances[0]).toBe(heading)
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
      configurable: true,
      value: originalScrollIntoView,
    })
  })

  it('shows a loading error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: false,
          status: 503,
          text: async () => 'unavailable',
        } as Response),
      ),
    )

    render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel />
      </LanguageProvider>,
    )

    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Impossible de charger les règles (503)',
      )
    })
  })

  it('leaves scrolling to the page in the full-page variant', async () => {
    const fetchMock = vi.fn(() =>
      Promise.resolve({
        ok: true,
        text: async () => '# Règles du jeu\n\nUn texte suffisamment long.\n',
      } as Response),
    )
    vi.stubGlobal('fetch', fetchMock)

    const { container } = render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel variant="page" />
      </LanguageProvider>,
    )

    await screen.findByRole('heading', { name: 'Règles du jeu' })
    expect(container.querySelector('[class*="max-h-"]')).not.toBeInTheDocument()
    expect(container.querySelector('[class*="overflow-y-auto"]')).not.toBeInTheDocument()
  })

  it('scrolls to the requested rules section', async () => {
    const originalScrollIntoView = HTMLElement.prototype.scrollIntoView
    const scrollIntoView = vi.fn()
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
      configurable: true,
      value: scrollIntoView,
    })
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: true,
          text: async () =>
            '# Règles\n\n<a id="rules-action-orders"></a>\n\n## 4. Aide-mémoire des ordres\n\n<a id="rules-winter-orders"></a>\n\n## 5. Ordres d’hiver\n',
        } as Response),
      ),
    )

    const { rerender } = render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel />
      </LanguageProvider>,
    )
    await screen.findByRole('heading', { name: '4. Aide-mémoire des ordres' })

    rerender(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel targetSection="winter-orders" navigationKey={1} />
      </LanguageProvider>,
    )

    await waitFor(() => {
      expect(scrollIntoView).toHaveBeenCalledWith({ behavior: 'smooth', block: 'start' })
    })

    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
      configurable: true,
      value: originalScrollIntoView,
    })
  })

  it('draws an orders block like the order editor, with muted # comments', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: true,
          text: async () =>
            '# Règles\n\n```orders\nROS A BOI   # attaque BOI\nP ATL\n```\n',
        } as Response),
      ),
    )

    render(
      <LanguageProvider initialLanguage="fr">
        <RulesPanel />
      </LanguageProvider>,
    )

    const comment = await screen.findByText('# attaque BOI')
    expect(comment.tagName).toBe('SPAN')
    expect(comment.className).toContain('italic')
    expect(screen.getAllByText('A')[0].tagName).toBe('STRONG')
    expect(screen.getByText('P').tagName).toBe('STRONG')
  })

  it('loads the English document and keeps the section anchors of the document', async () => {
    const fetchMock = vi.fn(() =>
      Promise.resolve({
        ok: true,
        text: async () =>
          '# Game Rules\n\n<a id="rules-action-orders"></a>\n\n## 4. Order Cheat Sheet\n\n<a id="rules-bonus-cards"></a>\n\n### Bonus cards\n',
      } as Response),
    )
    vi.stubGlobal('fetch', fetchMock)

    render(
      <LanguageProvider initialLanguage="en">
        <RulesPanel />
      </LanguageProvider>,
    )

    expect(await screen.findByRole('heading', { name: 'Game Rules' })).toBeInTheDocument()
    expect(document.getElementById('rules-action-orders')).toBeInTheDocument()
    expect(document.getElementById('rules-bonus-cards')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/api/rules?lang=en', {
      signal: expect.anything(),
    })
  })
})
