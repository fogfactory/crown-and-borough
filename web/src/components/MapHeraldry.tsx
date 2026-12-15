import { useId } from 'react'

import {
  BANNER_HEIGHT,
  BANNER_PATH,
  BANNER_WIDTH,
  CONTROL_SHIELD_SCALE,
  FIGURE_HEAD_TOP,
  SPEAR_TOP,
  SPEAR_WIDTH,
  SPEAR_X,
  armyFigures,
  greyArms,
  hashSeed,
  SHIELD_BOX,
  SHIELD_HEIGHT,
  SHIELD_PATH,
  SHIELD_WIDTH,
  chargeShape,
  crownShape,
  CROWN_MAX_HEIGHT,
  type CrownKind,
  type ResolvedArms,
} from '@/lib/heraldry'
import {
  BISHOPRIC_FALLBACK,
  CARDINAL_SCARLET,
  CROWN_FILL,
  DUNGEON_IRON,
  MAP_HALO,
  MAP_INK,
  MARKER_BRASS,
  NEUTRAL_ARMY_COLOR,
  POPE_ROBE,
  SHIELD_NUMBER,
  SOLDIER_FACE,
  SOLDIER_SHADOW,
  SOLDIER_STEEL,
  VESTMENT_TRIM,
} from '@/lib/map-palette'
import {
  MEUBLE_BOX,
  MEUBLE_MIN_SHIELD_WIDTH,
  MEUBLE_OUTLINE,
  MEUBLE_PATHS,
  meublePlacement,
} from '@/lib/meubles'
import type { NobleAttributes } from '@/lib/noble-attributes'
import type { Meuble, NobleStatus } from '@/types'

/** A courtesy crown is a bare `brass-700` outline. */
const COURTESY_OUTLINE = MARKER_BRASS

/** Stroke of the ink casing around shields, banners and crowns, in units. */
const CASING = 0.9

/** Id of a meuble glyph defined once in `HeraldryDefs`. */
function meubleDefId(kind: Meuble): string {
  return `arms-meuble-${kind}`
}

export function shieldSymbolId(owner: string): string {
  return `arms-shield-${owner}`
}

export function bannerSymbolId(owner: string): string {
  return `arms-banner-${owner}`
}

/** The shield of a territory occupied against its controller: greyed. */
export function greyShieldSymbolId(owner: string): string {
  return `arms-shield-grey-${owner}`
}

export function soldierSymbolId(owner: string): string {
  return `arms-soldier-${owner}`
}

const SHADOW_SYMBOL_ID = 'arms-soldier-shadow'

// Soldier figurine, 5 x 11 units, feet on the origin: surcoat in the arms of
// its owner, steel helmet, face, and a spear held in the right hand (left of
// the image, the figurine facing the viewer).
const SURCOAT = 'M-2.4 0 L-2.65 -6.1 H2.65 L2.4 0 Z'
const HELMET = 'M-2.05 -7.75 Q-2.05 -10.95 0 -10.95 Q2.05 -10.95 2.05 -7.75 Z'

/**
 * A field with its charge, clipped to `outline`, cased in ink. `furnished`
 * adds the meuble: only a shield wears it, and only when wide enough.
 */
