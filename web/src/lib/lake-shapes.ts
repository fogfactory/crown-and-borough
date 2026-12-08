import { pointKey } from '@/lib/map-svg-geometry'
import { polygonContains } from '@/lib/region-geometry'
import type { Point } from '@/types'

/** A round area no water enters. */
export interface Disk {
  center: Point
  radius: number
}

/** A border segment that belongs to a lake. */
export interface LakeSegment {
  from: Point
  to: Point
}

export interface LakeRing {
  d: string
  /** Opacity of the ring: fainter towards the middle of the lake. */
  opacity: number
}

/** One body of water: the lake borders that touch one another, drawn as a whole. */
export interface LakeShape {
  key: string
  /** Closed outline path (even-odd fill). */
  shore: string
  /** The same outline as closed polylines, for hit tests. */
  outlines: Point[][]
  /** Concentric contours inside the shore. */
  rings: LakeRing[]
}

/** Lake half-width, in map units at annotation scale 1. */
const LAKE_RADIUS = 6.5
/**
 * A lake made of a single point (a corner contact) is a compact, organic
 * blob: a slightly stretched body to which a few rounded lobes are merged
 * smoothly. Its shore can only bulge outwards from the base body, so it never
 * shrinks below a readable size.
 */
const POINT_LAKE_MIN_RADIUS = 7.5
const POINT_LAKE_RADIUS_SPREAD = 1.5
const POINT_LAKE_MIN_STRETCH = 1.25
const POINT_LAKE_STRETCH_SPREAD = 0.45
const POINT_LAKE_WARP = 4
const POINT_LAKE_ROUGHNESS = 0.35
const POINT_LAKE_LOBES = 3
/** How softly lobes blend into the body, in map units at annotation scale 1. */
const POINT_LAKE_BLEND = 5
/**
 * A border lake wanders around its border: the warp and the roughness stay
 * small enough (together below the lake radius) for the border to remain
 * inside the water.
 */
const BORDER_LAKE_WARP = 2
const BORDER_LAKE_ROUGHNESS = 0.6
/** Distance between two concentric rings, in radius fractions. */
const RING_GAP = 0.28
const RING_OPACITIES = [0.8, 0.65, 0.5]
/** Grid cell size, in radius fractions. */
const CELL = 0.2

/** Deterministic value in [-1, 1] for a lattice point. */
function lattice(ix: number, iy: number, seed: number): number {
  let hash =
    Math.imul(ix, 374761393) ^ Math.imul(iy, 668265263) ^ Math.imul(seed, 2147483647)
  hash = Math.imul(hash ^ (hash >>> 13), 1274126177)
  hash ^= hash >>> 16
  return ((hash >>> 0) / 4294967295) * 2 - 1
}

/** Deterministic value in [0, 1] for a point and a seed. */
function unitAt(point: Point, seed: number): number {
  return (lattice(point[0], point[1], seed) + 1) / 2
}

/** Smooth value noise in [-1, 1] with the given lattice cell size. */
function valueNoise(x: number, y: number, cell: number, seed: number): number {
  const fx = x / cell
  const fy = y / cell
  const ix = Math.floor(fx)
  const iy = Math.floor(fy)
  const tx = fx - ix
  const ty = fy - iy
  const sx = tx * tx * (3 - 2 * tx)
  const sy = ty * ty * (3 - 2 * ty)
  const top = lattice(ix, iy, seed) * (1 - sx) + lattice(ix + 1, iy, seed) * sx
  const bottom = lattice(ix, iy + 1, seed) * (1 - sx) + lattice(ix + 1, iy + 1, seed) * sx
  return top * (1 - sy) + bottom * sy
}

/** Distance from a point to a segment, and where on it (0 to 1) the closest point lies. */
function projectOnSegment(
  px: number,
  py: number,
  segment: LakeSegment,
): { distance: number; t: number } {
  const [ax, ay] = segment.from
  const [bx, by] = segment.to
  const dx = bx - ax
  const dy = by - ay
  const lengthSquared = dx * dx + dy * dy
  const t =
    lengthSquared === 0
      ? 0
      : Math.max(0, Math.min(1, ((px - ax) * dx + (py - ay) * dy) / lengthSquared))
  return { distance: Math.hypot(px - (ax + t * dx), py - (ay + t * dy)), t }
}

/** Distance from a point to a segment. */
export function distanceToSegment(px: number, py: number, segment: LakeSegment): number {
  return projectOnSegment(px, py, segment).distance
}

