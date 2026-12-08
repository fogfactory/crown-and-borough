import { MAP_INK, MAP_PARCHMENT, SUPPLY_CUT_COLOR } from '@/lib/map-palette'
import { crossPath } from '@/lib/supply-layers'
import type { Point } from '@/types'

/**
 * A red cross, on a parchment disc unless `discRatio` is 0 (the disc radius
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
          stroke={SUPPLY_CUT_COLOR}
          strokeWidth="2"
          vectorEffect="non-scaling-stroke"
        />
      )}
      <path
        d={crossPath(at, arm)}
        stroke={SUPPLY_CUT_COLOR}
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
