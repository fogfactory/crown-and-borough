import type { BorderKind, Territory } from '@/types'

/** What crosses a border: an attack, a support or a manoeuvre (also retreat, supply, control). */
export type BorderReach = 'attack' | 'support' | 'maneuver'

/** Border kinds each reach can cross: a plain border, then a marsh, then a lake. */
const CROSSABLE: Record<BorderReach, readonly BorderKind[]> = {
  attack: ['none'],
  support: ['none', 'marsh'],
  maneuver: ['none', 'marsh', 'lake'],
}

/** Codes of the territories a territory reaches across its borders. */
export function neighborsOf(territory: Territory, reach: BorderReach): string[] {
  return territory.borders
    .filter((border) => CROSSABLE[reach].includes(border.kind))
    .map((border) => border.id)
}
