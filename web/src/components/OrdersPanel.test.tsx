import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { OrdersPanel, SealOrders } from '@/components/OrdersPanel'
import { LanguageProvider } from '@/i18n/LanguageContext'
import { buildOrdersBody } from '@/lib/orders-body'
import type {
  CardKind,
  Noble,
  OrdersPreview,
  Region,
  StateData,
  Territory,
} from '@/types'
import { withText } from '@/test/text'

/** Picks the first card of the hand fan, which shows its play controls. */
function pickHandCard(code?: string) {
  const card = document.querySelector<HTMLElement>(
    code ? `[data-hand-card="${code}"]` : '[data-hand-card]',
  )
  if (!card) throw new Error('no card in the hand fan')
  fireEvent.click(card)
}
const state: StateData = {
  turn: 4,
  season: 'spring',
  phase: 'regular',
  players: [{ id: 'P1', name: 'One', color: '#a84632' }],
  territories: [],
  nobles: [],
}

function phaseOf(season: StateData['season']): StateData['phase'] {
  return season === 'winter' ? 'winter' : 'regular'
}

function renderOrdersPanel(
  season: StateData['season'],
  onOpenRules = vi.fn(),
  nobles: Noble[] = state.nobles,
  specialDraft = '',
) {
  return render(
    <LanguageProvider initialLanguage="fr">
      <OrdersPanel
        state={{ ...state, season, phase: phaseOf(season), nobles }}
        player="P1"
        chainDrafts={{}}
        winterDraft=""
        specialDraft={specialDraft}
        onChainChange={vi.fn()}
        onWinterChange={vi.fn()}
        onSpecialChange={vi.fn()}
        onOpenRules={onOpenRules}
      />
      <SealOrders
        state={{ ...state, season, phase: phaseOf(season), nobles }}
        player="P1"
        winterDraft=""
        specialDraft={specialDraft}
        status="pending"
        submitting={null}
        error={null}
        onSeal={vi.fn()}
      />
    </LanguageProvider>,
  )
}

function renderWithPreview(
  season: StateData['season'],
  preview: OrdersPreview,
  language: 'fr' | 'en' = 'fr',
  drafts: {
    nobles?: Noble[]
    chainDrafts?: Record<string, string>
    winterDraft?: string
  } = {},
) {
  return render(
    <LanguageProvider initialLanguage={language}>
      <OrdersPanel
        state={{
          ...state,
          season,
          phase: phaseOf(season),
          nobles: drafts.nobles ?? state.nobles,
        }}
        player="P1"
        chainDrafts={drafts.chainDrafts ?? {}}
        winterDraft={drafts.winterDraft ?? ''}
        preview={preview}
        specialDraft=""
        onChainChange={vi.fn()}
        onWinterChange={vi.fn()}
        onSpecialChange={vi.fn()}
        onOpenRules={vi.fn()}
      />
    </LanguageProvider>,
  )
}

describe('OrdersPanel seasonal presentation', () => {
  it('makes winter direct investments visually and textually distinct', () => {
    const { container } = renderOrdersPanel('winter')

    const heading = screen.getByRole('heading', { name: "Ordres d'hiver" })
    expect(heading.querySelector('svg')).toBeInTheDocument()
    // One summary line; the full help waits behind the "?" button.
    expect(
      screen.getByText(
        'Investissements directs seulement : ni chaînes ni mouvement de troupes.',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByText(/Investissements directs uniquement/),
    ).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: "Aide : Ordres d'hiver" }))
    expect(screen.getByText(/Investissements directs uniquement/)).toBeInTheDocument()
    expect(screen.getByText(/sans chaînes ni mouvements militaires/)).toBeInTheDocument()
    // The full help names no order syntax: it lives in the input templates.
    expect(screen.getByText(/Investissements directs uniquement/)).not.toHaveTextContent(
      /D C/,
    )
    expect(screen.queryByLabelText('Ordres de cartes spéciales')).not.toBeInTheDocument()
    expect(screen.getByPlaceholderText(/D C BT/)).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: "Sceller les ordres d'hiver" }),
    ).toBeInTheDocument()
    expect(container.querySelector('section')).toHaveClass('bg-winter-100/80')
  })

  it('lists the server messages of malformed winter lines', () => {
    renderWithPreview(
      'winter',
      {
        errors: [],
        chains: [],
        winter: [
          { line: 1, status: 'invalid', message: 'Ordre d’hiver inconnu' },
          {
            line: 2,
            status: 'applied',
            type: 'recruit_troop',
            territory: 'ROS',
            cost: 1,
          },
          { line: 3, status: 'invalid', message: 'Code de territoire inconnu : ZZZ' },
        ],
        winterCost: { spent: 1, available: 25, conserved: 0 },
      },
      'fr',
      { winterDraft: 'X\nR ROS\nB ZZZ' },
    )

    const errors = screen.getByRole('alert', {
      name: "Erreurs de syntaxe des ordres d'hiver",
    })
    expect(within(errors).getAllByRole('listitem')).toHaveLength(2)
    expect(errors).toHaveTextContent(/Ligne 1 .*Ordre d’hiver inconnu/)
    expect(errors).toHaveTextContent(/Ligne 3 .*ZZZ/)
  })

  it('lists refused winter lines and resource warnings with line numbers', () => {
    renderWithPreview(
      'winter',
      {
        errors: [],
        chains: [],
        winter: [
          {
            line: 1,
            status: 'rejected',
            type: 'recruit_troop',
            territory: 'BRU',
            reason: 'troop_requires_adjacent_noble',
          },
          {
            line: 2,
            status: 'rejected',
            type: 'build',
            territory: 'BRU',
            reason: 'insufficient_resources',
          },
        ],
        warnings: [
          {
            source: 'winter',
            line: 1,
            code: 'troop_requires_adjacent_noble',
            message: 'troop_requires_adjacent_noble',
            level: 'error',
          },
          {
            source: 'winter',
            line: 2,
            code: 'insufficient_resources',
            message: 'insufficient_resources',
            level: 'warning',
          },
        ],
        winterCost: { spent: 0, available: 0, conserved: 0 },
      },
      'fr',
      { winterDraft: 'R T BRU\nC M BRU' },
    )

    const diagnostics = screen.getByRole('status', {
      name: "Diagnostics des ordres d'hiver",
    })
    expect(within(diagnostics).getAllByRole('listitem')).toHaveLength(2)
    expect(diagnostics).toHaveTextContent(
      /Ligne 1 .*Un noble libre doit être sur le territoire ou à côté/,
    )
    expect(diagnostics).toHaveTextContent(/Ligne 2 .*Ressources insuffisantes/)
  })

  it('drops the line of an error once its chain changed, until the next preview', () => {
    const nobles: Noble[] = [
      {
        id: 'N1',
        code: 'HUG',
        name: 'Hugues',
        owner: 'P1',
        location: 'ROS',
        status: 'free',
      },
    ]
    const preview: OrdersPreview = {
      errors: [
        {
          source: 'chain',
          noble: 'HUG',
          line: 2,
          code: 'not_adjacent',
          message: 'pas adjacent',
        },
      ],
      chains: [],
      winter: [],
    }
    const spring: StateData = { ...state, season: 'spring', nobles }
    const sent = (draft: string) =>
      buildOrdersBody(spring, 'P1', {
        chainDrafts: { HUG: draft },
        winterDraft: '',
        specialDraft: '',
      })
    const panel = (draft: string) => (
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={spring}
          player="P1"
          chainDrafts={{ HUG: draft }}
          winterDraft=""
          preview={preview}
          ordersBody={sent(draft)}
          previewedBody={sent('M BRU')}
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>
    )
    const { rerender } = render(panel('M BRU'))
    expect(document.querySelectorAll('[data-order-error-line]')).toHaveLength(1)

    rerender(panel('P ROS\nM BRU'))
    expect(document.querySelectorAll('[data-order-error-line]')).toHaveLength(0)
    const errors = screen.getByRole('alert', {
      name: 'Erreurs de la chaîne de Hugues (HUG)',
    })
    expect(errors).toHaveTextContent('pas adjacent')
    expect(errors).not.toHaveTextContent('Ligne')
  })

  it('shows chain errors found by the server while the player types', () => {
    renderWithPreview(
      'spring',
      {
        errors: [
          {
            source: 'chain',
            noble: 'HUG',
            line: 2,
            code: 'not_adjacent',
            message: 'BRU n’est pas adjacent',
          },
          { source: 'winter', code: 'winter_out_of_season', message: 'hors saison' },
        ],
        chains: [],
        winter: [],
      },
      'fr',
      {
        nobles: [
          {
            id: 'N1',
            code: 'HUG',
            name: 'Hugues',
            owner: 'P1',
            location: 'ROS',
            status: 'free',
          },
        ],
        // Sent as "HUG\nM BRU\nP ROS": the server line 2 is the draft line 1.
        chainDrafts: { HUG: 'M BRU\nP ROS' },
      },
    )

    const errors = screen.getByRole('alert', {
      name: 'Erreurs de la chaîne de Hugues (HUG)',
    })
    expect(within(errors).getAllByRole('listitem')).toHaveLength(1)
    expect(errors).toHaveTextContent(/Ligne 1 .*BRU n’est pas adjacent/)
    expect(screen.getByLabelText('Chaîne de HUG')).toHaveAttribute('aria-invalid', 'true')
    expect(document.querySelectorAll('[data-order-error-line]')).toHaveLength(1)
  })

  it('keeps the ordinary command panel outside winter', () => {
    renderOrdersPanel('spring')

    expect(screen.getByRole('heading', { name: "Chaînes d'ordres" })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sceller les ordres' })).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: "Sceller les ordres d'hiver" }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByText(/Investissements directs uniquement/),
    ).not.toBeInTheDocument()
  })

  it('allows hostage chains but blocks dungeon chains', () => {
    renderOrdersPanel('spring', vi.fn(), [
      {
        id: 'N1',
        code: 'HOS',
        name: 'Hostage',
        owner: 'P1',
        location: 'ROS',
        status: 'hostage',
      },
      {
        id: 'N2',
        code: 'DUN',
        name: 'Dungeon',
        owner: 'P1',
        location: 'ROS',
        status: 'dungeon',
      },
    ])

    expect(screen.getByLabelText('Chaîne de HOS')).not.toBeDisabled()
    expect(screen.getByLabelText('Chaîne de DUN')).toBeDisabled()
    expect(screen.getByText('Otage')).toBeInTheDocument()
    expect(screen.getByText('Donjon')).toBeInTheDocument()
  })

  it('does not require action orders when every noble is in a dungeon', () => {
    renderOrdersPanel('spring', vi.fn(), [
      {
        id: 'N1',
        code: 'DUN',
        name: 'Dungeon',
        owner: 'P1',
        location: 'ROS',
        status: 'dungeon',
      },
    ])

    expect(screen.getByText(/Aucun noble apte à émettre/)).toBeInTheDocument()
    expect(screen.getByLabelText('Ordres de cartes spéciales')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sceller les ordres' })).toBeDisabled()
  })

  it('allows a deck-only submission without an emitting noble', () => {
    renderOrdersPanel(
      'spring',
      vi.fn(),
      [
        {
          id: 'N1',
          code: 'DUN',
          name: 'Dungeon',
          owner: 'P1',
          location: 'ROS',
          status: 'dungeon',
        },
      ],
      'P BT ROS',
    )

    expect(screen.getByRole('button', { name: 'Sceller les ordres' })).not.toBeDisabled()
  })

  it('shows short card labels and aggregates duplicate cards', () => {
    const handState: StateData = {
      ...state,
      season: 'spring',
      specialHand: ['fair_weather', 'abundant_harvest', 'fair_weather'],
    }
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={handState}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )

    // The hand fan shows each card once, with its copies.
    expect(screen.getByRole('button', { name: 'Beau temps (BT) ×2' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Bonne récolte (RA)' })).toBeInTheDocument()
  })

  it('warns about scheduled calamities in the deck panel', () => {
    const warningState: StateData = {
      ...state,
      season: 'spring',
      announcements: [
        { kind: 'plague', season: 'summer', region: 'ROS', year: 2 },
        { kind: 'famine', season: 'winter', region: 'BOI', year: 2 },
      ],
    }
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={warningState}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )

    // A forecast is a warning, not an alert.
    expect(
      screen.getByText('Calamités en cours').closest('[data-calamity-forecast]'),
    ).toHaveClass('bg-warning-100')
    expect(screen.getByText(withText(/Peste \(PE\) — Été dans ROS/))).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Mauvaise récolte \(MR\) — Hiver dans BOI/)),
    ).toBeInTheDocument()
  })

  it('warns about scheduled calamities in the winter deck summary', () => {
    const warningState: StateData = {
      ...state,
      season: 'winter',
      phase: 'winter',
      announcements: [{ kind: 'bad_weather', season: 'spring', region: 'ROS', year: 3 }],
    }
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={warningState}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )

    expect(screen.getByText('Calamités en cours')).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Mauvais temps \(MT\) — Printemps dans ROS/)),
    ).toBeInTheDocument()
  })

  it('targets the winter rules section from the winter shortcut', () => {
    const onOpenRules = vi.fn()
    renderOrdersPanel('winter', onOpenRules)

    fireEvent.click(screen.getByRole('button', { name: 'Aide-mémoire des ordres' }))

    expect(onOpenRules).toHaveBeenCalledWith('winter-orders')
  })

  it('targets the action-order rules section outside winter', () => {
    const onOpenRules = vi.fn()
    renderOrdersPanel('spring', onOpenRules)

    fireEvent.click(screen.getByRole('button', { name: 'Aide-mémoire des ordres' }))

    expect(onOpenRules).toHaveBeenCalledWith('action-orders')
  })

  it('shows divergence note and restores winter orders', () => {
    const onRestore = vi.fn()
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={{ ...state, season: 'winter', phase: 'winter' }}
          player="P1"
          chainDrafts={{}}
          winterDraft="R T ROS"
          specialDraft=""
          draftDiffers={{ winter: true }}
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
          onRestoreFromServer={onRestore}
        />
      </LanguageProvider>,
    )

    expect(screen.getByText('Différent de la version du serveur')).toBeInTheDocument()
    const restoreBtn = screen.getByRole('button', { name: 'Restaurer depuis le serveur' })
    expect(restoreBtn).toBeInTheDocument()
    fireEvent.click(restoreBtn)
    expect(onRestore).toHaveBeenCalledWith('winter')
  })

  it('shows divergence note and restores chain orders in english', () => {
    const onRestore = vi.fn()
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={{
            ...state,
            season: 'spring',
            nobles: [
              {
                id: 'N1',
                code: 'GUI',
                name: 'Guillaume',
                owner: 'P1',
                location: 'ROS',
                status: 'free',
              },
            ],
          }}
          player="P1"
          chainDrafts={{ GUI: 'ROS A BT' }}
          winterDraft=""
          specialDraft=""
          draftDiffers={{ chains: { GUI: true } }}
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
          onRestoreFromServer={onRestore}
        />
      </LanguageProvider>,
    )

    expect(screen.getByText('Differs from the server version')).toBeInTheDocument()
    const restoreBtn = screen.getByRole('button', { name: 'Restore from server' })
    expect(restoreBtn).toBeInTheDocument()
    fireEvent.click(restoreBtn)
    expect(onRestore).toHaveBeenCalledWith('GUI')
  })

  it('does not show divergence note when there is no divergence', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={{
            ...state,
            season: 'spring',
            nobles: [
              {
                id: 'N1',
                code: 'GUI',
                name: 'Guillaume',
                owner: 'P1',
                location: 'ROS',
                status: 'free',
              },
            ],
          }}
          player="P1"
          chainDrafts={{ GUI: 'ROS A BT' }}
          winterDraft=""
          specialDraft=""
          draftDiffers={undefined}
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )

    expect(
      screen.queryByText('Différent de la version du serveur'),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Restaurer depuis le serveur' }),
    ).not.toBeInTheDocument()
  })
})

