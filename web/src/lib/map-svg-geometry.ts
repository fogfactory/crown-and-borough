import { clientToMapPoint } from '@/lib/map-gestures'
import { insetPolygon } from '@/lib/region-geometry'
import type { MapData, Point, Territory } from '@/types'

/** Centre of each territory: where the supply layers anchor their nodes and lines. */
export function territoryCenters(territories: Territory[]): Map<string, Point> {
  return new Map(
    territories.map((territory) => [territory.id, centroid(territory.points)] as const),
  )
}

/** SVG `points` attribute of a polyline. */
export function polylinePoints(points: Point[]): string {
  return points.map(([x, y]) => `${x},${y}`).join(' ')
}

export function pointsToPath(points: Point[]): string {
  if (points.length === 0) {
    return ''
  }

  const [first, ...rest] = points
  return `M ${first[0]},${first[1]} ${rest.map(([x, y]) => `L ${x},${y}`).join(' ')} Z`
}

/**
 * Path of one gradient ring: each boundary loop paired with its inset twin
 * (holes expand outward so the ring stays inside the region), filled with
 * the even-odd rule.
 */
export function regionRingPath(
  loops: Point[][],
  inset: number,
  isHole: (loop: Point[]) => boolean,
): string {
  return loops
    .map((loop) => {
      const offset = insetPolygon(loop, isHole(loop) ? -inset : inset)
      return `${pointsToPath(loop)} ${pointsToPath(offset)}`
    })
    .join(' ')
}

export function pointKey([x, y]: Point): string {
  return `${x},${y}`
}

export function edgeKey(from: Point, to: Point): string {
  const fromKey = pointKey(from)
  const toKey = pointKey(to)

  return fromKey < toKey ? `${fromKey}|${toKey}` : `${toKey}|${fromKey}`
}

export function polygonEdges(points: Point[]): Array<[Point, Point]> {
  if (points.length < 2) {
    return []
  }

  return points.map((point, index): [Point, Point] => [
    point,
    points[(index + 1) % points.length],
  ])
}

/** Bounding box [minX, minY, maxX, maxY] of point lists, or null when empty. */
export function boundsOf(pointLists: Point[][]): [number, number, number, number] | null {
  let bounds: [number, number, number, number] | null = null
  for (const points of pointLists) {
    for (const [x, y] of points) {
      bounds = bounds
        ? [
            Math.min(bounds[0], x),
            Math.min(bounds[1], y),
            Math.max(bounds[2], x),
            Math.max(bounds[3], y),
          ]
        : [x, y, x, y]
    }
  }
  return bounds
}

export function centroid(points: Point[]): Point {
  if (points.length === 0) {
    return [0, 0]
  }

  const total = points.reduce((sum, [x, y]) => ({ x: sum.x + x, y: sum.y + y }), {
    x: 0,
    y: 0,
  })

  return [total.x / points.length, total.y / points.length]
}

export function polygonArea(points: Point[]): number {
  if (points.length < 3) {
    return 0
  }

  let twiceArea = 0
  for (let index = 0; index < points.length; index += 1) {
    const [x, y] = points[index]
    const [nextX, nextY] = points[(index + 1) % points.length]
    twiceArea += x * nextY - nextX * y
  }
  return Math.abs(twiceArea) / 2
}

export function meanTerritoryArea(territories: MapData['territories']): number {
  if (territories.length === 0) {
    return 0
  }

  return (
    territories.reduce((total, territory) => total + polygonArea(territory.points), 0) /
    territories.length
  )
}

export function clientToSvgPoint(
  svg: SVGSVGElement,
  clientX: number,
  clientY: number,
  viewWidth: number,
  viewHeight: number,
  originX: number,
  originY: number,
): Point {
  const bounds = svg.getBoundingClientRect()
  const [x, y] = clientToMapPoint(clientX, clientY, viewWidth, viewHeight, bounds)
  return [x + originX, y + originY]
}

export function getTerritoryIdFromTarget(target: EventTarget | null): string | null {
  if (!(target instanceof Element)) {
    return null
  }

  return (
    target.closest<SVGPathElement>('[data-territory-id]')?.dataset.territoryId ?? null
  )
}

/** Ray-casting test: whether `point` lies inside the polygon `points`. */
export function pointInPolygon([x, y]: Point, points: Point[]): boolean {
  let inside = false
  for (
    let index = 0, previous = points.length - 1;
    index < points.length;
    previous = index++
  ) {
    const [xi, yi] = points[index]
    const [xj, yj] = points[previous]
    if (yi > y !== yj > y && x < ((xj - xi) * (y - yi)) / (yj - yi) + xi) {
      inside = !inside
    }
  }
  return inside
}

/** Whether the marker's footprint (offsets from its anchor) lies wholly inside the polygon. */
export function footprintFits(
  [x, y]: Point,
  points: Point[],
  footprint: Point[],
): boolean {
  return footprint.every(([dx, dy]) => pointInPolygon([x + dx, y + dy], points))
}

/**
 * Keeps a marker on its own territory. A marker whose footprint (offsets from
 * its anchor, in the polygon's units) fits stays at `preferred`; one that
 * spills over a neighbour is pulled back along the line to `center` until it
 * fits. On a cell too small for the footprint even at `center`, the first of
 * `fallbacks` (in order) that fits is used, else the first one anyway: the
 * marker may then overlap other elements, which beats standing on a neighbour.
 */
export function placeMarker(
  preferred: Point,
  fallbacks: Point[],
  points: Point[],
  center: Point,
  footprint: Point[],
): Point {
  const fits = (point: Point) => footprintFits(point, points, footprint)
  if (fits(preferred)) {
    return preferred
  }
  if (!fits(center)) {
    return fallbacks.find(fits) ?? fallbacks[0] ?? preferred
  }
  const along = (ratio: number): Point => [
    center[0] + (preferred[0] - center[0]) * ratio,
    center[1] + (preferred[1] - center[1]) * ratio,
  ]
  let inside = 0
  let outside = 1
  for (let step = 0; step < 12; step += 1) {
    const middle = (outside + inside) / 2
    if (fits(along(middle))) inside = middle
    else outside = middle
  }
  return along(inside)
}

/**
 * Edges bounding a set of territories: those no other territory of the set
 * shares, so the merged outline of the footprint without inner borders.
 */
export function footprintBoundary(
  territories: Array<{ id: string; points: Point[] }>,
  ids: ReadonlySet<string>,
): Array<{ key: string; from: Point; to: Point }> {
  const edges = new Map<string, { from: Point; to: Point; count: number }>()
  for (const territory of territories) {
    if (!ids.has(territory.id)) continue
    for (const [from, to] of polygonEdges(territory.points)) {
      const key = edgeKey(from, to)
      const known = edges.get(key)
      if (known) known.count += 1
      else edges.set(key, { from, to, count: 1 })
    }
  }
  return [...edges]
    .filter(([, edge]) => edge.count === 1)
    .map(([key, edge]) => ({ key, from: edge.from, to: edge.to }))
}
