import { GAME_ICON_GLYPHS, type GameIconGlyph } from '@/lib/game-icon-glyphs'
import { ICON_GOLD, ICON_GREEN, MAP_INK, MAP_PARCHMENT } from '@/lib/map-palette'

function glyph(name: string): GameIconGlyph {
  const found = GAME_ICON_GLYPHS[name]
  if (!found) {
    throw new Error(`unknown game icon glyph: ${name}`)
  }
  return found
}

/**
 * Map artwork for the calamity overlay, from game-icons.net
 * (CC BY 3.0, credited in lib/credits.ts). Glyphs are inline SVG paths so each
 * calamity can carry its own fill and outline.
 */
export interface CalamityIconStyle {
  glyph: GameIconGlyph
  count: number
  fill: string
  stroke?: string
  strokeWidth?: number
  opacity: number
}

/** Every calamity shares one look: parchment glyph, ink outline. */
const CALAMITY_ICON_LOOK = {
  fill: MAP_PARCHMENT,
  stroke: MAP_INK,
  strokeWidth: 14,
  opacity: 0.95,
}

export const CALAMITY_ICONS: Record<
  'plague' | 'bad_weather' | 'famine',
  CalamityIconStyle
> = {
  plague: { glyph: glyph('reaper-scythe'), count: 5, ...CALAMITY_ICON_LOOK },
  bad_weather: { glyph: glyph('raining'), count: 4, ...CALAMITY_ICON_LOOK },
  famine: { glyph: glyph('desert-skull'), count: 3, ...CALAMITY_ICON_LOOK },
}

/**
 * Map artwork for the card-order overlay, from game-icons.net
 * (CC BY 3.0, credited in lib/credits.ts).
 */
export interface CardIconStyle {
  glyph: GameIconGlyph
  className?: string
  fill: string
  stroke?: string
  strokeWidth?: number
  opacity: number
  /** Icon count per territory when the card scatters over a region. */
  count: number
}

export type CardIconKind = 'fair_weather' | 'abundant_harvest' | 'revolt'

export const CARD_ICONS: Record<CardIconKind, CardIconStyle> = {
  fair_weather: {
    glyph: glyph('sun'),
    fill: ICON_GOLD,
    stroke: MAP_PARCHMENT,
    strokeWidth: 16,
    opacity: 0.95,
    count: 3,
  },
  abundant_harvest: {
    glyph: glyph('wheat'),
    fill: ICON_GREEN,
    stroke: MAP_INK,
    strokeWidth: 16,
    opacity: 0.95,
    count: 3,
  },
  revolt: {
    glyph: glyph('uprising'),
    // The villager color comes from the player who drafted the card.
    fill: MAP_INK,
    stroke: MAP_INK,
    strokeWidth: 14,
    opacity: 0.95,
    count: 3,
  },
}

/** The calamity kind each bonus card cancels when played on a region. */
export const CANCELED_KIND_BY_CARD: Record<
  'fair_weather' | 'abundant_harvest',
  'bad_weather' | 'famine'
> = {
  fair_weather: 'bad_weather',
  abundant_harvest: 'famine',
}

export interface SpecialOrderPlacement {
  kind: CardIconKind
  /** Region seed for weather cards, territory for revolts. */
  target: string
}

const SPECIAL_KIND_CODES: Record<string, CardIconKind> = {
  BT: 'fair_weather',
  FW: 'fair_weather',
  RA: 'abundant_harvest',
  AH: 'abundant_harvest',
  RE: 'revolt',
  RV: 'revolt',
}

/**
 * Parses the deck-order draft lines (`P KIND TARGET`) into overlay icon
 * placements. Discards (`D C KIND`) and malformed lines are ignored: the
 * overlay only shows cards about to be played.
 */
export function parseSpecialOrderPlacements(lines: string): SpecialOrderPlacement[] {
  const placements: SpecialOrderPlacement[] = []
  for (const rawLine of lines.split('\n')) {
    // Like the server: the `#` comment the order helpers append is dropped,
    // and codes are case-insensitive.
    const fields = rawLine.split('#')[0].trim().toUpperCase().split(/\s+/)
    if (fields.length !== 3 || fields[0] !== 'P') {
      continue
    }
    const kind = SPECIAL_KIND_CODES[fields[1]]
    if (!kind) {
      continue
    }
    placements.push({ kind, target: fields[2] })
  }
  return placements
}
