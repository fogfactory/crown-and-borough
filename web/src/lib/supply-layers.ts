import { polylineLength } from '@/lib/region-geometry'
import {
  NEUTRAL_PLAYER_ID,
  type ArmySupplyLine,
  type PlayerId,
  type Point,
  type TerritoryState,
} from '@/types'
import { SUPPLY_NEUTRAL_COLOR, UNKNOWN_OWNER_COLOR } from '@/lib/map-palette'

/** Points of the cells of a path, skipping the ones the map does not know. */
export function centersAlongPath(centers: Map<string, Point>, path: string[]): Point[] {
  return path.flatMap((id) => {
    const point = centers.get(id)
    return point ? [point] : []
  })
}

/** SVG path data of an X of half-width `arm` centred on `at`. */
export function crossPath(at: Point, arm: number): string {
  return `M ${at[0] - arm} ${at[1] - arm} L ${at[0] + arm} ${at[1] + arm} M ${at[0] + arm} ${at[1] - arm} L ${at[0] - arm} ${at[1] + arm}`
}

/** Middle of a polyline, by its vertices: the point where its label sits. */
export function polylineMiddle(points: Point[]): Point | null {
  if (points.length === 0) return null
  if (points.length === 1) return points[0]
  const lengths = points.slice(1).map((point, index) => {
    const [x, y] = points[index]
    return Math.hypot(point[0] - x, point[1] - y)
  })
  let remaining = polylineLength(points) / 2
  for (let index = 0; index < lengths.length; index += 1) {
    if (remaining <= lengths[index] || index === lengths.length - 1) {
      const ratio = lengths[index] === 0 ? 0 : remaining / lengths[index]
      const [x1, y1] = points[index]
      const [x2, y2] = points[index + 1]
      return [x1 + (x2 - x1) * ratio, y1 + (y2 - y1) * ratio]
    }
    remaining -= lengths[index]
  }
  return points[0]
}

/**
 * A polyline stopped `by` units before its last point, with the direction it
 * was heading there; null when it is not longer than `by`.
 */
export function trimPolylineEnd(
  points: Point[],
  by: number,
): { points: Point[]; tip: Point; angle: number } | null {
  let remaining = by
  for (let index = points.length - 1; index > 0; index -= 1) {
    const [x1, y1] = points[index - 1]
    const [x2, y2] = points[index]
    const length = Math.hypot(x2 - x1, y2 - y1)
    if (remaining < length) {
      const ratio = (length - remaining) / length
      const tip: Point = [x1 + (x2 - x1) * ratio, y1 + (y2 - y1) * ratio]
      return {
        points: [...points.slice(0, index), tip],
        tip,
        angle: Math.atan2(y2 - y1, x2 - x1),
      }
    }
    remaining -= length
  }
  return null
}

/** SVG path data of a bar of half-length `half`, perpendicular to `angle`, centred on `at`. */
export function stopBarPath(at: Point, angle: number, half: number): string {
  const dx = -Math.sin(angle) * half
  const dy = Math.cos(angle) * half
  return `M ${at[0] - dx} ${at[1] - dy} L ${at[0] + dx} ${at[1] + dy}`
}

/** How well an army is supplied: the pattern its supply line is drawn in. */
export type SupplyLineState = 'fed' | 'short' | 'free'

/** The state of a supply line from what the engine reports: need and missing rations. */
export function supplyLineState(
  line: Pick<ArmySupplyLine, 'need' | 'missing'>,
): SupplyLineState {
  if (line.need === 0) return 'free'
  return line.missing > 0 ? 'short' : 'fed'
}

/**
 * Stroke of each supply line, in annotation units: round dots of `width`
 * every `gap` (the dash is a point, its round cap makes the dot). Dots only:
 * a supplied line has filled dots and a short one the same dots hollow, in the
 * owner's colour; a line with no need is finer and grey. A secondary line (a
 * further stock the army draws on) is finer and lighter than the main one.
 */
export const SUPPLY_LINE_STYLES: Record<
  SupplyLineState | 'secondary',
  { width: number; gap: number }
> = {
  fed: { width: 3.4, gap: 6.5 },
  short: { width: 3.4, gap: 6.5 },
  free: { width: 1.6, gap: 4 },
  secondary: { width: 1.8, gap: 4.8 },
}

/** Opacity of a secondary supply line. */
export const SECONDARY_LINE_OPACITY = 0.8

/**
 * Where the icon of the `index`-th infrastructure of a territory stands, from
 * the territory centre, in annotation units before `scale`: the map draws the
 * icons there and the supply layers link them.
 */
export function infrastructureIconAt(center: Point, index: number, scale: number): Point {
  return [center[0] + (index * 24 - 9) * scale, center[1] - 30 * scale]
}

/**
 * Where the supply layers anchor each territory: on its first infrastructure
 * icon when it has one (castle, village, depot, mill), else on its centre.
 */
export function supplyAnchors(
  centers: Map<string, Point>,
  states: TerritoryState[],
  scale: number,
): Map<string, Point> {
  const anchors = new Map(centers)
  for (const state of states) {
    const center = centers.get(state.id)
    if (center && state.infrastructures.length > 0) {
      anchors.set(state.id, infrastructureIconAt(center, 0, scale))
    }
  }
  return anchors
}

/**
 * SVG path data of a smooth curve through every point (Catmull-Rom spline, as
 * cubic Béziers): a link of the grid bends through each territory of its chain.
 */
export function smoothPath(points: Point[]): string {
  if (points.length === 0) return ''
  const [first, ...rest] = points
  let d = `M ${first[0]} ${first[1]}`
  if (rest.length === 0) return d
  for (let index = 0; index < rest.length; index += 1) {
    const before = points[Math.max(0, index - 1)]
    const from = points[index]
    const to = points[index + 1]
    const after = points[Math.min(points.length - 1, index + 2)]
    const c1: Point = [
      from[0] + (to[0] - before[0]) / 6,
      from[1] + (to[1] - before[1]) / 6,
    ]
    const c2: Point = [to[0] - (after[0] - from[0]) / 6, to[1] - (after[1] - from[1]) / 6]
    d += ` C ${c1[0]} ${c1[1]} ${c2[0]} ${c2[1]} ${to[0]} ${to[1]}`
  }
  return d
}

/** The colour of whoever cuts: the house of the cutter, or neutral grey for a neutral army. */
export function cutterColor(by: PlayerId, playerColors: Map<PlayerId, string>): string {
  if (by === NEUTRAL_PLAYER_ID) return SUPPLY_NEUTRAL_COLOR
  return playerColors.get(by) ?? UNKNOWN_OWNER_COLOR
}

/**
 * Where the army of a territory stands, for the supply layers: the middle of
 * its icon, above the feet `armyAnchor` gives. The pastille of what it receives
 * hangs under it.
 */
export function armyIconAt(feet: Point, scale: number): Point {
  return [feet[0], feet[1] - 12 * scale]
}