/** Groups segments that share an endpoint. */
export function groupLakeSegments(segments: LakeSegment[]): LakeSegment[][] {
  const parent = new Map<string, string>()
  const find = (key: string): string => {
    let root = key
    while ((parent.get(root) ?? root) !== root) root = parent.get(root) ?? root
    parent.set(key, root)
    return root
  }
  for (const { from, to } of segments) {
    const a = find(pointKey(from))
    const b = find(pointKey(to))
    if (a !== b) parent.set(a, b)
  }
  const groups = new Map<string, LakeSegment[]>()
  for (const segment of segments) {
    const root = find(pointKey(segment.from))
    const group = groups.get(root)
    if (group) group.push(segment)
    else groups.set(root, [segment])
  }
  return [...groups.values()]
}

interface Grid {
  nx: number
  ny: number
  originX: number
  originY: number
  step: number
  field: Float32Array
}

/** Marching squares: the edges (top, right, bottom, left) each cell code joins. */
const CASES: Record<number, Array<[string, string]>> = {
  1: [['L', 'B']],
  2: [['B', 'R']],
  3: [['L', 'R']],
  4: [['T', 'R']],
  5: [
    ['T', 'L'],
    ['B', 'R'],
  ],
  6: [['T', 'B']],
  7: [['T', 'L']],
  8: [['T', 'L']],
  9: [['T', 'B']],
  10: [
    ['T', 'R'],
    ['L', 'B'],
  ],
  11: [['T', 'R']],
  12: [['L', 'R']],
  13: [['B', 'R']],
  14: [['L', 'B']],
}

/** Marching squares: closed polylines where the field crosses `level`. */
function contourLoops(grid: Grid, level: number): Point[][] {
  const { nx, ny, originX, originY, step, field } = grid
  const at = (i: number, j: number) => field[j * nx + i]
  const points = new Map<number, Point>()
  const adjacency = new Map<number, number[]>()
  const edgePoint = (id: number, horizontal: boolean, i: number, j: number) => {
    if (points.has(id)) return
    const a = at(i, j)
    const b = horizontal ? at(i + 1, j) : at(i, j + 1)
    const t = (level - a) / (b - a)
    points.set(
      id,
      horizontal
        ? [originX + (i + t) * step, originY + j * step]
        : [originX + i * step, originY + (j + t) * step],
    )
  }
  const link = (a: number, b: number) => {
    adjacency.set(a, [...(adjacency.get(a) ?? []), b])
    adjacency.set(b, [...(adjacency.get(b) ?? []), a])
  }
  for (let j = 0; j < ny - 1; j += 1) {
    for (let i = 0; i < nx - 1; i += 1) {
      const code =
        (at(i, j) < level ? 8 : 0) +
        (at(i + 1, j) < level ? 4 : 0) +
        (at(i + 1, j + 1) < level ? 2 : 0) +
        (at(i, j + 1) < level ? 1 : 0)
      const cases = CASES[code]
      if (!cases) continue
      const ids: Record<string, [number, boolean, number, number]> = {
        T: [(j * nx + i) * 2, true, i, j],
        B: [((j + 1) * nx + i) * 2, true, i, j + 1],
        L: [(j * nx + i) * 2 + 1, false, i, j],
        R: [(j * nx + i + 1) * 2 + 1, false, i + 1, j],
      }
      for (const [from, to] of cases) {
        const [idA, ha, ia, ja] = ids[from]
        const [idB, hb, ib, jb] = ids[to]
        edgePoint(idA, ha, ia, ja)
        edgePoint(idB, hb, ib, jb)
        link(idA, idB)
      }
    }
  }
  const seen = new Set<number>()
  const loops: Point[][] = []
  for (const start of adjacency.keys()) {
    if (seen.has(start)) continue
    const loop: Point[] = []
    let previous = -1
    let current = start
    for (;;) {
      seen.add(current)
      const point = points.get(current)
      if (point) loop.push(point)
      const next = (adjacency.get(current) ?? []).find(
        (id) => id !== previous && !seen.has(id),
      )
      if (next === undefined) break
      previous = current
      current = next
    }
    loops.push(loop)
  }
  return loops
}

function chaikin(loop: Point[], rounds: number): Point[] {
  let result = loop
  for (let round = 0; round < rounds; round += 1) {
    const next: Point[] = []
    for (let index = 0; index < result.length; index += 1) {
      const a = result[index]
      const b = result[(index + 1) % result.length]
      next.push(
        [0.75 * a[0] + 0.25 * b[0], 0.75 * a[1] + 0.25 * b[1]],
        [0.25 * a[0] + 0.75 * b[0], 0.25 * a[1] + 0.75 * b[1]],
      )
    }
    result = next
  }
  return result
}

