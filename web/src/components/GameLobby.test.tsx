import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { GameLobby, orderCandidates } from '@/components/GameLobby'
import { MapPreview } from '@/components/MapPreview'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { GameLobby as LobbyData, CandidateMapData } from '@/types'

const square = (x: number, y: number): Array<[number, number]> => [
  [x, y],
  [x + 10, y],
  [x + 10, y + 10],
  [x, y + 10],
]

const candidateMap: CandidateMapData = {
  territories: [
    {
      id: 'AAA',
      name: 'A',
      terrain: 'plain',
      village: false,
      points: square(0, 0),
      borders: [{ id: 'BBB', kind: 'none' }],
    },
    {
      id: 'BBB',
      name: 'B',
      terrain: 'forest',
      village: true,
      points: square(10, 0),
      borders: [
        { id: 'AAA', kind: 'none' },
        { id: 'CCC', kind: 'none' },
      ],
    },
    {
      id: 'CCC',
      name: 'C',
      terrain: 'hill',
      village: false,
      points: square(20, 0),
      borders: [{ id: 'BBB', kind: 'none' }],
    },
  ],
  regions: [
    { id: 'R1', seed: 'AAA', territories: ['AAA', 'BBB'] },
    { id: 'R2', seed: 'CCC', territories: ['CCC'] },
  ],
  starts: [],
}

const fetchMock = vi.fn()

const lobby: LobbyData = {
  seedCandidates: [
    { index: 0, seed: 'aaaa' },
    { index: 1, seed: 'bbbb' },
    { index: 2, seed: 'cccc' },
  ],
  seedRanking: [],
  houseName: '',
  armsPreferences: {
    tinctures: [],
    tincturesLast: [],
    charges: [],
    chargesLast: [],
    chargeColor: '',
    meuble: '',
    meubleColor: '',
  },
  awaitingCreator: false,
}

function renderLobby(
  overrides: Partial<LobbyData> = {},
  onVote = vi.fn().mockResolvedValue(undefined),
  onConfirm?: () => Promise<void>,
  onArmsPreferences = vi.fn().mockResolvedValue(undefined),
) {
  render(
    <LanguageProvider initialLanguage="en">
      <GameLobby
        gameId="game-1"
        tokenProvider={{ getIdToken: async () => 'token' }}
        lobby={{ ...lobby, ...overrides }}
        houseName=""
        onRename={vi.fn().mockResolvedValue(undefined)}
        onVote={onVote}
        onArmsPreferences={onArmsPreferences}
        onConfirm={onConfirm}
      />
    </LanguageProvider>,
  )
  return onVote
}

describe('MapPreview', () => {
  it('draws every territory with its terrain, tinted by region and bordered by region', () => {
    const { container } = render(<MapPreview map={candidateMap} label="Preview" />)
    expect(screen.getByRole('img', { name: 'Preview' })).toBeInTheDocument()
    expect(container.querySelectorAll('[data-preview-territory]')).toHaveLength(3)
    expect(container.querySelectorAll('[data-preview-terrain]')).toHaveLength(3)
    expect(container.querySelectorAll('path[data-preview-region]')).toHaveLength(2)
    // No text: names stay off the preview.
    expect(container.querySelector('text')).toBeNull()
  })
})

describe('orderCandidates', () => {
  it('puts the saved ranking first, then the unranked candidates', () => {
    expect(orderCandidates(lobby.seedCandidates, [2])).toEqual([2, 0, 1])
    expect(orderCandidates(lobby.seedCandidates, lobby.seedRanking)).toEqual([0, 1, 2])
  })
})

