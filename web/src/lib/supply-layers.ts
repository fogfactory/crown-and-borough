import { polylineLength } from '@/lib/region-geometry'
import type { Point } from '@/types'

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
 * The part of a path up to the cell `at` (included): where a supply line
 * stops. A cut cell off the path ends the line at the cell itself.
 */
export function pathUntil(path: string[], at: string): string[] {
  const index = path.indexOf(at)
  return index >= 0 ? path.slice(0, index + 1) : [...path, at]
}
