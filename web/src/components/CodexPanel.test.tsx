import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { CodexPanel } from '@/components/CodexPanel'
import { LanguageProvider } from '@/i18n/LanguageContext'

const deck = {
  id: 'combat-support',
  title: 'Combats et soutiens',
  summary: 'Comment une saison tranche.',
  minutes: 6,
  slides: [
    {
      id: 'first',
      title: 'Première slide',
      kind: 'rule',
      cites: ['rules-chain'],
      concepts: ['support'],
      body: 'Une règle **claire**.',
    },
    {
      id: 'second',
      title: 'Seconde slide',
      kind: 'rule',
      cites: ['rules-support'],
      concepts: [],
      body: 'Autre texte.',
      image: '/codex/{lang}/demo.svg',
      image_alt: 'Un schéma',
      check: {
        question: 'Qui entre ?',
        options: ['Personne', 'Tout le monde'],
        answer: 0,
        explain: 'Statu quo.',
      },
    },
  ],
}

function stubCodex() {
  const fetchMock = vi.fn((url: string) => {
    const body = url.startsWith('/api/codex/tracks?')
      ? [
          {
            id: 'profile',
            title: 'Profil',
            assumes: 'Tu connais.',
            done_when: 'Tu sais.',
          },
        ]
      : url.startsWith('/api/codex/tracks/profile')
        ? {
            id: 'profile',
            title: 'Profil',
            assumes: 'Tu connais.',
            done_when: 'Tu sais.',
            deck_list: [{ ...deck, mode: 'skim', slides: [deck.slides[0]] }],
          }
        : url.startsWith('/api/codex/journeys?')
          ? [{ id: 'path' }]
          : url.startsWith('/api/codex/journeys/path')
            ? {
                id: 'path',
                title: 'Parcours',
                goal: 'Un but.',
                done_when: 'Tu sais.',
                deck_list: [deck],
              }
            : {
                id: 'support',
                name: 'Soutien',
                definition: 'Ajoute une force.',
                aliases: null,
              }
    return Promise.resolve({ ok: true, json: async () => body } as Response)
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => {
  vi.unstubAllGlobals()
})

function renderPanel() {
  render(
    <LanguageProvider initialLanguage="fr">
      <CodexPanel />
    </LanguageProvider>,
  )
}

describe('CodexPanel', () => {
  it('lists the journeys with their decks in the current language', async () => {
    const fetchMock = stubCodex()
    renderPanel()

    expect(await screen.findByRole('heading', { name: 'Parcours' })).toBeInTheDocument()
    expect(screen.getByText('Combats et soutiens')).toBeInTheDocument()
    expect(screen.getByText('2 slides, environ 6 min')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/codex/journeys?lang=fr',
      expect.anything(),
    )
  })

  it('reads a deck slide by slide, with a quiz and the concepts', async () => {
    stubCodex()
    renderPanel()

    fireEvent.click(await screen.findByRole('button', { name: /Combats et soutiens/ }))
    expect(screen.getByRole('heading', { name: 'Première slide' })).toBeInTheDocument()
    expect(screen.getByText('claire')).toBeInTheDocument()
    expect(screen.getByText('Slide 1 sur 3')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Précédent' })).toBeDisabled()

    const concept = await screen.findByRole('button', { name: 'Soutien' })
    fireEvent.click(concept)
    expect(screen.getByText('Ajoute une force.')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Suivant' }))
    expect(screen.getByRole('heading', { name: 'Seconde slide' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Un schéma' })).toHaveAttribute(
      'src',
      '/codex/fr/demo.svg',
    )

    // The quiz is a page of its own.
    fireEvent.click(screen.getByRole('button', { name: 'Suivant' }))
    expect(screen.getByRole('heading', { name: /Vérifie-toi/ })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Tout le monde' }))
    expect(screen.getByRole('status')).toHaveTextContent('Pas tout à fait. Statu quo.')

    fireEvent.click(screen.getByRole('button', { name: 'Terminer' }))
    expect(await screen.findByRole('heading', { name: 'Parcours' })).toBeInTheDocument()
  })

  it('offers the profiles and reads the essential slides of one', async () => {
    const fetchMock = stubCodex()
    renderPanel()

    fireEvent.click(await screen.findByRole('button', { name: /Profil/ }))
    expect(await screen.findByRole('heading', { name: 'Profil' })).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/codex/tracks/profile?lang=fr',
      expect.anything(),
    )
    expect(screen.getByText(/L'essentiel · 1 slides/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: /Combats et soutiens/ }))
    expect(screen.getByRole('heading', { name: 'Première slide' })).toBeInTheDocument()
    expect(screen.getByText('Slide 1 sur 1')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Terminer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Tous les parcours' }))
    expect(
      await screen.findByRole('heading', { name: 'Choisis ton profil' }),
    ).toBeInTheDocument()
  })

  it('moves between slides with the arrow keys', async () => {
    stubCodex()
    renderPanel()

    fireEvent.click(await screen.findByRole('button', { name: /Combats et soutiens/ }))
    fireEvent.keyDown(window, { key: 'ArrowRight' })
    expect(screen.getByRole('heading', { name: 'Seconde slide' })).toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'ArrowLeft' })
    expect(screen.getByRole('heading', { name: 'Première slide' })).toBeInTheDocument()
  })

  it('reports a loading failure', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.resolve({ ok: false, status: 500 } as Response)),
    )
    renderPanel()

    await waitFor(() =>
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Impossible de charger les decks (500)',
      ),
    )
  })
})
