import { useLanguage } from '@/i18n/LanguageContext'
import { memo } from 'react'
import { AmountBadge, CrossMark, HaloLine } from '@/components/MapSupplyMarks'
import { MAP_PARCHMENT, SUPPLY_CUT_COLOR, UNKNOWN_OWNER_COLOR } from '@/lib/map-palette'
import { polylinePoints } from '@/lib/map-svg-geometry'
import { centersAlongPath, pathUntil, polylineMiddle } from '@/lib/supply-layers'
import type { ArmySupplyLine, PlayerId, Point } from '@/types'

/**
 * The supply of each army: one dashed line per draw, in the colour of its
 * owner and labelled with the rations it brings, along the path the engine
 * chose; and one red dashed line per stock the armies of others cut off,
 * stopping at the cell that blocks it.
 */
export const SupplyLinesLayer = memo(function SupplyLinesLayer({
  centers,
  lines,
  playerColors,
  annotationScale,
}: {
  /** Centre of each territory. */
  centers: Map<string, Point>
  lines: ArmySupplyLine[]
  playerColors: Map<PlayerId, string>
  annotationScale: number
}) {
  const { t } = useLanguage()
  const dash = `${7 * annotationScale} ${5 * annotationScale}`

  return (
    <g aria-label={t('map.supplyLines')} data-supply-lines pointerEvents="none">
      {lines.flatMap((line) => {
        const color = playerColors.get(line.owner) ?? UNKNOWN_OWNER_COLOR
        const cuts = line.cuts.map((cut, index) => {
          const points = centersAlongPath(centers, pathUntil(cut.path, cut.at))
          const end = points[points.length - 1]
          if (points.length < 2 || !end) return null
          return (
            <g
              key={`cut-${line.army}-${cut.source}-${index}`}
              data-supply-line-cut={cut.at}
            >
              <title>
                {t('map.supplyLineCut', {
                  army: line.army,
                  at: cut.at,
                  source: cut.source,
                })}
              </title>
              <polyline
                points={polylinePoints(points)}
                fill="none"
                stroke={SUPPLY_CUT_COLOR}
                strokeWidth={3 * annotationScale}
                strokeDasharray={dash}
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              <CrossMark
                at={end}
                arm={5 * annotationScale}
                discRatio={0}
                strokeWidth={3 * annotationScale}
              />
            </g>
          )
        })
        const draws = line.draws.map((draw, index) => {
          const points = centersAlongPath(centers, draw.path)
          const middle = polylineMiddle(points)
          if (!middle) return null
          // An army on its own stock has no line: its label stands aside the army.
          const label: Point =
            points.length === 1
              ? [middle[0] + 24 * annotationScale, middle[1] + 12 * annotationScale]
              : middle
          return (
            <g
              key={`draw-${line.army}-${draw.source}-${index}`}
              data-supply-draw={`${line.army}<-${draw.source}`}
            >
              <title>
                {t('map.supplyDraw', {
                  army: line.army,
                  amount: draw.amount,
                  source: draw.source,
                })}
              </title>
              <HaloLine points={polylinePoints(points)} width={5 * annotationScale} />
              <polyline
                points={polylinePoints(points)}
                fill="none"
                stroke={color}
                strokeWidth={3 * annotationScale}
                strokeDasharray={dash}
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              <circle
                cx={points[0][0]}
                cy={points[0][1]}
                r={4 * annotationScale}
                fill={MAP_PARCHMENT}
                stroke={color}
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
              />
              <AmountBadge
                x={label[0]}
                y={label[1]}
                text={draw.amount}
                color={color}
                scale={annotationScale}
                width={24}
                height={14}
                radius={7}
              />
            </g>
          )
        })
        return [...draws, ...cuts]
      })}
    </g>
  )
})
