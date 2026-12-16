import {
  MAP_INK,
  MAP_PARCHMENT,
  SUPPLY_NEUTRAL_COLOR,
  SUPPLY_SHORTAGE_RED,
} from '@/lib/map-palette'
import {
  SECONDARY_LINE_OPACITY,
  SUPPLY_LINE_STYLES,
  crossPath,
  smoothPath,
  stopBarPath,
  type SupplyLineState,
} from '@/lib/supply-layers'
import type { Point } from '@/types'

/**
 * An ink cross, on a parchment disc unless `discRatio` is 0 (the disc radius
 * is `arm * discRatio`). A given `strokeWidth` is in map units; otherwise the
 * stroke keeps its screen width.
 */
export function CrossMark({
  at,
  arm,
  discRatio = 1.7,
  strokeWidth,
}: {
  at: Point
  arm: number
  discRatio?: number
  strokeWidth?: number
}) {
  return (
    <>
      {discRatio > 0 && (
        <circle
          cx={at[0]}
          cy={at[1]}
          r={arm * discRatio}
          fill={MAP_PARCHMENT}
          fillOpacity="0.9"
          stroke={MAP_INK}
          strokeWidth="2"
          vectorEffect="non-scaling-stroke"
        />
      )}
      <path
        d={crossPath(at, arm)}
        stroke={MAP_INK}
        strokeWidth={strokeWidth ?? 2.5}
        strokeLinecap="round"
        vectorEffect={strokeWidth === undefined ? 'non-scaling-stroke' : undefined}
      />
    </>
  )
}

/**
 * The ink casing under a coloured line, which sets it off the map: a segment
 * from `from` to `to`, or the polyline of an SVG `points` attribute.
 */
export function HaloLine({
  width,
  points,
  from,
  to,
}: {
  width: number
  points?: string
  from?: Point
  to?: Point
}) {
  const style = {
    stroke: MAP_INK,
    strokeOpacity: '0.6',
    strokeWidth: width,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  }
  return from && to ? (
    <line x1={from[0]} y1={from[1]} x2={to[0]} y2={to[1]} {...style} />
  ) : (
    <polyline points={points} fill="none" {...style} />
  )
}

/** A parchment tag centred on (x, y), outlined in `color`, holding a short text. */
export function AmountBadge({
  x,
  y,
  text,
  color,
  scale,
  width,
  height = 13,
  radius = 3,
  fillOpacity,
  dataStock,
}: {
  x: number
  y: number
  text: string | number
  color: string
  scale: number
  /** Width in annotation units, before `scale`. */
  width: number
  height?: number
  radius?: number
  fillOpacity?: string
  dataStock?: number
}) {
  return (
    <>
      <rect
        x={x - (width * scale) / 2}
        y={y - (height * scale) / 2}
        width={width * scale}
        height={height * scale}
        rx={radius * scale}
        fill={MAP_PARCHMENT}
        fillOpacity={fillOpacity}
        stroke={color}
        strokeWidth="1.5"
        vectorEffect="non-scaling-stroke"
      />
      <text
        x={x}
        y={y + 3.5 * scale}
        fontSize={10 * scale}
        fontWeight="700"
        textAnchor="middle"
        fill={MAP_INK}
        data-supply-stock={dataStock}
      >
        {text}
      </text>
    </>
  )
}

/**
 * The bar that ends a cut link or supply line, perpendicular to it at `at`
 * (`angle`: its heading), in the colour of whoever cuts.
 */
export function StopBar({
  at,
  angle,
  half,
  width,
  color,
}: {
  at: Point
  angle: number
  half: number
  width: number
  color: string
}) {
  return (
    <path
      data-supply-stop-bar
      d={stopBarPath(at, angle, half)}
      stroke={color}
      strokeWidth={width}
      strokeLinecap="round"
    />
  )
}

/** Top of a loaf seen from a high three-quarter angle: a slightly oval crust, in a 24-unit box. */
const LOAF_TOP =
  'M2.5 11.5 C2.5 7 7 4.5 12 4.5 C17 4.5 21.5 7 21.5 11.5 C21.5 15 17 17 12 17 C7 17 2.5 15 2.5 11.5 Z'
/** The visible side of the loaf, under the crust. */
const LOAF_SIDE =
  'M2.5 11.5 L2.5 14 C2.5 18 7 20.5 12 20.5 C17 20.5 21.5 18 21.5 14 L21.5 11.5 C21.5 15 17 17 12 17 C7 17 2.5 15 2.5 11.5 Z'
/** The slashes scored on the crust. */
const LOAF_SLASHES = 'M6.5 9 L9 13.2 M10.5 7.6 L13 12 M14.8 9 L17.3 13.2'

/**
 * A loaf of bread seen from above at three-quarters, scored with slashes and
 * crossed out by a bar: the rations an army lacks. Centred on (x, y), `size`
 * wide, in ink: only the players' colours carry meaning.
 */
