import { CardPictogram } from '@/components/CardPictogram'
import { StaticCard } from '@/components/HandFan'
import type { RulesSection } from '@/components/RulesPanel'
import {
  formatCardName,
  nobleCardHelp,
  nobleCardName,
  shortCode,
  specialCardHelp,
} from '@/lib/card-hand'
import { useLanguage } from '@/i18n/LanguageContext'
import type { Translate } from '@/i18n/messages'
import type { CardKind, NobleCard } from '@/types'

/** What a special card shows, in the hand and in the deck popover alike. */
export function specialCardFace(kind: CardKind, t: Translate) {
  return {
    family: 'special' as const,
    name: formatCardName(kind, t),
    code: shortCode(kind),
    icon: <CardPictogram kind={kind} />,
    help: specialCardHelp(kind, t),
  }
}

/** What a card of the noble deck shows, in the hand and in the deck popover alike. */
export function nobleCardFace(card: NobleCard, t: Translate) {
  return {
    family: card.kind === 'dignity' ? ('dignity' as const) : ('noble' as const),
    name: nobleCardName(card, t),
    code: card.code,
    icon: <CardPictogram kind={card.kind} />,
    help: nobleCardHelp(card, t),
  }
}

/**
 * A hand drawn as cards, without any control: special cards of one kind are
 * grouped with their copies.
 */
export function CardsOfHand({
  specialHand,
  nobleHand,
  onOpenRules,
}: {
  specialHand: CardKind[]
  nobleHand: NobleCard[]
  onOpenRules?: (section: RulesSection) => void
}) {
  const { t } = useLanguage()
  const copies = new Map<CardKind, number>()
  for (const kind of specialHand) copies.set(kind, (copies.get(kind) ?? 0) + 1)
  return (
    <ul className="flex flex-wrap gap-2.5">
      {[...copies].map(([kind, count]) => (
        <li key={kind}>
          <StaticCard
            card={{ key: kind, copies: count, ...specialCardFace(kind, t) }}
            onOpenRules={onOpenRules}
          />
        </li>
      ))}
      {nobleHand.map((card) => (
        <li key={card.id}>
          <StaticCard
            card={{ key: card.id, ...nobleCardFace(card, t) }}
            onOpenRules={onOpenRules}
          />
        </li>
      ))}
    </ul>
  )
}
