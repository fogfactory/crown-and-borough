import { useLanguage } from '@/i18n/LanguageContext'
import { memo } from 'react'
import {
  AmountBadge,
  EmptyBadge,
  PatternLine,
  ReceiptBadge,
  StopBar,
} from '@/components/MapSupplyMarks'
import {
  MAP_PARCHMENT,
  SUPPLY_NEUTRAL_COLOR,
  UNKNOWN_OWNER_COLOR,
} from '@/lib/map-palette'
import { polylinePoints } from '@/lib/map-svg-geometry'
import {
  centersAlongPath,
  cutterColor,
  supplyLineState,
  trimPolylineEnd,
} from '@/lib/supply-layers'
import type { ArmySupplyLine, PlayerId, Point } from '@/types'

/** Clear space left before the cell of the army that cuts a line, in annotation units. */
const STOP_GAP = 16

/** Offset of the pastille of what a node gives, from its icon: just below it, above the name. */
const TAKEN_OFFSET: Point = [0, 15]

/** Offset of the pastille of what an army receives, under the middle of its icon. */
const ARMY_PASTILLE_OFFSET = 22

/**
 * The supply of each army, in dots. The main line (to the nearest stock the
 * army draws on) is drawn above the grid layer, in the colour of its owner and
 * in the pattern of its state: medium dots when it is fed, larger and denser
 * dots with the struck-out loaf and the rations it lacks when it is short, fine
 * grey dots when it asks nothing of the grid. It ends on the army icon, with
 * the rations received under it, and each stock it draws from carries a
 * pastille of what the armies took from it. A line the armies of others cut is
 * interrupted on both sides of the cell they hold, with a bar of the colour of
 * the cutter at each end. The secondary lines (the other stocks the army draws
 * on, finer and lighter) are drawn apart, below the grid layer.
 */
