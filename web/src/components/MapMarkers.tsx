import { useId, type SVGProps } from 'react'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey, Translate } from '@/i18n/messages'
import type { WinterIntention } from '@/lib/winter-overlay'
import { type GameIconGlyph as GameIconGlyphSpec } from '@/lib/game-icon-glyphs'
import { StruckBreadIcon } from '@/components/MapSupplyMarks'
import { NoblePawn } from '@/components/MapHeraldry'
import type { ResolvedArms } from '@/lib/heraldry'
import type { NobleAttributes } from '@/lib/noble-attributes'
import type { Infrastructure, Noble, Point } from '@/types'
import {
  FORTIFICATION_WALL_FILL,
  INTENT_OUTLINE_COLOR,
  MAP_HALO,
  MAP_INK,
  MAP_PARCHMENT,
  MARKER_BRASS,
  NEUTRAL_MARKER_FILL,
  SELECTION_HALO,
  SELECTION_STROKE,
} from '@/lib/map-palette'
import { isRuined, showsLevelBadge } from '@/lib/infrastructure'

// Map marker artwork from game-icons.net (CC BY 3.0; authors in lib/credits.ts,
// shown on the /credits page):
// https://game-icons.net/1x1/delapouite/castle.html
// https://game-icons.net/1x1/delapouite/village.html
// https://game-icons.net/1x1/delapouite/windmill.html
// https://game-icons.net/1x1/delapouite/barn.html
// Filled 512x512 silhouettes, scaled down to the marker footprint.
export const MARKER_GLYPHS: Record<Infrastructure['type'], string> = {
  castle:
    'M255.95 27.11L180.6 107.614l150.7 1.168-75.35-81.674h-.003zM25 109.895v68.01l19.412 25.99h71.06l19.528-26v-68h-14v15.995h-18v-15.994H89v15.995H71v-15.994H57v15.995H39v-15.994H25zm352 0v68l19.527 26h71.06L487 177.906v-68.01h-14v15.995h-18v-15.994h-14v15.995h-18v-15.994h-14v15.995h-18v-15.994h-14zm-176 15.877V260.89h110V126.63l-110-.857zm55 20.118c8 0 16 4 16 12v32h-32v-32c0-8 8-12 16-12zM41 221.897V484.89h78V221.897H41zm352 0V484.89h78V221.897h-78zM56 241.89c4 0 8 4 8 12v32H48v-32c0-8 4-12 8-12zm400 0c4 0 8 4 8 12v32h-16v-32c0-8 4-12 8-12zm-303 37v23h-16v183h87v-55c0-24 16-36 32-36s32 12 32 36v55h87v-183h-16v-23h-14v23h-18v-23h-14v23h-18v-23h-14v23h-18v-23h-14v23h-18v-23h-14v23h-18v-23h-14v23h-18v-23h-14v23h-18v-23h-14zm-49 43c4 0 8 4 8 12v32H96v-32c0-8 4-12 8-12zm72 0c8 0 16 4 16 12v32h-32v-32c0-8 8-12 16-12zm80 0c8 0 16 4 16 12v32h-32v-32c0-8 8-12 16-12zm80 0c8 0 16 4 16 12v32h-32v-32c0-8 8-12 16-12zm72 0c4 0 8 4 8 12v32h-16v-32c0-8 4-12 8-12zm-352 64c4 0 8 4 8 12v32H48v-32c0-8 4-12 8-12zm400 0c4 0 8 4 8 12v32h-16v-32c0-8 4-12 8-12z',
  village:
    'M109.902 35.87l-71.14 59.284h142.28l-71.14-59.285zm288 32l-71.14 59.284h142.28l-71.14-59.285zM228.73 84.403l-108.9 90.75h217.8l-108.9-90.75zm-173.828 28.75v62h36.81l73.19-60.992v-1.008h-110zm23 14h16v18h-16v-18zm265 18v10.963l23 19.166v-16.13h16v18h-13.756l.104.087 19.098 15.914h-44.446v14h78v-39h18v39h14v-62h-110zm-194.345 48v20.08l24.095-20.08h-24.095zm28.158 0l105.1 87.582 27.087-22.574v-65.008H176.715zm74.683 14h35.735v34h-35.735v-34zm-76.714 7.74L30.37 335.153H319l-144.314-120.26zm198.046 13.51l-76.857 64.047 32.043 26.704H481.63l-108.9-90.75zm-23.214 108.75l.103.086 19.095 15.914h-72.248v77.467h60.435v-63.466h50v63.467h46v-93.466H349.516zm-278.614 16V476.13h126v-76.976h50v76.977h31.565V353.155H70.902zm30 30h50v50h-50v-50z',
  mill: 'M161.188 22L102.25 41.656 230.063 169.47l.843-.845 2.406-2.406L161.188 22zm246.906 18L280.28 167.813l.814.812 2.406 2.406 144.25-72.124L408.094 40zM256 40.938l-53.97 26.968 45.657 91.344c2.727-.648 5.52-.97 8.313-.97 3.306 0 6.614.467 9.813 1.376l75.875-75.875L256 40.938zm-88 89.093V184h53.906c.006-.02-.005-.043 0-.063L168 130.03zm176 28.657L293.375 184H344v-25.313zm-88 15.5c-4.975 0-9.94 1.908-13.78 5.75-7.686 7.685-7.686 19.91 0 27.594 7.683 7.686 19.877 7.686 27.56 0 7.686-7.683 7.686-19.908 0-27.593-3.84-3.842-8.805-5.75-13.78-5.75zM199.312 201l-2.875 13.594 25.094-12.563c-.08-.345-.146-.682-.218-1.03h-22zm91.375 0c-.176.856-.353 1.72-.593 2.563l29.312 29.312-6.72-31.875H290.69zM228.5 216.47L84.25 288.562l19.656 58.937L231.72 219.687l-.814-.843-2.406-2.375zm53.438 1.56l-.844.814-2.375 2.406L350.81 365.5l58.938-19.656L281.937 218.03zm-35.75 9.814l-66.532 66.53L139.094 487H216v-63h80v63h76.906l-22.03-104.688-1.595.532-6.56 2.22-3.126-6.22-75.28-150.625c-5.956 1.416-12.227 1.302-18.127-.376z',
  supply_depot:
    'M256 23.38L89.844 89.845l-64.9 162.254 14.85 5.943c20.312-50.766 40.62-101.535 60.93-152.304l1.432-3.58L256 40.616l153.844 61.54 1.43 3.58 60.93 152.305 14.853-5.942-64.9-162.254C366.77 67.69 311.386 45.534 256 23.38zm0 36.624l-139.996 55.998L72.8 224h.2v263h78V329h-39v-18h297v176h30V224h.2c-14.402-36-28.802-72-43.204-107.998L256 60.004zM151 135h210v114H151V135zm23.563 18L199 201.873V153h-24.438zM313 153v48.873L337.438 153H313zm-144 29.127V231h24.438L169 182.127zm174 0L318.562 231H343v-48.873zm-98.73 18.69c-1.207-.02-2.31.02-3.288.128-2.823.31-10.76 3.708-16.86 7.3-2.796 1.645-5.23 3.22-7.122 4.484V231h78v-16.97c-4.193-1.675-10.334-4.02-17.578-6.368-11.206-3.63-24.71-6.71-33.152-6.846zM160 263h192v18H160v-18zm15.16 66L208 389.205 240.84 329h-65.68zm144 0L352 389.205 384.84 329h-65.68zM169 355.295v105.41L197.748 408 169 355.295zm78 0L218.252 408 247 460.705v-105.41zm66 0v105.41L341.748 408 313 355.295zm78 0L362.252 408 391 460.705v-105.41zm-183 71.5L175.16 487h65.68L208 426.795zm144 0L319.16 487h65.68L352 426.795z',
}

