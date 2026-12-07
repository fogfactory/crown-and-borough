import { borderIconPlacements, type IconPlacement } from '@/lib/chaotic-icons'
import {
  edgeKey,
  meanTerritoryArea,
  pointKey,
  polygonEdges,
} from '@/lib/map-svg-geometry'
import { distanceToSegment, type LakeSegment } from '@/lib/lake-shapes'
import type { BorderKind, CornerContact, MapData, Point, Territory } from '@/types'

/** Reference of the maps stored before the server published it: 1000x700, 52 territories. */
const LEGACY_REFERENCE_MEAN_TERRITORY_AREA = (1000 * 700) / 52

export interface OuterBorder {
  key: string
  from: Point
  to: Point
}

export interface SharedBorder {
  key: string
  from: Point
  to: Point
  /** What the border allows; `none` is a plain border. */
  kind: BorderKind
  /** Codes of the two territories the border separates, sorted. */
  between: [string, string]
}

export interface MapBorders {
  mapWidth: number
  mapHeight: number
  /** Polygon edges that belong to a single territory: the map's outline. */
  outerBorders: OuterBorder[]
  /** Edges shared by two declared neighbours, passable or not. */
  sharedBorders: SharedBorder[]
}

/**
 * Variant of an impassable frontier, as tagged by the server: mountains and
 * marsh are strung as icon series, a lake is drawn as a body of water.
 */
export type ImpassableBorderKind = Exclude<BorderKind, 'none'>

export interface ImpassableBorderIcon {
  key: string
  kind: Exclude<ImpassableBorderKind, 'lake'>
  placement: IconPlacement
  /** Kept even over water: it marks a vertex where a wall meets a softer border. */
  pinned?: boolean
}

/**
 * Scale annotations from the actual territory footprint, not the player
 * count, so markers keep a constant size relative to their territory.
 */
export function mapAnnotationScale(
  territories: Territory[],
  referenceMeanArea: number = LEGACY_REFERENCE_MEAN_TERRITORY_AREA,
): number {
  const meanArea = meanTerritoryArea(territories)
  return meanArea > 0 ? Math.sqrt(meanArea / referenceMeanArea) : 1
}

/** Map extent and the outer/shared border segments derived from the polygons. */
export function computeMapBorders(map: MapData): MapBorders {
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity
  const territoriesById = new Map(
    map.territories.map((territory) => [territory.id, territory]),
  )
  const edges = new Map<string, { from: Point; to: Point; occurrences: number }>()
  const pairs = new Map<string, { ids: [string, string]; kind: BorderKind }>()

  const addPair = (firstId: string, secondId: string, kind: BorderKind) => {
    if (firstId === secondId || !territoriesById.has(secondId)) {
      return
    }

    const ids: [string, string] =
      firstId < secondId ? [firstId, secondId] : [secondId, firstId]
    const key = JSON.stringify(ids)
    if (!pairs.has(key)) {
      pairs.set(key, { ids, kind })
    }
  }

  for (const territory of map.territories) {
    for (const [x, y] of territory.points) {
      minX = Math.min(minX, x)
      minY = Math.min(minY, y)
      maxX = Math.max(maxX, x)
      maxY = Math.max(maxY, y)
    }

    for (const [from, to] of polygonEdges(territory.points)) {
      const key = edgeKey(from, to)
      const edge = edges.get(key)
      if (edge) {
        edge.occurrences += 1
      } else {
        edges.set(key, { from, to, occurrences: 1 })
      }
    }

    for (const border of territory.borders) {
      addPair(territory.id, border.id, border.kind)
    }
  }

  const outerBorders: OuterBorder[] = []
  for (const [key, edge] of edges) {
    if (edge.occurrences === 1) {
      outerBorders.push({ key, from: edge.from, to: edge.to })
    }
  }

  const sharedBorders: SharedBorder[] = []
  const renderedEdges = new Set<string>()
  for (const [pairKey, pair] of pairs) {
    const first = territoriesById.get(pair.ids[0])
    const second = territoriesById.get(pair.ids[1])
    if (!first || !second) {
      continue
    }

    const secondEdges = new Set(
      polygonEdges(second.points).map(([from, to]) => edgeKey(from, to)),
    )
    for (const [from, to] of polygonEdges(first.points)) {
      const key = edgeKey(from, to)
      if (!secondEdges.has(key) || renderedEdges.has(key)) {
        continue
      }

      renderedEdges.add(key)
      sharedBorders.push({
        key: `${pairKey}-${key}`,
        from,
        to,
        kind: pair.kind,
        between: pair.ids,
      })
    }
  }

  return {
    mapWidth: Number.isFinite(minX) ? maxX + minX : 1,
    mapHeight: Number.isFinite(minY) ? maxY + minY : 1,
    outerBorders,
    sharedBorders,
  }
}

