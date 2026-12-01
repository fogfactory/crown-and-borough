import { centroid, edgeKey, polygonEdges } from '@/lib/map-svg-geometry'
import { chainSegments, insetPolygon, polygonArea } from '@/lib/region-geometry'
import type { Point, Territory } from '@/types'

const BLOB_LOBES = 10
/** Share of the free distance to the territory border the blob reaches. */
const BLOB_REACH = 0.62
/** Relative radius wobble between lobes. */
const BLOB_WOBBLE = 0.18

function hash(text: string): number {
  let value = 2166136261
  for (let index = 0; index < text.length; index += 1) {
    value = Math.imul(value ^ text.charCodeAt(index), 16777619)
  }
  return value >>> 0
}

/** Distance from `origin` along `angle` to the polygon border (Infinity if none). */
function rayDistance(polygon: Point[], origin: Point, angle: number): number {
  const dx = Math.cos(angle)
  const dy = Math.sin(angle)
  let best = Infinity
  for (let index = 0; index < polygon.length; index += 1) {
    const [ax, ay] = polygon[index]
    const [bx, by] = polygon[(index + 1) % polygon.length]
    const ex = bx - ax
    const ey = by - ay
    const denominator = dx * ey - dy * ex
    if (Math.abs(denominator) < 1e-9) continue
    const t = ((ax - origin[0]) * ey - (ay - origin[1]) * ex) / denominator
    const u = ((ax - origin[0]) * dy - (ay - origin[1]) * dx) / denominator
    if (t > 0 && u >= 0 && u <= 1 && t < best) best = t
  }
  return best
}

/**
 * Organic closed blob around the territory's centroid, deterministic per
 * territory id and kept inside the territory: each lobe stops short of the
 * border along its own ray. Returned as a smooth closed SVG path.
 */
export function territoryBlobPath(territoryId: string, polygon: Point[]): string {
  if (polygon.length < 3) return ''
  const origin = centroid(polygon)
  const seed = hash(territoryId)
  const points: Point[] = []
  for (let lobe = 0; lobe < BLOB_LOBES; lobe += 1) {
    const angle = (lobe / BLOB_LOBES) * Math.PI * 2
    const free = rayDistance(polygon, origin, angle)
    if (!Number.isFinite(free)) continue
    const wobble = 1 - BLOB_WOBBLE + (((seed >>> (lobe * 3)) & 7) / 7) * BLOB_WOBBLE * 2
    const radius = free * BLOB_REACH * wobble
    points.push([
      origin[0] + Math.cos(angle) * radius,
      origin[1] + Math.sin(angle) * radius,
    ])
  }
  if (points.length < 3) return ''
  // Closed Catmull-Rom spline as cubic Béziers.
  const count = points.length
  let path = `M ${points[0][0]},${points[0][1]}`
  for (let index = 0; index < count; index += 1) {
    const p0 = points[(index - 1 + count) % count]
    const p1 = points[index]
    const p2 = points[(index + 1) % count]
    const p3 = points[(index + 2) % count]
    path += ` C ${p1[0] + (p2[0] - p0[0]) / 6},${p1[1] + (p2[1] - p0[1]) / 6} ${p2[0] - (p3[0] - p1[0]) / 6},${p2[1] - (p3[1] - p1[1]) / 6} ${p2[0]},${p2[1]}`
  }
  return `${path} Z`
}

/** Blob around a run of adjacent territories sharing a group key. */
export interface GroupBlob {
  key: string
  /** Territory ids of the run, in map order. */
  ids: string[]
  path: string
}

/** Inset of a merged blob from the outline of the territories it covers, in map units. */
const MERGED_BLOB_INSET = 9

/** Closed rounded outline: quadratic curves between edge midpoints, vertices as controls. */
function roundedLoopPath(points: Point[]): string {
  const count = points.length
  const middle = (first: Point, second: Point): Point => [
    (first[0] + second[0]) / 2,
    (first[1] + second[1]) / 2,
  ]
  const start = middle(points[count - 1], points[0])
  let path = `M ${start[0]},${start[1]}`
  for (let index = 0; index < count; index += 1) {
    const control = points[index]
    const end = middle(points[index], points[(index + 1) % count])
    path += ` Q ${control[0]},${control[1]} ${end[0]},${end[1]}`
  }
  return `${path} Z`
}

/**
 * One blob per run of adjacent territories with the same group key: a lone
 * territory gets its centroid blob; a run gets a single rounded blob inset
 * from the outline of its whole footprint (holes expand, so the blob stays
 * inside the territories it covers).
 */
export function groupBlobs(
  territories: Territory[],
  keyOf: (territoryId: string) => string | undefined,
): GroupBlob[] {
  const included = territories.filter((territory) => keyOf(territory.id) !== undefined)
  const sides = new Map<string, string[]>()
  for (const territory of included) {
    for (const edge of polygonEdges(territory.points)) {
      const key = edgeKey(edge[0], edge[1])
      sides.set(key, [...(sides.get(key) ?? []), territory.id])
    }
  }
  const neighbours = new Map<string, string[]>()
  for (const pair of sides.values()) {
    if (pair.length !== 2 || keyOf(pair[0]) !== keyOf(pair[1])) continue
    neighbours.set(pair[0], [...(neighbours.get(pair[0]) ?? []), pair[1]])
    neighbours.set(pair[1], [...(neighbours.get(pair[1]) ?? []), pair[0]])
  }

  const seen = new Set<string>()
  const blobs: GroupBlob[] = []
  for (const territory of included) {
    if (seen.has(territory.id)) continue
    const run: string[] = []
    const queue = [territory.id]
    seen.add(territory.id)
    while (queue.length > 0) {
      const id = queue.pop() as string
      run.push(id)
      for (const next of neighbours.get(id) ?? []) {
        if (!seen.has(next)) {
          seen.add(next)
          queue.push(next)
        }
      }
    }
    const inRun = new Set(run)
    const members = included.filter((candidate) => inRun.has(candidate.id))
    const key = keyOf(territory.id) as string
    if (members.length === 1) {
      blobs.push({
        key,
        ids: [territory.id],
        path: territoryBlobPath(territory.id, territory.points),
      })
      continue
    }
    const boundary: Array<[Point, Point]> = []
    for (const member of members) {
      for (const edge of polygonEdges(member.points)) {
        const owners = sides.get(edgeKey(edge[0], edge[1])) ?? []
        if (owners.filter((id) => inRun.has(id)).length === 1) boundary.push(edge)
      }
    }
    const loops = chainSegments(boundary).filter((loop) => loop.length >= 3)
    const outer = Math.max(...loops.map((loop) => polygonArea(loop)))
    const path = loops
      .map((loop) =>
        roundedLoopPath(
          insetPolygon(
            loop,
            polygonArea(loop) === outer ? MERGED_BLOB_INSET : -MERGED_BLOB_INSET,
          ),
        ),
      )
      .join(' ')
    blobs.push({ key, ids: members.map((member) => member.id), path })
  }
  return blobs
}