/** Capital crown stays a light stroke glyph (Tabler Icons, MIT). */
const CROWN_PATH = 'M12 6l4 6l5 -4l-2 10h-14l-2 -10l5 4l4 -6'

/**
 * Fortification overlay (game-icons.net "defensive wall" by HeavenlyDog, CC
 * BY 3.0 -- "thick castle wall very hard to climb upon or destroy"; search
 * "defensive wall" at https://game-icons.net). Drawn full width but squashed
 * to a third of its height, bottom-aligned and in front of the village glyph,
 * like a low stone course the village sits behind: three tiled full copies
 * read as visual noise at the marker's actual ~26px map footprint, and a
 * single undistorted copy either hid under the village's own silhouette or
 * read as an unrelated blob. Kept in a light grey stone tone (not the wood
 * tone the source icon suggests, and not the owner color) so it reads as
 * stone architecture, not allegiance.
 */
export const FORTIFICATION_WALL_GLYPH =
  'M25 41v110h462V41h-21v55h-36V41h-60v55h-36V41h-60v55h-36V41h-60v55h-36V41H82v55H46V41H25zm0 128v206h62v-46H64v-18h71v-46H96v-18h96v18h-39v46h71v18h-7v46h270V169h-30v39h-18v-39H329v39h-18v-39H201v39h-18v-39H73v39H55v-39H25zm247 78h176v18h-87v55h-18v-55h-71v-18zm-167 82v46h94v-46h-94zm-80 64v94h47.973l14.297-57.184 17.46 4.368L91.527 487h328.946l-13.203-52.816 17.46-4.368L439.027 487H487v-94H346.98l13.846 69.234-17.652 3.532L328.62 393H183.38l-14.554 72.766-17.652-3.532L165.02 393H25z'
