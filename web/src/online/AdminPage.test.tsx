import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

const auth = vi.hoisted(() => ({
  current: { status: 'signed-in', isAdmin: true, getIdToken: async () => 'token' },
}))

vi.mock('@/auth/AuthProvider', () => ({ useAuth: () => auth.current }))

import { LanguageProvider } from '@/i18n/LanguageContext'
import { AdminPage } from '@/online/AdminPage'

afterEach(() => {
  vi.unstubAllGlobals()
  auth.current = { status: 'signed-in', isAdmin: true, getIdToken: async () => 'token' }
})

function renderAdmin() {
  return render(
    <LanguageProvider initialLanguage="en">
      <MemoryRouter initialEntries={['/admin']}>
        <Routes>
          <Route path="/admin" element={<AdminPage />} />
          <Route path="/" element={<p>home</p>} />
        </Routes>
      </MemoryRouter>
    </LanguageProvider>,
  )
}

function jsonResponse(body: unknown) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('admin page', () => {
  it('sends a non-admin back home without calling the API', () => {
    auth.current = {
      status: 'signed-in',
      isAdmin: false,
      getIdToken: async () => 'token',
    }
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    renderAdmin()
    expect(screen.getByText('home')).toBeTruthy()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('picks the game and the house from lists, previews, then confirms', async () => {
    const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
      if (path === '/api/admin/games') {
        return jsonResponse({
          games: [
            {
              id: 'game-1',
              name: 'Les Marches',
              turn: 3,
              season: 'summer',
              players: ['Alba', 'Bran'],
            },
          ],
        })
      }
      if (path.endsWith('/houses')) {
        return jsonResponse({
          houses: [
            { player: 'P1', name: 'Alba', accountName: 'Alice', capital: 'ABC' },
            { player: 'P2', name: 'Bran', accountName: 'Bob', capital: 'DEF' },
          ],
        })
      }
      const dryRun = JSON.parse(String(init?.body)).dryRun as boolean
      return jsonResponse({
        dryRun,
        applied: !dryRun,
        revision: dryRun ? 4 : 5,
        changes: [
          { subject: 'territory ABC', field: 'army', before: '-', after: 'A9 (P1, 3)' },
        ],
      })
    })
    vi.stubGlobal('fetch', fetchMock)
    renderAdmin()
    const game = (await screen.findByRole('option', {
      name: /Les Marches/,
    })) as HTMLOptionElement
    fireEvent.change(screen.getByLabelText('Game in progress'), {
      target: { value: game.value },
    })
    await screen.findByRole('option', { name: /Alba \(P1\) · Alice · capital ABC/ })
    fireEvent.change(screen.getByLabelText('House id (for example P1)'), {
      target: { value: 'P1' },
    })
    expect((screen.getByLabelText('Territory code') as HTMLInputElement).value).toBe(
      'ABC',
    )
    fireEvent.change(screen.getByLabelText('Troops to add'), { target: { value: '3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Preview the change' }))
    await screen.findByText(/A9 \(P1, 3\)/)
    const posts = () => fetchMock.mock.calls.filter(([, init]) => init?.method === 'POST')
    expect(posts()).toHaveLength(1)
    expect(JSON.parse(String(posts()[0][1]?.body))).toMatchObject({
      dryRun: true,
      territory: 'ABC',
      player: 'P1',
      troops: 3,
    })

    fireEvent.click(screen.getByRole('button', { name: 'Confirm and apply' }))
    await waitFor(() => expect(posts()).toHaveLength(2))
    expect(JSON.parse(String(posts()[1][1]?.body)).dryRun).toBe(false)
    await screen.findByText('Applied. The game is now at revision 5.')
  })
})
