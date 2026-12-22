import type { BorderKind, MapData, Point } from '@/types'

/** A place on a path with the heading of the path there, in degrees (0 = towards +x). */
export interface PathMark {
  x: number
  y: number
  angle: number
}

/** A stretch of a path that is either on dry land or on a lake. */
export interface PathRun {
  water: boolean
  points: Point[]
}

export function polylineLength(points: Point[]): number {
  let length = 0
  for (let i = 1; i < points.length; i++) {
    length += Math.hypot(points[i][0] - points[i - 1][0], points[i][1] - points[i - 1][1])
  }
  return length
}

/** The point at `distance` along the polyline (clamped to its ends) and the heading there. */
export function markAt(points: Point[], distance: number): PathMark {
  let remaining = Math.max(0, distance)
  for (let i = 1; i < points.length; i++) {
    const [ax, ay] = points[i - 1]
    const [bx, by] = points[i]
    const segment = Math.hypot(bx - ax, by - ay)
    if (segment === 0) continue
    if (remaining <= segment || i === points.length - 1) {
      const t = Math.min(1, remaining / segment)
      return {
        x: ax + (bx - ax) * t,
        y: ay + (by - ay) * t,
        angle: (Math.atan2(by - ay, bx - ax) * 180) / Math.PI,
      }
    }
    remaining -= segment
  }
  const [x, y] = points[0] ?? [0, 0]
  return { x, y, angle: 0 }
}

/** The part of a polyline between `start` and `end` units from its two ends. */
export function trimPolyline(points: Point[], start: number, end: number): Point[] {
  const length = polylineLength(points)
  if (length === 0 || start + end >= length) return []
  const from = start
  const to = length - end
  const result: Point[] = []
  const first = markAt(points, from)
  result.push([first.x, first.y])
  let walked = 0
  for (let i = 1; i < points.length; i++) {
    walked += Math.hypot(points[i][0] - points[i - 1][0], points[i][1] - points[i - 1][1])
    if (walked > from && walked < to) result.push(points[i])
  }
  const last = markAt(points, to)
  result.push([last.x, last.y])
  return result
}

/** A border between two territories: a stretch of it, or the corner where they touch (a zero-length one). */
export interface BorderLink {
  between: [string, string]
  kind: BorderKind
  from: Point
  to: Point
}

/**
 * The borders of a map as links between territories, from the borders the
 * server declares: the edge two territories share, or, when they only touch at
 * a corner, that corner (a zero-length link).
 */
export function borderLinks(map: MapData): BorderLink[] {
  const byId = new Map(map.territories.map((territory) => [territory.id, territory]))
  const links: BorderLink[] = []
  for (const territory of map.territories) {
    for (const border of territory.borders) {
      const other = byId.get(border.id)
      if (!other || territory.id > other.id) continue
      const otherKeys = new Set(other.points.map(([x, y]) => `${x},${y}`))
      const shared = territory.points.map(([x, y]) => otherKeys.has(`${x},${y}`))
      const between: [string, string] = [territory.id, other.id]
      const count = territory.points.length
      let edges = 0
      territory.points.forEach((point, index) => {
        const next = (index + 1) % count
        if (shared[index] && shared[next]) {
          links.push({
            between,
            kind: border.kind,
            from: point,
            to: territory.points[next],
          })
          edges++
        }
      })
      if (edges === 0) {
        territory.points.forEach((point, index) => {
          if (shared[index]) {
            links.push({ between, kind: border.kind, from: point, to: point })
          }
        })
      }
    }
  }
  return links
}

/** The links of the border between two territories. */
export function linksBetween(links: BorderLink[], a: string, b: string): BorderLink[] {
  return links.filter((link) => link.between.includes(a) && link.between.includes(b))
}

/** Where two segments cross: the distance along the first one, or null. */
function crossingDistance(a: [Point, Point], b: [Point, Point]): number | null {
  const rx = a[1][0] - a[0][0]
  const ry = a[1][1] - a[0][1]
  const sx = b[1][0] - b[0][0]
  const sy = b[1][1] - b[0][1]
  const denominator = rx * sy - ry * sx
  if (denominator === 0) return null
  const qx = b[0][0] - a[0][0]
  const qy = b[0][1] - a[0][1]
  const t = (qx * sy - qy * sx) / denominator
  const u = (qx * ry - qy * rx) / denominator
  if (t < 0 || t > 1 || u < 0 || u > 1) return null
  return t * Math.hypot(rx, ry)
}