/** Bottom-aligned, full-width, one-third-height transform for the wall
 * overlay: squashing scaleY (not scaleX too) keeps it spanning the glyph's
 * full width as a low course, and dy pushes the squashed copy's bottom back
 * down to the glyph's own bottom edge. */
const FORTIFICATION_WALL_TRANSFORM = `translate(0 ${512 - 512 / 3}) scale(1 ${1 / 3})`

/**
 * Ruined village (level 0): the village glyph with its roofs torn off along
 * a jagged break, and a few rubble stones at its foot. Both shapes live in
 * the glyph's 512-unit space and take the same fill, halo or casing as the
 * intact glyph, so the village reads as the same building, destroyed.
 */
const RUIN_CUT_PATH =
  'M0 512V268L60 232 105 280 165 214 225 262 285 206 345 268 410 226 470 270 512 244V512z'
const RUIN_RUBBLE_PATH =
  'M70 500l22-26 28 8 10 22zM250 505l18-20 30 6 8 14zM380 500l24-24 26 10 6 14zM440 506l16-14 22 8 4 6z'

/**
 * Ruined castle: towers and keep broken off at three different heights, the
 * spire gone, with the same rubble at its foot.
 */
const CASTLE_RUIN_CUT_PATH =
  'M0 512V285L45 262 90 300 150 275 190 215 235 238 280 205 330 232 365 300 400 385 450 360 512 395V512z'

type RuinKind = 'castle' | 'village'

function ruinCutPath(kind: RuinKind): string {
  return kind === 'castle' ? CASTLE_RUIN_CUT_PATH : RUIN_CUT_PATH
}

/** Clip id for a ruined marker, undefined for an intact one. Each marker
 * needs its own id: a shared one would resolve to the first copy in the
 * document, which may sit in a hidden svg and drop the clip. */
export function useRuinClipId(ruined: boolean): string | undefined {
  const id = useId()
  return ruined ? `village-ruin-${id.replace(/[^a-zA-Z0-9_-]/g, '')}` : undefined
}

/** The roof-cutting clip, rendered once per ruined marker. */
export function RuinClipPath({ id, kind }: { id: string | undefined; kind: RuinKind }) {
  if (!id) return null
  return (
    <clipPath id={id}>
      <path d={ruinCutPath(kind)} />
    </clipPath>
  )
}

/** One layer (halo, fill or casing) of a marker glyph: the plain path, or,
 * for a ruined village, the glyph cut by ruinClipId plus its rubble. */
export function GlyphPath({
  d,
  ruinClipId,
  ...pathProps
}: { d: string; ruinClipId: string | undefined } & SVGProps<SVGPathElement>) {
  if (!ruinClipId) return <path d={d} {...pathProps} />
  return (
    <g data-ruined-marker="true">
      <g clipPath={`url(#${ruinClipId})`}>
        <path d={d} {...pathProps} />
      </g>
      <path d={RUIN_RUBBLE_PATH} {...pathProps} />
    </g>
  )
}

