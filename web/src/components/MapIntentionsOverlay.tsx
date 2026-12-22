import { useLanguage } from '@/i18n/LanguageContext'
import {
  attackingSupported,
  borderSlotPoint,
  type DefensiveSupport,
  supportTotals,
  type Intention,
  type IntentSegment,
} from '@/lib/intent-overlay'
import {
  attackCurve,
  borderCenter,
  lineSamples,
  marksAlong,
  markAt,
  nearestOnPath,
  penStrokePath,
  polylineLength,
  routeRuns,
  sideStep,
  spreadBadges,
  trimPolyline,
  tributaryCurve,
  borderCrossing,
  type BadgeSpot,
  type BorderLink,
} from '@/lib/intent-marks'
import { BANNER_HEIGHT, BANNER_WIDTH, FIGURE_HEAD_TOP } from '@/lib/heraldry'
import { BANNER_LIFT } from '@/components/MapHeraldry'
import { IntentCardTag } from '@/components/MapMarkers'
import {
  PenGlyph,
  PenStroke,
  SupportValue,
  SheetGlyph,
  SupportShield,
  TurnBadge,
} from '@/components/MapIntentGlyphs'
import {
  DRAFT_INTENTION_OPACITY,
  INTENT_OUTLINE_COLOR,
  MAP_PARCHMENT,
  NEUTRAL_ARMY_COLOR,
} from '@/lib/map-palette'
import { CrossMark } from '@/components/MapSupplyMarks'
import type { Point } from '@/types'

/** Heading of a torch, in degrees: a torch held at an angle, not upright. */
const TORCH_ANGLE = 38
/** Spacing of the marks along a trail, in map units at annotation scale 1. */
const FOOT_SPACING = 8
const BARQUE_SPACING = 26
const CART_SPACING = 42
/** An attack is a line of small swords, a support a line of arrows (they are wider apart). */
const SWORD_SPACING = 20
const ARROW_SPACING = 20

/** The marks of the leg a noble rides: the pawn and the name of the noble. */
function NobleMark({
  x,
  y,
  nobles,
  color,
  scale,
  draft,
}: {
  x: number
  y: number
  nobles: string[]
  color: string
  scale: number
  draft: boolean
}) {
  const named = nobles.filter((noble) => noble !== '*')
  return (
    <g data-intent-nobles={nobles.join(',')}>
      <title>{named.length > 0 ? named.join(', ') : '*'}</title>
      <PenGlyph
        glyph="pawn"
        x={x}
        y={y}
        size={0.95 * scale}
        scale={scale}
        color={color}
        draft={draft}
      />
      {named.length > 0 && (
        <text
          x={x + 9 * scale}
          y={y + 2 * scale}
          fill={color}
          fontSize={9 * scale}
          fontWeight="700"
          textAnchor="start"
          stroke={MAP_PARCHMENT}
          strokeWidth={2.5 * scale}
          paintOrder="stroke"
        >
          {named.join(' ')}
        </text>
      )}
    </g>
  )
}

/** Where an army stands on the map: what the defensive supports it receives are drawn against. */
export interface ArmyPack {
  /** Foot of the flag bearer, in map units. */
  foot: [number, number]
  owner: string
}

/**
 * A defensive support: a thin pen stroke from the supporting army to the
 * border of the supported territory, ending in a shield with its value.
 */
function DefensiveSupportMark({
  support,
  from,
  color,
  scale,
  draft,
  label,
  turnLabel,
}: {
  support: DefensiveSupport
  from: [number, number]
  color: string
  scale: number
  draft: boolean
  label: string
  turnLabel: string
}) {
  const border = borderSlotPoint(support.link, support.slot, support.slots)
  // The shield stands inside the supported territory, past the border.
  const anchor: [number, number] = [
    border[0] + support.link.inward[0] * 12 * scale,
    border[1] + support.link.inward[1] * 12 * scale,
  ]
  return (
    <g data-intent-defensive-support={support.supported}>
      <PenStroke
        d={penStrokePath(lineSamples(from, anchor), 2.2 * scale)}
        color={color}
        scale={scale}
        draft={draft}
        data-intent-support-link="true"
      />
      <SupportShield
        x={anchor[0]}
        y={anchor[1]}
        value={support.value}
        color={color}
        scale={scale * 0.8}
        label={label}
        turnLabel={turnLabel}
        draft={draft}
      />
    </g>
  )
}

