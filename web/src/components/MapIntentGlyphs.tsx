import type { ReactNode } from 'react'

import {
  INTENT_OUTLINE_COLOR,
  INTENT_SHEET_PARCHMENT,
  MAP_PARCHMENT,
  SHIELD_NUMBER,
} from '@/lib/map-palette'

/**
 * The glyphs of the intentions overlay, drawn as with a quill: the shape in
 * the colour of the order, a hairline of ink around it and a second, heavier
 * copy of the shape in ink, translucent, slipped down and to the right, which
 * reads as the downstroke of the nib. A draft is the same shape without the
 * downstroke (the overlay fades the whole group). Nothing wobbles: the shapes
 * are the same at every render.
 */

export type IntentGlyphName =
  | 'foot'
  | 'footLeft'
  | 'barque'
  | 'sword'
  | 'torch'
  | 'cart'
  | 'shield'
  | 'arrow'
  | 'pawn'
  | 'sheet'

function BareFoot() {
  return (
    <>
      <path d="M-3.6,-3.4 C-3.8,-6 -2,-7.4 0,-7.4 C2.4,-7.4 4,-5.8 3.8,-3 C3.6,-0.8 2.2,0.6 1.8,2.2 L-1.8,2.2 C-2.4,0.4 -3.5,-1 -3.6,-3.4 Z" />
      <path d="M-2.1,4 C-2.1,2.9 2.1,2.9 2.1,4 C2.3,6.6 1.2,8.4 0,8.4 C-1.2,8.4 -2.3,6.6 -2.1,4 Z" />
      <circle cx="-3.2" cy="-10.6" r="1.9" />
      <circle cx="0.2" cy="-11.8" r="1.3" />
      <circle cx="2.7" cy="-10.4" r="1.2" />
      <circle cx="4" cy="-8.4" r="1.1" />
      <circle cx="4.4" cy="-6.2" r="0.9" />
    </>
  )
}

/** Local geometry of each glyph, centred on the origin and heading right (+x). */
const GLYPHS: Record<IntentGlyphName, ReactNode> = {
  // A bare right foot, seen from below: toes, ball, arch and heel.
  foot: <BareFoot />,
  // The left foot, its mirror.
  footLeft: (
    <g transform="scale(-1 1)">
      <BareFoot />
    </g>
  ),
  barque: (
    <>
      <path d="M-17,0 C-10,-7 8,-7.5 18,0 C8,7.5 -10,7 -17,0 Z" />
      <path d="M-12,0 C-8,-4 6,-4.5 12,0 C6,4.5 -8,4 -12,0 Z" fill="none" />
      <path d="M-4,-4.6 V4.6 M4,-4.2 V4.2" fill="none" />
      <path d="M-1,-6 L-6,-13 M-1,6 L-6,13" fill="none" />
    </>
  ),
  sword: (
    <>
      <path d="M-6,-3.6 L19,-3.6 L28,0 L19,3.6 L-6,3.6 Z" />
      <path d="M-8.5,-8.5 L-5,-9 L-5,9 L-8.5,8.5 Z" />
      <path d="M-17,-2.2 H-8.5 V2.2 H-17 Z" />
      <circle cx="-19.5" cy="0" r="3.2" />
    </>
  ),
  torch: (
    <>
      <path d="M-1.5,2 L-1,14 L1,14 L1.5,2 Z" />
      <path d="M0,-14 C6,-8 7,-2 3,2 L-3,2 C-7,-1 -4,-6 0,-14 Z" />
    </>
  ),
  cart: (
    <>
      <path d="M-9,-5.5 H8 V5.5 H-9 Z" />
      <path d="M-8,-8.2 H-3 V-5.5 H-8 Z M3,-8.2 H8 V-5.5 H3 Z M-8,5.5 H-3 V8.2 H-8 Z M3,5.5 H8 V8.2 H3 Z" />
      <path d="M-9,0 H8" fill="none" />
      <path d="M8,0 H17" fill="none" />
    </>
  ),
  // An arrow of the bow, flying towards +x.
  arrow: (
    <>
      <path d="M-9,-1.6 H11 V1.6 H-9 Z" />
      <path d="M9.5,-5 L18,0 L9.5,5 Z" />
      <path d="M-9,0 L-14.5,-4.4 L-12,0 L-14.5,4.4 Z" />
    </>
  ),
  shield: <path d="M-8,-9 H8 V1 C8,6 3,9 0,11 C-3,9 -8,6 -8,1 Z" />,
  pawn: (
    <>
      <circle cx="0" cy="-6" r="3.4" />
      <path d="M-5.5,9 C-5.5,2 -3.5,-2 0,-2 C3.5,-2 5.5,2 5.5,9 Z" />
    </>
  ),
  // An unrolled scroll: the sheet and its two rolled ends.
  sheet: (
    <>
      <path d="M-4.6,-5.6 H4.6 V5.6 H-4.6 Z" />
      <path d="M-6,-8.4 H6 A1.2,1.2 0 0 1 6,-6 H-6 A1.2,1.2 0 0 1 -6,-8.4 Z" />
      <path d="M-6,6 H6 A1.2,1.2 0 0 1 6,8.4 H-6 A1.2,1.2 0 0 1 -6,6 Z" />
    </>
  ),
}