const MARKER_CASING_COLOR = MAP_INK

export const INFRASTRUCTURE_LABEL_KEYS: Record<Infrastructure['type'], MessageKey> = {
  mill: 'infrastructure.mill',
  supply_depot: 'infrastructure.supply_depot',
  castle: 'infrastructure.castle',
  village: 'infrastructure.village',
}

interface InfrastructureMarkerProps {
  infrastructure: Infrastructure
  x: number
  y: number
  isCapital: boolean
  scale: number
  ownerColor?: string | null
  opacity?: number
  variant?: 'normal' | 'winterGhost'
}

export function TablerMarkerPaths({
  paths,
  fill = 'none',
}: {
  paths: string[]
  fill?: string
}) {
  return (
    <>
      {paths.map((d) => (
        <path key={d} d={d} fill={fill} strokeLinecap="round" strokeLinejoin="round" />
      ))}
    </>
  )
}

export function InfrastructureMarker({
  infrastructure,
  x,
  y,
  isCapital,
  scale,
  ownerColor = null,
  opacity = 1,
  variant = 'normal',
}: InfrastructureMarkerProps) {
  const { t } = useLanguage()
  const fortified = infrastructure.type === 'village' && infrastructure.fortified === true
  const ruined = isRuined(infrastructure)
  const ruinClipId = useRuinClipId(ruined)
  const ruinKind: RuinKind = infrastructure.type === 'castle' ? 'castle' : 'village'
  const levelLabel = ruined
    ? t('infrastructure.ruined')
    : t('app.level', { level: infrastructure.level })
  const label = `${t(INFRASTRUCTURE_LABEL_KEYS[infrastructure.type])} · ${levelLabel}${fortified ? ` · ${t('infrastructure.fortified')}` : ''}${isCapital ? ` · ${t('app.capital')}` : ''}`
  const glyph = MARKER_GLYPHS[infrastructure.type]
  const fill = ownerColor ?? NEUTRAL_MARKER_FILL

  return (
    <g
      transform={`translate(${x} ${y}) scale(${scale})`}
      data-winter-ghost={variant === 'winterGhost' ? 'true' : undefined}
      opacity={opacity}
      pointerEvents="none"
    >
      <title>{label}</title>
      {variant === 'winterGhost' ? (
        <>
          {/* Enlarged disc fully contains the 26x26 glyph footprint. */}
          <circle
            cx="0"
            cy="0"
            r="18.5"
            fill={fill}
            stroke={INTENT_OUTLINE_COLOR}
            strokeWidth="2"
          />
          <g transform="translate(-13 -13) scale(0.05078125)">
            <RuinClipPath id={ruinClipId} kind={ruinKind} />
            <GlyphPath d={glyph} ruinClipId={ruinClipId} fill={MAP_PARCHMENT} />
            <GlyphPath
              d={glyph}
              ruinClipId={ruinClipId}
              fill="none"
              stroke={INTENT_OUTLINE_COLOR}
              strokeWidth={10}
            />
            {fortified && (
              <g transform={FORTIFICATION_WALL_TRANSFORM}>
                <path d={FORTIFICATION_WALL_GLYPH} fill={MAP_PARCHMENT} />
                <path
                  d={FORTIFICATION_WALL_GLYPH}
                  fill="none"
                  stroke={INTENT_OUTLINE_COLOR}
                  strokeWidth={10}
                />
              </g>
            )}
          </g>
        </>
      ) : (
        <g
          transform="translate(-13 -13) scale(0.05078125)"
          data-fortified-marker={fortified || undefined}
        >
          <RuinClipPath id={ruinClipId} kind={ruinKind} />
          {/* Owner tincture fills the building, ink casing defines its shape. */}
          <GlyphPath d={glyph} ruinClipId={ruinClipId} fill={fill} />
          <GlyphPath
            d={glyph}
            ruinClipId={ruinClipId}
            fill="none"
            stroke={MARKER_CASING_COLOR}
            strokeWidth={8}
          />
          {fortified && (
            /* Fortification wall sits in front of the village glyph, along
               its bottom edge, same fill/casing treatment, light grey
               stone tone. */
            <g transform={FORTIFICATION_WALL_TRANSFORM}>
              <path d={FORTIFICATION_WALL_GLYPH} fill={FORTIFICATION_WALL_FILL} />
              <path
                d={FORTIFICATION_WALL_GLYPH}
                fill="none"
                stroke={MARKER_CASING_COLOR}
                strokeWidth={8}
              />
            </g>
          )}
        </g>
      )}
      {isCapital && (
        <g
          data-capital-marker="true"
          transform="translate(0 -20) scale(0.5)"
          pointerEvents="none"
        >
          <g stroke={MARKER_BRASS} strokeWidth={2}>
            <TablerMarkerPaths paths={[CROWN_PATH]} />
          </g>
        </g>
      )}
      {showsLevelBadge(infrastructure) && (
        <text
          x="14"
          y="-9"
          fill={MAP_INK}
          fontSize="10"
          fontWeight="700"
          textAnchor="middle"
          stroke={MAP_HALO}
          strokeWidth={2.5}
          paintOrder="stroke"
          data-infrastructure-level={infrastructure.level}
        >
          {infrastructure.level}
        </text>
      )}
    </g>
  )
}

