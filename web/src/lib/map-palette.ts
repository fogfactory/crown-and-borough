/**
 * Raw colors for SVG drawings and inline styles (map, markers, lineage tree,
 * seal). UI chrome colors are Tailwind theme tokens in `src/index.css`;
 * this module is the only production file allowed to hold hex literals
 * (enforced by ESLint).
 */
import type { Metal, Season, Tincture } from '@/types'

// Terrain

/** Common paper of the engraved map, shared by every territory. */
export const MAP_PAPER_FILL = '#f1e6cb'

/** Shallow water of a lake: the paper of the map itself. */
export const LAKE_WATER = MAP_PAPER_FILL
/** Depth tints of a lake, from the shallows to the middle: ever darker, drifting towards blue-grey (never red). */
export const LAKE_DEPTHS = ['#e5e2cd', '#d3d9c9', '#bfcfc6'] as const
/** Contour lines of the inner rings of a lake. */
export const LAKE_LINE = '#556b70'

// Map canvas and shared ink/paper tones

export const MAP_BACKGROUND = '#e6d8bb'
/** Dark ink used for casings, labels and glyph fills. */
export const MAP_INK = '#30291f'
/** Light parchment used for marker foregrounds and strokes. */
export const MAP_PARCHMENT = '#fff8e7'
export const MAP_PAPER = '#fffaf0'
/** Halo around labels and icon casings. */
export const MAP_HALO = MAP_PAPER_FILL
/** Selection halo (`brass-400`) and stroke (`brass-700`). */
export const SELECTION_HALO = '#c9a24a'
export const SELECTION_STROKE = '#7d5a1c'
/** Fine inner rule of the bishopric frame (`brass-300`). */
export const FRAME_RULE = '#e2c47a'
export const MAP_BROWN_FILL = '#59401f'

// Players, owners and fallbacks

/** Player tinctures in seat order (the engine's `players[].color`). */
export const PLAYER_PALETTE = [
  '#b3322b',
  '#2b5c9e',
  '#3f7d3c',
  '#6e3f8f',
  '#2f2b27',
  '#c8651b',
  '#4fa3c7',
  '#8c2f5a',
]
/** Gules, the first seat's tincture: default and sample player color. */
export const PLAYER_RED = PLAYER_PALETTE[0]
/** Color of a player with no color set. */
export const DEFAULT_PLAYER_COLOR = '#b7a786'
/** Color of an owner missing from the player list. */
export const UNKNOWN_OWNER_COLOR = '#475569'
/** Rebel armies answer to no crown: an ashen shield with no charge. */
export const NEUTRAL_ARMY_COLOR = '#7d766a'
/** Heraldic metals of the player charges. */
export const METAL_COLORS = { or: '#d8ab35', argent: '#f1ede3' } as const
/** Crowns of titled nobles and fiefs (`brass-400`). */
export const CROWN_FILL = '#c9a24a'
/**
 * Cardinal's mozzetta, hat and tassels (a purplish scarlet, apart from the
 * red tincture of the first seat) and its gold trim.
 */
export const CARDINAL_SCARLET = '#a8183f'
export const VESTMENT_TRIM = '#e8c765'
/** Ball and chain at a prisoner's foot. */
export const DUNGEON_IRON = '#4a4e55'
/** Stand-in tint for a bishop whose bishopric is unknown. */
export const BISHOPRIC_FALLBACK = '#a9803a'
/** The pope's white robe on a noble's pawn. */
export const POPE_ROBE = '#f1ede3'
/** Number on an army banner. */
export const SHIELD_NUMBER = '#ffffff'
/** Soldier figurines: steel helmet, face and the grey shadows of a big army. */
export const SOLDIER_STEEL = '#8d8f93'
export const SOLDIER_FACE = '#e8d4b0'
export const SOLDIER_SHADOW = '#4a443a'

// Regions (bishoprics)

/** Earthy bishopric tints: ochre, slate, olive, brick, lavender, sage. */
export const HERALDIC_COLORS = [
  '#a9803a',
  '#5f7d8c',
  '#7b7d47',
  '#9a5f4b',
  '#7f7496',
  '#6b8a74',
] as const
/**
 * Each tint darkened to reach 4.5:1 on the map paper, for the name of the
 * bishopric's chef-lieu.
 */
export const HERALDIC_TEXT_COLORS = [
  '#80612c',
  '#516a77',
  '#67693c',
  '#8f5846',
  '#6b617e',
  '#536c5a',
] as const
/** Fill of a region with no assigned tint: `line-strong`, outside the tints. */
export const DEFAULT_REGION_COLOR = '#8f7d5c'

// Seasons

/** Veil laid over the whole map, announcing the season. */
export const SEASON_VEILS: Record<Season, { color: string; opacity: number }> = {
  spring: { color: '#9cc36b', opacity: 0.14 },
  summer: { color: '#e3b341', opacity: 0.14 },
  autumn: { color: '#c0703a', opacity: 0.17 },
  winter: { color: '#e3edf7', opacity: 0.42 },
}
/**
 * Veil of a calamity: ink (never a gameplay hue) at full strength at the
 * heart of the afflicted region, fading to nothing over `reach` map units
 * towards its boundary.
 */
