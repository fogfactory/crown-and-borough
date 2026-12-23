import type { ReactNode } from 'react'

import { BorderGlyph, TerrainGlyph } from '@/components/MapDecorations'
import { ArmyIcon, ControlShieldIcon } from '@/components/ArmsIcons'
import { NOBLE_PAWN_VIEWBOX, NoblePawn } from '@/components/MapHeraldry'
import {
  GameIconGlyph,
  GlyphPath,
  MARKER_GLYPHS,
  RuinClipPath,
  useRuinClipId,
} from '@/components/MapMarkers'
import {
  AmountBadge,
  ArrowHead,
  EmptyBadge,
  HaloLine,
  HollowPath,
  PatternLine,
  ReceiptBadge,
  StopBar,
} from '@/components/MapSupplyMarks'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { useLanguage } from '@/i18n/LanguageContext'
import { GAME_ICON_GLYPHS } from '@/lib/game-icon-glyphs'
import { type CrownKind, type ResolvedArms } from '@/lib/heraldry'
import type { ImpassableBorderKind } from '@/lib/map-borders'
import type { DisplayToggle } from '@/lib/use-intention-layers'
import type { NobleAttributes } from '@/lib/noble-attributes'
import { HERALDIC_COLORS } from '@/lib/region-color'
import type { MessageKey } from '@/i18n/messages'
import type { NobleStatus, Point, Terrain } from '@/types'
import {
  MAP_HALO,
  MAP_INK,
  MAP_PAPER_FILL,
  MAP_PARCHMENT,
  LAKE_DEPTHS,
  LAKE_LINE,
  LAKE_WATER,
  METAL_COLORS,
  PLAYER_PALETTE,
  PLAYER_RED,
  SUPPLY_NEUTRAL_COLOR,
  SUPPLY_HATCH_PERIOD,
  SUPPLY_HATCH_STRIPE,
  SUPPLY_OUTLINE_HALO_WIDTH,
  SUPPLY_OUTLINE_WIDTH,
  SUPPLY_POTENTIAL_DASH,
  SUPPLY_POTENTIAL_OUTLINE_WIDTH,
  SUPPLY_WASH_OPACITY,
} from '@/lib/map-palette'

export const TERRAIN_LABEL_KEYS: Record<Terrain, MessageKey> = {
  plain: 'terrain.plain',
  forest: 'terrain.forest',
  hill: 'terrain.hill',
  mountain: 'terrain.mountain',
  swamp: 'terrain.swamp',
}

const TERRAIN_ORDER: Terrain[] = ['plain', 'forest', 'hill', 'mountain', 'swamp']

/** Sample owner color shown on legend settlement glyphs. */
const LEGEND_SAMPLE_OWNER = PLAYER_RED
const LEGEND_CASING = MAP_INK

/** Settlement glyph with owner fill, halo and casing — mirrors the map. */
function LegendSettlement({
  type,
  ruined = false,
}: {
  type: 'castle' | 'village'
  ruined?: boolean
}) {
  const ruinClipId = useRuinClipId(ruined)
  return (
    <svg className="size-3.5 shrink-0" viewBox="0 0 512 512" aria-hidden="true">
      <RuinClipPath id={ruinClipId} kind={type} />
      <GlyphPath
        d={MARKER_GLYPHS[type]}
        ruinClipId={ruinClipId}
        fill={MAP_PARCHMENT}
        stroke={MAP_PARCHMENT}
        strokeWidth={20}
        opacity={0.9}
      />
      <GlyphPath
        d={MARKER_GLYPHS[type]}
        ruinClipId={ruinClipId}
        fill={LEGEND_SAMPLE_OWNER}
      />
      <GlyphPath
        d={MARKER_GLYPHS[type]}
        ruinClipId={ruinClipId}
        fill="none"
        stroke={LEGEND_CASING}
        strokeWidth={8}
      />
    </svg>
  )
}