/** A noble's pawn with its title attributes; its tooltip names it in full. */
export function NobleMarker({
  noble,
  x,
  y,
  color,
  scale,
  attributes,
  arms,
  captorColor,
  selected = false,
}: {
  noble: Noble
  x: number
  y: number
  color: string
  scale: number
  attributes?: NobleAttributes
  /** Arms of the owner, for a fief holder's surcoat. */
  arms?: ResolvedArms
  /** Tincture of the captor, for a hostage's sash. */
  captorColor?: string
  /** Draws the brass selection halo behind the pawn. */
  selected?: boolean
}) {
  const { t } = useLanguage()
  const prisoner = noble.status !== 'free'
  return (
    <g
      transform={`translate(${x} ${y}) scale(${scale})`}
      pointerEvents="none"
      data-noble-marker={noble.code}
      data-selected={selected || undefined}
    >
      {selected && (
        <circle
          cx={-2}
          cy={-4}
          r={13}
          fill={SELECTION_HALO}
          fillOpacity="0.45"
          stroke={SELECTION_STROKE}
          strokeWidth={1.5}
        />
      )}
      <title>{`${noble.name} (${noble.code})${prisoner ? ` · ${t(`orders.nobleStatus.${noble.status}` as MessageKey)}` : ''}`}</title>
      <NoblePawn
        color={color}
        attributes={attributes}
        status={noble.status}
        arms={arms}
        captorColor={captorColor}
      />
    </g>
  )
}

/**
 * Small badge overlaid on an army's own marker when it is starving
 * (models.Army.Starving, issue #208): it will fight at reduced strength this
 * turn. A crossed-out loaf on a parchment disc, in ink: colour is left to the
 * players.
 */
export function FamineMarker({ x, y, scale }: { x: number; y: number; scale: number }) {
  const { t } = useLanguage()
  return (
    <g data-starving-marker="true" pointerEvents="none">
      <title>{t('map.armyStarvingBadge')}</title>
      <circle
        cx={x}
        cy={y}
        r={7.5 * scale}
        fill={MAP_PARCHMENT}
        stroke={MAP_INK}
        strokeWidth="1"
        vectorEffect="non-scaling-stroke"
      />
      <StruckBreadIcon x={x} y={y} size={10.5 * scale} />
    </g>
  )
}

/**
 * Troops of an army marked for demobilization (specs/plafond-troupes.md): they
 * vanish at the end of winter unless the cap rises or the owner dismisses troops.
 */
