import type { BorderKind, Territory } from '@/types'

/** What crosses a border: an attack, a support (also every rule but the manoeuvre order: retreat, supply, fiefs) or a manoeuvre (`M` only). */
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

/**
 * The reach of each order that goes to a neighbouring territory: only the
 * manoeuvre order crosses a lake, and only the attack is stopped by a marsh.
 */
const REACH_OF_ORDER: Record<string, BorderReach> = {
  A: 'attack',
  S: 'support',
  J: 'support',
  D: 'support',
  M: 'maneuver',
}

/** The reach of the order whose verb is `verb` (A, S, J, D or M). */
export function reachOfOrder(verb: string): BorderReach {
  return REACH_OF_ORDER[verb]
}