/** Smoothed closed polylines of the contour loops worth drawing. */
function smoothLoops(loops: Point[][]): Point[][] {
  return loops.filter((loop) => loop.length > 8).map((loop) => chaikin(loop, 1))
}

function loopsToPath(loops: Point[][]): string {
  return loops
    .map(
      (loop) =>
        `M${loop.map(([x, y]) => `${x.toFixed(1)} ${y.toFixed(1)}`).join(' L')} Z`,
    )
    .join(' ')
}

/** Always-water band around a lake border, so the border never leaves its lake. */
const CORE_RADIUS = 2
/**
 * A bud is a broad lobe on a short, wide stalk, blended softly into the lake:
 * a bulge behind a gentle neck, never a thread.
 */
const BUD_STALK_RADIUS = 3
const BUD_MIN_RADIUS = 4.2
const BUD_RADIUS_SPREAD = 2
const BUD_MIN_LENGTH = 5
const BUD_MAX_LENGTH = 11
/** How softly buds blend into the lake, in map units at annotation scale 1. */
const BUD_BLEND = 5
/**
 * Each end of a border lake is a broad cap, cornered most of the time, so the
 * lake never tapers to a needle nor ends in a circle.
 */
const END_CAP_MIN_RADIUS = 0.95
const END_CAP_RADIUS_SPREAD = 0.3
const END_CAP_BLEND = 4
/** Farthest a bud can reach from its root, in map units at annotation scale 1. */
const BUD_MAX_EXTENT = BUD_MAX_LENGTH + BUD_MIN_RADIUS + BUD_RADIUS_SPREAD

interface LakeBud extends LakeSegment {
  /** The swelling at the end of the stalk. */
  bulb: Blob
}

/**
 * Buds: swellings on a stalk poking out of a border lake, into the territories
 * on either side of the border. The stalk
 * makes a neck, so the lake looks pinched and lobed.
 */
function lakeBuds(segments: LakeSegment[], scale: number): LakeBud[] {
  const spot = segments[0].from
  const unit = (seed: number) => unitAt(spot, seed)
  const total = segments.reduce(
    (sum, { from, to }) => sum + Math.hypot(to[0] - from[0], to[1] - from[1]),
    0,
  )
  const count = Math.max(1, Math.min(6, Math.round(total / (22 * scale))))
  return Array.from({ length: count }, (_, index) => {
    const segment =
      segments[Math.floor(unit(30 + index) * segments.length) % segments.length]
    const t = unit(40 + index)
    const dx = segment.to[0] - segment.from[0]
    const dy = segment.to[1] - segment.from[1]
    const root: Point = [segment.from[0] + dx * t, segment.from[1] + dy * t]
    const side = unit(50 + index) > 0.5 ? 1 : -1
    // Perpendicular to the border, turned a little at random.
    const direction = Math.atan2(side * dx, -side * dy) + (unit(60 + index) - 0.5)
    const reach =
      (BUD_MIN_LENGTH + (BUD_MAX_LENGTH - BUD_MIN_LENGTH) * unit(70 + index)) * scale
    const tip: Point = [
      root[0] + Math.cos(direction) * reach,
      root[1] + Math.sin(direction) * reach,
    ]
    return {
      from: root,
      to: tip,
      bulb: {
        center: tip,
        radius: (BUD_MIN_RADIUS + BUD_RADIUS_SPREAD * unit(90 + index)) * scale,
        angle: direction + (unit(95 + index) - 0.5),
        kind: blobKind(unit(98 + index)),
      },
    }
  })
}

/**
 * Outline of a blob: round now and then, otherwise with corners (a diamond, a
 * tilted square or an octagon). Never a needle: the corners are right or
 * obtuse.
 */
type BlobKind = 'round' | 'diamond' | 'square' | 'octagon'

function blobKind(unit: number): BlobKind {
  if (unit < 0.15) return 'round'
  if (unit < 0.45) return 'diamond'
  if (unit < 0.75) return 'square'
  return 'octagon'
}

/** Distance-like value of a point in the frame of a blob; its inradius is the value 1 unit away. */
function shapeDistance(u: number, v: number, kind: BlobKind): number {
  const au = Math.abs(u)
  const av = Math.abs(v)
  switch (kind) {
    case 'round':
      return Math.hypot(u, v)
    case 'diamond':
      return (au + av) / Math.SQRT2
    case 'square':
      return Math.max(au, av)
    case 'octagon':
      return Math.max(au, av, (au + av) / Math.SQRT2)
  }
}