/** Terrain sample: the engraved symbol on the map paper. */
function TerrainSwatch({ terrain }: { terrain: Terrain }) {
  return (
    <svg
      className="size-4 shrink-0"
      viewBox="-6.5 -6.5 13 13"
      aria-hidden="true"
      data-legend-terrain={terrain}
    >
      <rect x="-6.5" y="-6.5" width="13" height="13" fill={MAP_PAPER_FILL} />
      <TerrainGlyph terrain={terrain} />
    </svg>
  )
}

/** Outline of the lake sample, in the legend swatch box: cornered like the map's lakes. */
const LAKE_SWATCH_SHORE = 'M-9.5 0 L-6 -4 L1 -5 L7 -4 L9.5 0 L7 4 L0 5 L-6 4 Z'

/** Lake sample: shallow water, a darker inner ring and the ink shore. */
function LakeSwatch({ shore }: { shore: string }) {
  return (
    <g strokeLinejoin="round">
      <path d={shore} fill={LAKE_WATER} />
      <path
        d={shore}
        transform="scale(0.62)"
        fill={LAKE_DEPTHS[1]}
        stroke={LAKE_LINE}
        strokeOpacity="0.55"
        strokeWidth="0.9"
      />
      <path d={shore} fill="none" stroke={MAP_INK} strokeWidth="0.9" />
    </g>
  )
}

/** Border sample on the map paper: dotted passable line or icon series. */
function BorderSwatch({ kind }: { kind: 'passable' | ImpassableBorderKind }) {
  return (
    <svg
      className="h-4 w-6 shrink-0"
      viewBox="-12 -8 24 16"
      aria-hidden="true"
      data-legend-border={kind}
    >
      <rect x="-12" y="-8" width="24" height="16" fill={MAP_PAPER_FILL} />
      {kind === 'passable' ? (
        <line
          x1="-10"
          y1="0"
          x2="10"
          y2="0"
          stroke={MAP_INK}
          strokeOpacity="0.75"
          strokeWidth="1.7"
          strokeDasharray="0.1 4.5"
          strokeLinecap="round"
        />
      ) : kind === 'lake' ? (
        <LakeSwatch shore={LAKE_SWATCH_SHORE} />
      ) : kind === 'mountains' ? (
        <GameIconGlyph
          glyph={GAME_ICON_GLYPHS['peaks']}
          x={-7}
          y={-7}
          size={14}
          fill={MAP_INK}
          stroke={MAP_HALO}
          strokeWidth={20}
          opacity={1}
        />
      ) : (
        <g transform="scale(0.85)">
          <BorderGlyph kind={kind} />
        </g>
      )}
    </svg>
  )
}

const BORDER_LEGEND: Array<{
  kind: 'passable' | ImpassableBorderKind
  label: MessageKey
}> = [
  { kind: 'passable', label: 'legend.borderPassable' },
  { kind: 'mountains', label: 'legend.borderPeaks' },
  { kind: 'marsh', label: 'legend.borderMarsh' },
  { kind: 'lake', label: 'legend.borderLake' },
]

const LEGEND_ARMS: ResolvedArms = {
  field: PLAYER_RED,
  charge: { kind: 'bend', metal: METAL_COLORS.or },
}

/** Shield sample in the sample arms: plain, greyed, crowned or marked with a fief trigram. */
function LegendControl({
  crown,
  attachedTo,
  grey,
}: {
  crown?: CrownKind
  attachedTo?: string
  grey?: boolean
}) {
  const key = grey ? 'occupied' : (crown ?? attachedTo ?? 'plain')
  return (
    <span data-legend-control={key} className="contents">
      <ControlShieldIcon
        id={`legend-control-${key}`}
        arms={LEGEND_ARMS}
        crown={crown}
        attachedTo={attachedTo}
        grey={grey}
      />
    </span>
  )
}

/** Army sample: a standard-bearer of the sample arms, with its strength. */
function LegendArmy() {
  return (
    <span data-legend-army className="contents">
      <ArmyIcon id="legend-army" arms={LEGEND_ARMS} size={3} />
    </span>
  )
}

