import { useMemo } from 'react'

import { computeLakes, iconTouchesLake, type LakeShape } from '@/lib/lake-shapes'
import {
  computeMapBorders,
  impassableBorderIcons as computeImpassableBorderIcons,
  borderContext,
  WALL_CLEARANCE,
  mapAnnotationScale,
  type ImpassableBorderIcon,
  type MapBorders,
} from '@/lib/map-borders'
import type { MapData } from '@/types'

export interface MapBordersLayout extends MapBorders {
  /** Size multiplier for markers and labels, relative to the reference map. */
  annotationScale: number
  impassableBorderIcons: ImpassableBorderIcon[]
  lakes: LakeShape[]
}

/**
 * Map extent, border segments, the icon chains drawn along the impassable
 * ones and the lakes. Borders only recompute when the map changes; the chains
 * and lakes also follow the annotation scale.
 */
export function useMapBorders(map: MapData): MapBordersLayout {
  const borders = useMemo(() => computeMapBorders(map), [map])
  const annotationScale = mapAnnotationScale(
    map.territories,
    map.referenceMeanTerritoryArea,
  )
  const { sharedBorders } = borders
  const context = useMemo(
    () =>
      borderContext(sharedBorders, map.territories, map.cornerContacts, annotationScale),
    [sharedBorders, map.territories, map.cornerContacts, annotationScale],
  )
  const lakes = useMemo(
    () =>
      computeLakes(
        context.lakeSegments,
        annotationScale,
        [...context.walls.values()].map((center) => ({
          center,
          radius: WALL_CLEARANCE * annotationScale,
        })),
      ),
    [context, annotationScale],
  )
  // Icons that would paint over a lake are dropped, so a marsh or mountain
  // chain stops at the shore instead of overflowing onto the water.
  const impassableBorderIcons = useMemo(
    () =>
      computeImpassableBorderIcons(sharedBorders, annotationScale, context).filter(
        ({ placement, pinned }) =>
          pinned || !iconTouchesLake(placement.x, placement.y, placement.size, lakes),
      ),
    [sharedBorders, annotationScale, context, lakes],
  )
  return { ...borders, annotationScale, impassableBorderIcons, lakes }
}