interface Blob {
  center: Point
  radius: number
  /** Rotation of the blob, in radians. */
  angle: number
  kind: BlobKind
}

function blobValue(blob: Blob, x: number, y: number): number {
  const dx = x - blob.center[0]
  const dy = y - blob.center[1]
  const cos = Math.cos(blob.angle)
  const sin = Math.sin(blob.angle)
  return shapeDistance(dx * cos + dy * sin, -dx * sin + dy * cos, blob.kind) - blob.radius
}

/** Lobes around a point lake, at random angles, sizes and outlines. */
function pointLobes(spot: Point, radius: number, unit: (seed: number) => number): Blob[] {
  return Array.from({ length: POINT_LAKE_LOBES }, (_, index) => {
    const direction = Math.PI * 2 * unit(100 + index)
    const distance = radius * (0.5 + 0.5 * unit(110 + index))
    return {
      center: [
        spot[0] + Math.cos(direction) * distance,
        spot[1] + Math.sin(direction) * distance,
      ],
      radius: radius * (0.5 + 0.3 * unit(120 + index)),
      angle: Math.PI * unit(130 + index),
      kind: blobKind(unit(140 + index)),
    }
  })
}

/** Broad caps at the ends of a border lake, often cornered, aligned with the border. */
function borderEndCaps(segments: LakeSegment[], scale: number): Blob[] {
  const ends = new Map<string, { center: Point; direction: number }>()
  for (const { from, to } of segments) {
    const direction = Math.atan2(to[1] - from[1], to[0] - from[0])
    ends.set(pointKey(from), { center: from, direction })
    ends.set(pointKey(to), { center: to, direction })
  }
  return [...ends.values()].map(({ center, direction }) => {
    const unit = (seed: number) => unitAt(center, seed)
    return {
      center,
      radius:
        (END_CAP_MIN_RADIUS + END_CAP_RADIUS_SPREAD * unit(5)) * LAKE_RADIUS * scale,
      angle: direction + (unit(6) - 0.5) * 0.9,
      kind: blobKind(unit(8)),
    }
  })
}

/** Minimum of two fields with a soft join of the given width. */
function smoothMin(a: number, b: number, width: number): number {
  const blend = Math.max(width - Math.abs(a - b), 0) / width
  return Math.min(a, b) - (blend * blend * width) / 4
}

/**
 * Outline and inner rings of one lake: the zero contour of a signed field,
 * negative in the water. The field joins a body, whose width swells and
 * pinches along the border and whose shore is roughened by smooth noise, a
 * thin core that keeps the border inside the lake, and a few buds. The
 * noise depends on map coordinates only, so a lake never changes between
 * renders.
 */