/** Sample arms of the legend's pawns: the first seat's gules, a bend argent. */
const LEGEND_PAWN_ARMS: ResolvedArms = {
  field: PLAYER_RED,
  charge: { kind: 'bend', metal: METAL_COLORS.argent },
}

const NO_ATTRIBUTES: NobleAttributes = { crosier: false, excommunicated: false }

/** Noble pawn samples: statuses, then title attributes. */
const PAWN_LEGEND: Array<{
  key: string
  label: MessageKey
  status?: NobleStatus
  attributes?: NobleAttributes
}> = [
  { key: 'free', label: 'legend.noble' },
  { key: 'hostage', label: 'legend.pawn.hostage', status: 'hostage' },
  { key: 'dungeon', label: 'legend.pawn.dungeon', status: 'dungeon' },
  {
    key: 'excommunicated',
    label: 'legend.pawn.excommunicated',
    attributes: { ...NO_ATTRIBUTES, excommunicated: true },
  },
  {
    key: 'baron',
    label: 'legend.pawn.baron',
    attributes: { ...NO_ATTRIBUTES, crown: 'barony' },
  },
  {
    key: 'count',
    label: 'legend.pawn.count',
    attributes: { ...NO_ATTRIBUTES, crown: 'county' },
  },
  {
    key: 'marquis',
    label: 'legend.pawn.marquis',
    attributes: { ...NO_ATTRIBUTES, crown: 'marquisate' },
  },
  {
    key: 'duke',
    label: 'legend.pawn.duke',
    attributes: { ...NO_ATTRIBUTES, crown: 'duchy' },
  },
  {
    key: 'king',
    label: 'legend.pawn.king',
    attributes: { ...NO_ATTRIBUTES, crown: 'king' },
  },
  {
    key: 'courtesy',
    label: 'legend.pawn.courtesy',
    attributes: { ...NO_ATTRIBUTES, courtesyCrown: 'county' },
  },
  {
    key: 'bishop',
    label: 'legend.pawn.bishop',
    attributes: { ...NO_ATTRIBUTES, crosier: true },
  },
  {
    key: 'cardinal',
    label: 'legend.pawn.cardinal',
    attributes: { ...NO_ATTRIBUTES, robe: 'cardinal' },
  },
  {
    key: 'pope',
    label: 'legend.pawn.pope',
    attributes: { ...NO_ATTRIBUTES, robe: 'pope' },
  },
]

/** Miniature of one pattern of the grid and supply line layers, on the map paper. */
function SupplySwatch({ kind, children }: { kind: string; children: ReactNode }) {
  return (
    <svg
      className="h-5 w-[4.5rem] shrink-0"
      viewBox="-36 -10 72 20"
      aria-hidden="true"
      data-legend-supply={kind}
    >
      <rect x="-36" y="-10" width="72" height="20" fill={MAP_PAPER_FILL} />
      {children}
    </svg>
  )
}

const FOOTPRINT_SWATCH_BOX = { x: -26, y: -6, width: 52, height: 12, rx: 3 }

const SWATCH_FROM: [number, number] = [-24, 0]
const SWATCH_TO: [number, number] = [24, 0]

function SwatchNode({ at }: { at: [number, number] }) {
  return (
    <circle
      cx={at[0]}
      cy={at[1]}
      r={3.5}
      fill={LEGEND_SAMPLE_OWNER}
      stroke={MAP_INK}
      strokeWidth="1"
    />
  )
}

