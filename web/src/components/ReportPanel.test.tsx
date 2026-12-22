import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { MapLinksProvider } from '@/components/MapLinks'
import { ReportPanel } from '@/components/ReportPanel'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { MapData, StateData, TurnReport } from '@/types'
import { withText } from '@/test/text'

const map: MapData = {
  territories: [
    {
      id: 'ROS',
      name: 'Rosemont',
      terrain: 'plain',
      village: true,
      points: [],
      borders: [],
    },
    {
      id: 'BRU',
      name: 'Bruyères',
      terrain: 'forest',
      village: false,
      points: [],
      borders: [],
    },
    {
      id: 'CHA',
      name: 'Chavaux',
      terrain: 'hill',
      village: false,
      points: [],
      borders: [],
    },
  ],
}

const report: TurnReport = {
  header: { year: 1, season: 'spring', phase: 'regular', turn: 1 },
  players: [
    {
      id: 'P1',
      name: 'One',
      resourcesBefore: 2,
      resourcesAfter: 1,
      controlledBefore: 1,
      controlledAfter: 1,
      armies: [{ id: 'A1', owner: 'P1', territory: 'ROS', size: 2 }],
      nobles: [],
      infrastructures: [],
    },
  ],
  receptions: [],
  income: [
    {
      owner: 'P1',
      destination: 'ROS',
      territories: 3,
      villages: 1,
      base: 4,
      bonus: 0,
      suppressed: 1,
      credited: 4,
    },
    {
      owner: 'P2',
      territories: 1,
      villages: 0,
      base: 0,
      credited: 0,
      lost: true,
    },
  ],
  production: [
    {
      territory: 'ROS',
      owner: 'P1',
      terrainRations: 1,
      baseProduction: 1,
      millProduction: 2,
      bonusProduction: 1,
      produced: 5,
      sentToRations: { BRU: 3 },
      stockBefore: 5,
      stockConsumed: 2,
      stockAfter: 3,
    },
    {
      territory: 'BRU',
      region: 'ROS',
      terrainRations: 1,
      suppressedRations: 1,
      produced: 1,
    },
  ],
  consumption: [
    {
      army: 'A1',
      owner: 'P1',
      territory: 'ROS',
      size: 2,
      demand: 2,
      receivedLocal: 2,
      receivedTransfer: 0,
      totalReceived: 2,
      missing: 0,
    },
    {
      army: 'A2',
      owner: 'P1',
      territory: 'BRU',
      source: 'ROS',
      size: 3,
      demand: 4,
      receivedLocal: 1,
      receivedTransfer: 0,
      totalReceived: 1,
      missing: 3,
      famine: true,
      troopsLost: 1,
      savedByPillage: true,
      pillageInfrastructure: 'mill',
      resourceCredit: 0,
    },
    {
      army: 'A3',
      owner: 'P1',
      territory: 'BRU',
      size: 1,
      demand: 1,
      receivedLocal: 0,
      receivedTransfer: 0,
      totalReceived: 0,
      missing: 1,
      famine: true,
      warned: true,
    },
  ],
  combats: [],
  orders: [
    {
      army: 'A1',
      chain: 'C1',
      order: 'O1',
      owner: 'P1',
      noble: 'JEA',
      type: 'support',
      source: 'ROS',
      targets: ['BRU', 'CHA'],
      liaison: 'loop',
      outcome: 'success',
      progression: 'advanced',
      indexBefore: 0,
      indexAfter: 1,
    },
    {
      army: 'A1',
      chain: 'C1',
      order: 'O2',
      owner: 'P1',
      noble: 'JEA',
      type: 'attack',
      source: 'ROS',
      targets: ['BRU'],
      liaison: 'single',
      outcome: 'invalid',
      reason: 'support_void',
      progression: 'broken',
      indexBefore: 1,
      indexAfter: 1,
    },
    {
      army: 'A1',
      chain: 'C1',
      order: 'O3',
      owner: 'P1',
      noble: 'JEA',
      type: 'pillage',
      source: 'ROS',
      liaison: 'single',
      outcome: 'failure',
      reason: 'nothing_to_pillage',
      progression: 'broken',
      indexBefore: 1,
      indexAfter: 1,
    },
    {
      army: 'A1',
      chain: 'C1',
      order: 'O4',
      owner: 'P1',
      noble: 'JEA',
      type: 'attack',
      source: 'ROS',
      targets: ['CHA'],
      liaison: 'single',
      outcome: 'invalid',
      reason: 'bad_weather',
      progression: 'broken',
      indexBefore: 1,
      indexAfter: 1,
    },
  ],
  moves: [],
  nobles: [],
  cards: [
    {
      eventType: 'deck_order_played',
      kind: 'fair_weather',
      player: 'P1',
      region: 'ROS',
      season: 'spring',
      outcome: 'success',
    },
    {
      eventType: 'calamity_scheduled',
      kind: 'plague',
      region: 'ROS',
      season: 'summer',
      outcome: 'success',
    },
    {
      eventType: 'deck_restore',
      kind: 'revolt',
      player: 'P1',
      outcome: 'success',
    },
  ],
  seasonEffects: [
    { kind: 'calamity_applied', cardKind: 'plague', region: 'ROS', season: 'spring' },
    {
      kind: 'calamity_applied',
      cardKind: 'plague',
      region: 'ROS',
      season: 'spring',
      owner: 'P1',
      army: 'A1',
      territory: 'ROS',
      sizeBefore: 5,
      sizeAfter: 2,
    },
    {
      kind: 'plague_noble_death',
      cardKind: 'plague',
      region: 'ROS',
      season: 'spring',
      noble: 'ROB',
      nobleName: 'Robert de Rosemont',
      territory: 'ROS',
    },
    {
      kind: 'plague_noble_survived',
      cardKind: 'plague',
      region: 'ROS',
      season: 'spring',
      noble: 'JEA',
      nobleName: 'Jean de Rosemont',
      territory: 'ROS',
    },
    {
      kind: 'bad_weather_blocked',
      cardKind: 'bad_weather',
      region: 'ROS',
      season: 'spring',
      owner: 'P1',
      territory: 'ROS',
      target: 'BRU',
    },
    { kind: 'calamity_applied', cardKind: 'famine', region: 'ROS', season: 'spring' },
    {
      kind: 'famine_loss',
      cardKind: 'famine',
      region: 'ROS',
      season: 'spring',
      productionLost: 2,
      rationsLost: 2,
    },
    {
      kind: 'famine_loss',
      cardKind: 'famine',
      region: 'ROS',
      season: 'spring',
      territory: 'BRU',
      productionLost: 1,
    },
    {
      kind: 'bad_weather_loss',
      cardKind: 'bad_weather',
      region: 'ROS',
      season: 'spring',
      productionLost: 3,
    },
    {
      kind: 'bad_weather_loss',
      cardKind: 'bad_weather',
      region: 'ROS',
      season: 'spring',
      territory: 'BRU',
      productionLost: 3,
    },
    { kind: 'bonus_effect', cardKind: 'fair_weather', region: 'ROS', season: 'spring' },
    {
      kind: 'card_canceled',
      cardKind: 'revolt',
      region: 'ROS',
      season: 'spring',
      owner: 'P1',
      territory: 'BRU',
    },
    {
      kind: 'neutral_army_created',
      cardKind: 'revolt',
      region: 'ROS',
      season: 'spring',
      territory: 'BRU',
      troops: 2,
    },
  ],
  winter: {
    investments: [
      {
        kind: 'rejected',
        player: 'P1',
        outcome: 'failure',
        cost: 0,
        territory: 'ROS',
        reason: 'insufficient_resources',
        order: { type: 'build', territory: 'ROS', infrastructureType: 'mill' },
      },
      {
        kind: 'upgrade',
        player: 'P1',
        outcome: 'success',
        cost: 3,
        territory: 'ROS',
        type: 'mill',
        level: 2,
      },
      {
        kind: 'capital_elected',
        player: 'P1',
        outcome: 'success',
        cost: 0,
        territory: 'ROS',
      },
    ],
    stocks: [],
  },
  rumors: [{ key: 'rumor.fair_weather.level2', level: 2 }],
}

const players: StateData['players'] = [
  { id: 'P1', name: 'One', color: '#a84632' },
  { id: 'P2', name: 'Two', color: '#3a5fa0' },
]