describe('OrdersPanel noble deck (winter)', () => {
  const deckState: StateData = {
    ...state,
    season: 'winter',
    phase: 'winter',
    handLimit: 4,
    territories: [
      {
        id: 'ROS',
        owner: 'P1',
        resources: 0,
        army: { owner: 'P1', size: 2, chain: null },
        infrastructures: [{ type: 'castle', level: 1 }],
      },
      {
        id: 'BRU',
        owner: 'P1',
        resources: 0,
        army: null,
        infrastructures: [{ type: 'village', level: 1 }],
      },
    ],
    nobles: [
      {
        id: 'n1',
        code: 'HUG',
        name: 'Hugues',
        owner: 'P1',
        location: 'ROS',
        status: 'free',
      },
    ],
    nobleDeckSize: 5,
    specialDeckSize: 12,
    specialDeckCards: [
      { kind: 'fair_weather', count: 3 },
      { kind: 'plague', count: 1 },
    ],
    nobleDeckCards: [
      { kind: 'noble', code: 'ALB', name: 'Albert', sex: 'male', count: 1 },
      { kind: 'claim', code: 'PRE', count: 2 },
    ],
    nobleHand: [
      { id: 'c1', kind: 'noble', code: 'ALB', name: 'Albert', sex: 'male' },
      { id: 'c2', kind: 'dignity', code: 'BAS', dignity: 'bastard' },
    ],
  }

  function renderDeck(
    winterDraft: string,
    onWinterChange = vi.fn(),
    s = deckState,
    onOpenRules = vi.fn(),
  ) {
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={s}
          player="P1"
          chainDrafts={{}}
          winterDraft={winterDraft}
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={onWinterChange}
          onSpecialChange={vi.fn()}
          onOpenRules={onOpenRules}
        />
      </LanguageProvider>,
    )
    return onWinterChange
  }

  /** The special sheet of an action season, where cards are drawn and discarded. */
  function renderDeckAction(
    specialDraft: string,
    onSpecialChange = vi.fn(),
    s = deckState,
  ) {
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={{ ...s, season: 'spring', phase: 'regular' }}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft={specialDraft}
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={onSpecialChange}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    return onSpecialChange
  }

  it('draws a card and shows the deck size', () => {
    const onSpecialChange = renderDeckAction('')
    expect(screen.getByText(/^Main : 2\//)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /Piocher une carte de noble/ }))
    expect(onSpecialChange).toHaveBeenCalledWith('T N\n')
  })

  it('disables the draw when already ordered or the deck is empty', () => {
    renderDeckAction('T N\n')
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeDisabled()
  })

  it('shows the combined hand counter and disables the draw when the hand is full', () => {
    renderDeckAction('', vi.fn(), {
      ...deckState,
      specialHand: ['fair_weather', 'fair_weather'],
    })
    expect(screen.getByText('Nobles : 5')).toBeInTheDocument()
    expect(screen.getByText('Événements : 12')).toBeInTheDocument()
    expect(screen.getByText('Main : 4/4')).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeDisabled()
    expect(screen.getByText(/Votre main est pleine/)).toBeInTheDocument()
  })

  it('opens the whole content of a deck from its counter', () => {
    renderDeck('')
    fireEvent.click(
      screen.getByRole('button', { name: /Voir le contenu du deck : Deck d’événements/ }),
    )
    expect(screen.getByText(/4 cartes en tout/)).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /Beau temps.*×3/ })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /Peste/ })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Aide : Peste/ })).toBeInTheDocument()
  })

  it('keeps the count in the accessible name of a deck counter', () => {
    renderDeck('')
    expect(
      screen.getByRole('button', { name: /^Nobles : 5\. Voir le contenu du deck/ }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: /^Événements : 12\. Voir le contenu du deck/ }),
    ).toBeInTheDocument()
  })

  it('closes the deck contents when a card help opens the rules', () => {
    const onOpenRules = vi.fn()
    renderDeck('', vi.fn(), deckState, onOpenRules)
    fireEvent.click(
      screen.getByRole('button', { name: /Voir le contenu du deck : Deck d’événements/ }),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Aide : Peste' }))
    fireEvent.click(screen.getByRole('button', { name: /Voir la règle/ }))
    expect(onOpenRules).toHaveBeenCalledWith('calamities')
    expect(screen.queryByRole('img', { name: /Peste/ })).not.toBeInTheDocument()
  })

  it('lists the noble deck with the copies of each card', () => {
    renderDeck('')
    fireEvent.click(
      screen.getByRole('button', { name: /Voir le contenu du deck : Deck de nobles/ }),
    )
    expect(screen.getByText(/3 cartes en tout/)).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /Albert \(ALB\)/ })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: /Prétention \(PRE\) ×2/ })).toBeInTheDocument()
  })

  it('keeps the draw enabled while the shared hand has room', () => {
    renderDeckAction('', vi.fn(), { ...deckState, specialHand: ['fair_weather'] })
    expect(screen.getByText('Main : 3/4')).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeEnabled()
  })

  it('keeps the draw enabled when a played or discarded card frees a place', () => {
    const full = {
      ...deckState,
      specialHand: ['fair_weather', 'fair_weather'] as CardKind[],
    }
    renderDeckAction('D C ALB\n', vi.fn(), full)
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeEnabled()
    cleanup()
    renderDeckAction('R N ALB BRU\n', vi.fn(), full)
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeEnabled()
  })

  it('keeps the draw enabled when a special card played frees a place', () => {
    const full = {
      ...deckState,
      specialHand: ['fair_weather', 'fair_weather'] as CardKind[],
    }
    renderDeckAction('P BT ROS\n', vi.fn(), full)
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeEnabled()
  })

  it('does not count an appeasement as a card played', () => {
    const full = {
      ...deckState,
      specialHand: ['fair_weather', 'fair_weather'] as CardKind[],
    }
    renderDeckAction('P AG HUG ROS\n', vi.fn(), full)
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeDisabled()
  })

  it('disables the draw on an empty deck', () => {
    renderDeckAction('', vi.fn(), { ...deckState, nobleDeckSize: 0 })
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeDisabled()
  })

  it('plays a noble card only on controlled settlements with an army', () => {
    const onWinterChange = renderDeck('')
    pickHandCard('ALB')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    const dialog = screen.getByRole('dialog')
    expect(
      within(dialog)
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['ROS'])
    fireEvent.click(within(dialog).getByRole('button', { name: "Ajouter l'ordre" }))
    expect(onWinterChange).toHaveBeenCalledWith('R N ALB ROS # recruter Albert sur ROS\n')
  })

  it('plays the Éon card with a lady card, never on its own', () => {
    const onWinterChange = renderDeck('', vi.fn(), {
      ...deckState,
      nobleHand: [
        { id: 'c1', kind: 'noble', code: 'ELE', name: 'Éléonore', sex: 'female' },
        { id: 'c2', kind: 'dignity', code: 'EON', dignity: 'd_eon' },
      ],
    })
    pickHandCard('EON')
    expect(screen.queryByRole('button', { name: 'Jouer' })).toBeNull()
    pickHandCard('ELE')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer en D’Éon' }))
    const dialog = screen.getByRole('dialog')
    // The dialog names the lady, not the card codes.
    expect(within(dialog).getByText('Recruter Éléonore en D’Éon')).toBeTruthy()
    fireEvent.click(within(dialog).getByRole('button', { name: "Ajouter l'ordre" }))
    expect(onWinterChange).toHaveBeenCalledWith(
      'R N ELE ROS EON # recruter Éléonore sur ROS, déguisée en D’Éon\n',
    )
  })

  it('offers no Éon play with a male card', () => {
    renderDeck('', vi.fn(), {
      ...deckState,
      nobleHand: [
        { id: 'c1', kind: 'noble', code: 'ALB', name: 'Albert', sex: 'male' },
        { id: 'c2', kind: 'dignity', code: 'EON', dignity: 'd_eon' },
      ],
    })
    pickHandCard('ALB')
    expect(screen.queryByRole('button', { name: 'Jouer en D’Éon' })).toBeNull()
  })

  it('plays a dignity card on an own noble', () => {
    const onWinterChange = renderDeck('# note')
    pickHandCard('BAS')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    fireEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: "Ajouter l'ordre" }),
    )
    expect(onWinterChange).toHaveBeenCalledWith(
      '# note\nD N HUG BAS # Bâtard pour Hugues\n',
    )
  })

  it('keeps the second copy of a dignity card playable', () => {
    const twoBastards = {
      ...deckState,
      nobleHand: [
        ...(deckState.nobleHand ?? []),
        { id: 'c2b', kind: 'dignity' as const, code: 'BAS', dignity: 'bastard' as const },
      ],
    }
    renderDeck('D N HUG BAS\n', vi.fn(), twoBastards)
    pickHandCard('BAS')
    expect(screen.getByRole('button', { name: 'Jouer' })).toBeEnabled()
    cleanup()
    renderDeck('D N HUG BAS\nD N HUG BAS\n', vi.fn(), twoBastards)
    pickHandCard('BAS')
    expect(screen.getByRole('button', { name: 'Jouer' })).toBeDisabled()
  })

  it('offers a dignity card on any eligible noble, opponents included, own first', () => {
    const onWinterChange = renderDeck('', vi.fn(), {
      ...deckState,
      players: [...deckState.players, { id: 'P2', name: 'Rouge', color: '#2a4a8a' }],
      nobles: [
        {
          id: 'n2',
          code: 'ANN',
          name: 'Anne',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
        {
          id: 'n3',
          code: 'BOB',
          name: 'Bob',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
          dignities: ['bastard'],
        },
        ...deckState.nobles,
      ],
    })
    pickHandCard('BAS')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    const dialog = screen.getByRole('dialog')
    expect(
      within(dialog)
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['Hugues (HUG)', 'Anne (ANN) · Rouge'])
    fireEvent.change(within(dialog).getByRole('combobox'), { target: { value: 'ANN' } })
    fireEvent.click(within(dialog).getByRole('button', { name: "Ajouter l'ordre" }))
    expect(onWinterChange).toHaveBeenCalledWith('D N ANN BAS # Bâtard pour Anne\n')
  })

  it('plays a hidden dignity on own ladies only, next to a visible one', () => {
    renderDeck('', vi.fn(), {
      ...deckState,
      nobles: [
        {
          id: 'n2',
          code: 'ANN',
          name: 'Anne',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
          sex: 'female',
        },
        {
          id: 'n3',
          code: 'EVE',
          name: 'Eve',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          sex: 'female',
          dignities: ['astrologer'],
        },
        {
          id: 'n4',
          code: 'FAY',
          name: 'Faye',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          sex: 'female',
          dignities: ['spy'],
        },
        ...deckState.nobles,
      ],
      nobleHand: [{ id: 'c9', kind: 'dignity', code: 'SOR', dignity: 'witch' }],
    })
    pickHandCard('SOR')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    expect(
      within(screen.getByRole('dialog'))
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['Eve (EVE)'])
  })

  it('offers the cardinal card on any bishop that is not a cardinal yet, opponents included', () => {
    renderDeck('', vi.fn(), {
      ...deckState,
      nobles: [
        {
          id: 'n2',
          code: 'ANN',
          name: 'Anne',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          sex: 'female',
        },
        {
          id: 'n3',
          code: 'BER',
          name: 'Bernard',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          sex: 'male',
        },
        {
          id: 'n4',
          code: 'CLO',
          name: 'Clovis',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          sex: 'male',
        },
        {
          id: 'n5',
          code: 'DAN',
          name: 'Daniel',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
          sex: 'male',
        },
        ...deckState.nobles,
      ],
      bishoprics: [
        { region: 'r1', name: 'A', territories: [], bishop: 'BER' },
        { region: 'r2', name: 'B', territories: [], bishop: 'CLO' },
        { region: 'r3', name: 'C', territories: [], bishop: 'DAN' },
      ],
      cardinals: ['CLO'],
      nobleHand: [{ id: 'c8', kind: 'dignity', code: 'CAR', dignity: 'cardinal' }],
    })
    pickHandCard('CAR')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    expect(
      within(screen.getByRole('dialog'))
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['Bernard (BER)', expect.stringMatching(/^Daniel \(DAN\)/)])
  })

  it('leaves out a bishop already bought as cardinal in the draft', () => {
    renderDeck('N C BER\n', vi.fn(), {
      ...deckState,
      nobles: [
        {
          id: 'n3',
          code: 'BER',
          name: 'Bernard',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          sex: 'male',
        },
        ...deckState.nobles,
      ],
      bishoprics: [{ region: 'r1', name: 'A', territories: [], bishop: 'BER' }],
      nobleHand: [{ id: 'c8', kind: 'dignity', code: 'CAR', dignity: 'cardinal' }],
    })
    pickHandCard('CAR')
    expect(screen.queryByRole('button', { name: 'Jouer' })).toBeNull()
  })

  it('offers only the heirs placed while the chosen target was married to us', () => {
    renderDeck('', vi.fn(), {
      ...deckState,
      nobles: [
        { ...deckState.nobles[0], placedTurn: 3 },
        {
          id: 'n4',
          code: 'LEO',
          name: 'Leon',
          owner: 'P1',
          location: 'ROS',
          status: 'free',
          placedTurn: 6,
        },
        {
          id: 'n2',
          code: 'ANN',
          name: 'Anne',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
        {
          id: 'n3',
          code: 'BOB',
          name: 'Bob',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
      ],
      marriages: [
        { nobleA: 'HUG', nobleB: 'ANN', turn: 2 },
        { nobleA: 'LEO', nobleB: 'BOB', turn: 5 },
      ],
      nobleHand: [{ id: 'c3', kind: 'claim', code: 'CLM' }],
    })
    pickHandCard('CLM')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    const heirs = () =>
      within(screen.getByLabelText('Héritier'))
        .getAllByRole('option')
        .map((o) => o.textContent)
    // Anne's marriage dates from turn 2: both heirs were placed after it.
    expect(heirs()).toEqual(['Hugues (HUG)', 'Leon (LEO)'])
    // Bob's marriage dates from turn 5: Hugues was placed before it.
    fireEvent.change(screen.getByLabelText('Noble visé'), { target: { value: 'BOB' } })
    expect(heirs()).toEqual(['Leon (LEO)'])
  })

  it('plays a claim card with an own heir on a noble married to one of ours', () => {
    const onWinterChange = renderDeck('', vi.fn(), {
      ...deckState,
      nobles: [
        { ...deckState.nobles[0], placedTurn: 2 },
        {
          id: 'n2',
          code: 'ANN',
          name: 'Anne',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
        {
          id: 'n3',
          code: 'BOB',
          name: 'Bob',
          owner: 'P2',
          location: 'BRU',
          status: 'free',
        },
      ],
      marriages: [{ nobleA: 'HUG', nobleB: 'ANN', turn: 1 }],
      nobleHand: [{ id: 'c3', kind: 'claim', code: 'CLM' }],
    })
    pickHandCard('CLM')
    fireEvent.click(screen.getByRole('button', { name: 'Jouer' }))
    const dialog = screen.getByRole('dialog')
    expect(
      within(screen.getByLabelText('Noble visé'))
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['Anne (ANN)'])
    fireEvent.click(within(dialog).getByRole('button', { name: "Ajouter l'ordre" }))
    expect(onWinterChange).toHaveBeenCalledWith(
      'C N HUG ANN # prétention sur Anne par Hugues\n',
    )
  })

  it('offers no draw nor discard in winter', () => {
    renderDeck('')
    pickHandCard('ALB')
    expect(screen.getByRole('button', { name: 'Jouer' })).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeNull()
    expect(screen.queryByRole('button', { name: 'Défausser' })).toBeNull()
  })

  it('discards a noble or dignity card from the hand', () => {
    const onSpecialChange = renderDeckAction('')
    pickHandCard('ALB')
    fireEvent.click(screen.getByRole('button', { name: 'Défausser' }))
    expect(onSpecialChange).toHaveBeenCalledWith('D C ALB # défausser Albert\n')
    pickHandCard('BAS')
    fireEvent.click(screen.getByRole('button', { name: 'Défausser' }))
    expect(onSpecialChange).toHaveBeenLastCalledWith('D C BAS # défausser BAS\n')
  })

  it('disables the discard of a card already used by a draft line', () => {
    renderDeckAction('D C ALB\nD N HUG BAS\n')
    // A card discarded by the sheet is greyed and struck through in the fan.
    expect(document.querySelector('[data-hand-card="ALB"]')).toHaveAttribute(
      'data-discarded',
      'true',
    )
    pickHandCard('ALB')
    expect(screen.getByRole('button', { name: 'Défausser' })).toBeDisabled()
    pickHandCard('BAS')
    expect(screen.getByRole('button', { name: 'Défausser' })).toBeDisabled()
  })

  it('lets a drafted discard free a slot for the draw', () => {
    renderDeckAction('D C ALB\n', vi.fn(), {
      ...deckState,
      specialHand: ['fair_weather', 'fair_weather'],
    })
    expect(
      screen.getByRole('button', { name: /Piocher une carte de noble/ }),
    ).toBeEnabled()
  })
})

const electionNobles = {
  hug: { code: 'HUG', name: 'Sieur Hugues de Ros', owner: 'P1' },
  zem: { code: 'ZEM', name: 'Sieur Bertrand', owner: 'P2' },
  oto: { code: 'OTO', name: 'Baron Oton', owner: 'P1' },
}

function renderElectionsPanel(
  stateOverrides: Partial<StateData>,
  onWinterChange = vi.fn(),
  winterDraft = '',
) {
  render(
    <LanguageProvider initialLanguage="en">
      <OrdersPanel
        state={{
          ...state,
          season: 'winter',
          phase: 'winter',
          bishoprics: [{ region: 'R1', name: 'Ros', territories: ['AAA'] }],
          ...stateOverrides,
        }}
        player="P1"
        chainDrafts={{}}
        winterDraft={winterDraft}
        specialDraft=""
        onChainChange={vi.fn()}
        onWinterChange={onWinterChange}
        onSpecialChange={vi.fn()}
        onOpenRules={vi.fn()}
      />
    </LanguageProvider>,
  )
}

const bishopVoices = {
  voices: 3,
  voiceSources: [
    { kind: 'seat' as const, territory: 'AAA', votes: 2 },
    { kind: 'territory' as const, territory: 'BBB', votes: 1 },
  ],
}

describe('OrdersPanel candidacy turn', () => {
  function renderCandidacy(onWinterChange = vi.fn(), winterDraft = '') {
    renderElectionsPanel(
      {
        phase: 'candidacy',
        openElections: [
          {
            kind: 'bishop',
            region: 'R1',
            seat: 'AAA',
            ...bishopVoices,
            candidates: [electionNobles.hug],
            eligible: [electionNobles.hug, electionNobles.zem],
          },
          {
            kind: 'pope',
            required: 2,
            voices: 0,
            voiceSources: [],
            candidates: [],
            eligible: [],
          },
          {
            kind: 'king',
            minVotes: 3,
            voices: 2,
            voiceSources: [],
            candidates: [electionNobles.oto],
            eligible: [electionNobles.oto],
          },
        ],
      },
      onWinterChange,
      winterDraft,
    )
  }

  it('shows the candidacy editor alone, without chains, cards or winter orders', () => {
    renderCandidacy()
    expect(screen.getByRole('heading', { name: 'Call to candidacies' })).toBeTruthy()
    expect(screen.getByText('Bishopric of Ros (seat AAA)')).toBeTruthy()
    expect(screen.getByText('Candidacy: K E NNN AAA')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Vote (V)' })).toBeNull()
    expect(screen.queryByText('Winter orders')).toBeNull()
    expect(screen.queryByText('Your hand')).toBeNull()
    expect(screen.queryByText('Order chains')).toBeNull()
    expect(screen.getByLabelText(/^Candidacies of/)).toBeTruthy()
  })

  it('files a candidacy alone, without a vote', () => {
    const onWinterChange = vi.fn()
    renderCandidacy(onWinterChange)
    fireEvent.click(screen.getAllByRole('button', { name: 'Candidacy (K)' })[0])
    expect(screen.queryByLabelText('Vote for this candidate too')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(
      'K E HUG AAA # candidacy Sieur Hugues de Ros\n',
    )
  })

  it('files the royal candidacy with a K R line', () => {
    const onWinterChange = vi.fn()
    renderCandidacy(onWinterChange)
    fireEvent.click(screen.getAllByRole('button', { name: 'Candidacy (K)' })[2])
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('K R OTO # candidacy Baron Oton\n')
  })

  it('disables a candidate already on the sheet and says when none can stand', () => {
    renderCandidacy(vi.fn(), 'K E HUG AAA # candidacy Sieur Hugues de Ros\n')
    const buttons = screen.getAllByRole('button', {
      name: 'Candidacy (K)',
    }) as HTMLButtonElement[]
    expect(buttons[0].disabled).toBe(true)
    expect(buttons[1].disabled).toBe(true)
    expect(screen.getByText(/None of your nobles can run/)).toBeTruthy()
  })
})

describe('OrdersPanel winter elections', () => {
  function renderElections(onWinterChange = vi.fn()) {
    renderElectionsPanel(
      {
        candidacies: [
          {
            kind: 'bishop',
            region: 'R1',
            seat: 'AAA',
            noble: 'HUG',
            nobleName: 'Sieur Hugues de Ros',
            owner: 'P1',
          },
          {
            kind: 'bishop',
            region: 'R1',
            seat: 'AAA',
            noble: 'ZEM',
            nobleName: 'Sieur Bertrand',
            owner: 'P2',
          },
        ],
        openElections: [
          {
            kind: 'bishop',
            region: 'R1',
            seat: 'AAA',
            ...bishopVoices,
            candidates: [electionNobles.hug],
            eligible: [electionNobles.hug, electionNobles.zem],
          },
          {
            kind: 'king',
            minVotes: 3,
            voices: 2,
            voiceSources: [
              {
                kind: 'title',
                noble: 'HUG',
                nobleName: 'Sieur Hugues de Ros',
                title: 'bishop',
                territory: 'AAA',
                votes: 1,
              },
              {
                kind: 'fief',
                noble: 'OTO',
                nobleName: 'Baron Oton',
                territory: 'BBB',
                votes: 1,
              },
            ],
            candidates: [electionNobles.oto],
            eligible: [electionNobles.oto],
          },
        ],
      },
      onWinterChange,
    )
  }

  it('announces open elections with their rules, voices and declared candidates', () => {
    renderElections()
    expect(screen.getByText('Elections this winter')).toBeTruthy()
    expect(screen.getByText('Bishopric of Ros (seat AAA)')).toBeTruthy()
    expect(screen.getByText('Relative majority.')).toBeTruthy()
    expect(screen.getByText('Vote: V E NNN AAA')).toBeTruthy()
    expect(screen.getByText('Your voices: 3')).toBeTruthy()
    expect(
      screen.getByText(/Declared candidates: Sieur Hugues de Ros \(HUG\)/),
    ).toBeTruthy()
    expect(
      screen.getByText('A title won this winter serves from next winter on.'),
    ).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Help: Elections this winter' }))
    expect(screen.getByText(/can only be used next winter/)).toBeTruthy()
  })

  it('offers votes only, no candidacy editor', () => {
    renderElections()
    expect(screen.queryByRole('button', { name: 'Candidacy (K)' })).toBeNull()
    expect(screen.queryByText('Call to candidacies')).toBeNull()
  })

  it('does not show an election the server left out', () => {
    renderElections()
    expect(screen.queryByText('Conclave')).toBeNull()
  })

  it('adds a commented vote line among the declared candidates', () => {
    const onWinterChange = vi.fn()
    renderElections(onWinterChange)
    fireEvent.click(screen.getAllByRole('button', { name: 'Vote (V)' })[0])
    fireEvent.change(screen.getByLabelText('Candidate code'), {
      target: { value: 'ZEM' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('V E ZEM AAA # vote ZEM\n')
  })

  it('helps the royal election with the clergy count and a V R line', () => {
    const onWinterChange = vi.fn()
    renderElections(onWinterChange)
    expect(screen.getByText('Royal election')).toBeTruthy()
    expect(
      screen.getByText(/at least 3 voices and the blessing of the clergy/),
    ).toBeTruthy()
    expect(
      screen.getByText(/Clergy among your voices: 1 \(cardinal or pope: no\)/),
    ).toBeTruthy()
    fireEvent.click(screen.getAllByRole('button', { name: 'Vote (V)' })[1])
    fireEvent.change(screen.getByLabelText('Candidate code'), {
      target: { value: 'OTO' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('V R OTO # vote OTO\n')
  })
})

describe('OrdersPanel title and card order dialogs', () => {
  const nobles: Noble[] = [
    {
      id: 'n1',
      code: 'POP',
      name: 'Sieur Pie',
      firstName: 'Pie',
      owner: 'P1',
      location: 'AAA',
      status: 'free',
    },
    { id: 'n2', code: 'LEO', name: 'Leon', owner: 'P2', location: 'BBB', status: 'free' },
    { id: 'n3', code: 'ABE', name: 'Abel', owner: 'P2', location: 'BBB', status: 'free' },
  ]

  const aids = {
    excommunicable: [],
    liftable: [],
    buyableCardinals: [],
    cardinalCost: 8,
    inquirers: [] as string[],
    inquiryCosts: { POP: 1, LEO: 3, ABE: 1 },
    trialJudges: [] as string[],
    fiefSites: [],
    fiefCostPerTerritory: 2,
    rituals: [],
  }

  function renderWinter(
    extra: Partial<StateData>,
    onWinterChange = vi.fn(),
    season: StateData['season'] = 'winter',
    winterDraft = '',
  ) {
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={{ ...state, season, phase: phaseOf(season), nobles, ...extra }}
          player="P1"
          regions={[{ id: 'R1', name: 'Ros', seed: 'AAA', territories: ['AAA'] }]}
          chainDrafts={{}}
          winterDraft={winterDraft}
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={onWinterChange}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    return onWinterChange
  }

  it('lets the pope excommunicate and lift through dialogs', () => {
    const onWinterChange = renderWinter({
      pope: 'POP',
      excommunicated: [{ noble: 'ABE', reason: 'papal', turn: 3 }],
      winterAids: { ...aids, excommunicable: [{ code: 'LEO' }], liftable: ['ABE'] },
    })
    // The pope's orders sit on the pope's line, the code in the tooltip.
    const popeLine = document.querySelector('[data-holder-orders="POP"]') as HTMLElement
    expect(popeLine).toHaveTextContent('Pope')
    const excommunicate = within(popeLine).getByRole('button', { name: 'Excommunicate' })
    expect(excommunicate).toHaveAttribute('title', expect.stringContaining('(X E)'))
    expect(
      within(popeLine).getByRole('button', { name: 'Lift an excommunication' }),
    ).toBeInTheDocument()
    fireEvent.click(excommunicate)
    const options = within(screen.getByRole('dialog'))
      .getAllByRole('option')
      .map((o) => o.textContent)
    expect(options).toEqual(['Leon (LEO) · P2'])
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('X E LEO # excommunicate Leon\n')

    fireEvent.click(screen.getByRole('button', { name: 'Lift an excommunication' }))
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenLastCalledWith(
      'X L ABE # lift excommunication of Abel\n',
    )
  })

  it('offers no papal order to a player who is not the pope', () => {
    renderWinter({ pope: 'LEO', winterAids: aids })
    expect(screen.queryByRole('button', { name: /Excommunicate/ })).toBeNull()
    expect(screen.queryByRole('button', { name: /Lift an excommunication/ })).toBeNull()
    expect(screen.queryByRole('button', { name: /Bid for a cardinal/ })).toBeNull()
    expect(screen.queryByRole('button', { name: /Found a fief/ })).toBeNull()
  })

  it('lets a bishop buy a cardinal', () => {
    const onWinterChange = renderWinter({
      bishoprics: [{ region: 'R1', name: 'Ros', territories: ['AAA'], bishop: 'POP' }],
      winterAids: { ...aids, buyableCardinals: ['POP'] },
    })
    fireEvent.click(screen.getByRole('button', { name: /Bid for a cardinal/ }))
    expect(screen.getByText(/Minimum bid: 8 R/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('N C POP # buy cardinal Sieur Pie\n')
  })

  it("lets a player bid for the cardinal title of an opponent's bishop", () => {
    const onWinterChange = renderWinter({
      bishoprics: [{ region: 'R1', name: 'Ros', territories: ['AAA'], bishop: 'LEO' }],
      winterAids: { ...aids, buyableCardinals: ['LEO'] },
    })
    // The bid is an order of the house, not of the opponent's noble.
    const house = document.querySelector('[data-holder-orders="house"]')
    expect(house?.textContent).toMatch(/Bid for a cardinal/)
    expect(document.querySelector('[data-holder-orders="LEO"]')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Bid for a cardinal/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('N C LEO # buy cardinal Leon\n')
  })

  it('lets a bishop bid more than the price for a cardinal', () => {
    const onWinterChange = renderWinter({
      bishoprics: [{ region: 'R1', name: 'Ros', territories: ['AAA'], bishop: 'POP' }],
      winterAids: { ...aids, buyableCardinals: ['POP'] },
    })
    fireEvent.click(screen.getByRole('button', { name: /Bid for a cardinal/ }))
    fireEvent.change(screen.getByLabelText('Bid (R, optional)'), {
      target: { value: '12' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('N C POP 12 # buy cardinal Sieur Pie\n')
  })

  it('lets a cardinal investigate a noble and prices it', () => {
    const onWinterChange = renderWinter({
      cardinals: ['POP'],
      winterAids: { ...aids, inquirers: ['POP'] },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Investigate a noble' }))
    expect(screen.getByText('Cost: 3 R')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('Q POP LEO # investigate Leon\n')
  })

  it('lets a cardinal inquire into a dead noble at the cost of the title it bore', () => {
    const onWinterChange = renderWinter({
      cardinals: ['POP'],
      deceased: [
        { code: 'VIC', name: 'Victor', owner: 'P2', cause: 'assassination', turn: 1 },
      ],
      winterAids: {
        ...aids,
        inquirers: ['POP'],
        inquiryCosts: { ...aids.inquiryCosts, VIC: 4 },
      },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Investigate a noble' }))
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'VIC' } })
    expect(screen.getByText('Cost: 4 R')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith('Q POP VIC # investigate Victor\n')
  })

  it('lets a cardinal file a trial order and warns a second one is needed', () => {
    const onWinterChange = renderWinter({
      cardinals: ['POP'],
      winterAids: { ...aids, trialJudges: ['POP'] },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Put a noble on trial' }))
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(
      expect.stringMatching(/^J POP [A-Z]{3} # put .* on trial\n$/),
    )
  })

  it('founds a fief from a connected group and prices it', () => {
    const onWinterChange = renderWinter({
      winterAids: {
        ...aids,
        fiefSites: [
          {
            territories: ['AAA', 'BBB', 'CCC', 'DDD'],
            castles: ['AAA'],
            edges: [
              { from: 'AAA', to: 'BBB' },
              { from: 'BBB', to: 'CCC' },
              { from: 'CCC', to: 'DDD' },
            ],
          },
        ],
      },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Found a fief' }))
    const dialog = screen.getByRole('dialog')
    const confirm = within(dialog).getByRole('button', { name: 'Add the order' })
    expect(confirm).toBeDisabled()
    fireEvent.click(within(dialog).getByLabelText('DDD'))
    fireEvent.click(within(dialog).getByLabelText('BBB'))
    expect(within(dialog).getByText(/connected to the capital/)).toBeTruthy()
    fireEvent.click(within(dialog).getByLabelText('CCC'))
    expect(within(dialog).getByText('County · 4 territories · cost 8 R')).toBeTruthy()
    fireEvent.click(confirm)
    expect(onWinterChange).toHaveBeenCalledWith(
      expect.stringMatching(/^T F POP AAA BBB CCC DDD # found fief AAA for Sieur Pie\n$/),
    )
  })

  const ownFief = {
    capital: 'AAA',
    holder: 'POP',
    title: 'barony' as const,
    territories: ['AAA', 'BBB', 'CCC'],
    annexable: ['DDD', 'EEE'],
    nextTitle: 'county' as const,
    rankCost: 6,
  }

  it('annexes a free territory to a fief and prices it', () => {
    const onWinterChange = renderWinter({
      winterAids: {
        ...aids,
        ownFiefs: [ownFief],
        annexCostPerTerritory: 2,
        rankCostPerTerritory: 2,
      },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Annex a territory' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByText('Annex DDD · cost 2 R')).toBeTruthy()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(
      'T X POP AAA DDD # annex DDD to fief AAA\n',
    )
  })

  it('raises a fief by one rank, once per fief', () => {
    const onWinterChange = renderWinter({
      winterAids: {
        ...aids,
        ownFiefs: [ownFief],
        annexCostPerTerritory: 2,
        rankCostPerTerritory: 2,
      },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Raise a fief by one rank' }))
    const dialog = screen.getByRole('dialog')
    expect(
      within(dialog).getByText('Barony → County · 3 territories · cost 6 R'),
    ).toBeTruthy()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(
      'T R POP AAA # raise fief AAA to County\n',
    )
  })

  it('offers no rank change once the fief rose in the draft', () => {
    renderWinter(
      {
        winterAids: {
          ...aids,
          ownFiefs: [ownFief],
          annexCostPerTerritory: 2,
          rankCostPerTerritory: 2,
        },
      },
      vi.fn(),
      'winter',
      'T R POP AAA # raise fief AAA to County\n',
    )
    expect(screen.queryByRole('button', { name: /Raise a fief by one rank/ })).toBeNull()
  })

  it('hides the buy-cardinal order once it is on the sheet', () => {
    renderWinter(
      {
        winterAids: { ...aids, buyableCardinals: ['POP'] },
        // the sheet below already carries the order
      },
      vi.fn(),
      'winter',
      'N C POP # buy cardinal Sieur Pie\n',
    )
    expect(screen.queryByRole('button', { name: /Bid for a cardinal/ })).toBeNull()
  })

  it('discards a special card with the special orders in an action season', () => {
    const onSpecialChange = renderAction({ specialHand: ['fair_weather'] })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: 'Discard' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^D C BT # discard /),
    )
  })

  it('offers no discard of a special card in winter', () => {
    renderWinter({ specialHand: ['fair_weather'] })
    pickHandCard()
    expect(screen.queryByRole('button', { name: 'Discard' })).toBeNull()
  })

  const giftPlayers = [
    { id: 'P1', name: 'One', color: '#a84632', embassyTokens: 1 },
    { id: 'P2', name: 'Two', color: '#2f6f8f', embassyTokens: 0 },
  ]

  it('gives a special card to another house with the special orders', () => {
    const onSpecialChange = renderAction({
      players: giftPlayers,
      specialHand: ['fair_weather'],
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: 'Give' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByRole('option', { name: 'P2 · Two' })).toBeTruthy()
    // The giver's own house is not offered.
    expect(within(dialog).queryByRole('option', { name: /P1/ })).toBeNull()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^G BT P2 # give .* to Two\n$/),
    )
  })

  it('explains that a gift needs an embassy token', () => {
    renderAction({
      players: [{ ...giftPlayers[0], embassyTokens: 0 }, giftPlayers[1]],
      specialHand: ['fair_weather'],
    })
    pickHandCard()
    expect(screen.getByRole('button', { name: 'Give' })).toBeDisabled()
    expect(document.querySelector('[data-gift-blocker]')?.textContent).toContain(
      'No embassy token left',
    )
  })

  it('offers one gift per turn', () => {
    renderAction(
      { players: giftPlayers, specialHand: ['fair_weather'] },
      'G BT P2 # give\n',
    )
    pickHandCard()
    expect(screen.getByRole('button', { name: 'Give' })).toBeDisabled()
  })

  it('warns that the cards above the hand limit are discarded at random', () => {
    renderAction({
      players: giftPlayers,
      handLimit: 3,
      specialHand: ['fair_weather', 'abundant_harvest', 'revolt', 'plague'],
    })
    expect(document.querySelector('[data-hand-overflow]')?.textContent).toContain(
      'discarded at random',
    )
    expect(document.querySelector('[data-hand-count]')?.textContent).toBe('Hand: 4/3')
  })

  it('does not warn about the purge in winter, which has no discard', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={{
            ...state,
            season: 'winter',
            phase: 'winter',
            nobles,
            players: giftPlayers,
            handLimit: 3,
            specialHand: ['fair_weather', 'abundant_harvest', 'revolt', 'plague'],
          }}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    expect(document.querySelector('[data-hand-overflow]')).toBeNull()
  })

  it('warns no more once the draft discards the excess', () => {
    renderAction(
      {
        players: giftPlayers,
        handLimit: 3,
        specialHand: ['fair_weather', 'abundant_harvest', 'revolt', 'plague'],
      },
      'D C PE # discard\n',
    )
    expect(document.querySelector('[data-hand-overflow]')).toBeNull()
  })

  it('shows the calamity a bonus card cancels in the chosen region', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={{
            ...state,
            season: 'spring',
            nobles,
            specialHand: ['fair_weather'],
            announcements: [
              { kind: 'bad_weather', season: 'summer', region: 'AAA', year: 1001 },
            ],
          }}
          player="P1"
          regions={[
            { id: 'R0', name: 'Quiet', seed: 'ZZZ', territories: ['ZZZ'] },
            { id: 'R1', name: 'Ros', seed: 'AAA', territories: ['AAA'] },
          ]}
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play .*\(P\)$/ }))
    const dialog = screen.getByRole('dialog')
    const options = within(dialog)
      .getAllByRole('option')
      .map((o) => o.textContent)
    expect(options[0]).toContain('AAA')
    expect(options[0]).toContain('cancels a calamity')
    expect(within(dialog).getByText(/^Cancels: Bad weather/)).toBeTruthy()
  })

  function renderAction(
    extra: Partial<StateData>,
    specialDraft = '',
    onSpecialChange = vi.fn(),
    mapTerritories: Territory[] = [],
    regions: Region[] = [],
  ) {
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={{ ...state, season: 'spring', nobles, ...extra }}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft={specialDraft}
          mapTerritories={mapTerritories}
          regions={regions}
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={onSpecialChange}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    return onSpecialChange
  }

  it('lists only the valid revolt territories, counting a tax of the same sheet', () => {
    renderAction(
      {
        specialHand: ['revolt'],
        revoltTargets: ['CCC'],
        fiefs: [
          {
            capital: 'FFF',
            title: 'barony',
            territories: ['FFF', 'GGG', 'HHH'],
            owner: 'P2',
          },
        ],
      },
      'P TX FFF\n',
    )
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Revolt/ }))
    expect(
      within(screen.getByRole('dialog'))
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['CCC', 'FFF', 'GGG', 'HHH'])
  })

  it('marks a starving army target and explains the revolt threshold', () => {
    const onSpecialChange = renderAction({
      specialHand: ['revolt'],
      revoltTargets: ['BBB', 'CCC'],
      territories: [
        {
          id: 'CCC',
          owner: 'P2',
          resources: 0,
          army: { owner: 'P2', size: 3, chain: null, starving: true },
          infrastructures: [],
        },
      ],
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Revolt/ }))
    const dialog = screen.getByRole('dialog')
    expect(
      within(dialog)
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['BBB', 'CCC · starving army'])
    fireEvent.change(within(dialog).getByRole('combobox'), { target: { value: 'CCC' } })
    expect(
      within(dialog).getByText(/Starving army of 3 troops: it turns neutral/),
    ).toBeTruthy()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^P RE CCC # .*on the starving army at CCC\n$/),
    )
  })

  const pope: Noble = { ...nobles[0], religiousTitle: 'pope' }
  const bishoprics = [
    { region: 'AAA', name: 'Ros', territories: ['AAA', 'BBB'], bishop: 'POP' },
    { region: 'CCC', name: 'Cor', territories: ['CCC'], bishop: 'COR' },
  ]

  it('writes the pope’s tithe without asking for a bishopric', () => {
    const onSpecialChange = renderAction({
      specialHand: ['seigneurial_tax'],
      nobles: [pope],
      bishoprics,
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Tax/ }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByText(/tithe on every bishopric/)).toBeTruthy()
    expect(within(dialog).queryByText('Target (fief capital or bishopric)')).toBeNull()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^P DI POP # .*every bishopric\n$/),
    )
  })

  it('asks a cardinal which bishopric to tithe', () => {
    const onSpecialChange = renderAction({
      specialHand: ['seigneurial_tax'],
      nobles: [{ ...pope, religiousTitle: 'cardinal' }],
      bishoprics,
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Tax/ }))
    const dialog = screen.getByRole('dialog')
    fireEvent.change(
      within(dialog).getByLabelText('Target (fief capital or bishopric)'),
      { target: { value: 'CCC' } },
    )
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^P DI POP CCC # /),
    )
  })

  it('lets the king tax a fief he does not hold', () => {
    const king: Noble = {
      ...nobles[0],
      id: 'n9',
      code: 'KNG',
      name: 'Roi',
      firstName: 'Robert',
    }
    const fiefs = [
      {
        capital: 'FFF',
        title: 'barony' as const,
        territories: ['FFF', 'GGG', 'HHH'],
        owner: 'P2',
        holder: 'LEO',
      },
    ]
    const onSpecialChange = renderAction({
      specialHand: ['seigneurial_tax'],
      nobles: [king, ...nobles.slice(1)],
      king: 'KNG',
      fiefs,
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Tax/ }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByText(/royal tax on any fief/)).toBeTruthy()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^P TX KNG FFF # /),
    )
  })

  it('opens every territory of every bishopric to a revolt after the pope’s drafted tithe', () => {
    renderAction(
      { specialHand: ['revolt'], revoltTargets: ['ZZZ'], nobles: [pope], bishoprics },
      'P DI POP # tithe\n',
      vi.fn(),
      [],
      [
        { id: 'R1', name: 'Ros', seed: 'AAA', territories: ['AAA', 'BBB'] },
        { id: 'R2', name: 'Cor', seed: 'CCC', territories: ['CCC'] },
      ],
    )
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Revolt/ }))
    expect(
      within(screen.getByRole('dialog'))
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['AAA', 'BBB', 'CCC', 'ZZZ'])
  })

  it('writes the tunneled attack and the escape of a detained noble', () => {
    const territory = (
      id: string,
      owner: string | null,
      army: { owner: string; size: number; chain: null } | null,
    ) => ({
      id,
      owner,
      resources: 0,
      army,
      infrastructures: [],
    })
    const onSpecialChange = renderAction({
      specialHand: ['tunnel'],
      territories: [
        territory('AAA', 'P1', { owner: 'P1', size: 2, chain: null }),
        territory('BBB', 'P2', null),
      ],
      nobles: [{ ...nobles[0], id: 'N9', code: 'JAI', owner: 'P1', status: 'hostage' }],
    })
    pickHandCard()
    fireEvent.click(
      screen.getByRole('button', { name: /^Play Tunnel \(SO\): tunnel for an attack/ }),
    )
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Origin of the order'), {
      target: { value: 'AAA' },
    })
    fireEvent.change(within(dialog).getByLabelText('Destination of the order'), {
      target: { value: 'BBB' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(expect.stringMatching(/^P SO AAA - BBB/))
    expect(
      screen.getByRole('button', { name: /^Play Tunnel \(SO\): free a noble/ }),
    ).toBeTruthy()
  })

  it('writes the assassination order from a free noble on a noble of another player', () => {
    const onSpecialChange = renderAction({
      specialHand: ['assassination'],
      nobles: [
        { ...nobles[0], id: 'N8', code: 'AAA', owner: 'P1', status: 'free' },
        { ...nobles[0], id: 'N9', code: 'JAI', owner: 'P2', status: 'hostage' },
      ],
    })
    pickHandCard()
    fireEvent.click(
      screen.getByRole('button', {
        name: /^Play Assassination \(AS\): assassinate a noble/,
      }),
    )
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Commissioner (your free noble)'), {
      target: { value: 'AAA' },
    })
    fireEvent.change(within(dialog).getByLabelText('Noble to assassinate'), {
      target: { value: 'JAI' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(expect.stringMatching(/^P AS AAA JAI/))
  })

  it('writes the assassination order on the winter sheet', () => {
    const onWinterChange = renderWinter({
      specialHand: ['assassination'],
      nobles: [
        { ...nobles[0], id: 'N8', code: 'AAA', owner: 'P1', status: 'free' },
        { ...nobles[0], id: 'N9', code: 'JAI', owner: 'P2', status: 'hostage' },
      ],
    })
    fireEvent.click(screen.getByRole('button', { name: /^Assassination \(AS\)/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Play' }))
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Commissioner (your free noble)'), {
      target: { value: 'AAA' },
    })
    fireEvent.change(within(dialog).getByLabelText('Noble to assassinate'), {
      target: { value: 'JAI' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(expect.stringMatching(/^P AS AAA JAI/))
  })

  it('writes the justice order on any noble but the King', () => {
    const onSpecialChange = renderAction({
      specialHand: ['justice'],
      king: 'KIN',
      nobles: [
        { ...nobles[0], id: 'N8', code: 'AAA', owner: 'P1', status: 'free' },
        { ...nobles[0], id: 'N9', code: 'JAI', owner: 'P2', status: 'hostage' },
        { ...nobles[0], id: 'N7', code: 'KIN', owner: 'P3', status: 'free' },
      ],
    })
    pickHandCard()
    fireEvent.click(
      screen.getByRole('button', { name: /^Play Justice \(JU\): try a noble/ }),
    )
    const dialog = screen.getByRole('dialog')
    const options = within(dialog)
      .getAllByRole('option')
      .map((option) => (option as HTMLOptionElement).value)
    expect(options).toContain('AAA')
    expect(options).toContain('JAI')
    expect(options).not.toContain('KIN')
    fireEvent.change(within(dialog).getByLabelText('Noble to try'), {
      target: { value: 'JAI' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(expect.stringMatching(/^P JU JAI/))
  })

  it('writes the justice order on the winter sheet', () => {
    const onWinterChange = renderWinter({
      specialHand: ['justice'],
      nobles: [
        { ...nobles[0], id: 'N8', code: 'AAA', owner: 'P1', status: 'free' },
        { ...nobles[0], id: 'N9', code: 'JAI', owner: 'P2', status: 'hostage' },
      ],
    })
    fireEvent.click(screen.getByRole('button', { name: /^Justice \(JU\)/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Play' }))
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Noble to try'), {
      target: { value: 'JAI' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(expect.stringMatching(/^P JU JAI/))
  })

  it('offers only the territories next to the origin as tunnel destinations', () => {
    const territory = (
      id: string,
      army: { owner: string; size: number; chain: null } | null,
    ) => ({
      id,
      owner: 'P1',
      resources: 0,
      army,
      infrastructures: [],
    })
    const mapTerritory = (id: string, adjacencies: string[]) => ({
      id,
      name: id,
      terrain: 'plain' as const,
      village: false,
      points: [],
      borders: adjacencies.map((neighbor) => ({ id: neighbor, kind: 'none' as const })),
    })
    renderAction(
      {
        specialHand: ['tunnel'],
        territories: [
          territory('AAA', { owner: 'P1', size: 2, chain: null }),
          territory('BBB', null),
          territory('CCC', null),
        ],
      },
      '',
      vi.fn(),
      [
        mapTerritory('AAA', ['BBB']),
        mapTerritory('BBB', ['AAA', 'CCC']),
        mapTerritory('CCC', ['BBB']),
      ],
    )
    pickHandCard()
    fireEvent.click(
      screen.getByRole('button', { name: /^Play Tunnel \(SO\): tunnel for an attack/ }),
    )
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Origin of the order'), {
      target: { value: 'AAA' },
    })
    expect(
      within(dialog)
        .getAllByRole('option')
        .map((o) => o.textContent)
        .filter((text) => ['AAA', 'BBB', 'CCC'].includes(text ?? '')),
    ).toEqual(['AAA', 'BBB'])
  })

  it('writes the ambush on a planned attack', () => {
    const territory = (
      id: string,
      owner: string | null,
      army: { owner: string; size: number; chain: null } | null,
    ) => ({
      id,
      owner,
      resources: 0,
      army,
      infrastructures: [],
    })
    const onSpecialChange = renderAction({
      specialHand: ['ambush'],
      territories: [
        territory('AAA', 'P1', { owner: 'P1', size: 2, chain: null }),
        territory('BBB', 'P2', null),
      ],
    })
    pickHandCard()
    fireEvent.click(
      screen.getByRole('button', { name: /^Play Ambush \(EM\): ambush on an attack/ }),
    )
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Attack origin'), {
      target: { value: 'AAA' },
    })
    fireEvent.change(within(dialog).getByLabelText('Attack target'), {
      target: { value: 'BBB' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(expect.stringMatching(/^P EM AAA BBB/))
  })

  it('writes the slaughter on a planned attack', () => {
    const territory = (
      id: string,
      owner: string | null,
      army: { owner: string; size: number; chain: null } | null,
    ) => ({
      id,
      owner,
      resources: 0,
      army,
      infrastructures: [],
    })
    const onSpecialChange = renderAction({
      specialHand: ['slaughter'],
      territories: [
        territory('AAA', 'P1', { owner: 'P1', size: 2, chain: null }),
        territory('BBB', 'P2', null),
      ],
    })
    pickHandCard()
    fireEvent.click(
      screen.getByRole('button', {
        name: /^Play Slaughter \(BO\): slaughter on an attack/,
      }),
    )
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Attack origin'), {
      target: { value: 'AAA' },
    })
    fireEvent.change(within(dialog).getByLabelText('Attack target'), {
      target: { value: 'BBB' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(expect.stringMatching(/^P BO AAA BBB/))
  })

  it('says when a picked special card cannot be played now', () => {
    renderAction({ specialHand: ['plague'] })
    pickHandCard('PE')
    expect(screen.getByText('No possible target this turn')).toBeInTheDocument()
  })

  it('keeps every playable card of the hand in the launchers', () => {
    renderAction({
      specialHand: ['seigneurial_tax', 'tunnel', 'ambush'],
      fiefs: [{ capital: 'FFF', title: 'barony', territories: ['FFF'], owner: 'P1' }],
      territories: [
        {
          id: 'AAA',
          owner: 'P1',
          resources: 0,
          army: { owner: 'P1', size: 2, chain: null },
          infrastructures: [],
        },
      ],
    })
    // Each card of the fan offers its own play orders once picked.
    pickHandCard('TX')
    expect(screen.getByRole('button', { name: /^Play Tax \(TX\)/ })).toBeTruthy()
    pickHandCard('SO')
    expect(
      screen.getByRole('button', { name: /^Play Tunnel \(SO\): tunnel for an attack/ }),
    ).toBeTruthy()
    pickHandCard('EM')
    expect(screen.getAllByRole('button', { name: /^Play Ambush \(EM\)/ })).toHaveLength(1)
  })

  it('offers the armies of other players, not the neutral ones, as the origin of an ambush', () => {
    const territory = (
      id: string,
      owner: string,
      army: { owner: string; size: number; chain: null } | null,
    ) => ({
      id,
      owner,
      resources: 0,
      army,
      infrastructures: [],
    })
    renderAction({
      specialHand: ['ambush'],
      territories: [
        territory('AAA', 'P1', { owner: 'P1', size: 2, chain: null }),
        territory('BBB', 'P2', { owner: 'P2', size: 1, chain: null }),
        territory('CCC', 'NEUTRAL', { owner: 'NEUTRAL', size: 1, chain: null }),
        territory('DDD', 'P2', null),
      ],
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Ambush \(EM\)/ }))
    const origin = within(screen.getByRole('dialog')).getByLabelText('Attack origin')
    expect(
      within(origin)
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['AAA', 'BBB'])
  })

  it('offers every cell holding an army, neutral ones included, for a reinforcement', () => {
    const territory = (
      id: string,
      owner: string,
      army: { owner: string; size: number; chain: null } | null,
    ) => ({
      id,
      owner,
      resources: 0,
      army,
      infrastructures: [],
    })
    const onSpecialChange = renderAction({
      specialHand: ['reinforcement'],
      territories: [
        territory('AAA', 'P1', { owner: 'P1', size: 2, chain: null }),
        territory('BBB', 'P2', { owner: 'P2', size: 1, chain: null }),
        territory('CCC', 'NEUTRAL', { owner: 'NEUTRAL', size: 1, chain: null }),
        territory('DDD', 'P2', null),
      ],
    })
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play Reinforcement \(RF\)/ }))
    const dialog = screen.getByRole('dialog')
    const target = within(dialog).getByLabelText('Territory')
    expect(
      within(target)
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual(['AAA', 'BBB', 'CCC'])
    fireEvent.change(target, { target: { value: 'CCC' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(expect.stringMatching(/^P RF CCC/))
  })

  it('hides the revolt card when no territory is eligible', () => {
    renderAction({ specialHand: ['revolt'], revoltTargets: [] })
    expect(screen.queryByRole('button', { name: /^Play Revolt/ })).toBeNull()
  })

  it('strikes the first forecast calamity of a kind with the astrologer', () => {
    const onWinterChange = renderWinter({
      nobles: [{ ...nobles[0], dignities: ['astrologer'] }, ...nobles.slice(1)],
      calamityForecast: ['plague', 'famine', 'bad_weather', 'famine'],
      winterAids: {
        ...aids,
        rituals: [{ noble: 'POP', dignity: 'astrologer', region: 'AAA' }],
      },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Ritual' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getAllByRole('option')).toHaveLength(3)
    fireEvent.change(within(dialog).getByLabelText('Calamity'), {
      target: { value: 'FA' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(
      'D A POP FA # ritual: strike Bad harvest from the pile\n',
    )
  })

  it('offers only the forecast kinds to the astrologer', () => {
    renderWinter({
      nobles: [{ ...nobles[0], dignities: ['astrologer'] }, ...nobles.slice(1)],
      calamityForecast: ['plague', 'plague'],
      winterAids: {
        ...aids,
        rituals: [{ noble: 'POP', dignity: 'astrologer', region: 'AAA' }],
      },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Ritual' }))
    expect(within(screen.getByRole('dialog')).getAllByRole('option')).toHaveLength(1)
  })

  it.each([
    ['witch', 'D S', 'It would strike the region of AAA.', 'ritual: call Bad weather'],
    [
      'enchantress',
      'D E',
      'It would spare the region of AAA.',
      'ritual: spare my region of Bad weather',
    ],
  ] as const)('targets a calamity with the %s ritual', (dignity, code, hint, comment) => {
    const onWinterChange = renderWinter({
      winterAids: { ...aids, rituals: [{ noble: 'POP', dignity, region: 'AAA' }] },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Ritual' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByText(hint)).toBeTruthy()
    // The title names the dignity and the lady, never the order code.
    expect(within(dialog).getByText(/^Ritual · /).textContent).not.toContain(code)
    fireEvent.change(within(dialog).getByLabelText('Calamity'), {
      target: { value: 'MT' },
    })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Add the order' }))
    expect(onWinterChange).toHaveBeenCalledWith(`${code} POP MT # ${comment}\n`)
  })

  it('offers a ritual launcher per ritual dignity of a noble', () => {
    renderWinter({
      winterAids: {
        ...aids,
        rituals: [
          { noble: 'POP', dignity: 'witch', region: 'AAA' },
          { noble: 'POP', dignity: 'enchantress', region: 'AAA' },
        ],
      },
    })
    expect(screen.getAllByRole('button', { name: 'Ritual' })).toHaveLength(2)
  })

  it('hides the rituals of a noble already carrying one on the sheet', () => {
    renderWinter(
      {
        winterAids: {
          ...aids,
          rituals: [{ noble: 'POP', dignity: 'witch', region: 'AAA' }],
        },
      },
      vi.fn(),
      'winter',
      'D S POP PE\n',
    )
    expect(screen.queryByRole('button', { name: /^Ritual/ })).toBeNull()
  })

  it('offers no ritual without a ritual dignity', () => {
    renderWinter({ winterAids: aids })
    expect(screen.queryByRole('button', { name: /^Ritual/ })).toBeNull()
  })

  it('words the announcement of a ritual calamity differently', () => {
    renderAction({
      announcements: [
        {
          kind: 'bad_weather',
          season: 'summer',
          region: 'AAA',
          year: 1001,
          ritual: true,
        },
        { kind: 'famine', season: 'autumn', region: 'BBB', year: 1001 },
      ],
    })
    expect(screen.getByText(withText(/AAA \(unusual omens\)/))).toBeTruthy()
    expect(screen.getAllByText(withText(/unusual omens/))).toHaveLength(1)
  })

  it('offers no title order outside winter, even with aids on the state', () => {
    renderWinter(
      {
        pope: 'POP',
        nobles: [
          { ...nobles[0], dignities: ['astrologer', 'witch'] },
          ...nobles.slice(1),
        ],
        calamityForecast: ['plague'],
        winterAids: {
          ...aids,
          excommunicable: [{ code: 'LEO' }],
          buyableCardinals: ['POP'],
          rituals: [{ noble: 'POP', dignity: 'witch', region: 'AAA' }],
        },
      },
      vi.fn(),
      'spring',
    )
    for (const name of [/Excommunicate/, /Buy a cardinal/, /^Ritual/]) {
      expect(screen.queryByRole('button', { name })).toBeNull()
    }
  })

  it('plays a special card on a region outside winter', () => {
    const onSpecialChange = vi.fn()
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={{ ...state, season: 'spring', nobles, specialHand: ['fair_weather'] }}
          player="P1"
          regions={[{ id: 'R1', name: 'Ros', seed: 'AAA', territories: ['AAA'] }]}
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={onSpecialChange}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    pickHandCard()
    fireEvent.click(screen.getByRole('button', { name: /^Play .*\(P\)$/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^P BT AAA # .* on AAA\n$/),
    )
  })
})

describe('revolt appeasement orders', () => {
  const appeaseState: StateData = {
    ...state,
    season: 'spring',
    appeasementCostBase: 2,
    bishoprics: [
      { region: 'AAA', name: 'Aaa', territories: ['AAA', 'BBB'], bishop: 'RAI' },
      { region: 'CCC', name: 'Ccc', territories: ['CCC'] },
    ],
    territories: [
      {
        id: 'BBB',
        owner: null,
        resources: 0,
        army: { owner: 'NEUTRAL', size: 3, chain: null },
        infrastructures: [],
      },
      {
        id: 'CCC',
        owner: null,
        resources: 0,
        army: { owner: 'NEUTRAL', size: 1, chain: null },
        infrastructures: [],
      },
    ],
    nobles: [
      {
        id: 'N1',
        code: 'RAI',
        name: 'Rainaud',
        firstName: 'Rainaud',
        owner: 'P1',
        location: 'AAA',
        status: 'free',
        religiousTitle: 'bishop',
      },
    ],
  }

  function renderAppease(onSpecialChange = vi.fn(), s = appeaseState) {
    render(
      <LanguageProvider initialLanguage="en">
        <OrdersPanel
          state={s}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={onSpecialChange}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    return onSpecialChange
  }

  it('offers the rite in the cleric region and the paid way only in their bishopric', () => {
    const onSpecialChange = renderAppease()
    // One button per cleric; the dialog picks the way.
    fireEvent.click(
      screen.getByRole('button', { name: /Bishop Rainaud · Appease a revolt/ }),
    )
    fireEvent.change(screen.getByLabelText('Way'), { target: { value: 'paid' } })
    // Only BBB (the bishopric) is offered, with its 2^3 price.
    expect(screen.getByText(/^Cost: 8 R/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Add the order' }))
    expect(onSpecialChange).toHaveBeenCalledWith(
      expect.stringMatching(/^P AP RAI BBB # .*\n$/),
    )
  })

  it('lists the rite greyed out when the cleric is not in the region of a revolt', () => {
    renderAppease(vi.fn(), {
      ...appeaseState,
      territories: appeaseState.territories.filter((entry) => entry.id === 'CCC'),
      nobles: appeaseState.nobles.map((noble) => ({
        ...noble,
        religiousTitle: 'cardinal' as const,
      })),
    })
    fireEvent.click(screen.getByRole('button', { name: /Rainaud · Appease a revolt/ }))
    const rite = screen.getByRole('option', {
      name: 'Appease (rite) (must be in the region of the revolt)',
    })
    expect(rite).toBeDisabled()
    expect(screen.getByLabelText('Way')).toHaveValue('paid')
  })

  it('offers nothing in winter', () => {
    renderAppease(vi.fn(), { ...appeaseState, season: 'winter', phase: 'winter' })
    expect(
      screen.queryByRole('button', { name: /Appease a revolt/ }),
    ).not.toBeInTheDocument()
  })
})

describe('SealOrders status line', () => {
  function renderSeal(status: 'pending' | 'draft' | 'submitted', required: boolean) {
    render(
      <LanguageProvider initialLanguage="en">
        <SealOrders
          state={{ ...state, season: 'spring' }}
          player="P1"
          winterDraft=""
          specialDraft="P TX ZRK"
          status={status}
          submitting={null}
          error={null}
          required={required}
          onSeal={vi.fn()}
        />
      </LanguageProvider>,
    )
  }

  it('reads Nothing to seal for a house that has nothing to seal, and still lets it seal', () => {
    renderSeal('pending', false)
    const line = screen.getByRole('status')
    expect(line).toHaveAttribute('data-orders-status', 'optional')
    expect(line).toHaveTextContent('Nothing to seal')
    expect(screen.getByRole('button', { name: 'Seal orders' })).toBeEnabled()
  })

  it('keeps Pending for a required house', () => {
    renderSeal('pending', true)
    expect(screen.getByRole('status')).toHaveTextContent('Pending')
  })

  it('keeps Sealed and Sketched over Nothing to seal', () => {
    renderSeal('submitted', false)
    expect(screen.getByRole('status')).toHaveTextContent('Sealed')
  })
})

describe('SealOrders after the turn deadline', () => {
  it('disables saving, sealing and breaking the seal once locked', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <SealOrders
          state={{ ...state, season: 'spring' }}
          player="P1"
          winterDraft=""
          specialDraft="P TX ZRK"
          status="submitted"
          hasUnsavedChanges
          submitting={null}
          error={null}
          locked
          onSketch={vi.fn()}
          onSeal={vi.fn()}
          onBreakSeal={vi.fn()}
        />
      </LanguageProvider>,
    )
    expect(screen.getByRole('button', { name: 'Save sketch' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Break the seal' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Reseal orders' })).toBeDisabled()
    expect(screen.getByText(/orders can no longer change/)).toBeInTheDocument()
  })
})

describe('spy hand', () => {
  it('is no longer a panel of the orders sheet', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <OrdersPanel
          state={{ ...state, season: 'spring' }}
          player="P1"
          chainDrafts={{}}
          winterDraft=""
          specialDraft=""
          onChainChange={vi.fn()}
          onWinterChange={vi.fn()}
          onSpecialChange={vi.fn()}
          onOpenRules={vi.fn()}
        />
      </LanguageProvider>,
    )
    expect(document.querySelector('[data-spied-hand]')).toBeNull()
  })
})