/** The patterns of the grid and of the supply lines, shown while their layers are. */
function SupplyKey({ grid, lines }: { grid: boolean; lines: boolean }) {
  const { t } = useLanguage()
  const line: Point[] = [
    [-24, 0],
    [6, 0],
  ]
  const rows: Array<{ kind: string; label: MessageKey; swatch: ReactNode }> = []
  if (grid) {
    rows.push(
      {
        kind: 'grid-active',
        label: 'legend.gridActive',
        swatch: (
          <>
            <HaloLine from={SWATCH_FROM} to={SWATCH_TO} width={5.4} />
            <line
              x1={SWATCH_FROM[0]}
              y1={0}
              x2={SWATCH_TO[0]}
              y2={0}
              stroke={LEGEND_SAMPLE_OWNER}
              strokeWidth="3"
              strokeLinecap="round"
            />
            <SwatchNode at={SWATCH_FROM} />
            <SwatchNode at={SWATCH_TO} />
          </>
        ),
      },
      {
        kind: 'grid-inactive',
        label: 'legend.gridInactive',
        swatch: (
          <>
            <HollowPath
              d={`M ${SWATCH_FROM[0]} 0 C -8 -5 8 5 ${SWATCH_TO[0]} 0`}
              width={5.4}
            />
            <SwatchNode at={SWATCH_FROM} />
            <circle
              cx={SWATCH_TO[0]}
              cy={0}
              r={3.5}
              fill={PLAYER_PALETTE[1]}
              stroke={MAP_INK}
            />
          </>
        ),
      },
      {
        kind: 'grid-cut',
        label: 'legend.gridCut',
        swatch: (
          <>
            {([-1, 1] as const).map((side) => (
              <g key={side}>
                <HaloLine from={[side * 24, 0]} to={[side * 8, 0]} width={5.4} />
                <line
                  x1={side * 24}
                  y1={0}
                  x2={side * 8}
                  y2={0}
                  stroke={LEGEND_SAMPLE_OWNER}
                  strokeWidth="3"
                  strokeLinecap="round"
                />
                <SwatchNode at={[side * 24, 0]} />
                <StopBar
                  at={[side * 8, 0]}
                  angle={side === 1 ? Math.PI : 0}
                  half={7}
                  width={3.2}
                  color={PLAYER_PALETTE[1]}
                />
              </g>
            ))}
          </>
        ),
      },
      {
        kind: 'grid-node',
        label: 'legend.gridNode',
        swatch: <SwatchNode at={[0, 0]} />,
      },
      {
        kind: 'grid-mill',
        label: 'legend.gridMill',
        swatch: (
          <>
            <line
              x1={-22}
              y1={0}
              x2={20}
              y2={0}
              stroke={LEGEND_SAMPLE_OWNER}
              strokeWidth="2.5"
              strokeDasharray="6 4"
              strokeLinecap="round"
            />
            <ArrowHead
              from={[-22, 0]}
              to={[24, 0]}
              color={LEGEND_SAMPLE_OWNER}
              scale={1}
            />
          </>
        ),
      },
    )
  }
  if (lines) {
    rows.push(
      {
        kind: 'line-fed',
        label: 'legend.lineFed',
        swatch: (
          <>
            <PatternLine
              points={line}
              color={LEGEND_SAMPLE_OWNER}
              state="fed"
              scale={1}
            />
            <ReceiptBadge
              x={18}
              y={0}
              received={4}
              demanded={4}
              color={LEGEND_SAMPLE_OWNER}
              scale={0.8}
            />
          </>
        ),
      },
      {
        kind: 'line-short',
        label: 'legend.lineShort',
        swatch: (
          <>
            <PatternLine
              points={[
                [-30, 0],
                [-10, 0],
              ]}
              color={LEGEND_SAMPLE_OWNER}
              state="short"
              scale={1}
            />
            <ReceiptBadge
              x={15}
              y={0}
              received={2}
              demanded={4}
              color={LEGEND_SAMPLE_OWNER}
              scale={0.8}
            />
          </>
        ),
      },
      {
        kind: 'line-free',
        label: 'legend.lineFree',
        swatch: (
          <>
            <PatternLine
              points={line}
              color={LEGEND_SAMPLE_OWNER}
              state="free"
              scale={1}
            />
            <EmptyBadge x={14} y={0} color={SUPPLY_NEUTRAL_COLOR} scale={1} />
          </>
        ),
      },
      {
        kind: 'line-secondary',
        label: 'legend.lineSecondary',
        swatch: (
          <PatternLine
            points={[
              [-24, 0],
              [24, 0],
            ]}
            color={LEGEND_SAMPLE_OWNER}
            state="secondary"
            scale={1}
          />
        ),
      },
      {
        kind: 'line-taken',
        label: 'legend.lineTaken',
        swatch: (
          <>
            <SwatchNode at={[-12, 0]} />
            <AmountBadge
              x={8}
              y={0}
              text="-2"
              color={LEGEND_SAMPLE_OWNER}
              scale={1}
              width={22}
            />
          </>
        ),
      },
      {
        kind: 'line-cut',
        label: 'legend.lineCut',
        swatch: (
          <>
            <PatternLine
              points={[
                [-24, 0],
                [2, 0],
              ]}
              color={LEGEND_SAMPLE_OWNER}
              state="fed"
              scale={1}
            />
            <StopBar at={[2, 0]} angle={0} half={6} width={3} color={PLAYER_PALETTE[1]} />
            <StopBar
              at={[12, 0]}
              angle={Math.PI}
              half={6}
              width={3}
              color={PLAYER_PALETTE[1]}
            />
            <PatternLine
              points={[
                [12, 0],
                [24, 0],
              ]}
              color={LEGEND_SAMPLE_OWNER}
              state="fed"
              scale={1}
            />
          </>
        ),
      },
    )
  }
  rows.push({
    kind: 'footprint',
    label: 'legend.supplyFootprint',
    swatch: (
      <>
        <rect
          {...FOOTPRINT_SWATCH_BOX}
          fill={LEGEND_SAMPLE_OWNER}
          fillOpacity={SUPPLY_WASH_OPACITY}
        />
        <rect
          {...FOOTPRINT_SWATCH_BOX}
          fill="none"
          stroke={MAP_PAPER_FILL}
          strokeWidth={SUPPLY_OUTLINE_HALO_WIDTH}
          strokeOpacity="0.8"
        />
        <rect
          {...FOOTPRINT_SWATCH_BOX}
          fill="none"
          stroke={LEGEND_SAMPLE_OWNER}
          strokeWidth={SUPPLY_OUTLINE_WIDTH}
        />
      </>
    ),
  })
  rows.push({
    kind: 'footprint-potential',
    label: 'legend.supplyPotential',
    swatch: (
      <>
        <defs>
          <pattern
            id="legend-supply-potential-hatch"
            width={SUPPLY_HATCH_PERIOD}
            height={SUPPLY_HATCH_PERIOD}
            patternUnits="userSpaceOnUse"
            patternTransform="rotate(-45)"
          >
            <rect
              width={SUPPLY_HATCH_PERIOD}
              height={SUPPLY_HATCH_STRIPE}
              fill={LEGEND_SAMPLE_OWNER}
              fillOpacity={SUPPLY_WASH_OPACITY}
            />
          </pattern>
        </defs>
        <rect
          {...FOOTPRINT_SWATCH_BOX}
          fill="url(#legend-supply-potential-hatch)"
          stroke={LEGEND_SAMPLE_OWNER}
          strokeWidth={SUPPLY_POTENTIAL_OUTLINE_WIDTH}
          strokeDasharray={SUPPLY_POTENTIAL_DASH}
        />
      </>
    ),
  })
  return (
    <div
      className="space-y-1.5 rounded-md bg-paper-100 px-2 py-1.5"
      data-legend-supply-key
    >
      <p className="font-semibold">{t('legend.supplyKey')}</p>
      <p className="text-2xs text-ink-500">{t('legend.supplyKeyHint')}</p>
      {rows.map(({ kind, label, swatch }) => (
        <div key={kind} className="flex items-center gap-2">
          <SupplySwatch kind={kind}>{swatch}</SupplySwatch>
          <span>{t(label)}</span>
        </div>
      ))}
    </div>
  )
}

