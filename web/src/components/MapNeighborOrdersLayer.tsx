import { memo } from 'react'
import { MAP_INK, MAP_PAPER } from '@/lib/map-palette'
import type { Point } from '@/types'

/** Where the badge sits between the two centres: nearer the neighbour, on the border side. */
const BADGE_RATIO = 0.55

/**
 * The orders the selected army can send to each neighbouring territory, as a
 * badge of letters (A attack, S support, M manoeuvre, separated by slashes) on
 * the way to it. The badges are ink on paper: colour only tells the players
 * apart. A neighbour met across a point lake (a corner contact) has its badge
 * centred on that point.
 */
export const NeighborOrdersLayer = memo(function NeighborOrdersLayer({
  origin,
  centers,
  orders,
  lakePoints,
  annotationScale,
}: {
  origin: Point
  centers: Map<string, Point>
  /** Verbs of the orders reaching each neighbour, from the engine's border kinds. */
  orders: Map<string, string[]>
  /** The point lake shared with a neighbour, by neighbour: where its badge sits. */
  lakePoints?: Map<string, Point>
  annotationScale: number
}) {
  return (
    <g data-neighbor-orders pointerEvents="none">
      {[...orders].map(([id, verbs]) => {
        const center = centers.get(id)
        if (!center) return null
        const lake = lakePoints?.get(id)
        const x = lake ? lake[0] : origin[0] + (center[0] - origin[0]) * BADGE_RATIO
        const y = lake ? lake[1] : origin[1] + (center[1] - origin[1]) * BADGE_RATIO
        const label = verbs.join('/')
        const width = (8 + label.length * 7) * annotationScale
        const height = 16 * annotationScale
        return (
          <g key={id} data-neighbor-orders-to={id} data-orders={label}>
            <rect
              x={x - width / 2}
              y={y - height / 2}
              width={width}
              height={height}
              rx={height / 2}
              fill={MAP_PAPER}
              stroke={MAP_INK}
              strokeWidth="1"
              vectorEffect="non-scaling-stroke"
            />
            <text
              x={x}
              y={y}
              textAnchor="middle"
              dominantBaseline="central"
              fontSize={11 * annotationScale}
              fontWeight="700"
              letterSpacing={annotationScale}
              fill={MAP_INK}
            >
              {label}
            </text>
          </g>
        )
      })}
    </g>
  )
})