const glyphId = (name: IntentGlyphName) => `intent-glyph-${name}`

/** The glyphs, defined once for the whole map. */
export function IntentGlyphDefs() {
  return (
    <>
      {(Object.keys(GLYPHS) as IntentGlyphName[]).map((name) => (
        <g key={name} id={glyphId(name)}>
          {GLYPHS[name]}
        </g>
      ))}
    </>
  )
}

/** Offset of the ink downstroke, in map units at annotation scale 1. */
const DOWNSTROKE = 0.55
/** The translation that slips a copy to the downstroke position. */
const downstroke = (scale: number) =>
  `translate(${DOWNSTROKE * scale} ${DOWNSTROKE * scale})`
/** Opacity of the ink downstroke: a discreet shadow, not a second outline. */
const DOWNSTROKE_OPACITY = 0.55

interface PenGlyphProps {
  glyph: IntentGlyphName
  x: number
  y: number
  /** Heading in degrees (0 = towards +x). */
  angle?: number
  /** Size of the glyph, in map units per local unit. */
  size: number
  color: string
  /** Annotation scale: line weights follow it. */
  scale: number
  draft?: boolean
  /** Fill of the glyph in place of the colour of the order. */
  fill?: string
  /** Weight of the ink outline, in map units at annotation scale 1. */
  outline?: number
}

/** A glyph in the quill style, centred on (x, y), heading `angle`. */
export function PenGlyph({
  glyph,
  x,
  y,
  angle = 0,
  size,
  color,
  scale,
  draft = false,
  fill,
  outline = 0.7,
}: PenGlyphProps) {
  const local = (weight: number) => (weight * scale) / size
  return (
    <g
      transform={`translate(${x} ${y})`}
      data-intent-glyph={glyph === 'footLeft' ? 'foot' : glyph}
    >
      {!draft && (
        <g transform={`${downstroke(scale)} rotate(${angle}) scale(${size})`}>
          <use
            href={`#${glyphId(glyph)}`}
            fill={INTENT_OUTLINE_COLOR}
            stroke={INTENT_OUTLINE_COLOR}
            opacity={DOWNSTROKE_OPACITY}
            strokeWidth={local(outline + 0.3)}
            strokeLinejoin="round"
          />
        </g>
      )}
      <g transform={`rotate(${angle}) scale(${size})`}>
        <use
          href={`#${glyphId(glyph)}`}
          fill={fill ?? color}
          stroke={INTENT_OUTLINE_COLOR}
          strokeWidth={local(outline)}
          strokeLinejoin="round"
        />
      </g>
    </g>
  )
}

/** A stroke of the pen along a filled outline (see `penStrokePath`), with its downstroke. */
export function PenStroke({
  d,
  color,
  scale,
  draft = false,
  ...data
}: {
  d: string
  color: string
  scale: number
  draft?: boolean
  'data-intent-support-link'?: string
}) {
  return (
    <g {...data}>
      {!draft && (
        <path
          d={d}
          transform={downstroke(scale)}
          opacity={DOWNSTROKE_OPACITY}
          fill={INTENT_OUTLINE_COLOR}
          stroke={INTENT_OUTLINE_COLOR}
          strokeWidth={1.4 * scale}
          strokeLinejoin="round"
          data-intent-outline="true"
        />
      )}
      <path
        d={d}
        fill={color}
        stroke={color}
        strokeWidth={0.8 * scale}
        strokeLinejoin="round"
      />
    </g>
  )
}