export function ArmsField({
  arms,
  outline,
  clipId,
  box,
  casing = CASING,
  furnished = false,
  meubleDef,
}: {
  arms: ResolvedArms
  outline: string
  clipId: string
  box: [number, number, number, number]
  /** Stroke of the ink casing, in units. */
  casing?: number
  furnished?: boolean
  /**
   * Id of the meuble glyph already defined in the document (`HeraldryDefs`),
   * drawn with `<use>`; without it the glyph is defined once in this drawing.
   */
  meubleDef?: string
}) {
  const charge = arms.charge
  const shape = charge ? chargeShape(charge.kind, ...box) : null
  const meuble =
    furnished && arms.meuble && box[2] >= MEUBLE_MIN_SHIELD_WIDTH ? arms.meuble : null
  return (
    <>
      <clipPath id={clipId}>
        <path d={outline} />
      </clipPath>
      <path d={outline} fill={arms.field} />
      {charge && shape && (
        <g clipPath={`url(#${clipId})`} data-charge={charge.kind}>
          {charge.kind === 'bordure' ? (
            <path
              d={outline}
              fill="none"
              stroke={charge.metal}
              strokeWidth={shape.stroke! * 2}
            />
          ) : shape.stroke ? (
            <path
              d={shape.d}
              fill="none"
              stroke={charge.metal}
              strokeWidth={shape.stroke}
            />
          ) : (
            <path d={shape.d} fill={charge.metal} />
          )}
        </g>
      )}
      {meuble && (
        <>
          {!meubleDef && (
            <defs>
              <path id={`${clipId}-meuble`} d={MEUBLE_PATHS[meuble.kind]} />
            </defs>
          )}
          <use
            href={`#${meubleDef ?? `${clipId}-meuble`}`}
            transform={meublePlacement(...box)}
            fill={meuble.metal}
            stroke={meuble.outline ?? MAP_INK}
            strokeWidth={MEUBLE_BOX * MEUBLE_OUTLINE}
            strokeLinejoin="round"
            paintOrder="stroke"
            data-meuble={meuble.kind}
          />
        </>
      )}
      <path
        d={outline}
        fill="none"
        stroke={MAP_INK}
        strokeWidth={casing}
        strokeLinejoin="round"
      />
    </>
  )
}

/**
 * One shield per owner, drawn once and reused by every controlled territory
 * through `<use>`; the soldier and banner of an owner with an army, and the
 * greyed shield of an owner whose territory is occupied, only when needed.
 */
export function HeraldryDefs({
  armsByOwner,
  armyOwners,
  occupiedOwners,
}: {
  armsByOwner: Map<string, ResolvedArms>
  armyOwners: Set<string>
  occupiedOwners: Set<string>
}) {
  // Each meuble glyph once, for the shields (and grey shields) that bear it.
  const meubles = [
    ...new Set(
      [...armsByOwner.values()].flatMap((arms) =>
        arms.meuble ? [arms.meuble.kind] : [],
      ),
    ),
  ]
  return (
    <>
      {meubles.map((kind) => (
        <path key={kind} id={meubleDefId(kind)} d={MEUBLE_PATHS[kind]} />
      ))}
      {armyOwners.size > 0 && (
        <symbol id={SHADOW_SYMBOL_ID} overflow="visible">
          <g fill={SOLDIER_SHADOW}>
            <path d={SURCOAT} />
            <circle cy={-7.5} r={1.6} />
            <path d={HELMET} />
          </g>
        </symbol>
      )}
      {[...armsByOwner].map(([owner, arms]) => (
        <g key={owner}>
          <symbol id={shieldSymbolId(owner)} overflow="visible">
            <ArmsField
              arms={arms}
              outline={SHIELD_PATH}
              clipId={`${shieldSymbolId(owner)}-clip`}
              box={SHIELD_BOX}
              furnished
              meubleDef={arms.meuble && meubleDefId(arms.meuble.kind)}
            />
          </symbol>
          {occupiedOwners.has(owner) && (
            <symbol id={greyShieldSymbolId(owner)} overflow="visible">
              <ArmsField
                arms={greyArms(arms)}
                outline={SHIELD_PATH}
                clipId={`${greyShieldSymbolId(owner)}-clip`}
                box={SHIELD_BOX}
                furnished
                meubleDef={arms.meuble && meubleDefId(arms.meuble.kind)}
              />
            </symbol>
          )}
          {armyOwners.has(owner) && (
            <>
              <symbol id={soldierSymbolId(owner)} overflow="visible">
                <Soldier arms={arms} clipId={`${soldierSymbolId(owner)}-clip`} />
              </symbol>
              <symbol id={bannerSymbolId(owner)} overflow="visible">
                <ArmsField
                  arms={arms}
                  outline={BANNER_PATH}
                  clipId={`${bannerSymbolId(owner)}-clip`}
                  box={[0, 0, BANNER_WIDTH, BANNER_HEIGHT]}
                />
              </symbol>
            </>
          )}
        </g>
      ))}
    </>
  )
}