/** Impassable borders between lake terrains: the ones drawn as bodies of water. */
function lakeBorderSegments(sharedBorders: SharedBorder[]): LakeSegment[] {
  return sharedBorders
    .filter((border) => border.kind === 'lake')
    .map(({ from, to }) => ({ from, to }))
}

/** Radius around a wall vertex that no water enters, at scale 1: the mountain stands there. */
export const WALL_CLEARANCE = 13

/**
 * Vertices where mountains meet a marsh, a lake or a point contact (territories
 * touching only at the vertex): the most restrictive border is the one to show
 * there, so nothing softer seems to let an attack through.
 */
function wallVertices(
  sharedBorders: SharedBorder[],
  cornerContacts: CornerContact[] | null,
): Map<string, Point> {
  const contactPoints = new Set(
    (cornerContacts ?? []).map(({ point }) => pointKey(point)),
  )
  const kindsAt = new Map<string, { point: Point; kinds: Set<BorderKind> }>()
  for (const border of sharedBorders) {
    for (const vertex of [border.from, border.to]) {
      const key = pointKey(vertex)
      const entry = kindsAt.get(key) ?? { point: vertex, kinds: new Set<BorderKind>() }
      entry.kinds.add(border.kind)
      kindsAt.set(key, entry)
    }
  }
  return new Map(
    [...kindsAt]
      .filter(
        ([key, { kinds }]) =>
          kinds.has('mountains') &&
          (kinds.has('marsh') || kinds.has('lake') || contactPoints.has(key)),
      )
      .map(([key, { point }]) => [key, point]),
  )
}

/** How close a lake border must pass to a point contact for them to merge, at scale 1. */
const LAKE_NEARBY = 22

/**
 * Where territories meet at a single point, the contact is mountains at a wall
 * vertex (a mountain border ends there), otherwise a lake if a lake border
 * passes close by (so the two never clash, and no peaks are hidden under the
 * water) or no mountain terrain is involved, and mountains if one is. Never a
 * marsh: a diagonal shortcut across a marsh would need cross-support rules that
 * are not worth explaining.
 */
function cornerSites(
  lakeSegments: LakeSegment[],
  territoriesById: Map<string, Territory>,
  cornerContacts: CornerContact[] | null,
  annotationScale: number,
  walls: Map<string, Point>,
): Array<{ point: Point; kind: 'mountains' | 'lake' }> {
  const reach = LAKE_NEARBY * annotationScale
  const sites = new Map<string, { point: Point; mountain: boolean }>()
  for (const { point, between } of cornerContacts ?? []) {
    const terrains = between.map((id) => territoriesById.get(id)?.terrain)
    if (terrains.some((terrain) => terrain === undefined)) continue
    const key = pointKey(point)
    const site = sites.get(key) ?? { point, mountain: false }
    site.mountain ||= terrains.includes('mountain')
    sites.set(key, site)
  }
  return [...sites.values()].map(({ point, mountain }) => ({
    point,
    kind:
      !walls.has(pointKey(point)) &&
      (!mountain ||
        lakeSegments.some(
          (segment) => distanceToSegment(point[0], point[1], segment) < reach,
        ))
        ? 'lake'
        : 'mountains',
  }))
}

