import { memo, useMemo } from 'react'
import { useLanguage } from '@/i18n/LanguageContext'
import { AmountBadge, CrossMark, HaloLine } from '@/components/MapSupplyMarks'
import { MAP_INK, UNKNOWN_OWNER_COLOR } from '@/lib/map-palette'
import type { PlayerId, Point, SupplyGrid } from '@/types'

/** Back-offset of a stock badge from its node, in annotation units. */
const BADGE_OFFSET: Point = [-26, 12]

function ArrowHead({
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

/** A cross on a node held by an enemy army. */
function CutMark({ at, scale }: { at: Point; scale: number }) {
  return (
    <g data-supply-cut-mark>
      <CrossMark at={at} arm={6 * scale} />
    </g>
  )
}

/**
 * The supply grid of every player: links between the nodes of each grid in
 * the owner's colour, the stock of each node, the destination of each mill
 * and the nodes an enemy army cuts off.
 */
export const SupplyGridLayer = memo(function SupplyGridLayer({
  centers,
  grid,
  stocks,
  playerColors,
  annotationScale,
}: {
  /** Centre of each territory. */
  centers: Map<string, Point>
  grid: SupplyGrid
  /** Stock of each territory (`resources` of the state). */
  stocks: Map<string, number>
  playerColors: Map<PlayerId, string>
  annotationScale: number
}) {
  const { t } = useLanguage()
  const ownerByNode = useMemo(() => {
    const owners = new Map<string, PlayerId>()
    for (const owned of grid.grids) {
      for (const node of owned.nodes) if (!owners.has(node)) owners.set(node, owned.owner)
    }
    return owners
  }, [grid])
  const colorOf = (owner: PlayerId) => playerColors.get(owner) ?? UNKNOWN_OWNER_COLOR

  return (
    <g aria-label={t('map.supplyGrid')} data-supply-grid pointerEvents="none">
      {grid.grids.flatMap((owned) =>
        owned.links.map((link) => {
          const a = centers.get(link.a)
          const b = centers.get(link.b)
          if (!a || !b) return null
          return (
            <g
              key={`${owned.owner}-${link.a}-${link.b}`}
              data-supply-link={`${link.a}-${link.b}`}
            >
              <HaloLine from={a} to={b} width={4 * annotationScale} />
              <line
                x1={a[0]}
                y1={a[1]}
                x2={b[0]}
                y2={b[1]}
                stroke={colorOf(owned.owner)}
                strokeWidth={2.2 * annotationScale}
                strokeLinecap="round"
              />
            </g>
          )
        }),
      )}
      {grid.mills.map((mill) => {
        const from = centers.get(mill.mill)
        const to = centers.get(mill.destination)
        if (!from || !to) return null
        const owner = ownerByNode.get(mill.mill)
        const color = owner ? colorOf(owner) : UNKNOWN_OWNER_COLOR
        return (
          <g key={`mill-${mill.mill}`} data-supply-mill={mill.mill}>
            <line
              x1={from[0]}
              y1={from[1]}
              x2={to[0]}
              y2={to[1]}
              stroke={color}
              strokeWidth={2.5 * annotationScale}
              strokeDasharray={`${6 * annotationScale} ${4 * annotationScale}`}
              strokeLinecap="round"
            />
            <ArrowHead from={from} to={to} color={color} scale={annotationScale} />
          </g>
        )
      })}
      {grid.grids.flatMap((owned) =>
        owned.nodes.map((node) => {
          const center = centers.get(node)
          if (!center) return null
          const stock = stocks.get(node) ?? 0
          const color = colorOf(owned.owner)
          const x = center[0] + BADGE_OFFSET[0] * annotationScale
          const y = center[1] + BADGE_OFFSET[1] * annotationScale
          return (
            <g
              key={`${owned.owner}-${node}`}
              data-supply-node={node}
              data-supply-owner={owned.owner}
            >
              <title>{t('map.supplyGridNode', { owner: owned.owner, stock })}</title>
              <circle
                cx={center[0]}
                cy={center[1]}
                r={3.5 * annotationScale}
                fill={color}
                stroke={MAP_INK}
                strokeWidth="1"
                vectorEffect="non-scaling-stroke"
              />
              <AmountBadge
                x={x}
                y={y}
                text={stock}
                color={color}
                scale={annotationScale}
                width={22}
                dataStock={stock}
              />
            </g>
          )
        }),
      )}
      {grid.cuts.map((cut) => {
        const center = centers.get(cut.node)
        if (!center) return null
        return (
          <g key={`cut-${cut.owner}-${cut.node}`} data-supply-cut={cut.node}>
            <title>{t('map.supplyGridCut', { owner: cut.owner, by: cut.by })}</title>
            <CutMark at={center} scale={annotationScale} />
          </g>
        )
      })}
    </g>
  )
})