/** The turn an order is expected: a round badge, the number only. */
export function TurnBadge({
  x,
  y,
  turnLabel,
  color,
  scale,
  draft = false,
}: {
  x: number
  y: number
  turnLabel: string
  color: string
  scale: number
  draft?: boolean
}) {
  const radius = 8 * scale
  return (
    <g transform={`translate(${x} ${y})`} data-intent-turn={turnLabel}>
      {!draft && (
        <circle
          r={radius}
          cx={DOWNSTROKE * scale}
          cy={DOWNSTROKE * scale}
          opacity={DOWNSTROKE_OPACITY}
          fill={INTENT_OUTLINE_COLOR}
        />
      )}
      <circle
        r={radius}
        fill={color}
        stroke={INTENT_OUTLINE_COLOR}
        strokeWidth={0.7 * scale}
      />
      <text
        textAnchor="middle"
        dominantBaseline="central"
        fill={MAP_PARCHMENT}
        fontSize={10 * scale}
        fontWeight="700"
      >
        {turnLabel}
      </text>
    </g>
  )
}

/**
 * The value of a support, on a shield: the one shape for a defensive and an
 * offensive support, a white one rimmed with the colour for the total a
 * supported army receives.
 */
export function SupportShield({
  x,
  y,
  value,
  color,
  scale,
  label,
  turnLabel,
  light = false,
  draft = false,
}: {
  x: number
  y: number
  value: number
  color: string
  scale: number
  label: string
  turnLabel?: string
  /** White field rimmed with `color`, instead of `color`. */
  light?: boolean
  draft?: boolean
}) {
  return (
    <g transform={`translate(${x} ${y})`} data-intent-support-value={value}>
      <title>{label}</title>
      <PenGlyph
        glyph="shield"
        x={0}
        y={0}
        size={scale}
        scale={scale}
        color={color}
        fill={light ? SHIELD_NUMBER : color}
        draft={draft}
      />
      <text
        y={-1 * scale}
        textAnchor="middle"
        dominantBaseline="central"
        fill={light ? INTENT_OUTLINE_COLOR : MAP_PARCHMENT}
        fontSize={9 * scale}
        fontWeight="700"
      >
        +{value}
      </text>
      {turnLabel && (
        <TurnBadge
          x={10 * scale}
          y={-10 * scale}
          turnLabel={turnLabel}
          color={color}
          scale={0.7 * scale}
          draft={draft}
        />
      )}
    </g>
  )
}

/**
 * The value of an offensive support, written on the bend where its trail of
 * arrows joins the attack: "+N" beside the trail, the turn on a small badge.
 */
export function SupportValue({
  x,
  y,
  angle,
  value,
  color,
  scale,
  label,
  turnLabel,
  draft = false,
}: {
  x: number
  y: number
  /** Heading of the trail there, in degrees (0 = towards +x). */
  angle: number
  value: number
  color: string
  scale: number
  label: string
  turnLabel: string
  draft?: boolean
}) {
  const heading = (angle * Math.PI) / 180
  // The text sits on the left of the trail, the badge behind it.
  const side: [number, number] = [Math.sin(heading), -Math.cos(heading)]
  return (
    <g transform={`translate(${x} ${y})`} data-intent-support-value={value}>
      <title>{label}</title>
      <text
        x={side[0] * 12 * scale}
        y={side[1] * 12 * scale}
        textAnchor="middle"
        dominantBaseline="central"
        fill={color}
        stroke={MAP_PARCHMENT}
        strokeWidth={2.5 * scale}
        paintOrder="stroke"
        fontSize={11 * scale}
        fontWeight="700"
      >
        +{value}
      </text>
      <TurnBadge
        x={(side[0] * 12 - Math.cos(heading) * 16) * scale}
        y={(side[1] * 12 - Math.sin(heading) * 16) * scale}
        turnLabel={turnLabel}
        color={color}
        scale={0.7 * scale}
        draft={draft}
      />
    </g>
  )
}

/** A folded sheet with its lines: the order sheet that follows a group. */
export function SheetGlyph({
  x,
  y,
  size,
  color,
  scale,
  draft = false,
}: {
  x: number
  y: number
  size: number
  color: string
  scale: number
  draft?: boolean
}) {
  return (
    <g transform={`translate(${x} ${y})`}>
      <PenGlyph
        glyph="sheet"
        x={0}
        y={0}
        size={size}
        scale={scale}
        color={color}
        fill={INTENT_SHEET_PARCHMENT}
        draft={draft}
      />
      <path
        transform={`scale(${size})`}
        d="M-2.8,-3 H2.8 M-2.8,-0.6 H2.8 M-2.8,1.8 H2.8 M-2.8,4 H0.6"
        fill="none"
        stroke={color}
        strokeWidth={0.9}
        strokeLinejoin="round"
      />
    </g>
  )
}
