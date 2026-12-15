import { MEUBLES, type Meuble } from '@/types'

/**
 * Every game-icons.net icon drawn in the game, with its author. The icons are
 * licensed CC BY 3.0, which requires this attribution: the /credits page lists
 * this inventory. Using a new icon is one line here (and a test fails for a
 * meuble without one).
 */

export const GAME_ICONS_URL = 'https://game-icons.net'
export const CC_BY_URL = 'https://creativecommons.org/licenses/by/3.0/'

/** An author, with the slug game-icons.net uses in its URLs. */
export const CREDIT_AUTHORS = {
  lorc: { name: 'Lorc', slug: 'lorc' },
  delapouite: { name: 'Delapouite', slug: 'delapouite' },
  skoll: { name: 'Skoll', slug: 'skoll' },
  heavenlyDog: { name: 'HeavenlyDog', slug: 'heavenly-dog' },
} as const

export type CreditAuthor = keyof typeof CREDIT_AUTHORS

export interface IconCredit {
  /** Slug of the icon on game-icons.net. */
  slug: string
  /** Name of the icon on game-icons.net. */
  name: string
  author: CreditAuthor
}

/** A credit for an icon that has a small preview in the app. */
export type PreviewKey =
  | { kind: 'marker'; key: 'castle' | 'village' | 'mill' | 'supply_depot' | 'wall' }
  | { kind: 'glyph'; key: string }
  | { kind: 'meuble'; key: Meuble }

export interface UsedIconCredit extends IconCredit {
  /** Message key saying what the icon is used for (shown beside it). */
  use:
    | 'credits.use.castle'
    | 'credits.use.village'
    | 'credits.use.mill'
    | 'credits.use.supplyDepot'
    | 'credits.use.fortification'
    | 'credits.use.mountains'
    | 'credits.use.plague'
    | 'credits.use.badWeather'
    | 'credits.use.famine'
    | 'credits.use.fairWeather'
    | 'credits.use.abundantHarvest'
    | 'credits.use.revolt'
    | 'credits.use.meuble'
  preview: PreviewKey
}

/** Page of an icon on game-icons.net. */
export function iconUrl(credit: IconCredit): string {
  return `${GAME_ICONS_URL}/1x1/${CREDIT_AUTHORS[credit.author].slug}/${credit.slug}.html`
}

export const MARKER_CREDITS: UsedIconCredit[] = [
  {
    slug: 'castle',
    name: 'Castle',
    author: 'delapouite',
    use: 'credits.use.castle',
    preview: { kind: 'marker', key: 'castle' },
  },
  {
    slug: 'village',
    name: 'Village',
    author: 'delapouite',
    use: 'credits.use.village',
    preview: { kind: 'marker', key: 'village' },
  },
  {
    slug: 'windmill',
    name: 'Windmill',
    author: 'delapouite',
    use: 'credits.use.mill',
    preview: { kind: 'marker', key: 'mill' },
  },
  {
    slug: 'barn',
    name: 'Barn',
    author: 'delapouite',
    use: 'credits.use.supplyDepot',
    preview: { kind: 'marker', key: 'supply_depot' },
  },
  {
    slug: 'defensive-wall',
    name: 'Defensive Wall',
    author: 'heavenlyDog',
    use: 'credits.use.fortification',
    preview: { kind: 'marker', key: 'wall' },
  },
  {
    slug: 'peaks',
    name: 'Peaks',
    author: 'lorc',
    use: 'credits.use.mountains',
    preview: { kind: 'glyph', key: 'peaks' },
  },
]

export const CARD_CREDITS: UsedIconCredit[] = [
  {
    slug: 'reaper-scythe',
    name: 'Reaper Scythe',
    author: 'lorc',
    use: 'credits.use.plague',
    preview: { kind: 'glyph', key: 'reaper-scythe' },
  },
  {
    slug: 'raining',
    name: 'Raining',
    author: 'lorc',
    use: 'credits.use.badWeather',
    preview: { kind: 'glyph', key: 'raining' },
  },
  {
    slug: 'desert-skull',
    name: 'Desert Skull',
    author: 'lorc',
    use: 'credits.use.famine',
    preview: { kind: 'glyph', key: 'desert-skull' },
  },
  {
    slug: 'sun',
    name: 'Sun',
    author: 'lorc',
    use: 'credits.use.fairWeather',
    preview: { kind: 'glyph', key: 'sun' },
  },
  {
    slug: 'wheat',
    name: 'Wheat',
    author: 'lorc',
    use: 'credits.use.abundantHarvest',
    preview: { kind: 'glyph', key: 'wheat' },
  },
  {
    slug: 'uprising',
    name: 'Uprising',
    author: 'delapouite',
    use: 'credits.use.revolt',
    preview: { kind: 'glyph', key: 'uprising' },
  },
]

/** One credit per meuble: a new meuble does not compile without its icon. */
export const MEUBLE_CREDITS: Record<Meuble, IconCredit> = {
  eagle: { slug: 'eagle-emblem', name: 'Eagle Emblem', author: 'lorc' },
  hawk: { slug: 'hawk-emblem', name: 'Hawk Emblem', author: 'lorc' },
  steelwing: { slug: 'steelwing-emblem', name: 'Steelwing Emblem', author: 'lorc' },
  dove: { slug: 'peace-dove', name: 'Peace Dove', author: 'delapouite' },
  ermine: { slug: 'ermine', name: 'Ermine', author: 'delapouite' },
  bat: { slug: 'bat', name: 'Bat', author: 'skoll' },
  fleur_de_lis: { slug: 'fleur-de-lys', name: 'Fleur-de-Lys', author: 'delapouite' },
  bowen_knot: { slug: 'bowen-knot', name: 'Bowen Knot', author: 'delapouite' },
  triquetra: { slug: 'triquetra', name: 'Triquetra', author: 'delapouite' },
  gothic_cross: { slug: 'gothic-cross', name: 'Gothic Cross', author: 'lorc' },
  scales: { slug: 'scales', name: 'Scales', author: 'lorc' },
  horseshoe: { slug: 'horseshoe', name: 'Horseshoe', author: 'delapouite' },
  cornucopia: { slug: 'cornucopia', name: 'Cornucopia', author: 'delapouite' },
  barbed_sun: { slug: 'barbed-sun', name: 'Barbed Sun', author: 'lorc' },
  lion: { slug: 'lion', name: 'Lion', author: 'lorc' },
  dragon: { slug: 'dragon-head', name: 'Dragon Head', author: 'lorc' },
  stag: { slug: 'stag-head', name: 'Stag Head', author: 'lorc' },
  wolf: { slug: 'wolf-head', name: 'Wolf Head', author: 'lorc' },
  bear: { slug: 'bear-head', name: 'Bear Head', author: 'delapouite' },
  boar: { slug: 'boar-tusks', name: 'Boar Tusks', author: 'lorc' },
  unicorn: { slug: 'unicorn', name: 'Unicorn', author: 'delapouite' },
  tower: { slug: 'stone-tower', name: 'Stone Tower', author: 'lorc' },
}

/** The meuble credits, in the order of the catalogue. */
export const MEUBLE_USED_CREDITS: UsedIconCredit[] = MEUBLES.map((id) => ({
  ...MEUBLE_CREDITS[id],
  use: 'credits.use.meuble',
  preview: { kind: 'meuble', key: id },
}))