/**
 * A rank crown in brass cased with ink, resting on y = 0. A courtesy title
 * (4c) draws it as a bare brass outline.
 */
export function CrownGlyph({
  kind,
  outline,
}: {
  kind: CrownKind
  /** Courtesy title: the outline color, with no fill. */
  outline?: string
}) {
  const { solid, pearls } = crownShape(kind)
  const fill = outline ? 'none' : CROWN_FILL
  const stroke = outline ?? MAP_INK
  return (
    <g data-crown={kind} strokeLinejoin="round">
      <path d={solid} fill={fill} stroke={stroke} strokeWidth={0.5} />
      {pearls.map(([cx, cy, r]) => (
        <circle
          key={cx}
          cx={cx}
          cy={cy}
          r={r}
          fill={fill}
          stroke={stroke}
          strokeWidth={0.4}
        />
      ))}
    </g>
  )
}

/** One figurine of a pack, feet on the origin. */
export function Soldier({ arms, clipId }: { arms: ResolvedArms; clipId: string }) {
  return (
    <g>
      <line
        x1={SPEAR_X}
        y1={0.8}
        x2={SPEAR_X}
        y2={SPEAR_TOP}
        stroke={MAP_INK}
        strokeWidth={SPEAR_WIDTH}
        strokeLinecap="round"
      />
      <ArmsField
        arms={arms}
        outline={SURCOAT}
        clipId={clipId}
        box={[-2.65, -6.1, 5.3, 6.1]}
        casing={0.4}
      />
      <path
        d={`M-2.6 -5.4 L${SPEAR_X + 0.15} -3.8`}
        stroke={MAP_INK}
        strokeWidth={0.6}
        strokeLinecap="round"
      />
      <circle
        cx={SPEAR_X}
        cy={-3.8}
        r={0.75}
        fill={SOLDIER_FACE}
        stroke={MAP_INK}
        strokeWidth={0.3}
      />
      <circle cy={-7.5} r={1.6} fill={SOLDIER_FACE} stroke={MAP_INK} strokeWidth={0.35} />
      <path d={HELMET} fill={SOLDIER_STEEL} stroke={MAP_INK} strokeWidth={0.4} />
      <path d="M0 -7.75 V-6.6" stroke={MAP_INK} strokeWidth={0.4} />
    </g>
  )
}

/** Room between the standard-bearer's head and the banner above it, in units. */
export const BANNER_LIFT = 2

/**
 * Where the flag bearer of an army stands, at the foot of the flag, from the
 * point the pack's feet rest on (unscaled units).
 */
export function armyBearerFoot(
  size: number,
  seed: string,
  compact = false,
): [number, number] {
  const figures = armyFigures(size, hashSeed(seed))
  const bearer = compact ? { x: 0, y: 0 } : figures.soldiers[figures.bearer]
  return [bearer.x + SPEAR_X, bearer.y]
}

/**
 * An army: a pack of up to six upright figurines in the owner's arms, shifted
 * irregularly (a function of `seed`), grey shadows behind a big army, and a
 * numbered banner on the leftmost soldier's spear, which its pole continues:
 * the banner floats just above its bearer's head, in front of the pack.
 * `compact` keeps the standard-bearer alone (overview zoom). Feet on the
 * origin, centred on x = 0.
 */