/** Scale of the shield that adds up the supports, relative to a support's own shield. */
const TOTAL_SHIELD_SCALE = 0.65

/**
 * The sum of the supports a supported army receives: a small white shield
 * rimmed with its owner's colour, right of its flag.
 */
function SupportTotal({
  pack,
  color,
  total,
  crossed,
  scale,
}: {
  pack: ArmyPack
  /** Colour of the army's owner. */
  color: string
  total: number
  /** The army attacks: it cannot be defended, the shield is struck through. */
  crossed: boolean
  scale: number
}) {
  const x = pack.foot[0] + (BANNER_WIDTH + 7) * scale
  const y = pack.foot[1] + (FIGURE_HEAD_TOP - BANNER_LIFT - BANNER_HEIGHT / 2) * scale
  return (
    <g data-intent-support-total={total}>
      <SupportShield
        x={x}
        y={y}
        value={total}
        color={color}
        scale={scale * TOTAL_SHIELD_SCALE}
        light
        label={`+${total}`}
      />
      {crossed && (
        <g data-intent-support-crossed="true">
          <CrossMark at={[x, y]} arm={6 * scale} discRatio={0} strokeWidth={2 * scale} />
        </g>
      )}
    </g>
  )
}

/**
 * The sum of the defensive supports each supported army receives, on a small
 * shield beside its flag. Drawn under the live layer.
 */
export function SupportTotalsLayer({
  intentions,
  armyPacks,
  playerColors,
  annotationScale,
}: {
  intentions: Intention[]
  armyPacks: Map<string, ArmyPack>
  playerColors: Map<string, string>
  annotationScale: number
}) {
  const totals = supportTotals(intentions)
  if (totals.size === 0) return null
  const crossed = attackingSupported(intentions)
  return (
    <g pointerEvents="none" data-intent-support-totals="true">
      {Array.from(totals, ([territory, total]) => {
        const pack = armyPacks.get(territory)
        return pack ? (
          <SupportTotal
            key={territory}
            pack={pack}
            color={playerColors.get(pack.owner) ?? NEUTRAL_ARMY_COLOR}
            total={total}
            crossed={crossed.has(territory)}
            scale={annotationScale}
          />
        ) : null
      })}
    </g>
  )
}

/** A cross on a cell of a transfer where another army would take the stock. */
function InterceptionMark({
  at,
  scale,
  label,
}: {
  at: Point
  scale: number
  label: string
}) {
  return (
    <g data-transfer-interception>
      <title>{label}</title>
      <CrossMark at={at} arm={5 * scale} discRatio={1.8} />
    </g>
  )
}

/** The path a trail follows: the leg itself, or the cells a transfer crosses. */
function legPath(segment: IntentSegment): Point[] {
  return [segment.from, ...(segment.via ?? []), segment.to]
}

/**
 * Where the turn badge of a leg sits, with the way it is nudged when it
 * touches another one; null for the legs whose badge is on a shield.
 */
function badgeSpot(
  intention: Intention,
  segment: IntentSegment | undefined,
  segmentIndex: number,
  scale: number,
  attackPath: Point[] | undefined,
): BadgeSpot | null {
  if (!segment) {
    return {
      at: [intention.from[0] + 44 * scale, intention.from[1] - 10 * scale],
      normal: [0, 1],
    }
  }
  if (segment.defensive || segment.offensive) return null
  if (segment.kind === 'loop') {
    const direction = segmentIndex % 2 === 0 ? 1 : -1
    return {
      at: [segment.from[0] - direction * 16 * scale, segment.from[1] - 22 * scale],
      normal: [1, 0],
    }
  }
  const path = attackPath ?? legPath(segment)
  const end = markAt(path, Math.max(0, polylineLength(path) - 12 * scale))
  const heading = (end.angle * Math.PI) / 180
  return {
    at: [end.x, end.y],
    normal: [-Math.sin(heading), Math.cos(heading)],
  }
}