export const CALAMITY_VEIL = { opacity: 0.3, reach: 45 }
export const SNOW_STROKE = '#f8fbff'
export const WINTER_ERROR_COLOR = '#c43b2a'
/** Supply line of an army that asks nothing of the grid: neutral, no house colour (`ink-500`). */
export const SUPPLY_NEUTRAL_COLOR = '#74644d'
/**
 * Red of the shortage text under an army that receives less than it demands
 * (X/Y). The only red a supply layer uses, an explicit exception to the rule
 * that colour only distinguishes the players.
 */
export const SUPPLY_SHORTAGE_RED = '#b3261e'
export const WINTER_WARNING_COLOR = '#e07a30'

// Markers

/** Outline color shared by every intention/order annotation on the map. */
export const INTENT_OUTLINE_COLOR = MAP_INK
/** Sheet of parchment of the order sheet's mark on the intentions overlay. */
export const INTENT_SHEET_PARCHMENT = '#f1e2b4'
/**
 * Opacity of a drafted (sketched or unsaved, not sealed) order's glyphs and
 * badges; sealed orders are drawn at full opacity.
 */
export const DRAFT_INTENTION_OPACITY = 0.6
export const FORTIFICATION_WALL_FILL = '#b8b8b4'
/** Neutral fill for infrastructure without a controlling player (`paper-50`). */
export const NEUTRAL_MARKER_FILL = '#fbf7ee'
/** Capital crown over a castle (`brass-700`). */
export const MARKER_BRASS = '#7d5a1c'

// Game icons

export const ICON_GOLD = '#e3b341'
export const ICON_GREEN = '#4e7d3b'

// Lineage tree

/** Brown outline of the head marriage bond, filled with brass gold (`ink-700` warmed). */
export const LINEAGE_HEAD_BROWN = '#4a3417'
/**
 * Ivy of the head marriage: a dark olive, yellower and darker than the green
 * player tincture (`#3f7d3c`), so that it never reads as a player colour.
 */
export const LINEAGE_IVY = '#4a5526'
/** Secondary marriage, claim stems and pending selection (`ink-700`). */
export const LINEAGE_SECONDARY = '#594b3c'
/** Ended marriage hatching (`ink-500`). */
export const LINEAGE_ENDED = '#74644d'
/** Parchment of the cartouches and the legend (`paper-50`). */
export const LINEAGE_PAPER = '#fbf7ee'
/** Cloth of the tapestry the tree is woven on (`paper-100`). */
export const LINEAGE_CLOTH = '#f3ead9'
/** Threads of the weave, barely darker than the cloth (`line-soft`). */
export const LINEAGE_WEAVE = '#d9cfba'
/** Woven band of the tapestry border and rolled ends of a noble's scroll (`paper-300`). */
export const LINEAGE_BAND = '#e6d8bb'
/** Outer rule of the border and outline of the cartouches (`ink-900`). */
export const LINEAGE_INK = MAP_INK
/** Head marriage, inner rule and corner ornaments (`brass-700` / `brass-400`). */
export const LINEAGE_BRASS = '#7d5a1c'
export const LINEAGE_BRASS_LIGHT = '#c9a24a'
/** Digit of a rank seal, outlined in ink on the house colour (near-white). */
export const LINEAGE_RANK_DIGIT = MAP_PAPER
/** Shaded face and inner curl of a roll (`paper-200`). */
export const LINEAGE_SCROLL_SHADE = '#efe7d8'

// Seal (emblem). The wax red is not an interface color.

export const SEAL_WAX_LIGHT = '#c8433a'
export const SEAL_WAX_DARK = '#6d1210'
export const SEAL_WAX_RIM = '#8f2420'
export const SEAL_WAX_SHADOW = '#4a0b0a'
export const SEAL_LETTER = '#f6e7d0'

/**
 * The catalogue colour and metal of every tincture (charte graphique,
 * "Teintures"), for the lobby's wish preview only: the game itself publishes
 * the colour and the metal of each house.
 */
export const TINCTURE_INFO: Record<Tincture, { color: string; metal: Metal }> = {
  gules: { color: '#b3322b', metal: 'argent' },
  azure: { color: '#2b5c9e', metal: 'or' },
  vert: { color: '#3f7d3c', metal: 'argent' },
  purpure: { color: '#6e3f8f', metal: 'or' },
  sable: { color: '#2f2b27', metal: 'or' },
  tenne: { color: '#c8651b', metal: 'argent' },
  celeste: { color: '#4fa3c7', metal: 'argent' },
  murrey: { color: '#8c2f5a', metal: 'or' },
  pers: { color: '#14285a', metal: 'or' },
  rose: { color: '#c24a86', metal: 'argent' },
  sanguine: { color: '#6e1a1a', metal: 'or' },
  turquoise: { color: '#0e5f66', metal: 'or' },
}

/** Wash of the supply footprint; the potential-range hatch uses the same opacity. */
export const SUPPLY_WASH_OPACITY = 0.14
/** Same period and stripe as the occupation bands, running the opposite way. */
export const SUPPLY_HATCH_PERIOD = 18
export const SUPPLY_HATCH_STRIPE = 8
/** Outline of the real footprint: halo under a house-coloured line. */
export const SUPPLY_OUTLINE_HALO_WIDTH = 5.2
export const SUPPLY_OUTLINE_WIDTH = 2.6
/** Dashed outline of the potential range. */
export const SUPPLY_POTENTIAL_OUTLINE_WIDTH = 1.8
export const SUPPLY_POTENTIAL_DASH = '5 4'