/** What the borders of a map imply together, computed once and shared by the renderers. */
export interface BorderContext {
  /** Vertices where mountains meet something softer, by point key: a mountain stands there. */
  walls: Map<string, Point>
  /**
   * The water: the lake borders, and each lake corner as a zero-length segment
   * (a small lake, merged with the lakes that touch it).
   */
  lakeSegments: LakeSegment[]
  /** Point contacts shown as mountains, apart from the wall vertices. */
  cornerMountains: Point[]
}

export function borderContext(
  sharedBorders: SharedBorder[],
  territories: Territory[],
  cornerContacts: CornerContact[] | null | undefined,
  annotationScale: number,
): BorderContext {
  const territoriesById = new Map(
    territories.map((territory) => [territory.id, territory]),
  )
  const walls = wallVertices(sharedBorders, cornerContacts ?? null)
  const borderSegments = lakeBorderSegments(sharedBorders)
  const corners = cornerSites(
    borderSegments,
    territoriesById,
    cornerContacts ?? null,
    annotationScale,
    walls,
  )
  return {
    walls,
    lakeSegments: [
      ...borderSegments,
      ...corners
        .filter((site) => site.kind === 'lake')
        .map(({ point }) => ({ from: point, to: point })),
    ],
    // A wall vertex already has its mountain.
    cornerMountains: corners
      .filter((site) => site.kind === 'mountains' && !walls.has(pointKey(site.point)))
      .map(({ point }) => point),
  }
}

/**
 * Impassable frontiers other than lakes render as a chaotic chain of icons
 * along each shared border segment instead of a plain stroke, the series
 * given by the border's tag. Deterministic per segment so the chains
 * never jump between renders. A point contact has no frontier to string icons
 * along: mountains mark it as non-adjacent where a mountain is involved (the other
 * contacts are lakes).
 */
export function impassableBorderIcons(
  sharedBorders: SharedBorder[],
  annotationScale: number,
  context: BorderContext,
): ImpassableBorderIcon[] {
  const strung: ImpassableBorderIcon[] = []
  for (const border of sharedBorders) {
    const kind = border.kind
    if (kind === 'none' || kind === 'lake') {
      continue
    }
    const placements = borderIconPlacements(
      border.from,
      border.to,
      border.key,
      18 * annotationScale,
      17 * annotationScale,
    )
    placements.forEach((placement, index) => {
      strung.push({
        key: `${border.key}-${index}`,
        kind,
        placement: { ...placement, rotation: 0 },
      })
    })
  }
  // At a vertex where a wall meets something softer, the wall is what shows: a
  // mountain stands on the vertex and no marsh icon crowds it.
  const { walls } = context
  const wallPoints = [...walls.values()]
  const clearance = WALL_CLEARANCE * annotationScale
  const items = strung.filter(
    ({ kind, placement }) =>
      kind !== 'marsh' ||
      !wallPoints.some(
        ([x, y]) => Math.hypot(placement.x - x, placement.y - y) < clearance,
      ),
  )
  for (const [key, [x, y]] of walls) {
    items.push({
      key: `wall-${key}`,
      kind: 'mountains',
      placement: { x, y, size: 18 * annotationScale, rotation: 0 },
      pinned: true,
    })
  }
  for (const [x, y] of context.cornerMountains) {
    items.push({
      key: `corner-${x}-${y}`,
      kind: 'mountains',
      placement: { x, y, size: 18 * annotationScale, rotation: 0 },
    })
  }
  // Depth-sort by canvas position: icons lower on the map paint over the
  // ones they overlap above them. Mountains always paint over marsh icons.
  const layer = (icon: ImpassableBorderIcon) => (icon.kind === 'mountains' ? 1 : 0)
  return items.sort(
    (first, second) =>
      layer(first) - layer(second) || first.placement.y - second.placement.y,
  )
}