/** Collapsible legend section; the browser handles the expand/collapse. */
function LegendSection({
  title,
  defaultOpen = true,
  bare = false,
  children,
}: {
  title: string
  defaultOpen?: boolean
  /** Render only the content: the surrounding panel already has the title. */
  bare?: boolean
  children: ReactNode
}) {
  if (bare) return <div className="space-y-2">{children}</div>
  return (
    <details
      open={defaultOpen}
      className="group break-inside-avoid rounded-md border border-line/60 bg-paper-50"
    >
      <summary className="flex cursor-pointer select-none items-center justify-between px-2 py-1.5 text-2xs font-semibold uppercase tracking-[0.14em] text-ink-700">
        {title}
        <span aria-hidden="true" className="transition-transform group-open:rotate-90">
          ›
        </span>
      </summary>
      <div className="space-y-2 px-2 pb-2">{children}</div>
    </details>
  )
}

export type LegendSectionId = 'display' | 'supply' | 'terrain' | 'places' | 'players'

/** What no player influences (terrain, borders, places), then what belongs to players. */
export const LEGEND_SECTIONS: LegendSectionId[] = [
  'display',
  'supply',
  'terrain',
  'places',
  'players',
]

/** Icon of each legend's toggle button, drawn in a 24-unit stroke box. */
export const LEGEND_TOGGLE_ICONS: Record<LegendSectionId, ReactNode> = {
  display: (
    <>
      <path d="M4 7h10" />
      <path d="M18 7h2" />
      <circle cx="16" cy="7" r="2" />
      <path d="M4 17h2" />
      <path d="M10 17h10" />
      <circle cx="8" cy="17" r="2" />
    </>
  ),
  supply: (
    <>
      <circle cx="5" cy="17" r="2" />
      <circle cx="19" cy="7" r="2" />
      <path d="M7 16l10-8" strokeDasharray="3 2" />
    </>
  ),
  terrain: (
    <>
      <path d="M3 19l6-11 4 7 3-4 5 8z" />
      <path d="M3 12h2M8 12h2" />
    </>
  ),
  places: (
    <>
      <path d="M5 20V9l3-2 4 2 4-2 3 2v11z" />
      <path d="M10 20v-5h4v5" />
    </>
  ),
  players: (
    <>
      <circle cx="12" cy="7" r="3" />
      <path d="M6 20c0-4 3-6 6-6s6 2 6 6z" />
    </>
  ),
}

