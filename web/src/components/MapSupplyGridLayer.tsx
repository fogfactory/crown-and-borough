import { memo, useMemo } from 'react'
import { useLanguage } from '@/i18n/LanguageContext'
import { ArrowHead, HollowPath, StopBar } from '@/components/MapSupplyMarks'
import { MAP_INK, UNKNOWN_OWNER_COLOR } from '@/lib/map-palette'
import {
  centersAlongPath,
  cutterColor,
  smoothPath,
  trimPolylineEnd,
} from '@/lib/supply-layers'
import type { PlayerId, Point, SupplyGrid } from '@/types'

/** Clear space left around an enemy army where a link of the grid is cut, in annotation units. */
const CUT_GAP = 26

/**
 * The supply grid of every player: active links between the nodes of each
 * grid as solid lines in the owner's colour, inactive links (between two
 * players, or toward a neutral settlement) as hollow ink lines, links cut by
 * an enemy army interrupted on both sides of it, the dot of each node (a node an
 * enemy army occupies stays one, cut off from the grids) and
 * the destination of each mill. A link may cross uncontrolled territories.
 */
export const SupplyGridLayer = memo(function SupplyGridLayer({
  centers,
  grid,
  playerColors,
  annotationScale,
}: {
  /** Anchor of each territory: its node icon when it has one, else its centre. */
  centers: Map<string, Point>
  grid: SupplyGrid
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
  /** A node: its dot on the icon of its castle, village or depot. */
  const nodeMark = (node: string, owner: PlayerId) => {
    const center = centers.get(node)
    if (!center) return null
    return (
      <g key={`${owner}-${node}`} data-supply-node={node} data-supply-owner={owner}>
        <title>{t('map.supplyGridNode', { owner })}</title>
        <circle
          cx={center[0]}
          cy={center[1]}
          r={3.5 * annotationScale}
          fill={colorOf(owner)}
          stroke={MAP_INK}
          strokeWidth="1"
          vectorEffect="non-scaling-stroke"
        />
      </g>
    )
  }

  return (
    <g aria-label={t('map.supplyGrid')} data-supply-grid pointerEvents="none">
      {grid.inactive.map((link) => {
        const points = centersAlongPath(centers, [link.a, ...(link.via ?? []), link.b])
        if (points.length < 2) return null
        return (
          <g
            key={`inactive-${link.a}-${link.b}`}
            data-supply-inactive-link={`${link.a}-${link.b}`}
          >
            <HollowPath d={smoothPath(points)} width={5.4 * annotationScale} />
          </g>
        )
      })}
      {grid.grids.flatMap((owned) =>
        owned.links.map((link) => {
          const points = centersAlongPath(centers, [link.a, ...(link.via ?? []), link.b])
          if (points.length < 2) return null
          const d = smoothPath(points)
          return (
            <g
              key={`${owned.owner}-${link.a}-${link.b}`}
              data-supply-link={`${link.a}-${link.b}`}
            >
              <path
                d={d}
                fill="none"
                stroke={MAP_INK}
                strokeOpacity="0.6"
                strokeWidth={5.4 * annotationScale}
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              <path
                d={d}
                fill="none"
                stroke={colorOf(owned.owner)}
                strokeWidth={3 * annotationScale}
                strokeLinecap="round"
                strokeLinejoin="round"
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
        owned.nodes.map((node) => nodeMark(node, owned.owner)),
      )}
      {grid.cuts.map((cut) => {
        const end = centers.get(cut.node)
        if (!end) return null
        const barColor = cutterColor(cut.by, playerColors)
        return (
          <g key={`cut-${cut.owner}-${cut.node}`} data-supply-cut={cut.node}>
            <title>{t('map.supplyGridCut', { owner: cut.owner, by: cut.by })}</title>
            {cut.neighbors.map((neighbor) => {
              const start = centers.get(neighbor)
              const stub =
                start && trimPolylineEnd([start, end], CUT_GAP * annotationScale)
              if (!start || !stub) return null
              const d = smoothPath(stub.points)
              return (
                <g key={neighbor} data-supply-cut-link={`${neighbor}-${cut.node}`}>
                  <path
                    d={d}
                    fill="none"
                    stroke={MAP_INK}
                    strokeOpacity="0.6"
                    strokeWidth={5.4 * annotationScale}
                    strokeLinecap="round"
                  />
                  <path
                    d={d}
                    fill="none"
                    stroke={colorOf(cut.owner)}
                    strokeWidth={3 * annotationScale}
                    strokeLinecap="round"
                  />
                  <StopBar
                    at={stub.tip}
                    angle={stub.angle}
                    half={7 * annotationScale}
                    width={3.2 * annotationScale}
                    color={barColor}
                  />
                </g>
              )
            })}
          </g>
        )
      })}
      {grid.cuts.filter((cut) => cut.isNode).map((cut) => nodeMark(cut.node, cut.owner))}
    </g>
  )
})