/**
 * Where a leg crosses the border links between its two territories, as a
 * distance from its start; null when there is none. A leg that passes beside
 * the drawn border (a lake touching at a corner, say) is still sent over it: it
 * falls back on the point of the leg nearest the border.
 */
export function borderCrossing(
  from: Point,
  to: Point,
  borders: Array<{ from: Point; to: Point }>,
): number | null {
  if (borders.length === 0) return null
  const length = Math.hypot(to[0] - from[0], to[1] - from[1])
  for (const border of borders) {
    const distance = crossingDistance([from, to], [border.from, border.to])
    if (distance !== null) return distance
  }
  let nearest = Infinity
  let result = length / 2
  const dx = to[0] - from[0]
  const dy = to[1] - from[1]
  for (const border of borders) {
    const middle: Point = [
      (border.from[0] + border.to[0]) / 2,
      (border.from[1] + border.to[1]) / 2,
    ]
    const t =
      length === 0
        ? 0
        : Math.min(
            1,
            Math.max(
              0,
              ((middle[0] - from[0]) * dx + (middle[1] - from[1]) * dy) / length ** 2,
            ),
          )
    const distance = Math.hypot(
      from[0] + dx * t - middle[0],
      from[1] + dy * t - middle[1],
    )
    if (distance < nearest) {
      nearest = distance
      result = t * length
    }
  }
  return result
}

/**
 * The runs of a path between `start` and `end` units from its ends, with the
 * water around each crossing (a distance from the start of the path) at least
 * `minWater` long and centred on it: a lake is a narrow body along a border,
 * and the boat that crosses it is longer than the water is wide, so the feet
 * on either side stop short of it. Crossings that would overlap are merged.
 */
export function routeRuns(
  points: Point[],
  crossings: number[],
  minWater: number,
  start: number,
  end: number,
): PathRun[] {
  const total = polylineLength(points)
  const first = start
  const last = total - end
  if (last <= first) return []
  const merged: Array<[number, number]> = []
  for (const crossing of [...crossings].sort((a, b) => a - b)) {
    const water: [number, number] = [crossing - minWater / 2, crossing + minWater / 2]
    const previous = merged[merged.length - 1]
    if (previous && water[0] <= previous[1]) previous[1] = water[1]
    else merged.push(water)
  }
  const slice = (from: number, to: number): Point[] =>
    to - from > 0.5 ? trimPolyline(points, from, total - to) : []
  const runs: PathRun[] = []
  let at = first
  for (const [from, to] of merged) {
    const water = [Math.max(first, from), Math.min(last, to)]
    if (water[1] <= water[0]) continue
    runs.push({ water: false, points: slice(at, water[0]) })
    runs.push({ water: true, points: slice(water[0], water[1]) })
    at = water[1]
  }
  runs.push({ water: false, points: slice(at, last) })
  return runs.filter((run) => run.points.length > 1)
}

/**
 * Marks laid out along a path about `spacing` apart, evenly spread: one per
 * stretch, centred in it. A path shorter than half a spacing carries none.
 */
export function marksAlong(points: Point[], spacing: number): PathMark[] {
  const length = polylineLength(points)
  if (length < spacing * 0.5) return []
  const count = Math.max(1, Math.round(length / spacing))
  return Array.from({ length: count }, (_, i) =>
    markAt(points, ((i + 0.5) * length) / count),
  )
}

/** `steps + 1` evenly spaced points on the segment from `a` to `b`, ends included. */
export function lineSamples(a: Point, b: Point, steps = 12): Point[] {
  return Array.from({ length: steps + 1 }, (_, i) => [
    a[0] + ((b[0] - a[0]) * i) / steps,
    a[1] + ((b[1] - a[1]) * i) / steps,
  ])
}

/** A vector of `distance` to the left of a path heading `angle` degrees (y down: the side that is up for a path heading east). */
export function sideStep(angle: number, distance: number): Point {
  const heading = (angle * Math.PI) / 180
  return [Math.sin(heading) * distance, -Math.cos(heading) * distance]
}