describe('GameLobby', () => {
  beforeEach(() => {
    fetchMock.mockReset()
    fetchMock.mockImplementation(
      async () =>
        new Response(JSON.stringify(candidateMap), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
    )
    vi.stubGlobal('fetch', fetchMock)
  })

  it('asks the creator to confirm, and tells the others the game waits', async () => {
    const onConfirm = vi.fn().mockResolvedValue(undefined)
    const { unmount } = render(
      <LanguageProvider initialLanguage="en">
        <GameLobby
          gameId="game-1"
          tokenProvider={{ getIdToken: async () => 'token' }}
          lobby={{ ...lobby, awaitingCreator: true }}
          houseName=""
          onRename={vi.fn().mockResolvedValue(undefined)}
          onVote={vi.fn().mockResolvedValue(undefined)}
          onArmsPreferences={vi.fn().mockResolvedValue(undefined)}
          onConfirm={onConfirm}
        />
      </LanguageProvider>,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Confirm my house and my vote' }))
    await waitFor(() => expect(onConfirm).toHaveBeenCalledTimes(1))
    unmount()
    renderLobby({ awaitingCreator: true })
    expect(screen.getByText(/once its creator has confirmed/)).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Confirm my house and my vote' }),
    ).toBeNull()
  })

  it('shows a preview of every candidate map', async () => {
    renderLobby()
    await waitFor(() => expect(screen.getAllByRole('img')).toHaveLength(3))
    const urls = fetchMock.mock.calls.map((call) => String(call[0]))
    expect(urls).toEqual(
      expect.arrayContaining([
        '/api/games/game-1/seed-candidates/0/map',
        '/api/games/game-1/seed-candidates/1/map',
        '/api/games/game-1/seed-candidates/2/map',
      ]),
    )
    expect(screen.getByText('You have not voted yet.')).toBeInTheDocument()
  })

  it('reorders the candidates and saves the ranking', async () => {
    const onVote = renderLobby()
    await waitFor(() => expect(screen.getAllByRole('img')).toHaveLength(3))
    fireEvent.click(screen.getByRole('button', { name: 'Move map 3 up' }))
    fireEvent.click(screen.getByRole('button', { name: 'Move map 2 up' }))
    const cards = screen
      .getAllByRole('listitem')
      .filter((card) => card.hasAttribute('data-seed-candidate'))
    expect(cards.map((card) => card.getAttribute('data-seed-candidate'))).toEqual([
      '2',
      '0',
      '1',
    ])
    expect(within(cards[0]).getByText('cccc')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save my vote' }))
    await waitFor(() => expect(onVote).toHaveBeenCalledWith([2, 0, 1]))
  })

  it('names a game whose seed the creator imposed without a vote', () => {
    renderLobby({ seedCandidates: [] })
    expect(
      screen.getByText('The seed of this game was chosen by its creator.'),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Save my vote' })).toBeNull()
  })

  it('offers the house name field with its note', () => {
    renderLobby()
    expect(screen.getByLabelText('Your house name')).toBeInTheDocument()
    expect(screen.getByText(/until you seal your first orders/)).toBeInTheDocument()
  })

  it('saves the three-zone wishes, with the absence of a charge last by default', async () => {
    const onArms = vi.fn().mockResolvedValue(undefined)
    renderLobby({}, undefined, undefined, onArms)
    const save = screen.getByRole('button', { name: 'Save my wishes' })
    expect(save).toBeDisabled()
    const list = (axis: RegExp) => within(screen.getByRole('group', { name: axis }))
    const card = (axis: RegExp, text: string) =>
      Array.from(
        screen
          .getByRole('group', { name: axis })
          .querySelectorAll<HTMLElement>('[data-card-main]'),
      ).find((node) => new RegExp(`^\\d*${text}$`).test(node.textContent ?? ''))!
    const field = /^Field/
    const charge = /^Charge(?! colour)/
    // Clicking an indifferent card ranks it last; the cards reflow.
    fireEvent.click(card(field, 'Rose'))
    fireEvent.click(card(field, 'Pers'))
    fireEvent.click(card(field, 'Gules'))
    const rankedNames = () =>
      Array.from(
        document
          .querySelector('[data-arms-axis="Field (tincture)"] [data-zone="ranked"]')!
          .querySelectorAll('[data-card-main]'),
      ).map((node) =>
        (node.textContent ?? '')
          .replace(/^\d+/, '')
          .replace(/\(.*\)/, '')
          .trim(),
      )
    expect(rankedNames()).toEqual(['Rose', 'Pers', 'Gules'])
    // Clicking a ranked card sends it back to indifferent.
    fireEvent.click(card(field, 'Rose'))
    expect(rankedNames()).toEqual(['Pers', 'Gules'])
    // The menu moves a card later, and to the not-selected zone.
    fireEvent.keyDown(list(field).getByRole('button', { name: /^Move Pers \(/ }), {
      key: 'ArrowDown',
    })
    expect(rankedNames()).toEqual(['Gules', 'Pers'])
    fireEvent.click(list(field).getByRole('button', { name: 'Not selected: Vert' }))
    expect(list(field).getByText('Ranked (2)', { exact: false })).toBeInTheDocument()
    // The absence of a charge starts not selected; ranking it puts it in the ranking.
    expect(
      document.querySelector('[data-arms-axis="Charge"] [data-zone="last"]')!.textContent,
    ).toContain('No charge')
    fireEvent.click(card(charge, 'Bend'))
    fireEvent.click(card(charge, 'No charge'))
    // The meuble is one choice, replaced by the next one; no ranking.
    const radio = (axis: RegExp, name: string) =>
      within(screen.getByRole('group', { name: axis })).getByRole('radio', { name })
    fireEvent.click(radio(/^Meuble \(figure\)/, 'Lion'))
    fireEvent.click(radio(/^Meuble \(figure\)/, 'Unicorn'))
    expect(radio(/^Meuble \(figure\)/, 'Lion')).not.toBeChecked()
    fireEvent.click(radio(/^Charge colour/, 'Argent (silver)'))
    fireEvent.click(radio(/^Meuble colour/, 'Or (gold)'))
    fireEvent.click(save)
    await waitFor(() =>
      expect(onArms).toHaveBeenCalledWith({
        tinctures: ['gules', 'pers'],
        tincturesLast: ['vert'],
        charges: ['bend', 'none'],
        chargesLast: [],
        chargeColor: 'argent',
        meuble: 'unicorn',
        meubleColor: 'or',
      }),
    )
  })

  it('leaves the absence of a charge out of the last charges, and resets a list', async () => {
    const onArms = vi.fn().mockResolvedValue(undefined)
    renderLobby({}, undefined, undefined, onArms)
    const axis = within(screen.getByRole('group', { name: /^Charge(?! colour)/ }))
    const reset = axis.getByRole('button', { name: 'Everything indifferent' })
    expect(reset).toBeDisabled()
    const mainOf = (text: string) =>
      Array.from(
        document.querySelectorAll<HTMLElement>(
          '[data-arms-axis="Charge"] [data-card-main]',
        ),
      ).find((node) => new RegExp(`^\\d*${text}$`).test(node.textContent ?? ''))!
    fireEvent.click(mainOf('No charge'))
    fireEvent.click(mainOf('No charge'))
    // Back to its default zone: nothing changed, nothing to save.
    expect(screen.getByRole('button', { name: 'Save my wishes' })).toBeDisabled()
    fireEvent.click(mainOf('Fess'))
    fireEvent.click(axis.getByRole('button', { name: 'Not selected: Pale' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save my wishes' }))
    await waitFor(() =>
      expect(onArms).toHaveBeenCalledWith({
        tinctures: [],
        tincturesLast: [],
        charges: ['fess'],
        chargesLast: ['pale'],
        chargeColor: '',
        meuble: '',
        meubleColor: '',
      }),
    )
    fireEvent.click(reset)
    expect(reset).toBeDisabled()
  })

  it('previews the first wish and follows the saved wishes', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <GameLobby
          gameId="game-1"
          tokenProvider={{ getIdToken: async () => 'token' }}
          lobby={{
            ...lobby,
            armsPreferences: {
              tinctures: ['pers'],
              tincturesLast: [],
              charges: ['pall'],
              chargesLast: [],
              chargeColor: 'rose',
              meuble: 'lion',
              meubleColor: 'argent',
            },
          }}
          houseName=""
          onRename={vi.fn().mockResolvedValue(undefined)}
          onVote={vi.fn().mockResolvedValue(undefined)}
          onArmsPreferences={vi.fn().mockResolvedValue(undefined)}
        />
      </LanguageProvider>,
    )
    const preview = container.querySelector('[data-arms-preview]')!
    expect(preview.querySelector('path[fill="#14285a"]')).toBeInTheDocument()
    expect(preview.querySelector('[data-charge="pall"]')).toBeInTheDocument()
    expect(preview.querySelector('[data-meuble="lion"]')).toBeInTheDocument()
    expect(
      within(preview as HTMLElement).getByText(/a wish, not a promise/),
    ).toBeInTheDocument()
    expect(screen.getByText('Your wishes are saved.')).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'Lion' })).toBeChecked()
    // The charge takes its chosen colour and the meuble its metal.
    expect(
      preview.querySelector('[data-charge="pall"] path')?.getAttribute('stroke'),
    ).toBe('#c24a86')
    expect(preview.querySelector('[data-meuble="lion"]')).toHaveAttribute(
      'fill',
      '#f1ede3',
    )
    // The saved ranking is shown as ranked cards.
    expect(
      within(
        document.querySelector(
          '[data-arms-axis="Field (tincture)"] [data-zone="ranked"]',
        )!,
      ).getByRole('button', { name: 'Make Pers indifferent' }),
    ).toBeInTheDocument()
  })

  it('explains that an indifferent meuble is drawn at the start', () => {
    renderLobby()
    expect(
      within(screen.getByRole('group', { name: /^Meuble \(figure\)/ })).getByRole(
        'radio',
        {
          name: 'Indifferent',
        },
      ),
    ).toBeChecked()
    expect(screen.getByText(/a meuble is drawn for you/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('radio', { name: 'No meuble' }))
    expect(screen.queryByText(/a meuble is drawn for you/)).toBeNull()
  })

  it('previews the contrast metal when a colour wish equals the first field', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <GameLobby
          gameId="game-1"
          tokenProvider={{ getIdToken: async () => 'token' }}
          lobby={{
            ...lobby,
            armsPreferences: {
              tinctures: ['pers'],
              tincturesLast: [],
              charges: ['pall'],
              chargesLast: [],
              chargeColor: 'pers',
              meuble: 'lion',
              meubleColor: 'pers',
            },
          }}
          houseName=""
          onRename={vi.fn().mockResolvedValue(undefined)}
          onVote={vi.fn().mockResolvedValue(undefined)}
          onArmsPreferences={vi.fn().mockResolvedValue(undefined)}
        />
      </LanguageProvider>,
    )
    const preview = container.querySelector('[data-arms-preview]')!
    // Pers takes or as its contrast metal.
    expect(
      preview.querySelector('[data-charge="pall"] path')?.getAttribute('stroke'),
    ).toBe('#d8ab35')
    expect(preview.querySelector('[data-meuble="lion"]')).toHaveAttribute(
      'fill',
      '#d8ab35',
    )
  })

  it('previews the first indifferent card when nothing is ranked', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <GameLobby
          gameId="game-1"
          tokenProvider={{ getIdToken: async () => 'token' }}
          lobby={lobby}
          houseName=""
          onRename={vi.fn().mockResolvedValue(undefined)}
          onVote={vi.fn().mockResolvedValue(undefined)}
          onArmsPreferences={vi.fn().mockResolvedValue(undefined)}
        />
      </LanguageProvider>,
    )
    const preview = container.querySelector('[data-arms-preview]')!
    expect(preview.querySelector('path[fill="#b3322b"]')).toBeInTheDocument()
    expect(preview.querySelector('[data-charge="bend"]')).toBeInTheDocument()
    expect(within(preview as HTMLElement).getByText(/nothing ranked/)).toBeInTheDocument()
  })

  it('previews the noble, the fiefed noble and the army in the previewed arms', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <GameLobby
          gameId="game-1"
          tokenProvider={{ getIdToken: async () => 'token' }}
          lobby={{
            ...lobby,
            armsPreferences: {
              ...lobby.armsPreferences,
              tinctures: ['pers'],
              charges: ['pall'],
              chargeColor: 'rose',
              meuble: 'lion',
              meubleColor: 'argent',
            },
          }}
          houseName=""
          onRename={vi.fn().mockResolvedValue(undefined)}
          onVote={vi.fn().mockResolvedValue(undefined)}
          onArmsPreferences={vi.fn().mockResolvedValue(undefined)}
        />
      </LanguageProvider>,
    )
    const piece = (name: string) =>
      container.querySelector(`[data-preview-piece="${name}"]`) as HTMLElement
    for (const name of ['noble', 'fief', 'army']) {
      const root = piece(name)
      expect(root).toBeInTheDocument()
      expect(root.querySelector('path[fill="#14285a"]')).toBeInTheDocument()
      // Never a meuble on a tunic or a flag.
      expect(root.querySelector('[data-meuble]')).toBeNull()
    }
    // The surcoat of a fief holder and the flag carry the charge in its color;
    // a noble without a fief wears the plain tincture.
    for (const name of ['fief', 'army']) {
      expect(piece(name).querySelector('[data-charge="pall"] path')).toHaveAttribute(
        'stroke',
        '#c24a86',
      )
    }
    expect(piece('noble').querySelector('[data-charge]')).toBeNull()
    // The fiefed noble wears a crown over its surcoat; the other does not.
    expect(piece('fief').querySelector('[data-crown="county"]')).toBeInTheDocument()
    expect(piece('noble').querySelector('[data-crown]')).toBeNull()
    expect(piece('army').querySelector('[data-army-icon]')).toBeInTheDocument()
    expect(within(piece('fief')).getByText('Noble with a fief')).toBeInTheDocument()
  })
})