export function IntentionsOverlay({
  intentions,
  annotationScale,
  intentionsColor,
  borderLinks = [],
}: {
  intentions: Intention[]
  annotationScale: number
  intentionsColor: string
  /** The borders as links between territories (see `borderLinks`). */
  borderLinks?: BorderLink[]
}) {
  const { t } = useLanguage()
  if (intentions.length === 0) return null

  const scale = annotationScale
  // The badges of every order, nudged apart where they would touch.
  // The curved path of each attack, computed once: by segment for its swords
  // and badge, and by army, target and turn for the trail of an offensive
  // support, which joins the line of the attack it backs.
  const attackOf = new Map<IntentSegment, Point[]>()
  const attackBacked = new Map<string, Point[]>()
  for (const intention of intentions) {
    for (const segment of intention.segments) {
      if (segment.kind !== 'attack') continue
      const between = borderLinks.filter(
        (link) =>
          link.between.includes(intention.position) &&
          link.between.includes(segment.target ?? ''),
      )
      const path = attackCurve(segment.from, segment.to, borderCenter(between))
      attackOf.set(segment, path)
      attackBacked.set(`${intention.position}>${segment.target}:${intention.turn}`, path)
    }
  }
  const spotKeys: string[] = []
  const spots: BadgeSpot[] = []
  intentions.forEach((intention, index) => {
    const legs: Array<IntentSegment | undefined> =
      intention.segments.length === 0 ? [undefined] : intention.segments
    legs.forEach((segment, segmentIndex) => {
      const spot = badgeSpot(
        intention,
        segment,
        segmentIndex,
        scale,
        segment && attackOf.get(segment),
      )
      if (!spot) return
      spotKeys.push(`${index}-${segmentIndex}`)
      spots.push(spot)
    })
  })
  const badgeAt = new Map(
    spreadBadges(spots, 17 * scale).map((point, i) => [spotKeys[i], point] as const),
  )

  return (
    <g aria-label={t('map.intentionsOverlay')} pointerEvents="none">
      {intentions.map((intention, index) => {
        const isDraft = intention.source === 'draft'
        const color = intention.color ?? intentionsColor
        const badge = (segmentIndex: number) => {
          const at = badgeAt.get(`${index}-${segmentIndex}`)
          return at ? (
            <TurnBadge
              x={at[0]}
              y={at[1]}
              turnLabel={intention.turnLabel}
              color={color}
              scale={scale}
              draft={isDraft}
            />
          ) : null
        }
        // The marks of a leg sit beside its trail: the pawn of the nobles,
        // then the order sheet, set back along `step`.
        const carrierMarks = (
          segment: IntentSegment,
          x: number,
          y: number,
          step: Point,
        ) => (
          <>
            {segment.nobles && (
              <NobleMark
                x={x}
                y={y}
                nobles={segment.nobles}
                color={color}
                scale={scale}
                draft={isDraft}
              />
            )}
            {segment.carriesChain && (
              <g data-intent-chain="true">
                <title>{t('map.chainCarrier')}</title>
                <SheetGlyph
                  x={segment.nobles ? x + step[0] : x}
                  y={segment.nobles ? y + step[1] : y}
                  size={0.95 * scale}
                  color={color}
                  scale={scale}
                  draft={isDraft}
                />
              </g>
            )}
          </>
        )

        return (
          <g
            key={`${intention.armyTerritory}-${index}`}
            opacity={isDraft ? DRAFT_INTENTION_OPACITY : 1}
            data-intent-draft={isDraft || undefined}
          >
            <title>
              {intention.nobleCode ? `${intention.nobleCode} · ` : ''}
              {intention.label}
            </title>
            {intention.segments.map((segment, segmentIndex) => {
              if (segment.kind === 'loop') {
                const radius = 12 * scale
                const direction = segmentIndex % 2 === 0 ? 1 : -1
                const sweep = direction === 1 ? 0 : 1
                const path = `M ${segment.from[0] + radius * direction} ${segment.from[1]} A ${radius} ${radius} 0 1 ${sweep} ${segment.from[0]} ${segment.from[1] - radius}`
                return (
                  <g key={segmentIndex}>
                    {!isDraft && (
                      <path
                        d={path}
                        data-intent-outline="true"
                        fill="none"
                        stroke={INTENT_OUTLINE_COLOR}
                        strokeWidth={4.5 * scale}
                        strokeLinecap="round"
                      />
                    )}
                    <path
                      d={path}
                      fill="none"
                      stroke={color}
                      strokeWidth={2.5 * scale}
                      strokeLinecap="round"
                      markerEnd="url(#intent-arrow)"
                    />
                    {badge(segmentIndex)}
                    {carrierMarks(
                      segment,
                      segment.from[0] + direction * 30 * scale,
                      segment.from[1] - 8 * scale,
                      [direction * 22 * scale, 0],
                    )}
                  </g>
                )
              }
              if (segment.defensive) {
                return (
                  <g key={segmentIndex}>
                    <DefensiveSupportMark
                      support={segment.defensive}
                      from={segment.from}
                      color={color}
                      scale={scale}
                      draft={isDraft}
                      label={intention.label}
                      turnLabel={intention.turnLabel}
                    />
                  </g>
                )
              }
              if (segment.offensive) {
                const support = segment.offensive
                const backed = attackBacked.get(
                  `${support.supported}>${support.destination}:${intention.turn}`,
                )
                // The trail of arrows runs from the supporting army and joins
                // the line of the attack it backs, arriving along it (the way
                // the swords point). Without that attack on the map, it aims
                // at the army it would back.
                const joinOn = backed
                  ? nearestOnPath(backed, support.origin, 0.4, 0.75)
                  : {
                      x: support.arrowEnd[0],
                      y: support.arrowEnd[1],
                      angle:
                        (Math.atan2(
                          support.arrowEnd[1] - support.origin[1],
                          support.arrowEnd[0] - support.origin[0],
                        ) *
                          180) /
                        Math.PI,
                    }
                // The trail runs beside the line, on the supporter's side, in
                // the same axis as the swords, so that it does not hide them.
                const [nx, ny] = sideStep(joinOn.angle, 1)
                const towards =
                  (support.origin[0] - joinOn.x) * nx +
                    (support.origin[1] - joinOn.y) * ny >=
                  0
                    ? 1
                    : -1
                const join = backed
                  ? {
                      ...joinOn,
                      x: joinOn.x + nx * towards * 11 * scale,
                      y: joinOn.y + ny * towards * 11 * scale,
                    }
                  : joinOn
                const reach = Math.hypot(
                  join.x - support.origin[0],
                  join.y - support.origin[1],
                )
                const curve = tributaryCurve(support.origin, join, reach * 0.4)
                // The last arrow lies on the join, in the axis of the swords.
                const heading = (join.angle * Math.PI) / 180
                const marks = [
                  ...marksAlong(
                    trimPolyline(curve, 14 * scale, 20 * scale),
                    ARROW_SPACING * scale,
                  ),
                  {
                    x: join.x - Math.cos(heading) * 4 * scale,
                    y: join.y - Math.sin(heading) * 4 * scale,
                    angle: join.angle,
                  },
                ]
                // The value is written on the final bend of the trail.
                const onBend = curve[Math.floor(curve.length * 0.78)]
                const afterBend = curve[Math.floor(curve.length * 0.78) + 1]
                return (
                  <g key={segmentIndex} data-intent-affluent={support.destination}>
                    {marks.map((mark, markIndex) => (
                      <PenGlyph
                        key={markIndex}
                        glyph="arrow"
                        x={mark.x}
                        y={mark.y}
                        angle={mark.angle}
                        size={0.5 * scale}
                        color={color}
                        scale={scale}
                        draft={isDraft}
                      />
                    ))}
                    <SupportValue
                      x={onBend[0]}
                      y={onBend[1]}
                      angle={
                        (Math.atan2(afterBend[1] - onBend[1], afterBend[0] - onBend[0]) *
                          180) /
                        Math.PI
                      }
                      value={support.value}
                      color={color}
                      scale={scale}
                      label={intention.label}
                      turnLabel={intention.turnLabel}
                      draft={isDraft}
                    />
                  </g>
                )
              }

              if (segment.kind === 'attack') {
                const path = attackOf.get(segment)
                if (!path) return null
                const badgeSpotAt = badgeAt.get(`${index}-${segmentIndex}`)
                const swords = marksAlong(
                  trimPolyline(path, 14 * scale, 20 * scale),
                  SWORD_SPACING * scale,
                )
                const along = markAt(path, polylineLength(path) * 0.4)
                const aside = sideStep(along.angle, 15 * scale)
                return (
                  <g key={segmentIndex} data-intent-attack="true">
                    {swords.map((mark, markIndex) => (
                      <PenGlyph
                        key={markIndex}
                        glyph="sword"
                        x={mark.x}
                        y={mark.y}
                        angle={mark.angle}
                        size={0.34 * scale}
                        color={color}
                        scale={scale}
                        draft={isDraft}
                      />
                    ))}
                    {badge(segmentIndex)}
                    {intention.cards && badgeSpotAt && (
                      <IntentCardTag
                        x={badgeSpotAt[0] + 11 * scale}
                        y={badgeSpotAt[1]}
                        cards={intention.cards}
                        color={color}
                        scale={scale}
                      />
                    )}
                    {carrierMarks(
                      segment,
                      along.x + aside[0],
                      along.y + aside[1],
                      [0, 0],
                    )}
                  </g>
                )
              }

              // A maneuver or a transfer: a trail of marks along the path.
              const transfer = segment.kind === 'transfer'
              const path = legPath(segment)
              // The lake borders a maneuver leg crosses are the ones between its
              // two territories: a boat takes the troops over the water.
              const lakeBorders = transfer
                ? []
                : borderLinks.filter(
                    (link) =>
                      link.kind === 'lake' &&
                      link.between.includes(intention.position) &&
                      link.between.includes(segment.target ?? ''),
                  )
              const crossing = borderCrossing(segment.from, segment.to, lakeBorders)
              const runs = routeRuns(
                path,
                crossing === null ? [] : [crossing],
                19 * scale,
                14 * scale,
                28 * scale,
              )
              let footCount = 0
              const marks = runs.flatMap((run) => {
                const spacing = transfer
                  ? CART_SPACING
                  : run.water
                    ? BARQUE_SPACING
                    : FOOT_SPACING
                return marksAlong(run.points, spacing * scale).map((mark) => ({
                  ...mark,
                  water: run.water,
                }))
              })
              const along = markAt(path, polylineLength(path) * 0.7)
              const heading = (along.angle * Math.PI) / 180
              const aside = sideStep(along.angle, 15 * scale)
              return (
                <g key={segmentIndex}>
                  {marks.map((mark, markIndex) => {
                    if (transfer) {
                      return (
                        <PenGlyph
                          key={markIndex}
                          glyph="cart"
                          x={mark.x}
                          y={mark.y}
                          angle={mark.angle}
                          size={0.95 * scale}
                          color={color}
                          scale={scale}
                          draft={isDraft}
                        />
                      )
                    }
                    if (mark.water) {
                      return (
                        <PenGlyph
                          key={markIndex}
                          glyph="barque"
                          x={mark.x}
                          y={mark.y}
                          angle={mark.angle}
                          size={0.55 * scale}
                          color={color}
                          scale={scale}
                          draft={isDraft}
                        />
                      )
                    }
                    // Left and right feet, one after the other.
                    const side = footCount++ % 2 === 0 ? 1 : -1
                    const a = (mark.angle * Math.PI) / 180
                    return (
                      <PenGlyph
                        key={markIndex}
                        glyph={side === 1 ? 'foot' : 'footLeft'}
                        x={mark.x - Math.sin(a) * 1.9 * scale * side}
                        y={mark.y + Math.cos(a) * 1.9 * scale * side}
                        angle={mark.angle + 90}
                        size={0.45 * scale}
                        outline={0.3}
                        color={color}
                        scale={scale}
                        draft={isDraft}
                      />
                    )
                  })}
                  {segment.interceptions?.map((cell) => (
                    <InterceptionMark
                      key={cell.id}
                      at={cell.at}
                      scale={scale}
                      label={t('map.transferInterception', { cell: cell.id })}
                    />
                  ))}
                  {badge(segmentIndex)}
                  {carrierMarks(segment, along.x + aside[0], along.y + aside[1], [
                    -Math.cos(heading) * 22 * scale,
                    -Math.sin(heading) * 22 * scale,
                  ])}
                </g>
              )
            })}
            {intention.type === 'pillage' && intention.segments.length === 0 && (
              <>
                <PenGlyph
                  glyph="torch"
                  x={intention.from[0] + 24 * scale}
                  y={intention.from[1] - 22 * scale}
                  angle={TORCH_ANGLE}
                  size={1.2 * scale}
                  color={color}
                  scale={scale}
                  draft={isDraft}
                />
                {badge(0)}
              </>
            )}
          </g>
        )
      })}
    </g>
  )
}