/** The heading, in degrees (0 = towards +x), of the way from `from` to `to`. */
export function headingBetween(from: Point, to: Point): number {
  return (Math.atan2(to[1] - from[1], to[0] - from[0]) * 180) / Math.PI
}

/** Samples of the cubic Bézier curve `a b c d`, `a` and `d` included. */
export function sampleCubic(
  [a, b, c, d]: [Point, Point, Point, Point],
  steps = 12,
): Point[] {
  return Array.from({ length: steps + 1 }, (_, i) => {
    const t = i / steps
    const u = 1 - t
    return [
      u * u * u * a[0] + 3 * u * u * t * b[0] + 3 * u * t * t * c[0] + t * t * t * d[0],
      u * u * u * a[1] + 3 * u * u * t * b[1] + 3 * u * t * t * c[1] + t * t * t * d[1],
    ]
  })
}

/**
 * The outline of a pen stroke along a path: thin at both ends, full width
 * towards the middle, a little heavier on its first half (the nib presses
 * down as it starts). Returns an SVG path to fill.
 */
export function penStrokePath(points: Point[], width: number): string {
  if (points.length < 2) return ''
  const lengths = [0]
  for (let i = 1; i < points.length; i++) {
    lengths.push(
      lengths[i - 1] +
        Math.hypot(points[i][0] - points[i - 1][0], points[i][1] - points[i - 1][1]),
    )
  }
  const total = lengths[lengths.length - 1] || 1
  const left: Point[] = []
  const right: Point[] = []
  points.forEach((point, i) => {
    const before = points[Math.max(0, i - 1)]
    const after = points[Math.min(points.length - 1, i + 1)]
    const dx = after[0] - before[0]
    const dy = after[1] - before[1]
    const norm = Math.hypot(dx, dy) || 1
    const t = lengths[i] / total
    const half = (width / 2) * (0.25 + 0.75 * Math.sin(Math.PI * Math.pow(t, 0.8)))
    left.push([point[0] - (dy / norm) * half, point[1] + (dx / norm) * half])
    right.push([point[0] + (dy / norm) * half, point[1] - (dx / norm) * half])
  })
  const round = (value: number) => Math.round(value * 100) / 100
  const outline = [...left, ...right.reverse()]
  return `M ${outline.map(([x, y]) => `${round(x)} ${round(y)}`).join(' L ')} Z`
}

export interface BadgeSpot {
  at: Point
  /** Unit vector across the path the badge belongs to: the way it is nudged. */
  normal: Point
}

/**
 * Nudges badges that would touch one another: each one that comes too close to
 * an earlier one slides along its normal until they are `minDistance` apart.
 * The result keeps the order of the input.
 */
export function spreadBadges(spots: BadgeSpot[], minDistance: number): Point[] {
  const placed: Point[] = []
  for (const { at, normal } of spots) {
    let point: Point = [at[0], at[1]]
    // Try the nearest free place on either side of the original one.
    for (let step = 0; step <= 6; step++) {
      const candidates: Point[] =
        step === 0
          ? [point]
          : [
              [
                at[0] + normal[0] * minDistance * step,
                at[1] + normal[1] * minDistance * step,
              ],
              [
                at[0] - normal[0] * minDistance * step,
                at[1] - normal[1] * minDistance * step,
              ],
            ]
      const free = candidates.find((candidate) =>
        placed.every(
          (other) =>
            Math.hypot(other[0] - candidate[0], other[1] - candidate[1]) >= minDistance,
        ),
      )
      if (free) {
        point = free
        break
      }
    }
    placed.push(point)
  }
  return placed
}

/** The middle of the border between two territories: the links' midpoints, weighted by their length. */
export function borderCenter(links: BorderLink[]): Point | null {
  if (links.length === 0) return null
  let weight = 0
  let x = 0
  let y = 0
  for (const link of links) {
    const length = Math.hypot(link.to[0] - link.from[0], link.to[1] - link.from[1])
    weight += length
    x += ((link.from[0] + link.to[0]) / 2) * length
    y += ((link.from[1] + link.to[1]) / 2) * length
  }
  if (weight === 0) {
    // Corner contacts only: the mean of the points.
    const mean = (pick: (link: BorderLink) => number) =>
      links.reduce((sum, link) => sum + pick(link), 0) / links.length
    return [mean((link) => link.from[0]), mean((link) => link.from[1])]
  }
  return [x / weight, y / weight]
}