export function ArmyGlyph({
  owner,
  size,
  seed,
  compact = false,
  hrefs,
}: {
  owner: string
  size: number
  /** Names the pack's disorder: the territory id. */
  seed: string
  compact?: boolean
  /** Symbols to draw, by default the owner's from `HeraldryDefs`. */
  hrefs?: { soldier: string; banner: string }
}) {
  const figures = armyFigures(size, hashSeed(seed))
  const soldiers = compact ? [{ x: 0, y: 0 }] : figures.soldiers
  const shadows = compact ? [] : figures.shadows
  const bearer = compact ? soldiers[0] : soldiers[figures.bearer]
  const poleX = bearer.x + SPEAR_X
  const flagTop = bearer.y + FIGURE_HEAD_TOP - BANNER_LIFT - BANNER_HEIGHT
  const ordered = [...soldiers].sort((first, second) => first.y - second.y)
  return (
    <g data-army-owner={owner} data-army-size={size}>
      {shadows.map((shadow) => (
        <use
          key={`${shadow.x}-${shadow.y}`}
          href={`#${SHADOW_SYMBOL_ID}`}
          x={shadow.x}
          y={shadow.y}
          opacity={0.4}
          data-army-shadow
        />
      ))}
      {ordered.map((soldier) => (
        <use
          key={`${soldier.x}-${soldier.y}`}
          href={hrefs?.soldier ?? `#${soldierSymbolId(owner)}`}
          x={soldier.x}
          y={soldier.y}
          data-army-soldier
        />
      ))}
      <line
        x1={poleX}
        y1={bearer.y + SPEAR_TOP}
        x2={poleX}
        y2={flagTop}
        stroke={MAP_INK}
        strokeWidth={SPEAR_WIDTH}
        strokeLinecap="round"
        data-army-pole
      />
      <use href={hrefs?.banner ?? `#${bannerSymbolId(owner)}`} x={poleX} y={flagTop} />
      <text
        x={poleX + BANNER_WIDTH * 0.4}
        y={flagTop + BANNER_HEIGHT / 2}
        fill={SHIELD_NUMBER}
        fontSize={6.5}
        fontWeight="700"
        textAnchor="middle"
        dominantBaseline="central"
        stroke={MAP_INK}
        strokeWidth={1.6}
        strokeLinejoin="round"
        paintOrder="stroke"
      >
        {size}
      </text>
    </g>
  )
}

/** Half the control shield's width and its height, in units. */
const CONTROL_HALF_WIDTH = (SHIELD_WIDTH * CONTROL_SHIELD_SCALE) / 2
const CONTROL_HEIGHT = SHIELD_HEIGHT * CONTROL_SHIELD_SCALE

/** From a label's left edge to the control shield's centre: half a shield and a gap. */
export const CONTROL_REACH = CONTROL_HALF_WIDTH + 3

/**
 * The shield of the controller, its point on the origin: greyed while an
 * army of another player occupies the territory, crowned on a fief capital,
 * and writing its fief's capital trigram under its point.
 */
export function ControlShield({
  owner,
  grey = false,
  crown,
  attachedTo,
  shieldHref,
}: {
  owner: string
  grey?: boolean
  crown?: CrownKind
  attachedTo?: string
  /** Shield symbol to draw, by default the owner's from `HeraldryDefs`. */
  shieldHref?: string
}) {
  const href =
    shieldHref ?? `#${grey ? greyShieldSymbolId(owner) : shieldSymbolId(owner)}`
  return (
    <g data-control-owner={owner} data-control-grey={grey ? '' : undefined}>
      <use
        href={href}
        transform={`translate(0 ${-CONTROL_HEIGHT / 2}) scale(${CONTROL_SHIELD_SCALE})`}
      />
      {crown && (
        <g transform={`translate(0 ${-CONTROL_HEIGHT - 0.4})`}>
          <CrownGlyph kind={crown} />
        </g>
      )}
      {attachedTo && (
        <text
          x={0}
          y={7}
          fill={MAP_INK}
          fontFamily="var(--font-display)"
          fontSize={6}
          fontWeight="700"
          letterSpacing={0.3}
          textAnchor="middle"
          stroke={MAP_HALO}
          strokeWidth={2}
          paintOrder="stroke"
          data-fief-attachment={attachedTo}
        >
          {attachedTo}
        </text>
      )}
    </g>
  )
}