export function DemobilizedMarker({
  x,
  y,
  count,
  scale,
}: {
  x: number
  y: number
  count: number
  scale: number
}) {
  const { t } = useLanguage()
  const radius = 8 * scale
  return (
    <g data-demobilized-marker="true" data-count={count} pointerEvents="none">
      <title>{t('map.armyDemobilizedBadge', { count })}</title>
      <circle
        cx={x}
        cy={y}
        r={radius}
        fill={MAP_PARCHMENT}
        stroke={MAP_INK}
        strokeWidth="1"
        vectorEffect="non-scaling-stroke"
      />
      <text
        x={x}
        y={y + 3.5 * scale}
        textAnchor="middle"
        fontSize={10 * scale}
        fontWeight={700}
        fill={MAP_INK}
      >
        {`−${count}`}
      </text>
    </g>
  )
}

export function IntentBadge({
  x,
  y,
  symbol,
  turnLabel,
  color,
  scale,
}: {
  x: number
  y: number
  symbol: string
  turnLabel: string
  color: string
  scale: number
}) {
  return (
    <g transform={`translate(${x} ${y})`}>
      <circle
        cx="0"
        cy="0"
        r={8 * scale}
        fill={color}
        stroke={MAP_PARCHMENT}
        strokeWidth={1.5 * scale}
      />
      <text
        x="0"
        y="0"
        fill={MAP_PARCHMENT}
        fontSize={9 * scale}
        fontWeight="800"
        textAnchor="middle"
        dominantBaseline="central"
      >
        {symbol}
      </text>
      <text
        x={11 * scale}
        y={-1 * scale}
        fill={color}
        fontSize={9 * scale}
        fontWeight="700"
        textAnchor="middle"
        stroke={MAP_PARCHMENT}
        strokeWidth={2.5 * scale}
        paintOrder="stroke"
      >
        {turnLabel}
      </text>
    </g>
  )
}

/** The cards played on an attack, in a small tag beside its badge. */
export function IntentCardTag({
  x,
  y,
  cards,
  color,
  scale,
}: {
  x: number
  y: number
  cards: string[]
  color: string
  scale: number
}) {
  const label = cards.join(' ')
  const width = (label.length * 6 + 8) * scale
  return (
    <g transform={`translate(${x} ${y})`} data-intent-card={label}>
      <rect
        x={0}
        y={-6 * scale}
        width={width}
        height={12 * scale}
        rx={3 * scale}
        fill={MAP_PARCHMENT}
        stroke={color}
        strokeWidth={1.5 * scale}
      />
      <text
        x={width / 2}
        y={0}
        textAnchor="middle"
        dominantBaseline="central"
        fill={color}
        fontSize={8 * scale}
        fontWeight="700"
      >
        {label}
      </text>
    </g>
  )
}

export function WinterBadge({
  x,
  y,
  label,
  detail,
  title,
  color,
  scale,
}: {
  x: number
  y: number
  label: string
  detail?: string
  title: string
  color: string
  scale: number
}) {
  return (
    <g transform={`translate(${x} ${y})`} pointerEvents="none">
      <title>{title}</title>
      <circle
        cx="0"
        cy="0"
        r={9 * scale}
        fill={color}
        fillOpacity="0.48"
        stroke={MAP_PARCHMENT}
        strokeWidth={2 * scale}
      />
      <text
        x="0"
        y="0"
        fill={MAP_INK}
        fontSize={label.length > 2 ? 6.5 * scale : 8 * scale}
        fontWeight="800"
        textAnchor="middle"
        dominantBaseline="central"
      >
        {label}
      </text>
      {detail && (
        <text
          x={13 * scale}
          y={-1 * scale}
          fill={MAP_INK}
          fontSize={8 * scale}
          fontWeight="800"
          textAnchor="start"
          stroke={MAP_PARCHMENT}
          strokeWidth={2.5 * scale}
          paintOrder="stroke"
        >
          {detail}
        </text>
      )}
    </g>
  )
}