describe('ReportPanel', () => {
  it('renders complete order labels, ownership, noble, outcomes, and winter labels', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={report} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('(ROS S BRU - CHA)')).toBeInTheDocument()
    expect(screen.getAllByText(withText(/Noble .*JEA/))).not.toHaveLength(0)
    expect(
      screen.getByText(
        withText(
          "L'armée de Rosemont (ROS) soutient l'attaque de l'armée de Bruyères (BRU) sur Chavaux (CHA).",
        ),
      ),
    ).toBeInTheDocument()
    expect(screen.getAllByText('Réussi')).not.toHaveLength(0)
    expect(screen.getAllByText('Échec')).not.toHaveLength(0)
    expect(screen.getAllByText('Invalidé')).not.toHaveLength(0)
    expect(screen.getByText(/Bloqué par le mauvais temps/)).toBeInTheDocument()
    expect(screen.getAllByText('C M ROS')).toHaveLength(2)
    expect(
      screen.getByText(withText(/^Améliore le moulin de .* au niveau 2\.$/)),
    ).toBeInTheDocument()
    // The cost sits next to the outcome; a free order shows none.
    expect(screen.getByText(withText('Réussi · 3 R'))).toBeInTheDocument()
    expect(screen.queryByText(withText(/Réussi · 0 R/))).not.toBeInTheDocument()
    expect(screen.getByText(/Ressources insuffisantes/)).toBeInTheDocument()
    expect(screen.getAllByLabelText('Couleur de One')).not.toHaveLength(0)
    expect(screen.getByText('+4 R crédités')).toBeInTheDocument()
    expect(screen.getByText(/3 territoires/)).toBeInTheDocument()
    expect(screen.getByText('1 supprimés par une mauvaise récolte')).toBeInTheDocument()
    expect(
      screen.getByText('perdu, aucune capitale, château ou village pour le recevoir'),
    ).toBeInTheDocument()
    expect(screen.getAllByText('(demande 2 R)').length).toBeGreaterThan(0)
    expect(screen.getByText(/· sauvée par pillage/)).toBeInTheDocument()
    expect(screen.getByText(/· −1 troupe/)).toBeInTheDocument()
    expect(
      screen.getByText(/manque de vivres — elle se défend à force réduite/),
    ).toBeInTheDocument()
    expect(screen.getByText(/Un bel ensoleillement gagne le royaume/)).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Beau temps \(BT\) jouée sur Rosemont \(ROS\)/)),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Peste \(PE\) à venir en Été dans Rosemont \(ROS\)/)),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText(/One : Révolte \(RE\) annulée à Bruyères \(BRU\)/)),
    ).toBeInTheDocument()
    expect(screen.getByText(/One : Révolte \(RE\) récupérée/)).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Mauvaise récolte \(MR\) active dans Rosemont \(ROS\)/)),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Beau temps \(BT\) actif dans Rosemont \(ROS\)/)),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText('Peste (PE) active dans Rosemont (ROS)')),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Armée de One à Rosemont \(ROS\) : 5 → 2 troupes/)),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        withText('Le noble Robert de Rosemont (ROB) meurt de la peste à Rosemont (ROS)'),
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        withText('Le noble Jean de Rosemont (JEA) à Rosemont (ROS) survit à la peste'),
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        withText(
          /Armée de One à Rosemont \(ROS\) : mouvement vers Bruyères \(BRU\) bloqué/,
        ),
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/2 R de production supprimées, 2 rations/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Bruyères \(BRU\) : 1 R non produites/)),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/3 R de production des moulins supprimées/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        withText(/Moulin à Bruyères \(BRU\) à l’arrêt : 3 R non produites/),
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText('Armée neutre de 2 troupes créée à Bruyères (BRU)')),
    ).toBeInTheDocument()
  })

  it('does not display storage identifiers in visible report text', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={report} map={map} players={players} />
      </LanguageProvider>,
    )
    const text = container.textContent ?? ''

    expect(text).not.toMatch(/T\d+/)
    expect(text).not.toMatch(/A\d+/)
    expect(text).not.toMatch(/C\d+/)
    expect(text).not.toMatch(/O\d+/)
  })

  it('reports the victim of a public assassination and the commissioner an inquiry revealed', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            seasonEffects: [
              {
                kind: 'assassination',
                cardKind: 'assassination',
                noble: 'TWO',
                nobleName: 'Two',
                territory: 'AAA',
              },
              {
                kind: 'assassination_revealed',
                owner: 'P1',
                noble: 'TWO',
                nobleName: 'Two',
                commissioner: 'ONE',
                commissionerName: 'One',
              },
            ],
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const text = container.textContent ?? ''
    expect(text).toContain('Two (TWO) was assassinated')
    expect(text).toContain('nobody claims the deed')
    expect(text).toContain(
      'Your inquiry reveals that One (ONE) commissioned the assassination of Two (TWO)',
    )
  })

  it('tells the owner of an Éon who hides behind the male noble', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            winter: {
              ...(report.winter ?? { stocks: [], cards: [], rumors: [] }),
              investments: [
                {
                  kind: 'eon_identity',
                  player: 'P1',
                  outcome: 'success',
                  cost: 0,
                  nobleCode: 'ARM',
                  nobleName: 'Armand',
                  secretCode: 'ELE',
                  secretName: 'Éléonore',
                  order: {
                    type: 'recruit_noble',
                    cardCode: 'ELE',
                    territory: 'ROS',
                    eon: true,
                  },
                },
                {
                  kind: 'rejected',
                  player: 'P1',
                  outcome: 'failure',
                  cost: 0,
                  reason: 'eon_only_at_recruitment',
                },
              ],
            },
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const text = container.textContent ?? ''
    expect(text).toContain('The lady Éléonore (ELE) hides behind Armand (ARM).')
    // The order only comes as the small line under the title.
    expect(text).toContain('R N ELE ROS EON')
    expect(text).not.toContain('R N ELE EON')
    expect(text).toContain('only played with a lady card')
  })

  it('words the ritual outcomes after the dignity that performed them', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            winter: {
              ...(report.winter ?? { stocks: [], cards: [], rumors: [] }),
              investments: [
                {
                  kind: 'ritual',
                  player: 'P1',
                  outcome: 'success',
                  cost: 0,
                  reason: 'succeeded',
                  dignity: 'enchantress',
                  territory: 'ROS',
                  nobleCode: 'ENC',
                  nobleName: 'Dame Enid',
                  order: {
                    type: 'ritual',
                    dignity: 'enchantress',
                    nobleCode: 'ENC',
                    calamity: 'plague',
                  },
                },
                {
                  kind: 'ritual',
                  player: 'P1',
                  outcome: 'failure',
                  cost: 0,
                  reason: 'failed',
                  dignity: 'enchantress',
                  nobleCode: 'ENC',
                  nobleName: 'Dame Enid',
                  order: {
                    type: 'ritual',
                    dignity: 'enchantress',
                    nobleCode: 'ENC',
                    calamity: 'plague',
                  },
                },
                {
                  kind: 'ritual',
                  player: 'P1',
                  outcome: 'success',
                  cost: 0,
                  reason: 'succeeded',
                  dignity: 'astrologer',
                  nobleCode: 'AST',
                  nobleName: 'Dame Astrid',
                  order: {
                    type: 'ritual',
                    dignity: 'astrologer',
                    nobleCode: 'AST',
                    calamity: 'famine',
                  },
                },
                {
                  kind: 'ritual',
                  player: 'P1',
                  outcome: 'success',
                  cost: 0,
                  reason: 'succeeded',
                  dignity: 'witch',
                  territory: 'ROS',
                  nobleCode: 'ZOE',
                  nobleName: 'Dame Zoé',
                  order: {
                    type: 'ritual',
                    dignity: 'witch',
                    nobleCode: 'ZOE',
                    calamity: 'bad_weather',
                  },
                },
              ],
            },
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const text = container.textContent ?? ''
    expect(text).toContain('kept a calamity away from the region of')
    expect(text).toContain('met no calamity to keep away')
    expect(text).toContain('struck a calamity from the draw pile')
    expect(text).toContain('bent a calamity onto the region of')
    // Each entry is titled after the dignity and the lady; the order is the subtitle.
    expect(text).toContain('Ritual of the Enchantress Dame Enid')
    expect(text).toContain('Ritual of the Astrologer Dame Astrid')
    expect(text).toContain('Ritual of the Witch Dame Zoé')
    expect(text).toContain('D S ZOE')
  })

  it('draws the hands seen by the spy as cards', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            spiedHands: [
              {
                player: 'P2',
                specialHand: ['fair_weather', 'fair_weather', 'famine'],
                nobleHand: [
                  {
                    id: 'n1',
                    kind: 'noble',
                    code: 'ELE',
                    name: 'Éléonore',
                    sex: 'female',
                  },
                ],
              },
            ],
          }}
          map={map}
          players={[
            { id: 'P1', name: 'One', color: '#a84632' },
            { id: 'P2', name: 'Two', color: '#2f6f8f' },
          ]}
        />
      </LanguageProvider>,
    )
    expect(container.textContent).toContain('Hands seen by your spy')
    const spied = container.querySelector<HTMLElement>('[data-spied-hand="P2"]')
    if (!spied) throw new Error('no spied hand')
    expect(spied.textContent).toContain('Hand of Two · 4 cards')
    expect(spied.querySelectorAll('[data-deck-card]')).toHaveLength(3)
    expect(within(spied).getByRole('img', { name: /ELE/ })).toBeTruthy()
    expect(within(spied).getByRole('img', { name: /×2/ })).toBeTruthy()
  })

  it('tells the gifts, the rejections and the hand overflow of the house', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            gifts: [
              { eventType: 'card_given', player: 'P1', other: 'P2', kind: 'fair_weather' },
              {
                eventType: 'card_received',
                player: 'P1',
                other: 'P2',
                cardCode: 'ELE',
                cardType: 'noble',
                cardName: 'Éléonore',
              },
              {
                eventType: 'card_gift_rejected',
                player: 'P1',
                other: 'P2',
                kind: 'revolt',
                reason: 'no_embassy_token',
              },
              { eventType: 'hand_overflow_discard', player: 'P1', kind: 'plague' },
            ],
          }}
          map={map}
          players={[
            { id: 'P1', name: 'One', color: '#a84632' },
            { id: 'P2', name: 'Two', color: '#2f6f8f' },
          ]}
        />
      </LanguageProvider>,
    )
    const block = container.querySelector<HTMLElement>('[data-report-gifts]')
    if (!block) throw new Error('no gifts block')
    expect(block.querySelectorAll('[data-gift-event]')).toHaveLength(4)
    const text = block.textContent ?? ''
    expect(text).toMatch(/One gave .* to Two\./)
    expect(text).toContain('One received Éléonore from Two.')
    expect(text).toMatch(/did not take place: no embassy token\./)
    expect(text).toMatch(/One lost .*, above the hand limit\./)
    expect(container.textContent).not.toContain('Nothing to report')
  })

  it('shows no gifts section without a gift', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={{ ...report, gifts: [] }} map={map} players={[]} />
      </LanguageProvider>,
    )
    expect(container.querySelector('[data-report-gifts]')).toBeNull()
  })

  it('shows no spied hands section without a spy', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={{ ...report, spiedHands: [] }} map={map} players={[]} />
      </LanguageProvider>,
    )
    expect(container.querySelector('[data-report-spied-hands]')).toBeNull()
  })

  it('reports a revolt that turns a starving army neutral and one it holds against', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            seasonEffects: [
              {
                kind: 'army_revolt',
                cardKind: 'revolt',
                territory: 'AAA',
                victimOwner: 'P1',
                sizeBefore: 3,
                troops: 4,
                reason: 'neutralized',
              },
              {
                kind: 'army_revolt',
                cardKind: 'revolt',
                territory: 'AAA',
                victimOwner: 'P1',
                sizeBefore: 3,
                troops: 2,
                reason: 'suppressed',
              },
            ],
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const text = container.textContent ?? ''
    expect(text).toMatch(/starving army of .+ \(3 troops\) turns neutral, revolt total 4/)
    expect(text).toMatch(/starving army of .+ \(3 troops\) holds, revolt total 2/)
  })

  it('names the player and the noble of a justice done, and tells a failure to its player', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            seasonEffects: [
              {
                kind: 'justice',
                cardKind: 'justice',
                owner: 'P1',
                reason: 'justice_executed',
                noble: 'TWO',
                nobleName: 'Two',
                territory: 'AAA',
              },
              {
                kind: 'justice',
                cardKind: 'justice',
                owner: 'P1',
                reason: 'justice_no_effect',
                noble: 'ONE',
                nobleName: 'One',
              },
            ],
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const text = container.textContent ?? ''
    expect(text).toContain('Justice is done: One had noble Two (TWO) executed')
    expect(text).toContain('One (ONE) has no assassination to answer for')
  })

  it('names the victim and the commissioner on the assassination card entry of its author', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            cards: [
              {
                kind: 'assassination',
                eventType: 'deck_order_played',
                player: 'P1',
                outcome: 'success',
                noble: 'TWO',
                nobleName: 'Two',
                commissioner: 'ONE',
                commissionerName: 'One',
              },
            ],
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    expect(container.textContent).toContain(
      'played on Two (TWO), commissioned by One (ONE)',
    )
  })

  it('renders a rejected winter order stripped of its order and noble', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            winter: {
              investments: [
                {
                  kind: 'rejected',
                  player: 'P2',
                  outcome: 'failure',
                  cost: 0,
                  reason: 'card_not_in_hand',
                },
              ],
              stocks: [],
              cards: [],
              rumors: [],
            },
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    expect(container.textContent).toContain('Two')
  })

  it('shows an order type the client does not know as an error to report', () => {
    const unknownReport = {
      ...report,
      winter: {
        investments: [
          {
            kind: 'rejected',
            player: 'P1',
            outcome: 'failure',
            cost: 0,
            reason: 'card_not_in_hand',
            order: { type: 'brand_new_order' },
          },
        ],
        stocks: [],
      },
    } as unknown as TurnReport

    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={unknownReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(
      screen.getByText(
        /Événement de type inconnu : brand_new_order\. Merci de signaler ce bug\./,
      ),
    ).toBeInTheDocument()
  })

  it('localizes the mill maximum-level rejection reason', () => {
    const capReport: TurnReport = {
      ...report,
      winter: {
        investments: [
          {
            kind: 'rejected',
            player: 'P1',
            outcome: 'failure',
            cost: 0,
            territory: 'ROS',
            reason: 'mill_max_level_reached',
            order: { type: 'build', territory: 'ROS', infrastructureType: 'mill' },
          },
        ],
        stocks: [],
      },
    }

    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={capReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(
      screen.getByText(/Le moulin a atteint son niveau maximal\./),
    ).toBeInTheDocument()
  })

  it('lists who stands for what in the report of the candidacy turn', () => {
    const candidacyReport: TurnReport = {
      ...report,
      header: { year: 1, season: 'winter', turn: 4, phase: 'candidacy' },
      candidacies: [
        {
          kind: 'king',
          noble: 'N7',
          nobleCode: 'HUG',
          nobleName: 'Sieur Hugues',
          owner: 'P1',
        },
        {
          kind: 'pope',
          noble: 'N8',
          nobleCode: 'ZEM',
          nobleName: 'Sieur Bertrand',
          owner: 'P2',
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={candidacyReport} map={map} players={players} />
      </LanguageProvider>,
    )
    expect(
      screen.getByText(
        withText(/Sieur Hugues \(HUG\) \(.*\) se présente à Élection royale/),
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(withText(/Sieur Bertrand.*se présente à Conclave/)),
    ).toBeInTheDocument()
  })

  it('lists who voted for whom in the report of an election', () => {
    const electionReport: TurnReport = {
      ...report,
      header: { year: 1, season: 'winter', turn: 5, phase: 'regular' },
      elections: [
        {
          kind: 'king',
          result: 'elected',
          winner: 'N7',
          cast: 3,
          candidates: [
            {
              noble: 'N7',
              nobleCode: 'HUG',
              nobleName: 'Sieur Hugues',
              owner: 'P1',
              votes: 3,
            },
          ],
          ballots: [
            { player: 'P1', noble: 'N7', voices: 3 },
            { player: 'P2', voices: 1 },
          ],
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={electionReport} map={map} players={players} />
      </LanguageProvider>,
    )
    expect(
      screen.getByText(withText(/Votes : .*\(3\) → Sieur Hugues · .*\(1\) → sans vote/)),
    ).toBeInTheDocument()
  })

  it('shows the claim target and titles the card section outside winter', () => {
    const claimReport: TurnReport = {
      ...report,
      header: { ...report.header, season: 'spring' },
      winter: {
        investments: [
          {
            kind: 'claim',
            player: 'P1',
            outcome: 'success',
            cost: 0,
            noble: 'N3',
            nobleCode: 'JUL',
            nobleName: 'Dame Julienne',
            claimTarget: 'JEN',
            claimTargetName: 'Dame Jeanne',
          },
        ],
        stocks: [],
      },
    }

    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={claimReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('C N JUL JEN')).toBeInTheDocument()
    expect(
      screen.getByText(
        withText(/Dame Julienne \(JUL\) revendique les titres de Dame Jeanne \(JEN\)/),
      ),
    ).toBeInTheDocument()
    expect(screen.getByText('Cartes de noble')).toBeInTheDocument()
    expect(screen.queryByText('Hiver')).toBeNull()
  })

  it('labels a fief income line with its title and capital instead of the bare destination', () => {
    const fiefIncomeReport: TurnReport = {
      ...report,
      income: [
        {
          owner: 'P1',
          destination: 'BRU',
          fief: 'BRU',
          title: 'barony',
          territories: 2,
          villages: 0,
          base: 3,
          credited: 3,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={fiefIncomeReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText(withText('Barony of Bruyères (BRU)'))).toBeInTheDocument()
  })

  it('tells the rent an occupation cost and titles an occupation income line', () => {
    const rentReport: TurnReport = {
      ...report,
      income: [
        {
          owner: 'P1',
          destination: 'ROS',
          fief: 'ROS',
          title: 'barony',
          kind: 'rent',
          territories: 1,
          villages: 0,
          base: 2,
          credited: 2,
          lostRents: [{ territory: 'BRU', amount: 3 }],
        },
        {
          owner: 'P2',
          destination: 'CHA',
          kind: 'occupation',
          territories: 1,
          villages: 0,
          base: 1,
          credited: 1,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={rentReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText(/Occupation income/)).toBeInTheDocument()
    expect(screen.getByText(/−3 R/)).toBeInTheDocument()
  })

  it('lists the resources a capital handed out at the end of the winter', () => {
    const handoutReport: TurnReport = {
      ...report,
      header: { year: 1, season: 'winter', phase: 'regular', turn: 4 },
      winter: {
        investments: [],
        stocks: [],
        handouts: [
          { owner: 'P1', source: 'ROS', destination: 'BRU', amount: 1 },
          { owner: 'P1', source: 'ROS', destination: 'CHA', amount: 1 },
        ],
      },
    }

    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={handoutReport} map={map} players={players} />
      </LanguageProvider>,
    )

    const rows = Array.from(container.querySelectorAll('[data-winter-handout]'))
    expect(rows.map((row) => row.getAttribute('data-winter-handout'))).toEqual([
      'BRU',
      'CHA',
    ])
    expect(rows[0].textContent).toContain('Rosemont')
    expect(rows[0].textContent).toContain('Bruyères')
    expect(rows[0].textContent).toContain('1 R')
    expect(screen.getByText('Capital handout')).toBeInTheDocument()
  })

  it('names the cell where an intercepted transfer laid its stock', () => {
    const interceptedReport: TurnReport = {
      ...report,
      orders: [
        {
          army: 'A1',
          chain: 'C1',
          order: 'O1',
          owner: 'P1',
          noble: 'HUG',
          type: 'transfer',
          source: 'ROS',
          target: 'CHA',
          amount: 2,
          outcome: 'success',
          reason: 'transferred_intercepted',
          interceptedAt: 'BRU',
        },
      ],
    }

    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={interceptedReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(container.querySelector('[data-intercepted-at="BRU"]')?.textContent).toContain(
      'Bruyères',
    )
    expect(container.textContent).toContain('Resources intercepted')
  })

  it('lists the transfers of the turn in the ledger of each house concerned', () => {
    const transferReport: TurnReport = {
      ...report,
      transfers: [
        {
          chain: 'C1',
          order: 'O1',
          army: 'A1',
          owner: 'P1',
          source: 'ROS',
          target: 'CHA',
          recipient: 'P2',
          requested: 3,
          amount: 2,
          partial: true,
          outcome: 'success',
          reason: 'transferred_intercepted',
          interceptedAt: 'BRU',
          interceptorArmy: 'A9',
          interceptorOwner: 'P3',
        },
        {
          chain: 'C2',
          order: 'O1',
          army: 'A2',
          owner: 'P1',
          source: 'ROS',
          target: 'CHA',
          requested: 4,
          amount: 0,
          outcome: 'failure',
          reason: 'insufficient_resources',
        },
      ],
    }

    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={transferReport} map={map} players={players} />
      </LanguageProvider>,
    )

    const sent = Array.from(container.querySelectorAll('[data-transfer-sent]'))
    expect(sent.map((row) => row.getAttribute('data-transfer-sent'))).toEqual([
      'success',
      'failure',
    ])
    expect(sent[0].textContent).toContain('Rosemont')
    expect(sent[0].textContent).toContain('−2 R')
    expect(sent[0].textContent).toContain('2 R taken at Bruyères')
    expect(sent[0].textContent).toContain('partial, 3 R ordered')
    expect(sent[1].textContent).toContain('Insufficient resources')
    const received = Array.from(container.querySelectorAll('[data-transfer-received]'))
    expect(
      received.map((row) => row.getAttribute('data-transfer-received')).sort(),
    ).toEqual(['intercepted', 'seized'])
  })

  it('reports a fief member occupied by an enemy army', () => {
    const occupiedReport: TurnReport = {
      ...report,
      fiefs: [
        {
          kind: 'fief_member_occupied',
          owner: 'P1',
          occupant: 'P2',
          capital: 'ROS',
          title: 'barony',
          territories: [],
          territory: 'BRU',
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={occupiedReport} map={map} players={players} />
      </LanguageProvider>,
    )

    const occupiedLine = screen.getByText(
      withText('Bruyères (BRU) (fief of Rosemont (ROS)) occupied by Two'),
    )
    expect(occupiedLine).toBeInTheDocument()
    expect(occupiedLine.closest('[data-event-card]')).toHaveClass('text-vermilion-700')
  })

  it('reports usurpations, their settlement and renunciations', () => {
    const usurpationReport: TurnReport = {
      ...report,
      fiefs: [
        {
          kind: 'fief_conquered',
          owner: 'P1',
          previousOwner: 'P2',
          capital: 'ROS',
          title: 'barony',
          territories: [],
          reason: 'usurpation',
          noble: 'N1',
          nobleName: 'Baron Hugon',
          exiledName: 'Sieur Anne',
        },
        {
          kind: 'fief_conquered',
          owner: 'P2',
          capital: 'ROS',
          title: 'barony',
          territories: [],
          reason: 'usurper_died',
          nobleName: 'Baron Anne',
        },
        {
          kind: 'fief_title_settled',
          owner: 'P1',
          capital: 'ROS',
          title: 'barony',
          territories: [],
          reason: 'usurper_legitimised',
          nobleName: 'Baron Hugon',
        },
        {
          kind: 'title_renounced',
          owner: 'P1',
          capital: '',
          title: 'barony',
          territories: [],
          reason: 'claim',
          nobleName: 'Sieur Kid',
          targetName: 'Dame Ann',
        },
        {
          kind: 'fief_member_occupied',
          owner: 'P1',
          occupant: 'P2',
          capital: 'ROS',
          title: 'barony',
          territories: [],
          territory: 'ROS',
          reason: 'capital',
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={usurpationReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText(/Baron Hugon usurps the fief/)).toBeInTheDocument()
    expect(
      screen.getByText(/the usurper is dead; Baron Anne recovers the fief/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/Baron Hugon is now the official titleholder/),
    ).toBeInTheDocument()
    expect(
      screen.getByText('Sieur Kid gives up the claim on Dame Ann'),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/the capital is occupied by Two without being conquered/),
    ).toBeInTheDocument()
  })

  it('warns distinctly about a fief automatically assigned at the end of winter', () => {
    const autoAssignedReport: TurnReport = {
      ...report,
      winter: {
        investments: [
          {
            kind: 'fief_auto_assigned',
            player: 'P1',
            outcome: 'success',
            cost: 0,
            territory: 'ROS',
            nobleCode: 'JEA',
            reason: 'fief_auto_assigned_default_holder',
          },
        ],
        stocks: [],
      },
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={autoAssignedReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('T A JEA ROS')).toBeInTheDocument()
    expect(
      screen.getByText('Default attribution — remember to submit T A'),
    ).toBeInTheDocument()
    expect(
      screen.getByText(
        /No T A order this winter: automatically assigned to the free noble with the smallest trigram\./,
      ),
    ).toBeInTheDocument()
  })

  it('localizes the transfer-target-occupied rejection reason', () => {
    const rejectedTransferReport: TurnReport = {
      ...report,
      orders: [
        {
          army: 'A1',
          chain: 'C1',
          order: 'O1',
          owner: 'P1',
          noble: 'JEA',
          type: 'transfer',
          source: 'ROS',
          target: 'BRU',
          amount: 2,
          liaison: 'single',
          outcome: 'invalid',
          reason: 'transfer_out_of_range',
          progression: 'broken',
          indexBefore: 0,
          indexAfter: 0,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={rejectedTransferReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(
      screen.getByText('The destination is out of range of the supply grid.'),
    ).toBeInTheDocument()
  })

  it('displays the noble command bonus in combat forces', () => {
    const combatReport: TurnReport = {
      ...report,
      movements: [
        {
          visibility: 'exact',
          kind: 'failure',
          army: 'A1',
          owner: 'P1',
          legs: [{ to: 'BRU' }],
          combat: 'BRU',
          reason: 'standoff',
        },
      ],
      combats: [
        {
          territory: 'BRU',
          baseDefense: 1,
          defense: 1,
          castleBonus: 0,
          contenders: [
            { army: 'A1', owner: 'P1', force: 2, nobleBonus: 1, defender: false },
            { army: 'A2', owner: 'P2', force: 1, defender: true },
          ],
          cutSupporters: [],
          reason: 'standoff',
          standoff: true,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={combatReport} map={map} players={players} />
      </LanguageProvider>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Afficher le détail du combat' }))
    expect(screen.getByText(/force 2 \(\+1 noble\)/)).toBeInTheDocument()
  })

  it('reports an ambush capture and a card played with no region', () => {
    const ambushReport: TurnReport = {
      ...report,
      cards: [
        {
          eventType: 'deck_order_played',
          kind: 'ambush',
          player: 'P1',
          season: 'spring',
          outcome: 'success',
        },
      ],
      seasonEffects: [
        {
          kind: 'ambush',
          cardKind: 'ambush',
          season: 'spring',
          owner: 'P1',
          target: 'ROS',
          territory: 'BRU',
          noble: 'JEN',
          nobleName: 'Jeanne de Ravinval',
          reason: 'ambush_capture',
        },
        {
          kind: 'ambush',
          cardKind: 'ambush',
          season: 'spring',
          owner: 'P1',
          target: 'ROS',
          territory: 'BRU',
          reason: 'ambush_void',
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={ambushReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('One: Ambush (EM) played')).toBeInTheDocument()
    expect(
      screen.getByText(
        withText(/^Ambush: .*JEN.* was captured when the army driven from/),
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/^The ambush played on the attack from .* had no effect$/),
    ).toBeInTheDocument()
  })

  it('reports the troops a slaughter cost an adversary', () => {
    const slaughterReport: TurnReport = {
      ...report,
      seasonEffects: [
        {
          kind: 'slaughter',
          cardKind: 'slaughter',
          season: 'spring',
          owner: 'P1',
          victimOwner: 'P2',
          army: 'A2',
          target: 'ROS',
          territory: 'BRU',
          troops: 2,
          sizeBefore: 5,
          sizeAfter: 3,
          cards: 1,
        },
        {
          kind: 'slaughter',
          cardKind: 'slaughter',
          season: 'spring',
          owner: 'P1',
          target: 'ROS',
          territory: 'BRU',
          reason: 'slaughter_void',
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={slaughterReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(
      screen.getByText(/^Slaughter at .*: Two loses 2 troops \(5 → 3\)$/),
    ).toBeInTheDocument()
    expect(
      screen.getByText(/^The slaughter played on the attack from .* had no effect$/),
    ).toBeInTheDocument()
  })

  it('reports the troops a reinforcement added to an army', () => {
    const reinforcementReport: TurnReport = {
      ...report,
      seasonEffects: [
        {
          kind: 'reinforcement',
          cardKind: 'reinforcement',
          season: 'spring',
          owner: 'P1',
          army: 'A1',
          territory: 'BRU',
          sizeBefore: 2,
          sizeAfter: 3,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={reinforcementReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(
      screen.getByText(
        withText(/^Reinforcement: the army on .*BRU.* grows from 2 to 3 troops$/),
      ),
    ).toBeInTheDocument()
  })

  it('shows the defense a tunneled attack faced without the fortifications', () => {
    const combatReport: TurnReport = {
      ...report,
      movements: [
        {
          visibility: 'exact',
          kind: 'failure',
          army: 'A1',
          owner: 'P1',
          legs: [{ to: 'BRU' }],
          combat: 'BRU',
          reason: 'standoff',
        },
      ],
      combats: [
        {
          territory: 'BRU',
          baseDefense: 2,
          defense: 2,
          castleBonus: 1,
          contenders: [
            { army: 'A2', owner: 'P2', force: 2, defender: true, tunnelForce: 1 },
            { army: 'A1', owner: 'P1', force: 2, defender: false, tunnel: true },
          ],
          cutSupporters: [],
          reason: 'standoff',
          standoff: true,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={combatReport} map={map} players={players} />
      </LanguageProvider>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Afficher le détail du combat' }))
    expect(
      screen.getByText(/force 2 · fortification \+1 · \(1 face à un souterrain\)/),
    ).toBeInTheDocument()
    expect(screen.getByText(/force 2 \(souterrain\)/)).toBeInTheDocument()
  })

  it('renders a general combat without exposing forces', () => {
    const generalReport: TurnReport = {
      ...report,
      combats: [
        {
          visibility: 'general',
          territory: 'BRU',
          outcome: 'standoff',
        },
      ],
      movements: [
        {
          visibility: 'general',
          kind: 'failure',
          legs: [{ to: 'BRU' }],
          combat: 'BRU',
          reason: 'standoff',
        },
      ],
    }

    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={generalReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('Standoff')).toBeInTheDocument()
    expect(container.textContent).not.toContain('2 (+1 noble)')
  })

  it.each([
    ['standoff', 'Statu quo'],
    ['attack_wins', "Une armée s'empare de Bruyères (BRU)"],
    ['defense_holds', 'La défense tient'],
  ])('translates the %s outcome of a general combat', (outcome, expected) => {
    const generalReport: TurnReport = {
      ...report,
      combats: [{ visibility: 'general', territory: 'BRU', outcome }],
      movements: [
        {
          visibility: 'general',
          kind: outcome === 'attack_wins' ? 'victory' : 'failure',
          legs: [{ to: 'BRU' }],
          combat: 'BRU',
          reason: outcome === 'attack_wins' ? undefined : outcome,
        },
      ],
    }

    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={generalReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText(withText(expected))).toBeInTheDocument()
  })

  it('translates the rejection of an attack by a famished army', () => {
    const famishedReport: TurnReport = {
      ...report,
      orders: [
        {
          army: 'A1',
          chain: 'C1',
          order: 'O1',
          owner: 'P1',
          noble: 'JEA',
          type: 'attack',
          source: 'ROS',
          targets: ['BRU'],
          liaison: 'single',
          outcome: 'invalid',
          reason: 'famished_attacker',
          progression: 'broken',
          indexBefore: 0,
          indexAfter: 0,
        },
      ],
    }

    const { container } = render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={famishedReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(container.textContent).toContain('Une armée affamée ne peut pas attaquer.')
    expect(container.textContent).not.toContain('famished_attacker')
  })

  it('tolerates null report collections from older server responses', () => {
    const sparseReport = {
      ...report,
      receptions: null,
      production: null,
      consumption: null,
      combats: null,
      orders: null,
    } as unknown as TurnReport

    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={sparseReport} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('Resolution complete')).toBeInTheDocument()
    // Empty categories are left out rather than announced.
    expect(document.querySelector('[data-report-category="combats"]')).toBeNull()
    expect(document.querySelector('[data-report-category="houses"]')).toBeNull()
  })

  it('renders the same report in English with translated reason labels', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={report} map={map} players={players} />
      </LanguageProvider>,
    )

    expect(screen.getByText('Resolution complete')).toBeInTheDocument()
    expect(screen.getAllByText('Success')).not.toHaveLength(0)
    expect(screen.getByText(/Insufficient resources/)).toBeInTheDocument()
    expect(screen.getByText('Support void')).toBeInTheDocument()
  })
})

describe('ReportPanel event cards', () => {
  const links = {
    focus: vi.fn(),
    follow: vi.fn(),
    showEvent: vi.fn(),
    highlight: vi.fn(),
    regionTerritories: (seed: string) => [seed],
    hasTerritory: () => true,
    territoryName: () => undefined,
    nobleName: () => undefined,
    nobleTerritory: () => undefined,
    isDeceased: () => false,
  }

  it('folds repetitive results into summary cards and leaves empty lines out', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            winter: {
              ...(report.winter ?? { investments: [], cards: [], rumors: [] }),
              stocks: [
                { territory: 'ROS', stockBefore: 40, stockAfter: 20 },
                { territory: 'BRU', stockBefore: 0, stockAfter: 0 },
              ],
            },
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )

    const summaries = Array.from(
      container.querySelectorAll('[data-summary-card] summary'),
    ).map((summary) => summary.textContent)
    expect(summaries.some((summary) => summary?.startsWith('Economy:'))).toBe(true)
    expect(container.querySelector('[data-summary-card]')).not.toHaveAttribute('open')
    // The kept stock is listed in the winter block of its house, not in the economy.
    const conservation = container.querySelector('[data-winter-group="conservation"]')
    expect(conservation).toHaveTextContent('Rosemont (ROS): 40 → 20 R')
    expect(
      container.querySelector('[data-report-category="economy"]'),
    ).not.toHaveTextContent('Rosemont (ROS): 40 → 20 R')
    expect(container).not.toHaveTextContent('0 → 0')
  })

  describe('winter houses', () => {
    const houses: StateData['players'] = [
      { id: 'P1', name: 'One', color: '#a84632' },
      { id: 'P2', name: 'Two', color: '#2f5d8a' },
    ]
    const winterReport = {
      ...report,
      winter: {
        investments: [
          {
            kind: 'build',
            player: 'P1',
            outcome: 'success',
            cost: 3,
            territory: 'ROS',
            type: 'mill',
          },
          {
            kind: 'fief_assigned',
            player: 'P2',
            outcome: 'success',
            cost: 0,
            territory: 'ROS',
            nobleCode: 'ROB',
          },
          {
            kind: 'marriage_refused',
            player: 'P2',
            outcome: 'failure',
            cost: 0,
            nobleCode: 'JEA',
          },
        ],
        stocks: [{ territory: 'ROS', owner: 'P2', stockBefore: 40, stockAfter: 20 }],
        cards: [],
        rumors: [],
      },
    } as TurnReport

    function renderWinter(viewerId: string, value: TurnReport = winterReport) {
      return render(
        <LanguageProvider initialLanguage="en">
          <ReportPanel report={value} map={map} players={houses} viewerId={viewerId} />
        </LanguageProvider>,
      )
    }

    it("gives each house a block, the viewer's first and open, the others folded", () => {
      renderWinter('P2')
      const blocks = Array.from(document.querySelectorAll('[data-winter-house]'))
      expect(blocks.map((block) => block.getAttribute('data-winter-house'))).toEqual([
        'P2',
        'P1',
      ])
      expect(blocks[0]).toHaveAttribute('open')
      expect(blocks[1]).not.toHaveAttribute('open')
      expect(blocks[0].querySelector('summary')).toHaveTextContent(
        '2 orders · 1 failed · stocks halved: 1',
      )
      expect(blocks[1].querySelector('summary')).toHaveTextContent('1 order')
    })

    it('ranges the orders of a house by nature and keeps its kept stocks there', () => {
      renderWinter('P2')
      const house = document.querySelector('[data-winter-house="P2"]') as HTMLElement
      const groups = Array.from(house.querySelectorAll('[data-winter-group]')).map(
        (group) => group.getAttribute('data-winter-group'),
      )
      expect(groups).toEqual(['titles', 'court', 'conservation'])
      expect(house.querySelector('[data-winter-group="conservation"]')).toHaveTextContent(
        'Rosemont (ROS): 40 → 20 R',
      )
    })

    it("describes each order in the viewer's language", () => {
      renderWinter('P2')
      const house = document.querySelector('[data-winter-house="P2"]') as HTMLElement
      expect(house).toHaveTextContent('Gives the fief of Rosemont (ROS) to ROB.')
      expect(house).toHaveTextContent('Marriage proposed for')
    })

    it('credits a transfer to the house that receives it, not to the sender', () => {
      // P1 sends 3 R to P2 (a cost of P1): 5 R before, 2 R left, 1 R kept;
      // P2 has 0 R before, receives 3 R, keeps 2 R. The report holds nothing
      // but the order and the stocks, as every report stored so far.
      renderWinter('P1', {
        ...winterReport,
        winter: {
          ...winterReport.winter,
          investments: [
            {
              kind: 'transfer',
              player: 'P1',
              outcome: 'success',
              cost: 3,
              source: 'ROS',
              target: 'BRU',
              amount: 3,
            },
            {
              kind: 'recruit',
              player: 'P2',
              outcome: 'success',
              cost: 0,
              territory: 'BRU',
            },
          ],
          stocks: [
            { territory: 'ROS', owner: 'P1', stockBefore: 5, stockAfter: 1 },
            { territory: 'BRU', owner: 'P2', stockBefore: 0, stockAfter: 2 },
          ],
        },
      } as TurnReport)
      const sender = document.querySelector('[data-winter-house="P1"]') as HTMLElement
      const receiver = document.querySelector('[data-winter-house="P2"]') as HTMLElement
      expect(sender).toHaveTextContent('Stocks 5 R − costs 3 R = 2 R → kept 1 R')
      expect(receiver).toHaveTextContent(
        'Stocks 0 R − costs 0 R + received 3 R = 3 R → kept 2 R',
      )
    })

    it('ignores a transfer that failed', () => {
      renderWinter('P1', {
        ...winterReport,
        winter: {
          ...winterReport.winter,
          investments: [
            {
              kind: 'transfer',
              player: 'P1',
              outcome: 'failure',
              cost: 0,
              source: 'ROS',
              target: 'BRU',
              amount: 3,
              reason: 'insufficient_resources',
            },
          ],
          stocks: [
            { territory: 'ROS', owner: 'P1', stockBefore: 4, stockAfter: 2 },
            { territory: 'BRU', owner: 'P2', stockBefore: 2, stockAfter: 1 },
          ],
        },
      } as TurnReport)
      const receiver = document.querySelector('[data-winter-house="P2"]') as HTMLElement
      expect(receiver).toHaveTextContent('Stocks 2 R − costs 0 R = 2 R → kept 1 R')
      expect(receiver).not.toHaveTextContent('received')
    })

    it('does not guess the infrastructure of a build stored without its type', () => {
      renderWinter('P1', {
        ...winterReport,
        winter: {
          ...winterReport.winter,
          investments: [
            {
              kind: 'build',
              player: 'P1',
              outcome: 'success',
              cost: 3,
              territory: 'ROS',
            },
          ],
        },
      } as TurnReport)
      const house = document.querySelector('[data-winter-house="P1"]') as HTMLElement
      expect(house).not.toHaveTextContent('Builds a')
      expect(house).toHaveTextContent('C M ROS')
    })

    it('sums the cost of a house and balances its kept stocks', () => {
      renderWinter('P1', {
        ...winterReport,
        winter: {
          ...winterReport.winter,
          investments: [
            {
              kind: 'build',
              player: 'P1',
              outcome: 'success',
              cost: 3,
              territory: 'ROS',
              type: 'mill',
            },
            {
              kind: 'fief_founded',
              player: 'P1',
              outcome: 'success',
              cost: 6,
              territory: 'ROS',
              nobleCode: 'ROB',
              territories: ['ROS'],
            },
          ],
          stocks: [
            { territory: 'ROS', owner: 'P1', stockBefore: 40, stockAfter: 16 },
            { territory: 'BRU', owner: 'P1', stockBefore: 1, stockAfter: 1 },
          ],
        },
      } as TurnReport)
      const house = document.querySelector('[data-winter-house="P1"]') as HTMLElement
      expect(house.querySelector('summary')).toHaveTextContent('cost: 9 R')
      // 41 R of stocks − 9 R of costs = 32 R, of which 17 R are kept.
      expect(house).toHaveTextContent('Stocks 41 R − costs 9 R = 32 R → kept 17 R')
      // The stock left as it was is not listed.
      expect(house).not.toHaveTextContent('Bruyères (BRU): 1 → 1')
    })

    it('puts rumors and public events before the winter orders', () => {
      renderWinter('P1', {
        ...winterReport,
        marriages: [
          {
            outcome: 'success',
            noble: 'n1',
            nobleCode: 'ROB',
            nobleName: 'Robert',
            owner: 'P1',
            spouse: 'n2',
            spouseCode: 'JEA',
            spouseName: 'Jean',
            spouseOwner: 'P2',
          },
        ],
      } as TurnReport)
      const rumors = document.querySelector('[data-report-rumors]') as HTMLElement
      const events = document.querySelector(
        '[data-report-category="events"]',
      ) as HTMLElement
      const winter = document.querySelector(
        '[data-report-category="winter"]',
      ) as HTMLElement
      const before = (a: HTMLElement, b: HTMLElement) =>
        Boolean(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING)
      expect(before(rumors, events)).toBe(true)
      expect(before(events, winter)).toBe(true)
    })

    it('keeps the events no house ordered in an open realm block, last', () => {
      renderWinter('P1', {
        ...winterReport,
        winter: {
          ...winterReport.winter,
          investments: [
            ...winterReport.winter!.investments,
            {
              kind: 'prosperity_founded',
              player: '',
              outcome: 'success',
              cost: 0,
              source: 'ROS',
              target: 'BRU',
            },
          ],
        },
      } as TurnReport)
      const blocks = Array.from(document.querySelectorAll('[data-winter-house]'))
      expect(blocks.map((block) => block.getAttribute('data-winter-house'))).toEqual([
        'P1',
        'P2',
        '',
      ])
      expect(blocks[2]).toHaveAttribute('open')
      expect(blocks[2].querySelector('summary')).toHaveTextContent('Realm')
    })

    it('reads a report stored before stocks had an owner', () => {
      renderWinter('P1', {
        ...winterReport,
        winter: {
          ...winterReport.winter,
          stocks: [{ territory: 'ROS', stockBefore: 40, stockAfter: 20 }],
        },
      } as TurnReport)
      expect(
        document.querySelector(
          '[data-winter-house="NEUTRAL"] [data-winter-group="conservation"]',
        ),
      ).toHaveTextContent('Rosemont (ROS): 40 → 20 R')
    })
  })

  it('shows the source of every move, from its leg or else its order, and house names only', () => {
    const moving: TurnReport = {
      ...report,
      movements: [
        {
          visibility: 'exact',
          kind: 'move',
          army: 'A3',
          owner: 'P1',
          legs: [{ from: 'ROS', to: 'CHA' }],
        },
        {
          visibility: 'exact',
          kind: 'move',
          army: 'A1',
          owner: 'P2',
          legs: [{ to: 'BRU' }],
        },
      ],
      orders: [
        {
          visibility: 'known',
          army: 'A1',
          owner: 'P2',
          type: 'attack',
          source: 'ROS',
          targets: ['BRU'],
          outcome: 'success',
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={moving} map={map} players={players} viewerId="P1" />
      </LanguageProvider>,
    )
    const group = document.querySelector('[data-movement-group="move"]') as HTMLElement
    expect(group).toHaveTextContent('Army of One moves to Chavaux (CHA)')
    expect(group).toHaveTextContent('Army of Two moves to Bruyères (BRU)')
    expect(group.textContent?.match(/from Rosemont \(ROS\)/g)).toHaveLength(2)
    expect(group.textContent).not.toMatch(/\bP[0-9]\b/)
  })

  it('groups armies into conquests, moves and failures, and ends on the houses', () => {
    const moving: TurnReport = {
      ...report,
      rumors: [{ key: 'rumor.famine.1' }],
      movements: [
        {
          visibility: 'exact',
          kind: 'victory',
          army: 'A1',
          owner: 'P1',
          legs: [{ from: 'ROS', to: 'BRU' }],
          combat: 'BRU',
        },
        {
          visibility: 'exact',
          kind: 'move',
          army: 'A3',
          owner: 'P1',
          legs: [{ from: 'ROS', to: 'CHA' }],
        },
        {
          visibility: 'exact',
          kind: 'failure',
          army: 'A4',
          owner: 'P1',
          legs: [{ from: 'BRU', to: 'ROS' }],
          reason: 'dislodged',
        },
      ],
      receptions: [
        { player: 'P1', noble: 'JEA', nobleName: 'Jean de Rosemont', received: true },
        { player: 'P2', noble: 'ROB', nobleName: 'Robert de Rosemont', received: false },
      ],
      combats: [
        {
          visibility: 'exact',
          territory: 'BRU',
          contenders: [
            { army: 'A1', owner: 'P1', force: 3, defender: false },
            { army: 'A2', owner: 'P2', force: 2, defender: true },
          ],
          winner: 'A1',
          reason: 'attack_wins',
        },
        {
          visibility: 'exact',
          territory: 'CHA',
          contenders: [{ army: 'A3', owner: 'P1', force: 1, defender: false }],
          winner: 'A3',
          reason: 'attack_wins',
        },
      ],
      orders: [
        {
          visibility: 'known',
          army: 'A1',
          owner: 'P1',
          type: 'attack',
          source: 'ROS',
          targets: ['BRU'],
          outcome: 'success',
        },
        {
          visibility: 'known',
          army: 'A3',
          owner: 'P1',
          type: 'attack',
          source: 'ROS',
          targets: ['CHA'],
          outcome: 'success',
        },
        {
          visibility: 'known',
          army: 'A4',
          owner: 'P1',
          type: 'maneuver',
          source: 'BRU',
          targets: ['ROS'],
          outcome: 'failure',
          reason: 'dislodged',
        },
        {
          visibility: 'known',
          army: 'A2',
          owner: 'P2',
          type: 'pillage',
          source: 'BRU',
          outcome: 'failure',
        },
        { visibility: 'hidden', outcome: 'success' },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={moving} map={map} players={players} viewerId="P1" />
      </LanguageProvider>,
    )

    const kinds = Array.from(document.querySelectorAll('[data-movement-group]')).map(
      (group) => group.getAttribute('data-movement-group'),
    )
    expect(kinds).toEqual(['victory', 'move', 'failure'])
    const group = (kind: string) =>
      document.querySelector(`[data-movement-group="${kind}"]`) as HTMLElement
    expect(group('victory')).toHaveTextContent('Army of One takes Bruyères (BRU)')
    expect(group('move')).toHaveTextContent('Army of One moves to Chavaux (CHA)')
    expect(group('failure')).toHaveTextContent(
      'Army of One fails to reach Rosemont (ROS)',
    )
    // An unopposed move is not a fight: only the conquest unfolds.
    expect(
      within(group('move')).queryByRole('button', { name: /combat details/ }),
    ).toBeNull()
    expect(
      within(group('victory')).getByRole('button', { name: /combat details/ }),
    ).toBeInTheDocument()

    // The closing blocks: receptions of every house, then the orders the server
    // lets the viewer read (here a known order of P2, as a hostage held by P1
    // would give), under the house that gave them; hidden ones are not listed.
    const houses = document.querySelector(
      '[data-report-category="houses"]',
    ) as HTMLElement
    expect(houses).toHaveTextContent('Jean de Rosemont (JEA)')
    expect(houses).toHaveTextContent('Robert de Rosemont (ROB)')
    expect(houses).toHaveTextContent('The army at Rosemont (ROS) attacks Bruyères (BRU).')
    expect(houses).toHaveTextContent(
      'The army at Bruyères (BRU) sends troops to Rosemont (ROS).',
    )
    expect(houses).toHaveTextContent('The army at Bruyères (BRU) pillages the territory.')
    const last = Array.from(document.querySelectorAll('[data-report-category]')).at(-1)
    expect(last).toBe(houses)
    const rumors = document.querySelector('[data-report-rumors]') as HTMLElement
    const movementsSection = document.querySelector(
      '[data-report-category="movements"]',
    ) as HTMLElement
    expect(
      rumors.compareDocumentPosition(movementsSection) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
  })

  it('draws a support toward the destination it backs', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={report} map={map} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const orders = document.querySelector(
      '[data-report-category="houses"]',
    ) as HTMLElement
    fireEvent.click(within(orders).getAllByRole('button', { name: 'Show' })[0])
    expect(links.showEvent).toHaveBeenCalledWith({
      territories: ['ROS', 'BRU', 'CHA'],
      // ROS supports BRU into CHA: no arrow from ROS onto its ally.
      arrows: [
        ['BRU', 'CHA'],
        ['ROS', 'CHA'],
      ],
    })
  })

  it('lights every territory of an event card while it is hovered or focused', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={report} map={map} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const orders = document.querySelector(
      '[data-report-category="houses"]',
    ) as HTMLElement
    const card = within(orders)
      .getAllByRole('button', { name: 'Show' })[0]
      .closest('[data-event-card]') as HTMLElement
    links.highlight.mockClear()
    fireEvent.mouseOver(card)
    expect(links.highlight).toHaveBeenLastCalledWith({
      territories: ['ROS', 'BRU', 'CHA'],
      arrows: [
        ['BRU', 'CHA'],
        ['ROS', 'CHA'],
      ],
    })
    fireEvent.mouseLeave(card)
    expect(links.highlight).toHaveBeenLastCalledWith(null)
    fireEvent.focus(within(card).getByRole('button', { name: 'Show' }))
    expect(links.highlight).toHaveBeenLastCalledWith({
      territories: ['ROS', 'BRU', 'CHA'],
      arrows: [
        ['BRU', 'CHA'],
        ['ROS', 'CHA'],
      ],
    })
  })

  it('lights the whole region of a regional effect and the supply line of a famine', () => {
    const regional: MapData = {
      ...map,
      regions: [{ id: 'R1', seed: 'ROS', territories: ['ROS', 'BRU', 'CHA'] }],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={report} map={regional} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const events = document.querySelector(
      '[data-report-category="events"]',
    ) as HTMLElement
    const plague = within(events).getAllByRole('button', { name: 'Show' })[0]
    links.highlight.mockClear()
    fireEvent.focus(plague)
    expect(links.highlight).toHaveBeenLastCalledWith(
      expect.objectContaining({
        territories: expect.arrayContaining(['ROS', 'BRU', 'CHA']),
      }),
    )

    const supplied = Array.from(
      document.querySelectorAll<HTMLElement>('[data-event-card]'),
    ).find((card) => card.textContent?.includes('source ROS')) as HTMLElement
    links.highlight.mockClear()
    fireEvent.mouseOver(supplied)
    expect(links.highlight).toHaveBeenLastCalledWith({
      territories: ['ROS', 'BRU'],
      arrows: [['ROS', 'BRU']],
    })
  })

  it('lights the attackers and supporters of a combat with arrows to the fight', () => {
    const fight: TurnReport = {
      ...report,
      movements: [
        {
          visibility: 'exact',
          kind: 'failure',
          army: 'A2',
          owner: 'P2',
          legs: [{ from: 'BRU', to: 'CHA' }],
          combat: 'CHA',
        },
      ],
      combats: [
        {
          territory: 'CHA',
          contenders: [
            { army: 'A2', owner: 'P2', force: 3, defender: false },
            { army: 'A3', owner: 'P3', force: 2, defender: true },
          ],
          supporters: ['A1'],
          cutSupporters: ['A4'],
          standoff: false,
        },
      ],
      orders: [
        {
          army: 'A1',
          type: 'support',
          source: 'ROS',
          targets: ['BRU', 'CHA'],
          outcome: 'success',
        },
        {
          army: 'A2',
          type: 'attack',
          source: 'BRU',
          targets: ['CHA'],
          outcome: 'success',
        },
        {
          army: 'A4',
          type: 'support',
          source: 'VAL',
          targets: ['CHA'],
          outcome: 'success',
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={fight} map={map} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const card = document.querySelector(
      '[data-report-category="movements"] [data-event-card]',
    ) as HTMLElement
    links.highlight.mockClear()
    fireEvent.mouseOver(card)
    expect(links.highlight).toHaveBeenLastCalledWith({
      territories: ['BRU', 'CHA', 'ROS', 'VAL'],
      arrows: [
        ['BRU', 'CHA'],
        ['ROS', 'CHA'],
        ['VAL', 'CHA'],
      ],
    })
  })

  it('unfolds a combat card into its forces, supports and result', () => {
    const fight: TurnReport = {
      ...report,
      movements: [
        {
          visibility: 'exact',
          kind: 'victory',
          army: 'A2',
          owner: 'P2',
          legs: [{ from: 'BRU', to: 'CHA' }],
          combat: 'CHA',
        },
      ],
      combats: [
        {
          territory: 'CHA',
          baseDefense: 1,
          defense: 2,
          castleBonus: 1,
          contenders: [
            { army: 'A2', owner: 'P2', force: 3, nobleBonus: 1, defender: false },
            { army: 'A3', owner: 'P3', force: 3, supported: 2, defender: true },
          ],
          supporters: ['A1'],
          cutSupporters: ['A4'],
          winner: 'A2',
          standoff: false,
        },
      ],
      orders: [
        {
          army: 'A1',
          owner: 'P1',
          type: 'support',
          source: 'ROS',
          targets: ['BRU', 'CHA'],
          outcome: 'success',
        },
        {
          army: 'A2',
          owner: 'P2',
          type: 'attack',
          source: 'BRU',
          targets: ['CHA'],
          outcome: 'success',
        },
        {
          army: 'A4',
          owner: 'P4',
          type: 'support',
          source: 'VAL',
          targets: ['CHA'],
          outcome: 'success',
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={fight} map={map} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const card = document.querySelector(
      '[data-report-category="movements"] [data-event-card]',
    ) as HTMLElement
    expect(card.querySelector('[data-event-more]')).toBeNull()
    const toggle = within(card).getByRole('button', { name: 'Show the combat details' })
    fireEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    const more = card.querySelector('[data-event-more]') as HTMLElement
    for (const heading of [
      'Attackers',
      'Defender',
      'Attack support',
      'Defense support',
      'Result',
    ]) {
      expect(within(more).getByRole('heading', { name: heading })).toBeInTheDocument()
    }
    expect(more).toHaveTextContent('Two')
    expect(more).toHaveTextContent('force 3 (+1 noble)')
    expect(more).toHaveTextContent('fortification +1')
    expect(more).toHaveTextContent('force 3 (1 own + 2 from supports)')
    expect(more).toHaveTextContent('· cut')

    // A click on the card's own text folds it back; its buttons act alone.
    fireEvent.click(card.querySelector('.font-medium') as HTMLElement)
    expect(card.querySelector('[data-event-more]')).toBeNull()
    fireEvent.click(within(card).getByRole('button', { name: 'Show' }))
    expect(card.querySelector('[data-event-more]')).toBeNull()
  })

  it('lists a cut support once, and a castle defending alone without an owner', () => {
    const fight: TurnReport = {
      ...report,
      movements: [
        {
          visibility: 'exact',
          kind: 'failure',
          army: 'A2',
          owner: 'P2',
          legs: [{ from: 'BRU', to: 'CHA' }],
          combat: 'CHA',
        },
      ],
      combats: [
        {
          territory: 'CHA',
          contenders: [
            { army: 'A2', owner: 'P2', force: 3, defender: false },
            // A castle defends alone: no army, no owner.
            { force: 2, defender: true },
          ],
          // A cut support still applies: the engine lists it in both lists.
          supporters: ['A4'],
          cutSupporters: ['A4'],
          standoff: false,
        },
      ],
      orders: [
        { type: 'pillage', source: 'ROS', outcome: 'success', visibility: 'hidden' },
        {
          army: 'A2',
          owner: 'P2',
          type: 'attack',
          source: 'BRU',
          targets: ['CHA'],
          outcome: 'success',
        },
        {
          army: 'A4',
          owner: 'P4',
          type: 'support',
          source: 'VAL',
          targets: ['CHA'],
          outcome: 'success',
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={fight} map={map} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const card = document.querySelector(
      '[data-report-category="movements"] [data-event-card]',
    ) as HTMLElement
    fireEvent.click(within(card).getByRole('button', { name: 'Show the combat details' }))
    const more = card.querySelector('[data-event-more]') as HTMLElement
    expect(within(more).getAllByText(/· cut/)).toHaveLength(1)
    const defender = within(more).getByRole('heading', { name: 'Defender' }).parentElement
    expect(defender).not.toHaveTextContent('Unknown player')
    expect(defender).toHaveTextContent('force 2')
    // The hidden order is not taken for the castle's.
    expect(defender).not.toHaveTextContent('ROS')

    // A click inside the unfolded detail does not fold the card.
    fireEvent.click(more)
    expect(card.querySelector('[data-event-more]')).not.toBeNull()
  })

  it('keeps a line about one territory to it, and lights a regional effect whole', () => {
    const value = { ...links, regionTerritories: () => ['ROS', 'BRU', 'CHA'] }
    const regional: MapData = {
      ...map,
      regions: [{ id: 'R1', seed: 'ROS', territories: ['ROS', 'BRU', 'CHA'] }],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={value}>
          <ReportPanel
            report={{
              ...report,
              seasonEffects: [
                {
                  kind: 'calamity_canceled',
                  cardKind: 'fair_weather',
                  region: 'ROS',
                  season: 'spring',
                },
                {
                  kind: 'famine_loss',
                  cardKind: 'famine',
                  region: 'ROS',
                  territory: 'BRU',
                  productionLost: 1,
                },
              ],
            }}
            map={regional}
            players={players}
          />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const events = document.querySelector(
      '[data-report-category="events"]',
    ) as HTMLElement
    const [regionCard, territoryCard] = Array.from(
      events.querySelectorAll<HTMLElement>('[data-event-card]'),
    )
    value.highlight.mockClear()
    fireEvent.focus(within(regionCard).getByRole('button', { name: 'Show' }))
    expect(value.highlight).toHaveBeenLastCalledWith(
      expect.objectContaining({ territories: ['ROS', 'BRU', 'CHA'] }),
    )
    fireEvent.focus(within(territoryCard).getByRole('button', { name: 'Show' }))
    expect(value.highlight).toHaveBeenLastCalledWith(
      expect.objectContaining({ territories: ['BRU', 'ROS'] }),
    )
  })

  it('lights the whole region named by a scheduled card', () => {
    const value = { ...links, regionTerritories: () => ['ROS', 'BRU', 'CHA'] }
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={value}>
          <ReportPanel
            report={{
              ...report,
              cards: [
                {
                  eventType: 'calamity_scheduled',
                  kind: 'bad_weather',
                  region: 'ROS',
                  season: 'spring',
                  outcome: 'success',
                },
              ],
            }}
            map={map}
            players={players}
          />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const cards = document.querySelector('[data-report-cards]') as HTMLElement
    value.highlight.mockClear()
    fireEvent.mouseEnter(within(cards).getByRole('button', { name: /Rosemont/ }))
    expect(value.highlight).toHaveBeenLastCalledWith(['ROS', 'BRU', 'CHA'])
  })

  it('leaves a name inside an event card to light its own territory', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <MapLinksProvider value={links}>
          <ReportPanel report={report} map={map} players={players} />
        </MapLinksProvider>
      </LanguageProvider>,
    )

    const card = Array.from(document.querySelectorAll('[data-event-card]')).find(
      (candidate) =>
        candidate.querySelector('[data-map-link]') &&
        candidate.querySelector('[data-show-event]'),
    ) as HTMLElement
    const name = card.querySelector('[data-map-link]') as HTMLElement
    links.highlight.mockClear()
    fireEvent.mouseOver(name)
    fireEvent.focus(name)
    const territory = name.getAttribute('data-map-link')
    expect(links.highlight.mock.calls.length).toBeGreaterThan(0)
    for (const [lit] of links.highlight.mock.calls)
      expect([lit].flat()).toEqual([territory])
    links.highlight.mockClear()
    fireEvent.mouseOver(card)
    expect(links.highlight).toHaveBeenCalledTimes(1)
  })

  it('sets the rumors apart, in italics', () => {
    const { container } = render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel
          report={{ ...report, rumors: [{ key: 'reports.rumors' }] }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )

    const box = container.querySelector('[data-report-rumors]')
    expect(box).toHaveTextContent('On dit au marché…')
    expect(box?.querySelector('ul')).toHaveClass('italic')
  })

  it('sets the economy in one block per house, viewer open, with regions framed', () => {
    const twoPlayers: StateData['players'] = [
      { id: 'P1', name: 'One', color: '#a84632' },
      { id: 'P2', name: 'Two', color: '#2a6f97' },
    ]
    const groupedMap: MapData = {
      ...map,
      regions: [{ id: 'R1', seed: 'ROS', territories: ['ROS', 'BRU', 'CHA'] }],
    }
    const grouped: TurnReport = {
      ...report,
      income: [
        {
          owner: 'P2',
          destination: 'ROS',
          territories: 2,
          villages: 0,
          base: 2,
          credited: 2,
        },
      ],
      mills: [
        { owner: 'P2', territory: 'BRU', level: 2, destination: 'ROS', production: 3 },
      ],
      production: [
        {
          territory: 'BRU',
          region: 'ROS',
          owner: 'P1',
          terrainRations: 1,
          baseProduction: 1,
          produced: 2,
        },
        {
          territory: 'ROS',
          region: 'ROS',
          owner: 'P2',
          terrainRations: 2,
          baseProduction: 4,
          produced: 6,
        },
      ],
      consumption: [
        {
          army: 'A9',
          owner: 'P1',
          territory: 'BRU',
          size: 1,
          demand: 1,
          receivedLocal: 1,
          receivedTransfer: 0,
          totalReceived: 1,
          missing: 0,
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={grouped}
          map={groupedMap}
          players={twoPlayers}
          viewerId="P2"
        />
      </LanguageProvider>,
    )
    const houses = Array.from(document.querySelectorAll('[data-report-house]'))
    expect(houses.map((node) => node.getAttribute('data-report-house'))).toEqual([
      'P2',
      'P1',
    ])
    expect(houses[0].querySelector('details')).toHaveAttribute('open')
    expect(houses[1].querySelector('details')).not.toHaveAttribute('open')
    // The mill is a bonus nested under the income paid to its destination.
    expect(within(houses[0] as HTMLElement).getByText('+3 R')).toBeInTheDocument()
    expect(houses[1].querySelector('[data-report-region="ROS"]')).not.toBeNull()
  })

  it('ranks fiefs by title, counts a mill bonus and tells a first deficit from a famine', () => {
    const economy: TurnReport = {
      ...report,
      players: report.players.map((entry) =>
        entry.id === 'P1' ? { ...entry, resourcesBefore: 10, resourcesAfter: 27 } : entry,
      ),
      income: [
        {
          owner: 'P1',
          destination: 'ROS',
          region: 'ROS',
          territories: 1,
          villages: 0,
          base: 1,
          credited: 1,
        },
        {
          owner: 'P1',
          destination: 'BRU',
          fief: 'BRU',
          title: 'barony',
          territories: 3,
          villages: 0,
          base: 3,
          credited: 3,
        },
        {
          owner: 'P1',
          destination: 'ROS',
          fief: 'ROS',
          title: 'duchy',
          territories: 6,
          villages: 2,
          villageIncome: [
            { territory: 'CHA', level: 3, amount: 3 },
            { territory: 'BRU', level: 2, amount: 2 },
          ],
          territoryAmount: 6,
          base: 11,
          credited: 11,
        },
      ],
      mills: [
        {
          owner: 'P1',
          territory: 'BRU',
          level: 2,
          fief: 'BRU',
          destination: 'BRU',
          production: 2,
          bonus: 2,
        },
      ],
      production: [],
      consumption: [
        {
          army: 'A1',
          owner: 'P1',
          territory: 'ROS',
          size: 2,
          demand: 3,
          receivedLocal: 1,
          receivedTransfer: 0,
          totalReceived: 1,
          missing: 2,
          famine: true,
          warned: true,
        },
        {
          army: 'A2',
          owner: 'P1',
          territory: 'BRU',
          size: 2,
          demand: 3,
          receivedLocal: 1,
          receivedTransfer: 2,
          totalReceived: 3,
          missing: 2,
          famine: true,
          troopsLost: 1,
        },
        {
          army: 'A3',
          owner: 'P1',
          territory: 'CHA',
          size: 1,
          demand: 1,
          receivedLocal: 1,
          receivedTransfer: 0,
          totalReceived: 1,
          missing: 0,
        },
      ],
    }
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel report={economy} map={map} players={players} viewerId="P1" />
      </LanguageProvider>,
    )

    const house = document.querySelector('[data-report-house="P1"]') as HTMLElement
    const titles = Array.from(
      house.querySelectorAll('li > div.bg-brass-300\\/25 > span:first-child'),
    ).map((node) => node.textContent)
    expect(titles[0]).toMatch(/Duchy/)
    expect(titles[1]).toMatch(/Barony/)
    expect(titles[2]).toMatch(/Outside fiefs/)
    expect(house).toHaveTextContent('village lvl 3')
    expect(house).toHaveTextContent('+6 R')
    // The barony's 3 R plus its mill's 2 + 2 R of fair weather.
    expect(house).toHaveTextContent('+7 R credited')
    expect(house).toHaveTextContent('+4 R')
    expect(house).toHaveTextContent('(demand 3 R)')
    // What the network really distributed, and the balance of the house.
    expect(house).toHaveTextContent('−2 R')
    expect(house).toHaveTextContent('Balance+17 R')
    expect(house).toHaveTextContent('Resources10 → 27 R')
    expect(house).toHaveTextContent('2 missing, famine looms')
    expect(house).toHaveTextContent('famine: 2 missing, 1 lost')
    const summary = document.querySelector('[data-summary-card] summary') as HTMLElement
    expect(summary).toHaveTextContent(
      'Economy: +17 R · 1 fed · 1 starving · 1 with losses',
    )
  })

  it("shows the tithe on the mill and on the collector's balance", () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            mills: [
              {
                territory: 'ROS',
                owner: 'P2',
                level: 3,
                destination: 'ROS',
                production: 0,
                tithed: 3,
              },
            ],
            tithes: [{ region: 'ROS', owner: 'P1', capital: 'ROS', amount: 3 }],
            production: [],
            consumption: [],
            income: [],
          }}
          map={null}
          players={[]}
        />
      </LanguageProvider>,
    )
    expect(screen.getByText('tithed: 3')).toBeInTheDocument()
    expect(screen.getByText(/Tithe on the mills of/)).toBeInTheDocument()
  })

  it('drops the army tally from the economy summary when no army is fed', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            mills: [],
            production: [],
            consumption: [],
            income: [
              {
                owner: 'P1',
                destination: 'ROS',
                territories: 1,
                villages: 0,
                base: 1,
                credited: 1,
              },
            ],
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const summary = document.querySelector('[data-summary-card] summary') as HTMLElement
    expect(summary.textContent?.trim()).toBe('Economy: +1 R')
  })

  it('keeps the mills of a lost income line on screen and in the balance', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            production: [],
            consumption: [],
            income: [
              {
                owner: 'P1',
                region: 'ROS',
                territories: 2,
                villages: 0,
                base: 2,
                credited: 2,
                lost: true,
              },
            ],
            mills: [
              {
                owner: 'P1',
                territory: 'BRU',
                level: 2,
                region: 'ROS',
                destination: 'BRU',
                production: 2,
              },
            ],
          }}
          map={map}
          players={players}
          viewerId="P1"
        />
      </LanguageProvider>,
    )
    const house = document.querySelector('[data-report-house="P1"]') as HTMLElement
    expect(house).toHaveTextContent('Bruyères')
    expect(house).toHaveTextContent('+2 R')
    expect(house).toHaveTextContent('Balance+2 R')
  })

  it('reads a report stored before income lines carried regions, villages and mill fiefs', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            production: [],
            consumption: [],
            income: [
              {
                owner: 'P1',
                destination: 'ROS',
                fief: 'ROS',
                title: 'barony',
                territories: 3,
                villages: 1,
                base: 6,
                credited: 6,
              },
              {
                owner: 'P1',
                destination: 'ROS',
                territories: 1,
                villages: 0,
                base: 1,
                credited: 1,
              },
            ],
            mills: [
              {
                owner: 'P1',
                territory: 'BRU',
                level: 2,
                destination: 'ROS',
                production: 2,
              },
            ],
          }}
          map={map}
          players={players}
          viewerId="P1"
        />
      </LanguageProvider>,
    )
    const house = document.querySelector('[data-report-house="P1"]') as HTMLElement
    // The mill goes to the line paid to its destination, the territories keep their share.
    expect(house).toHaveTextContent('3 territories · 1 villages+6 R')
    expect(house).toHaveTextContent('Bruyères')
    expect(house).toHaveTextContent('Outside fiefs')
    expect(house).not.toHaveTextContent('+0 R')
    expect(house).toHaveTextContent('Balance+9 R')
  })

  it('lists the orders set aside by the forced resolution as an error', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            discards: [
              {
                player: 'P1',
                scope: 'line',
                source: 'chain',
                noble: 'JEA',
                line: 2,
                code: 'bad_order',
                message: 'unknown order',
              },
              {
                player: 'P1',
                scope: 'draft',
                code: 'no_valid_line',
                message: 'none left',
              },
              {
                player: 'P1',
                scope: 'draft',
                code: 'chains_in_winter',
                message: 'no chains in winter',
              },
            ],
          }}
          map={map}
          players={players}
          viewerId="P1"
        />
      </LanguageProvider>,
    )
    const block = screen.getByRole('alert')
    expect(within(block).getByText('Orders set aside')).toBeInTheDocument()
    expect(
      within(block).getByText(withText(/Chain of .*JEA.*, line 2.*unknown order/)),
    ).toBeInTheDocument()
    // The sentence says it all for a sketch with no valid line left.
    expect(within(block).queryByText(withText(/none left/))).not.toBeInTheDocument()
    expect(
      within(block).getByText(
        withText(/Your whole sketch was not read.*no chains in winter/),
      ),
    ).toBeInTheDocument()
  })

  it('names the house of each discard for the observer', () => {
    render(
      <LanguageProvider initialLanguage="en">
        <ReportPanel
          report={{
            ...report,
            discards: [
              {
                player: 'P1',
                scope: 'line',
                source: 'chain',
                noble: 'JEA',
                line: 2,
                code: 'bad_order',
                message: 'unknown order',
              },
              {
                player: 'P1',
                scope: 'draft',
                code: 'chains_in_winter',
                message: 'no chains',
              },
            ],
          }}
          map={map}
          players={players}
        />
      </LanguageProvider>,
    )
    const block = screen.getByRole('alert')
    expect(block).not.toHaveTextContent('Your whole sketch')
    expect(block).toHaveTextContent(/The whole sketch of .* was not read/)
    expect(block).toHaveTextContent(/Chain of .*JEA.*, line 2.*unknown order/)
    expect(block.querySelectorAll('li')[0]).toHaveTextContent(players[0].name ?? '')
  })

  it('lists the houses without orders, neutrally, and tells the viewer', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel
          report={{ ...report, noOrders: ['P1'] }}
          map={map}
          players={players}
          viewerId="P1"
        />
      </LanguageProvider>,
    )
    const notice = document.querySelector('[data-report-no-orders]') as HTMLElement
    expect(notice).toHaveTextContent('Sans ordres ce tour')
    expect(notice).toHaveTextContent("Tu n'as scellé aucun ordre ce tour.")
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows no notice when every house sealed orders', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={{ ...report, noOrders: [] }} map={map} players={players} />
      </LanguageProvider>,
    )
    expect(document.querySelector('[data-report-no-orders]')).toBeNull()
  })

  it('shows no block without discards', () => {
    render(
      <LanguageProvider initialLanguage="fr">
        <ReportPanel report={{ ...report, discards: [] }} map={map} players={players} />
      </LanguageProvider>,
    )
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.queryByText('Ordres écartés')).not.toBeInTheDocument()
  })
})