interface MapLegendProps {
  /** Render a single section as its own compact panel. */
  section?: LegendSectionId
  /** Checkboxes of the display section, already narrowed to the ones on offer. */
  toggles?: DisplayToggle[]
}

/** Checkbox row of one display layer: label, then its hints when it has some. */
function LegendToggle({ toggle }: { toggle: DisplayToggle }) {
  const { t } = useLanguage()
  const { id, label, hints, checked, onChange, tone } = toggle
  return (
    <label
      className={`flex items-center gap-2 rounded-md px-2 py-1.5 ${
        tone === 'winter' ? 'bg-winter-100' : 'bg-paper-100'
      }`}
    >
      <input
        type="checkbox"
        data-legend-layer={id}
        checked={checked}
        onChange={(event) => onChange(event.target.checked)}
        className="size-3.5 shrink-0 accent-brass-700"
      />
      {hints ? (
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="font-semibold">{t(label)}</span>
          {hints.map((hint) => (
            <span key={hint} className="text-2xs text-ink-500">
              {t(hint)}
            </span>
          ))}
        </span>
      ) : (
        <span>{t(label)}</span>
      )}
    </label>
  )
}

export function MapLegend({ section, toggles = [] }: MapLegendProps) {
  const { t } = useLanguage()
  const layerOn = (id: string) =>
    toggles.some((toggle) => toggle.id === id && toggle.checked)

  return (
    <Card
      aria-label={section ? t(`legend.section.${section}`) : t('legend.title')}
      className="w-full border-line bg-paper-50 shadow-panel"
    >
      <CardHeader className="gap-0 pb-2">
        <CardTitle className="text-sm uppercase tracking-[0.16em] text-ink-700">
          {section ? t(`legend.section.${section}`) : t('legend.title')}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-2 text-xs text-ink-700">
        {!section && <p className="text-2xs text-ink-500">{t('app.mapInstructions')}</p>}
        <div
          className={
            section
              ? 'grid gap-2'
              : 'grid grid-cols-[repeat(auto-fit,minmax(14rem,1fr))] items-start gap-2'
          }
        >
          {(!section || section === 'display') && toggles.length > 0 && (
            <LegendSection title={t('legend.section.display')} bare={!!section}>
              {toggles.map((toggle) => (
                <LegendToggle key={toggle.id} toggle={toggle} />
              ))}
              {toggles.some((toggle) => toggle.id === 'regions') && (
                <div
                  className="flex flex-wrap gap-1.5 rounded-md bg-winter-100 px-2 py-1.5"
                  data-region-swatches
                >
                  {HERALDIC_COLORS.map((color, index) => (
                    <span
                      key={`region-color-${index}`}
                      data-region-color={index}
                      className="size-4 rounded-sm border border-winter-700/40"
                      style={{ backgroundColor: color }}
                    />
                  ))}
                </div>
              )}
            </LegendSection>
          )}
          {(!section || section === 'supply') && (
            <LegendSection title={t('legend.section.supply')} bare={!!section}>
              <SupplyKey grid={layerOn('supplyGrid')} lines={layerOn('supplyLines')} />
            </LegendSection>
          )}
          {(!section || section === 'terrain') && (
            <LegendSection title={t('legend.section.terrain')} bare={!!section}>
              <div className="grid grid-cols-2 gap-x-3 gap-y-1.5">
                {TERRAIN_ORDER.map((terrain) => (
                  <div key={terrain} className="flex items-center gap-2">
                    <TerrainSwatch terrain={terrain} />
                    <span>{t(TERRAIN_LABEL_KEYS[terrain])}</span>
                  </div>
                ))}
                {BORDER_LEGEND.map(({ kind, label }) => (
                  <div key={kind} className="flex items-center gap-2">
                    <BorderSwatch kind={kind} />
                    <span>{t(label)}</span>
                  </div>
                ))}
              </div>
            </LegendSection>
          )}
          {(!section || section === 'places') && (
            <LegendSection title={t('legend.section.places')} bare={!!section}>
              <div className="grid grid-cols-2 gap-x-3 gap-y-1.5">
                <div className="flex items-center gap-2">
                  <LegendSettlement type="village" />
                  <span>{t('legend.village')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendSettlement type="village" ruined />
                  <span>{t('legend.villageRuin')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendSettlement type="castle" />
                  <span>{t('legend.castle')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendSettlement type="castle" ruined />
                  <span>{t('legend.castleRuin')}</span>
                </div>
              </div>
            </LegendSection>
          )}
          {(!section || section === 'players') && (
            <LegendSection title={t('legend.section.players')} bare={!!section}>
              <div className="grid grid-cols-2 gap-x-3 gap-y-1.5">
                <div className="flex items-center gap-2">
                  <LegendControl />
                  <span>{t('legend.control')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendControl grey />
                  <span>{t('legend.controlOccupied')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendControl crown="barony" />
                  <span>{t('legend.fiefCapital')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendControl attachedTo="ROS" />
                  <span>{t('legend.fief')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <LegendArmy />
                  <span>{t('legend.army')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="w-6 shrink-0 text-center font-bold text-ink-900">
                    R
                  </span>
                  <span>{t('legend.stock')}</span>
                </div>
              </div>
              <div className="grid grid-cols-2 gap-x-3 gap-y-1.5" data-legend-nobles>
                {PAWN_LEGEND.map(({ key, label, status, attributes }) => (
                  <div
                    key={key}
                    className="flex items-center gap-2"
                    data-legend-pawn={key}
                  >
                    <svg
                      className="h-6 w-5 shrink-0"
                      viewBox={NOBLE_PAWN_VIEWBOX}
                      aria-hidden="true"
                    >
                      <NoblePawn
                        color={PLAYER_RED}
                        status={status}
                        attributes={attributes}
                        arms={LEGEND_PAWN_ARMS}
                        captorColor={PLAYER_PALETTE[1]}
                      />
                    </svg>
                    <span>{t(label)}</span>
                  </div>
                ))}
              </div>
            </LegendSection>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