export function WinterMarkerTriangle({
  x,
  y,
  line,
  title,
  scale,
  color,
  dataTag,
}: {
  x: number
  y: number
  line: number
  title: string
  scale: number
  color: string
  dataTag: 'error' | 'warning'
}) {
  const size = 8 * scale
  return (
    <g transform={`translate(${x} ${y})`} pointerEvents="none">
      <title>{title}</title>
      <path
        data-winter-error={dataTag === 'error' ? 'true' : undefined}
        data-winter-warning={dataTag === 'warning' ? 'true' : undefined}
        d={`M 0 ${-size} L ${size} ${size} L ${-size} ${size} Z`}
        fill={color}
        stroke={INTENT_OUTLINE_COLOR}
        strokeWidth={1.5 * scale}
        strokeLinejoin="round"
      />
      <text
        x="0"
        y={3 * scale}
        fill={MAP_PARCHMENT}
        fontSize={7 * scale}
        fontWeight="800"
        textAnchor="middle"
      >
        {line}
      </text>
    </g>
  )
}

export function WinterTransferArrow({
  from,
  to,
  color,
  amount,
  title,
  scale,
}: {
  from: Point
  to: Point
  color: string
  amount?: number
  title: string
  scale: number
}) {
  const dx = to[0] - from[0]
  const dy = to[1] - from[1]
  const distance = Math.hypot(dx, dy)
  if (distance === 0) return null

  const ux = dx / distance
  const uy = dy / distance
  const start = [from[0] + ux * 12 * scale, from[1] + uy * 12 * scale] as Point
  const tip = [to[0] - ux * 13 * scale, to[1] - uy * 13 * scale] as Point
  const base = [tip[0] - ux * 9 * scale, tip[1] - uy * 9 * scale] as Point
  const sideX = -uy * 4 * scale
  const sideY = ux * 4 * scale
  const badge = [(from[0] + to[0]) / 2, (from[1] + to[1]) / 2] as Point

  return (
    <g pointerEvents="none">
      <title>{title}</title>
      <line
        x1={start[0]}
        y1={start[1]}
        x2={base[0]}
        y2={base[1]}
        stroke={color}
        strokeOpacity="0.58"
        strokeWidth={2.5 * scale}
        strokeDasharray={`${5 * scale} ${3 * scale}`}
        strokeLinecap="round"
      />
      <path
        d={`M ${tip[0]} ${tip[1]} L ${base[0] + sideX} ${base[1] + sideY} L ${base[0] - sideX} ${base[1] - sideY} Z`}
        fill={color}
        fillOpacity="0.58"
        stroke={INTENT_OUTLINE_COLOR}
        strokeOpacity="0.45"
        strokeWidth={1.2 * scale}
      />
      <WinterBadge
        x={badge[0]}
        y={badge[1] - 5 * scale}
        label="G"
        detail={amount === undefined ? undefined : String(amount)}
        title={title}
        color={color}
        scale={scale}
      />
    </g>
  )
}

export function winterReasonKey(reason: string): MessageKey {
  return (reason.startsWith('error.') ? reason : `reports.reason.${reason}`) as MessageKey
}

export function winterReasonText(t: Translate, intention: WinterIntention): string {
  if (intention.message) return intention.message
  return intention.reason
    ? t(winterReasonKey(intention.reason), intention.reasonValues)
    : intention.label
}

export function winterMarkerTitle(t: Translate, intention: WinterIntention): string {
  return t('error.line', {
    line: intention.line,
    message: winterReasonText(t, intention),
  })
}

/**
 * Inline game-icons.net glyph: one filled path recolored at render time,
 * optionally outlined (the liseré) directly on the path edges.
 */
export function GameIconGlyph({
  glyph,
  x,
  y,
  size,
  fill,
  stroke,
  strokeWidth = 0,
  opacity,
  rotation = 0,
}: {
  glyph: GameIconGlyphSpec
  x: number
  y: number
  size: number
  fill: string
  stroke?: string
  strokeWidth?: number
  opacity: number
  rotation?: number
}) {
  return (
    <svg
      x={x}
      y={y}
      width={size}
      height={size}
      viewBox="0 0 512 512"
      opacity={opacity}
      transform={`rotate(${rotation} ${x + size / 2} ${y + size / 2})`}
      pointerEvents="none"
    >
      <g transform={glyph.transform}>
        <path
          d={glyph.path}
          fill={fill}
          stroke={stroke ?? 'none'}
          strokeWidth={strokeWidth}
        />
      </g>
    </svg>
  )
}