// Noble pawn, 11 × 17 units centred on the origin: base, body and head.
const PAWN_BASE = 'M-5.5 5.6 H5.5 V7.3 Q5.5 8.5 4.3 8.5 H-4.3 Q-5.5 8.5 -5.5 7.3 Z'
const PAWN_BODY = 'M-4.1 5.6 L-2 -2.6 Q0 -3.6 2 -2.6 L4.1 5.6 Z'
const PAWN_HEAD = { cy: -5.6, r: 2.9 }
/** The bare pawn shape in a single flat fill, for badges. */
export function NoblePawnSilhouette({ fill }: { fill?: string }) {
  return (
    <g fill={fill} data-noble-silhouette="true">
      <path d={PAWN_BASE} />
      <path d={PAWN_BODY} />
      <circle cy={PAWN_HEAD.cy} r={PAWN_HEAD.r} />
    </g>
  )
}

// Noble pawn parts, in the pawn's own units.
const BODY_BOX: [number, number, number, number] = [-4.1, -3.6, 8.2, 9.2]
/** A vestment worn over a surcoat: it stops above the skirt. */
const SHORT_VESTMENT = 'M-3.8 1.9 L-2 -2.6 Q0 -3.6 2 -2.6 L3.8 1.9 Q0 3.3 -3.8 1.9 Z'
const ORPHREY_FULL = 'M-2.4 -2.6 L0 1.4 L2.4 -2.6 M0 1.4 V5.4'
const ORPHREY_SHORT = 'M-2.2 -2.6 L0 0 L2.2 -2.6 M0 0 V2.4'
const PAPAL_CROSS_FULL = 'M0 -3 V5.4 M-1.8 -0.4 H1.8'
const PAPAL_CROSS_SHORT = 'M0 -2.8 V2.6 M-1.4 -0.8 H1.4'
const HEM = 'M-3.6 4.6 H3.6'
const BELT = 'M-3.5 3.2 H3.5'
const MOZZETTA = 'M-5 2.6 L-3.7 -2.5 Q0 -4 3.7 -2.5 L5 2.6 Q0 4.2 -5 2.6 Z'
const MOZZETTA_TRIM = 'M-4.6 2.2 Q0 3.8 4.6 2.2 M0 -3.6 V3.4'
const CARDINAL_HAT =
  'M-7 -7.5 Q0 -10.3 7 -7.5 Q0 -5.9 -7 -7.5 Z M-2.9 -8.5 Q0 -12.6 2.9 -8.5 Z'
const TASSEL_X = [-6.6, 6.6]
const CARDINAL_CORDS = 'M-6.4 -7 Q-7.6 -4.5 -6.6 -2.2 M6.4 -7 Q7.6 -4.5 6.6 -2.2'
const MITRE = 'M-2.8 -7.7 Q-2.8 -11 0 -13.6 Q2.8 -11 2.8 -7.7 Q0 -6.8 -2.8 -7.7 Z'
const MITRE_TRIM = 'M-2.8 -8.3 Q0 -7.4 2.8 -8.3 M0 -12.4 V-8.1'
const TIARA = 'M-2.3 -7.9 Q-2.6 -12.4 0 -12.9 Q2.6 -12.4 2.3 -7.9 Z'
const TIARA_BAND_LOWER = 'M-2.4 -9.3 H2.4'
/** A fief-holding pope: the crown of its title rings the base of the tiara. */
const TIARA_CROWN_TRANSFORM = 'translate(0 -7.6) scale(0.5)'
const TIARA_BAND_UPPER = 'M-2.3 -10.9 H2.3'
// Held on the left: pawns side by side paint left to right, so a crosier on
// the right would hide under the next pawn.
const CROSIER = 'M-6.7 8.5 V-5.2 Q-6.7 -9.2 -9.1 -8.7 Q-10.7 -8.1 -9.7 -6.4'
const CROSIER_VEIL = 'M-6.7 -3.2 Q-9.6 -2.4 -8.8 2.6 L-7.8 1.4 L-6.7 3 Z'
const FERULA = 'M-6.7 8.5 V-9.6 M-8.4 -7.4 H-5 M-8 -9 H-5.4'
/** Cap inside a crown (crown units), raised above its circlet. */
const CROWN_CAP = 'M-4.6 -2 Q-4.4 -6.6 0 -6.8 Q4.4 -6.6 4.6 -2 Z'
const SCEPTRE = 'M6.8 8.5 V-3.6'
const SASH = 'M-3.4 -2.9 L3.8 4.3 L2.2 5.7 L-4.4 -1.6 Z'
const BALL_CHAIN = 'M4.2 7.2 Q6 8.6 7 8'

