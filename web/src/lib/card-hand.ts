import type { Translate, MessageKey } from '@/i18n/messages'
import type { RulesSection } from '@/components/RulesPanel'
import type { CardKind, NobleCard, RitualDignity } from '@/types'

const CARD_KIND_ORDER: CardKind[] = [
  'fair_weather',
  'abundant_harvest',
  'seigneurial_tax',
  'tunnel',
  'ambush',
  'slaughter',
  'reinforcement',
  'assassination',
  'justice',
  'plague',
  'bad_weather',
  'revolt',
  'famine',
]

/** Calamities: the kinds a ritual targets (`D S|E|A NNN CAL`). */
export const CALAMITY_KINDS: CardKind[] = ['plague', 'bad_weather', 'famine']

/** Letter of each ritual dignity in the order sheets (`D S`, `D E`, `D A`). */
export const RITUAL_LETTERS: Record<RitualDignity, string> = {
  witch: 'S',
  enchantress: 'E',
  astrologer: 'A',
}

/** Name of a card of the noble deck: the noble, the dignity, or a claim. */
export function nobleCardName(card: NobleCard, t: Translate): string {
  if (card.kind === 'claim') return t('hand.claimCard')
  if (card.kind === 'dignity')
    return t(`dignity.${card.dignity ?? 'bastard'}` as MessageKey)
  return card.name ?? card.code
}

/** Code of a card kind in the order sheets (`P BT TER`, `D C BT`). */
const SHORT_CODES: Record<CardKind, string> = {
  fair_weather: 'BT',
  abundant_harvest: 'RA',
  revolt: 'RE',
  plague: 'PE',
  bad_weather: 'MT',
  famine: 'FA',
  seigneurial_tax: 'TX',
  tunnel: 'SO',
  ambush: 'EM',
  slaughter: 'BO',
  reinforcement: 'RF',
  assassination: 'AS',
  justice: 'JU',
}

export function shortCode(kind: CardKind): string {
  return SHORT_CODES[kind]
}

const CARD_SHORT_KEYS: Record<CardKind, MessageKey> = {
  fair_weather: 'card.short.fair_weather',
  abundant_harvest: 'card.short.abundant_harvest',
  revolt: 'card.short.revolt',
  plague: 'card.short.plague',
  bad_weather: 'card.short.bad_weather',
  famine: 'card.short.famine',
  seigneurial_tax: 'card.short.seigneurial_tax',
  tunnel: 'card.short.tunnel',
  ambush: 'card.short.ambush',
  slaughter: 'card.short.slaughter',
  reinforcement: 'card.short.reinforcement',
  assassination: 'card.short.assassination',
  justice: 'card.short.justice',
}

const CARD_NAME_KEYS: Record<CardKind, MessageKey> = {
  fair_weather: 'card.fair_weather',
  abundant_harvest: 'card.abundant_harvest',
  revolt: 'card.revolt',
  plague: 'card.plague',
  bad_weather: 'card.bad_weather',
  famine: 'card.famine',
  seigneurial_tax: 'card.seigneurial_tax',
  tunnel: 'card.tunnel',
  ambush: 'card.ambush',
  slaughter: 'card.slaughter',
  reinforcement: 'card.reinforcement',
  assassination: 'card.assassination',
  justice: 'card.justice',
}

export function formatCardLabel(kind: CardKind, t: Translate): string {
  return `${t(CARD_NAME_KEYS[kind])} (${t(CARD_SHORT_KEYS[kind])})`
}

export function formatCardName(kind: CardKind, t: Translate): string {
  return t(CARD_NAME_KEYS[kind])
}

export function formatCardCode(kind: CardKind, t: Translate): string {
  return t(CARD_SHORT_KEYS[kind])
}

export function formatCardHand(hand: readonly CardKind[], t: Translate): string {
  if (hand.length === 0) return t('orders.deckEmpty')

  const counts = new Map<CardKind, number>()
  for (const kind of hand) counts.set(kind, (counts.get(kind) ?? 0) + 1)

  return CARD_KIND_ORDER.filter((kind) => counts.has(kind))
    .map((kind) => {
      const count = counts.get(kind) ?? 0
      return `${formatCardLabel(kind, t)}${count > 1 ? `x${count}` : ''}`
    })
    .join(', ')
}

const SPECIAL_CARD_HELP_KEYS: Record<CardKind, MessageKey> = {
  plague: 'cardHelp.plague',
  bad_weather: 'cardHelp.bad_weather',
  famine: 'cardHelp.famine',
  fair_weather: 'cardHelp.fair_weather',
  abundant_harvest: 'cardHelp.abundant_harvest',
  revolt: 'cardHelp.revolt',
  seigneurial_tax: 'cardHelp.seigneurial_tax',
  tunnel: 'cardHelp.tunnel',
  ambush: 'cardHelp.ambush',
  slaughter: 'cardHelp.slaughter',
  reinforcement: 'cardHelp.reinforcement',
  assassination: 'cardHelp.assassination',
  justice: 'cardHelp.justice',
}

/**
 * Tooltip text and rules section of a special card: a bonus card of the hand,
 * or any card of the deck contents (calamities included).
 */
export function specialCardHelp(kind: CardKind, t: Translate) {
  return {
    text: t(SPECIAL_CARD_HELP_KEYS[kind]),
    section: (CALAMITY_KINDS.includes(kind)
      ? 'calamities'
      : 'bonus-cards') as RulesSection,
  }
}

const NOBLE_CARD_HELP: Record<NobleCard['kind'], [MessageKey, RulesSection]> = {
  noble: ['hand.nobleHelp', 'noble-deck'],
  claim: ['hand.claimHelp', 'claims'],
  dignity: ['hand.dignityHelp', 'dignities'],
}

/** Tooltip text and rules section of a card of the noble deck. */
export function nobleCardHelp(card: NobleCard, t: Translate) {
  const [key, section] = NOBLE_CARD_HELP[card.kind]
  return { text: t(key, { name: nobleCardName(card, t) }), section }
}