/**
 * The slightly curved path of an attack, from the attacking army to the
 * attacked one, bending through (or towards) the middle of their border. The
 * bend is capped so that a border far off the chord does not make a loop.
 */
export function attackCurve(
  from: Point,
  to: Point,
  through: Point | null,
  steps = 24,
): Point[] {
  const mid: Point = [(from[0] + to[0]) / 2, (from[1] + to[1]) / 2]
  const chord = Math.hypot(to[0] - from[0], to[1] - from[1])
  let bend: Point = through ? [through[0] - mid[0], through[1] - mid[1]] : [0, 0]
  const size = Math.hypot(bend[0], bend[1])
  const cap = chord * 0.25
  if (size > cap) bend = [(bend[0] * cap) / size, (bend[1] * cap) / size]
  // The quadratic curve passes through `mid + bend` at its middle.
  const control: Point = [mid[0] + 2 * bend[0], mid[1] + 2 * bend[1]]
  return Array.from({ length: steps + 1 }, (_, i) => {
    const t = i / steps
    const u = 1 - t
    return [
      u * u * from[0] + 2 * u * t * control[0] + t * t * to[0],
      u * u * from[1] + 2 * u * t * control[1] + t * t * to[1],
    ]
  })
}

/**
 * The place of a path nearest to `point`, looked for between the fractions
 * `lo` and `hi` of its length: the position and the heading there.
 */
export function nearestOnPath(points: Point[], point: Point, lo = 0, hi = 1): PathMark {
  const length = polylineLength(points)
  let best = markAt(points, length * lo)
  let bestDistance = Infinity
  let walked = 0
  for (let i = 1; i < points.length; i++) {
    const [ax, ay] = points[i - 1]
    const [bx, by] = points[i]
    const segment = Math.hypot(bx - ax, by - ay)
    if (segment > 0) {
      const t = Math.min(
        1,
        Math.max(
          0,
          ((point[0] - ax) * (bx - ax) + (point[1] - ay) * (by - ay)) / segment ** 2,
        ),
      )
      const at = Math.min(Math.max(walked + t * segment, length * lo), length * hi)
      const mark = markAt(points, at)
      const distance = Math.hypot(mark.x - point[0], mark.y - point[1])
      if (distance < bestDistance) {
        bestDistance = distance
        best = mark
      }
    }
    walked += segment
  }
  return best
}

/**
 * Where the trail of an offensive support joins the line of the attack it backs:
 * the place of that line nearest the supporting army (between 40 % and 75 % of
 * its length), moved sideways by `offset` towards the army so the trail runs
 * beside the swords instead of over them, with the heading of the line there.
 * Without that attack, the trail aims straight at `arrowEnd`.
 */
export function supportJoin(
  attackPath: Point[] | undefined,
  origin: Point,
  arrowEnd: Point,
  offset: number,
): PathMark {
  if (!attackPath) {
    return { x: arrowEnd[0], y: arrowEnd[1], angle: headingBetween(origin, arrowEnd) }
  }
  const on = nearestOnPath(attackPath, origin, 0.4, 0.75)
  const [nx, ny] = sideStep(on.angle, 1)
  const side = (origin[0] - on.x) * nx + (origin[1] - on.y) * ny >= 0 ? 1 : -1
  return { ...on, x: on.x + nx * side * offset, y: on.y + ny * side * offset }
}

/**
 * The curve of an offensive support's trail: from the supporting army to a
 * place of the attack line, arriving along that line (the last stretch runs in
 * its axis, the way the swords point), after a bend of about `hook` units
 * behind the join.
 */
export function tributaryCurve(
  origin: Point,
  join: PathMark,
  hook: number,
  steps = 24,
): Point[] {
  const end: Point = [join.x, join.y]
  const heading = (join.angle * Math.PI) / 180
  const behind: Point = [
    end[0] - Math.cos(heading) * hook,
    end[1] - Math.sin(heading) * hook,
  ]
  const first: Point = [
    origin[0] + (end[0] - origin[0]) * 0.35,
    origin[1] + (end[1] - origin[1]) * 0.35,
  ]
  return sampleCubic([origin, first, behind, end], steps)
}