export const SupplyLinesLayer = memo(function SupplyLinesLayer({
  centers,
  armyPoints,
  lines,
  playerColors,
  annotationScale,
  part,
}: {
  /** Anchor of each territory: its node icon when it has one, else its centre. */
  centers: Map<string, Point>
  /** Middle of the army icon of each territory that holds an army. */
  armyPoints: Map<string, Point>
  lines: ArmySupplyLine[]
  playerColors: Map<PlayerId, string>
  annotationScale: number
  /**
   * `main` lines go above the grid layer, `secondary` ones below it, and the
   * `pastilles` (what each army receives, what each node gives) above the pieces.
   */
  part: 'main' | 'secondary' | 'pastilles'
}) {
  const { t } = useLanguage()
  const colorOf = (owner: PlayerId) => playerColors.get(owner) ?? UNKNOWN_OWNER_COLOR

  /** The cells of a path as points, ending on the icon of the army. */
  const chainPoints = (path: string[], army: string): Point[] => {
    const points = centersAlongPath(centers, path)
    const icon = armyPoints.get(army)
    if (!icon) return points
    return path.length === 1 ? [...points, icon] : [...points.slice(0, -1), icon]
  }

  if (part === 'secondary') {
    return (
      <g
        aria-label={t('map.supplyLines')}
        data-supply-lines-secondary
        pointerEvents="none"
      >
        {lines.flatMap((line) =>
          line.draws.slice(1).map((draw, index) => {
            const points = chainPoints(draw.path, line.army)
            if (points.length < 2) return null
            return (
              <g
                key={`secondary-${line.army}-${draw.source}-${index}`}
                data-supply-secondary={`${line.army}<-${draw.source}`}
              >
                <PatternLine
                  points={polylinePoints(points)}
                  color={colorOf(line.owner)}
                  state="secondary"
                  scale={annotationScale}
                />
              </g>
            )
          }),
        )}
      </g>
    )
  }

  if (part === 'pastilles') {
    // What the armies take from each stock, by stock.
    const taken = new Map<string, { amount: number; owner: PlayerId }>()
    for (const line of lines) {
      for (const draw of line.draws) {
        if (draw.amount === 0) continue
        const known = taken.get(draw.source)
        taken.set(draw.source, {
          amount: (known?.amount ?? 0) + draw.amount,
          owner: line.owner,
        })
      }
    }

    return (
      <g aria-label={t('map.supplyLines')} data-supply-pastilles pointerEvents="none">
        {lines.map((line) => {
          const state = supplyLineState(line)
          const icon = armyPoints.get(line.army) ?? centers.get(line.army)
          if (!icon) return null
          const at: Point = [icon[0], icon[1] + ARMY_PASTILLE_OFFSET * annotationScale]
          const received = line.draws.reduce((sum, draw) => sum + draw.amount, 0)
          if (state === 'free') {
            return line.draws.length > 0 ? (
              <EmptyBadge
                key={`free-${line.army}`}
                x={at[0]}
                y={at[1]}
                color={SUPPLY_NEUTRAL_COLOR}
                scale={annotationScale}
              />
            ) : null
          }
          return (
            <g key={`receipt-${line.army}`}>
              <title>
                {t('map.supplyReceipt', {
                  army: line.army,
                  received,
                  demanded: line.need,
                })}
              </title>
              <ReceiptBadge
                x={at[0]}
                y={at[1]}
                received={received}
                demanded={line.need}
                color={colorOf(line.owner)}
                scale={annotationScale}
              />
            </g>
          )
        })}
        {Array.from(taken, ([source, { amount, owner }]) => {
          const at = centers.get(source)
          if (!at) return null
          return (
            <g key={`taken-${source}`} data-supply-taken={source}>
              <AmountBadge
                x={at[0] + TAKEN_OFFSET[0] * annotationScale}
                y={at[1] + TAKEN_OFFSET[1] * annotationScale}
                text={`-${amount}`}
                color={colorOf(owner)}
                scale={annotationScale}
                width={22}
                dataStock={amount}
              />
            </g>
          )
        })}
      </g>
    )
  }

  return (
    <g aria-label={t('map.supplyLines')} data-supply-lines pointerEvents="none">
      {lines.flatMap((line) => {
        const color = colorOf(line.owner)
        const state = supplyLineState(line)
        const cuts = line.cuts.map((cut, index) => {
          const points = chainPoints(cut.path, line.army)
          const at = centers.get(cut.at)
          const split = points.findIndex(
            (point) => point[0] === at?.[0] && point[1] === at?.[1],
          )
          if (!at || split < 1 || split >= points.length - 1) return null
          const barColor = cutterColor(cut.by, playerColors)
          // Interrupted on both sides of the cell held by the cutter, a bar at each end.
          const before = trimPolylineEnd(
            points.slice(0, split + 1),
            STOP_GAP * annotationScale,
          )
          const after = trimPolylineEnd(
            points.slice(split).reverse(),
            STOP_GAP * annotationScale,
          )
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
              {[before, after].map((side, sideIndex) =>
                side ? (
                  <g key={sideIndex}>
                    <PatternLine
                      points={polylinePoints(side.points)}
                      color={color}
                      state="fed"
                      scale={annotationScale}
                    />
                    <StopBar
                      at={side.tip}
                      angle={side.angle}
                      half={6 * annotationScale}
                      width={3 * annotationScale}
                      color={barColor}
                    />
                  </g>
                ) : null,
              )}
            </g>
          )
        })
        const main = line.draws[0]
        const points = main ? chainPoints(main.path, line.army) : []
        const received = line.draws.reduce((sum, draw) => sum + draw.amount, 0)
        const mainLine = main && points.length > 1 && (
          <g
            key={`draw-${line.army}-${main.source}`}
            data-supply-draw={`${line.army}<-${main.source}`}
            data-supply-state={state}
          >
            <title>
              {t('map.supplyDraw', {
                army: line.army,
                amount: received,
                source: main.source,
              })}
            </title>
            <PatternLine
              points={polylinePoints(points)}
              color={color}
              state={state}
              scale={annotationScale}
            />
            <circle
              cx={points[0][0]}
              cy={points[0][1]}
              r={4 * annotationScale}
              fill={MAP_PARCHMENT}
              stroke={state === 'free' ? SUPPLY_NEUTRAL_COLOR : color}
              strokeWidth="2"
              vectorEffect="non-scaling-stroke"
            />
          </g>
        )
        return [mainLine, ...cuts]
      })}
    </g>
  )
})