export function StruckBreadIcon({ x, y, size }: { x: number; y: number; size: number }) {
  return (
    <g
      data-struck-bread
      transform={`translate(${x - size / 2} ${y - size / 2}) scale(${size / 24})`}
      fill="none"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path
        d={LOAF_SIDE}
        stroke={MAP_INK}
        strokeWidth="1.7"
        fill={MAP_INK}
        fillOpacity="0.4"
      />
      <path d={LOAF_TOP} stroke={MAP_INK} strokeWidth="1.7" fill={MAP_PARCHMENT} />
      <path d={LOAF_SLASHES} stroke={MAP_INK} strokeWidth="1.7" />
      <path d="M2 22 L22 2" stroke={MAP_PARCHMENT} strokeWidth="5.5" />
      <path d="M2 22 L22 2" stroke={MAP_INK} strokeWidth="2.3" />
    </g>
  )
}

/**
 * The pastille under an army: the rations it receives over the rations it
 * demands (X/Y). A supplied army has it in ink, outlined in the colour of its
 * owner; a short one (X < Y) has the struck-out loaf and the figures in red,
 * the one red of the supply layers.
 */
export function ReceiptBadge({
  x,
  y,
  received,
  demanded,
  color,
  scale,
}: {
  x: number
  y: number
  received: number
  demanded: number
  color: string
  scale: number
}) {
  const short = received < demanded
  const width = (short ? 52 : 34) * scale
  const height = 16 * scale
  return (
    <g data-supply-receipt={`${received}/${demanded}`} data-supply-short={short}>
      <rect
        x={x - width / 2}
        y={y - height / 2}
        width={width}
        height={height}
        rx={7.5 * scale}
        fill={MAP_PARCHMENT}
        stroke={short ? SUPPLY_SHORTAGE_RED : color}
        strokeWidth="1.5"
        vectorEffect="non-scaling-stroke"
      />
      {short && (
        <StruckBreadIcon x={x - width / 2 + 11 * scale} y={y} size={15 * scale} />
      )}
      <text
        x={short ? x + 9 * scale : x}
        y={y + 3.5 * scale}
        fontSize={10 * scale}
        fontWeight="700"
        textAnchor="middle"
        fill={short ? SUPPLY_SHORTAGE_RED : MAP_INK}
      >
        {received}/{demanded}
      </text>
    </g>
  )
}

/** An empty pastille: an army that asks nothing of the grid. */
export function EmptyBadge({
  x,
  y,
  color,
  scale,
}: {
  x: number
  y: number
  color: string
  scale: number
}) {
  return (
    <circle
      data-supply-free-mark
      cx={x}
      cy={y}
      r={4 * scale}
      fill={MAP_PARCHMENT}
      stroke={color}
      strokeWidth="1.5"
      vectorEffect="non-scaling-stroke"
    />
  )
}

/**
 * A hollow curve, outlined in ink and open in parchment: a link between nodes
 * that carries no supply. Its ends are rounded.
 */
export function HollowPath({ d, width }: { d: string; width: number }) {
  const curve = {
    d,
    fill: 'none',
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  }
  return (
    <>
      <path {...curve} stroke={MAP_INK} strokeWidth={width} />
      <path {...curve} stroke={MAP_PARCHMENT} strokeWidth={width * 0.45} />
    </>
  )
}

/** The head of a mill's destination arrow, pointing at `to`. */
export function ArrowHead({
  from,
  to,
  color,
  scale,
}: {
  from: Point
  to: Point
  color: string
  scale: number
}) {
  const angle = Math.atan2(to[1] - from[1], to[0] - from[0])
  const size = 9 * scale
  const wing = (offset: number): Point => [
    to[0] - size * Math.cos(angle + offset),
    to[1] - size * Math.sin(angle + offset),
  ]
  const [left, right] = [wing(0.45), wing(-0.45)]
  return (
    <polygon
      points={`${to[0]},${to[1]} ${left[0]},${left[1]} ${right[0]},${right[1]}`}
      fill={color}
      stroke={MAP_INK}
      strokeWidth={1}
      strokeLinejoin="round"
      vectorEffect="non-scaling-stroke"
    />
  )
}

/**
 * A supply line in dots: filled dots with an ink casing when supplied, hollow
 * ring dots in the owner's colour (outline, paper centre) when short. A line
 * with no need is neutral grey, a secondary line finer and lighter; neither has
 * a casing.
 */
export function PatternLine({
  points,
  color,
  state,
  scale,
}: {
  /** The cells of the route, a smooth curve passes through each of them. */
  points: Point[]
  color: string
  state: SupplyLineState | 'secondary'
  scale: number
}) {
  const { width, gap } = SUPPLY_LINE_STYLES[state]
  const dots = {
    d: smoothPath(points),
    fill: 'none',
    strokeDasharray: `0.1 ${gap * scale}`,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  }
  const plain = state === 'free' || state === 'secondary'
  const hollow = state === 'short'
  return (
    <>
      {!plain && !hollow && (
        <path
          {...dots}
          stroke={MAP_INK}
          strokeOpacity="0.6"
          strokeWidth={(width + 2) * scale}
        />
      )}
      <path
        {...dots}
        stroke={state === 'free' ? SUPPLY_NEUTRAL_COLOR : color}
        strokeOpacity={state === 'secondary' ? SECONDARY_LINE_OPACITY : undefined}
        strokeWidth={width * scale}
      />
      {hollow && (
        <path {...dots} stroke={MAP_PARCHMENT} strokeWidth={width * 0.46 * scale} />
      )}
    </>
  )
}