/** Headwear of a pawn, with the line a crown rests on and the top it reaches. */
type Headwear = 'none' | 'mitre' | 'galero' | 'tiara'
const HEADWEAR: Record<Headwear, { rest: number; top: number }> = {
  none: { rest: -7, top: -8.5 },
  mitre: { rest: -12.4, top: -13.6 },
  galero: { rest: -12.4, top: -12.6 },
  tiara: { rest: -12.6, top: -12.9 },
}
/** A crown on a pawn is drawn at this scale; the tallest (the king's) reaches this high. */
const PAWN_CROWN_SCALE = 0.62
const CROWN_HEIGHT = CROWN_MAX_HEIGHT * PAWN_CROWN_SCALE
/** Room between the top of a prisoner's headwear and the top of its niche. */
const NICHE_MARGIN = 2.8

/** Drawing area of a standalone pawn icon: crown or mitre, crosier, sceptre, ball and chain. */
export const NOBLE_PAWN_VIEWBOX = '-11 -20 23 29'

/** The dungeon niche: an arch behind the pawn, as tall as its headwear. */
function nichePath(top: number): string {
  return `M-6.4 9 V${top + 10.8} Q-6.4 ${top} 0 ${top} Q6.4 ${top} 6.4 ${top + 10.8} V9 Z`
}

/**
 * A noble's pawn in its owner's tincture, whatever its status. Its attire
 * follows its titles: a fief holder wears a surcoat in its owner's arms and
 * the crown of its highest title (a bare brass outline for a courtesy title;
 * the king adds a sceptre); a bishop a chasuble, a mitre and a crosier in
 * the tint of its bishopric; a cardinal a scarlet mozzetta and a tasselled
 * hat, with a crosier veiled in its house tincture; the pope a white robe, a
 * tiara and a ferula. A crown replaces the mitre or the hat, and rings the
 * pope's tiara. A hostage wears a sash in its captor's colors; a prisoner
 * stands in a dungeon niche with a ball and chain. An excommunicated noble's
 * base is ringed with ink dots.
 */