export function lakeShape(
  segments: LakeSegment[],
  scale: number,
  exclusions: Disk[] = [],
): LakeShape | null {
  if (segments.length === 0) return null
  const isPoint = segments.every(({ from, to }) => from[0] === to[0] && from[1] === to[1])
  const spot = segments[0].from
  const unit = (seed: number) => unitAt(spot, seed)
  const pointRadius = (POINT_LAKE_MIN_RADIUS + POINT_LAKE_RADIUS_SPREAD * unit(7)) * scale
  const reference = isPoint ? pointRadius : LAKE_RADIUS * scale
  const stretch = POINT_LAKE_MIN_STRETCH + POINT_LAKE_STRETCH_SPREAD * unit(11)
  const angle = Math.PI * unit(13)
  const bodyKind = blobKind(unit(15))
  const warp = (isPoint ? POINT_LAKE_WARP : BORDER_LAKE_WARP) * scale
  const roughnessScale =
    (isPoint ? POINT_LAKE_ROUGHNESS : BORDER_LAKE_ROUGHNESS) * (LAKE_RADIUS / 10)
  // Largest value the noise can add to the distance field.
  const maxRoughness = (3.2 + 1.8) * 1.7 * scale * roughnessScale
  const buds = isPoint ? [] : lakeBuds(segments, scale)
  const lobes = isPoint ? pointLobes(spot, pointRadius, unit) : []
  const endCaps = isPoint ? [] : borderEndCaps(segments, scale)
  const step = Math.max(1, reference * CELL)
  const margin = reference * 2.5 + warp * 1.5 + 2 * maxRoughness + BUD_MAX_EXTENT * scale
  const xs = segments.flatMap(({ from, to }) => [from[0], to[0]])
  const ys = segments.flatMap(({ from, to }) => [from[1], to[1]])
  const originX = Math.min(...xs) - margin
  const originY = Math.min(...ys) - margin
  const nx = Math.ceil((Math.max(...xs) + margin - originX) / step) + 1
  const ny = Math.ceil((Math.max(...ys) + margin - originY) / step) + 1
  const field = new Float32Array(nx * ny)
  const nearby = exclusions.filter(
    ({ center, radius }) =>
      center[0] >= originX - radius &&
      center[0] <= originX + nx * step + radius &&
      center[1] >= originY - radius &&
      center[1] <= originY + ny * step + radius,
  )
  for (let j = 0; j < ny; j += 1) {
    for (let i = 0; i < nx; i += 1) {
      const x = originX + i * step
      const y = originY + j * step
      const warpedX = x + valueNoise(x, y, 14 * scale, 21) * warp
      const warpedY = y + valueNoise(x, y, 14 * scale, 22) * warp
      const roughness =
        (valueNoise(x, y, 38 * scale, 1) * 3.2 + valueNoise(x, y, 17 * scale, 2) * 1.8) *
        1.7 *
        scale *
        roughnessScale
      let value: number
      if (isPoint) {
        const dx = warpedX - spot[0]
        const dy = warpedY - spot[1]
        const along = (dx * Math.cos(angle) + dy * Math.sin(angle)) / stretch
        const across = -dx * Math.sin(angle) + dy * Math.cos(angle)
        value =
          shapeDistance(along, across, bodyKind) + roughness - maxRoughness - pointRadius
        for (const lobe of lobes) {
          const lobeValue = blobValue(lobe, warpedX, warpedY) + roughness - maxRoughness
          value = smoothMin(value, lobeValue, POINT_LAKE_BLEND * scale)
        }
      } else {
        let warped = Infinity
        let straight = Infinity
        for (const segment of segments) {
          warped = Math.min(warped, distanceToSegment(warpedX, warpedY, segment))
          straight = Math.min(straight, distanceToSegment(x, y, segment))
        }
        // The lake swells and pinches along its border.
        const swell = 0.6 + 0.8 * ((valueNoise(x, y, 30 * scale, 3) + 1) / 2)
        value = Math.min(
          warped + roughness - LAKE_RADIUS * scale * swell,
          straight - CORE_RADIUS * scale,
        )
        for (const cap of endCaps) {
          const capValue = blobValue(cap, warpedX, warpedY) + roughness
          value = smoothMin(value, capValue, END_CAP_BLEND * scale)
        }
      }
      for (const bud of buds) {
        const stalk =
          projectOnSegment(warpedX, warpedY, bud).distance - BUD_STALK_RADIUS * scale
        const bulb = blobValue(bud.bulb, warpedX, warpedY)
        value = smoothMin(value, Math.min(stalk, bulb), BUD_BLEND * scale)
      }
      // No water inside an exclusion disk: something else stands there.
      for (const { center, radius } of nearby) {
        value = Math.max(value, radius - Math.hypot(x - center[0], y - center[1]))
      }
      field[j * nx + i] = value
    }
  }
  const grid: Grid = { nx, ny, originX, originY, step, field }
  const outlines = smoothLoops(contourLoops(grid, 0))
  const shore = loopsToPath(outlines)
  if (!shore) return null
  const rings: LakeRing[] = []
  RING_OPACITIES.forEach((opacity, index) => {
    const d = loopsToPath(
      smoothLoops(contourLoops(grid, -reference * RING_GAP * (index + 1))),
    )
    if (d) rings.push({ d, opacity })
  })
  const first = segments[0]
  return { key: `${pointKey(first.from)}|${pointKey(first.to)}`, shore, outlines, rings }
}

/** Whether a point lies in the water of one of the lakes (even-odd over the outlines). */
export function isInLake(point: Point, lakes: LakeShape[]): boolean {
  return lakes.some(
    ({ outlines }) =>
      outlines.filter((outline) => polygonContains(outline, point)).length % 2 === 1,
  )
}

/**
 * Whether an icon of the given size would paint over a lake: its centre or
 * any of four points around it falls in the water.
 */
export function iconTouchesLake(
  x: number,
  y: number,
  size: number,
  lakes: LakeShape[],
): boolean {
  const reach = size * 0.4
  return [
    [x, y],
    [x - reach, y],
    [x + reach, y],
    [x, y - reach],
    [x, y + reach],
  ].some((point) => isInLake(point as Point, lakes))
}

/** Every lake of a map, one per group of touching lake borders. */
export function computeLakes(
  segments: LakeSegment[],
  scale: number,
  exclusions: Disk[] = [],
): LakeShape[] {
  return groupLakeSegments(segments).flatMap((group) => {
    const shape = lakeShape(group, scale, exclusions)
    return shape ? [shape] : []
  })
}