export function NoblePawn({
  color,
  attributes,
  status = 'free',
  arms,
  captorColor,
}: {
  color: string
  attributes?: NobleAttributes
  status?: NobleStatus
  /** Arms of the owner, for a fief holder's surcoat; the tincture by default. */
  arms?: ResolvedArms
  /** Tincture of the captor, for a hostage's sash. */
  captorColor?: string
}) {
  const clipId = `${useId().replace(/:/g, '')}-surcoat`
  const robe = attributes?.robe
  const realCrown = attributes?.crown
  const crown = realCrown ?? attributes?.courtesyCrown
  const surcoat = !!realCrown
  const bishop = !!attributes?.crosier && !robe
  // A crown takes the place of the mitre or the hat; the pope's tiara stays.
  const headwear: Headwear =
    robe === 'pope'
      ? 'tiara'
      : crown
        ? 'none'
        : robe
          ? 'galero'
          : bishop
            ? 'mitre'
            : 'none'
  const bishopric = attributes?.bishopricColor ?? BISHOPRIC_FALLBACK
  // The crown of a fief-holding pope rings the tiara instead.
  const crownDrawn = !!crown && !(robe === 'pope' && realCrown)
  const crownRest = HEADWEAR[headwear].rest
  // A crown that takes the place of a mitre or a hat keeps its color: a cap
  // in the bishopric's tint, or in cardinal scarlet, shows inside the crown.
  const capColor = crownDrawn
    ? robe === 'cardinal'
      ? CARDINAL_SCARLET
      : bishop
        ? bishopric
        : undefined
    : undefined
  const top = Math.min(HEADWEAR[headwear].top, crownDrawn ? crownRest - CROWN_HEIGHT : 0)
  const bodyFill = robe === 'pope' && !surcoat ? POPE_ROBE : color
  return (
    <g data-noble-pawn={status} strokeLinejoin="round" strokeLinecap="round">
      {status === 'dungeon' && (
        <path
          d={nichePath(top - NICHE_MARGIN)}
          fill={MAP_INK}
          fillOpacity={0.38}
          stroke={MAP_INK}
          strokeWidth={0.8}
          data-attribute="dungeon"
        />
      )}
      <g fill={MAP_HALO} stroke={MAP_HALO} strokeWidth={2.6}>
        <NoblePawnSilhouette />
      </g>
      {robe === 'pope' ? (
        <g data-attribute="ferula" fill="none">
          <path d={FERULA} stroke={MAP_INK} strokeWidth={2} />
          <path d={FERULA} stroke={CROWN_FILL} strokeWidth={1} />
        </g>
      ) : (
        attributes?.crosier && (
          <g data-attribute="crosier" fill="none">
            <path d={CROSIER} stroke={MAP_HALO} strokeWidth={3} />
            <path d={CROSIER} stroke={MAP_INK} strokeWidth={2} />
            <path d={CROSIER} stroke={CROWN_FILL} strokeWidth={1} />
            <path
              d={CROSIER_VEIL}
              fill={robe === 'cardinal' ? color : bishopric}
              stroke={MAP_INK}
              strokeWidth={0.5}
              data-attribute="crosier-veil"
            />
            <circle
              cx={-6.7}
              cy={-3.2}
              r={0.9}
              fill={CROWN_FILL}
              stroke={MAP_INK}
              strokeWidth={0.4}
            />
          </g>
        )
      )}
      {realCrown === 'king' && (
        <g data-attribute="sceptre" fill="none">
          <path d={SCEPTRE} stroke={MAP_INK} strokeWidth={2} />
          <path d={SCEPTRE} stroke={CROWN_FILL} strokeWidth={1} />
          <circle
            cx={6.8}
            cy={-5}
            r={1.5}
            fill={CROWN_FILL}
            stroke={MAP_INK}
            strokeWidth={0.5}
          />
        </g>
      )}
      <path
        d={PAWN_BASE}
        data-part="base"
        fill={color}
        stroke={MAP_INK}
        strokeWidth={attributes?.excommunicated ? 1.1 : 0.7}
        strokeDasharray={attributes?.excommunicated ? '0.1 1.5' : undefined}
        data-attribute={attributes?.excommunicated ? 'excommunicated' : undefined}
      />
      <path
        d={PAWN_BODY}
        data-part="body"
        fill={bodyFill}
        stroke={MAP_INK}
        strokeWidth={0.7}
        data-attribute={robe === 'pope' && !surcoat ? 'pope-robe' : undefined}
      />
      {surcoat && (
        <g data-attribute="surcoat">
          <ArmsField
            arms={arms ?? { field: color, charge: null }}
            outline={PAWN_BODY}
            clipId={clipId}
            box={BODY_BOX}
            casing={0.7}
          />
          <path d={BELT} stroke={CROWN_FILL} strokeWidth={0.7} fill="none" />
        </g>
      )}
      {bishop && (
        <g data-attribute="chasuble">
          <path
            d={surcoat ? SHORT_VESTMENT : PAWN_BODY}
            fill={bishopric}
            stroke={MAP_INK}
            strokeWidth={0.7}
          />
          <path
            d={surcoat ? ORPHREY_SHORT : ORPHREY_FULL}
            fill="none"
            stroke={color}
            strokeWidth={1.2}
          />
          {!surcoat && <path d={HEM} stroke={CROWN_FILL} strokeWidth={0.6} fill="none" />}
        </g>
      )}
      {robe === 'pope' && surcoat && (
        <g data-attribute="pope-robe">
          <path d={SHORT_VESTMENT} fill={POPE_ROBE} stroke={MAP_INK} strokeWidth={0.7} />
          <path d={PAPAL_CROSS_SHORT} stroke={CROWN_FILL} strokeWidth={0.7} fill="none" />
        </g>
      )}
      {robe === 'pope' && !surcoat && (
        <path d={PAPAL_CROSS_FULL} stroke={CROWN_FILL} strokeWidth={0.7} fill="none" />
      )}
      {robe === 'cardinal' && (
        <g data-attribute="cardinal-robe">
          <path d={MOZZETTA} fill={CARDINAL_SCARLET} stroke={MAP_INK} strokeWidth={0.7} />
          <path d={MOZZETTA_TRIM} fill="none" stroke={VESTMENT_TRIM} strokeWidth={0.7} />
        </g>
      )}
      {status === 'hostage' && (
        <path
          d={SASH}
          fill={captorColor ?? NEUTRAL_ARMY_COLOR}
          stroke={MAP_INK}
          strokeWidth={0.5}
          data-attribute="hostage-sash"
        />
      )}
      <circle
        cy={PAWN_HEAD.cy}
        r={PAWN_HEAD.r}
        fill={color}
        stroke={MAP_INK}
        strokeWidth={0.7}
      />
      {headwear === 'mitre' && (
        <g data-attribute="mitre">
          <path d={MITRE} fill={bishopric} stroke={MAP_INK} strokeWidth={0.6} />
          <path d={MITRE_TRIM} stroke={VESTMENT_TRIM} strokeWidth={0.8} fill="none" />
        </g>
      )}
      {headwear === 'galero' && (
        <g data-attribute="cardinal-hat">
          <path
            d={CARDINAL_CORDS}
            fill="none"
            stroke={CARDINAL_SCARLET}
            strokeWidth={0.8}
          />
          {TASSEL_X.map((x) => (
            <circle
              key={x}
              cx={x}
              cy={-1.6}
              r={1}
              fill={CARDINAL_SCARLET}
              stroke={MAP_INK}
              strokeWidth={0.4}
            />
          ))}
          <path
            d={CARDINAL_HAT}
            fill={CARDINAL_SCARLET}
            stroke={MAP_INK}
            strokeWidth={0.6}
          />
        </g>
      )}
      {headwear === 'tiara' && (
        <g data-attribute="tiara">
          <path d={TIARA} fill={POPE_ROBE} stroke={MAP_INK} strokeWidth={0.6} />
          <path
            d={realCrown ? TIARA_BAND_UPPER : `${TIARA_BAND_LOWER} ${TIARA_BAND_UPPER}`}
            stroke={CROWN_FILL}
            strokeWidth={0.7}
          />
          {realCrown && (
            <g transform={TIARA_CROWN_TRANSFORM} data-attribute="crown">
              <CrownGlyph kind={realCrown} />
            </g>
          )}
        </g>
      )}
      {crownDrawn && (
        <g
          transform={`translate(0 ${crownRest}) scale(${PAWN_CROWN_SCALE})`}
          data-attribute={attributes?.crown ? 'crown' : 'courtesy-crown'}
        >
          {capColor && (
            <path
              d={CROWN_CAP}
              fill={capColor}
              stroke={MAP_INK}
              strokeWidth={0.5}
              data-attribute="crown-cap"
            />
          )}
          <CrownGlyph
            kind={crown}
            outline={attributes?.crown ? undefined : COURTESY_OUTLINE}
          />
        </g>
      )}
      {status === 'dungeon' && (
        <g data-attribute="ball-and-chain">
          <path
            d={BALL_CHAIN}
            stroke={MAP_INK}
            strokeWidth={1.4}
            fill="none"
            strokeDasharray="1.1 0.8"
          />
          <circle
            cx={8}
            cy={7.8}
            r={2.1}
            fill={DUNGEON_IRON}
            stroke={MAP_INK}
            strokeWidth={0.6}
          />
        </g>
      )}
    </g>
  )
}
