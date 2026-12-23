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
  M: 'maneuver',
}

/** The reach of the order whose verb is `verb` (A, S or M). */
export function reachOfOrder(verb: string): BorderReach {
  return REACH_OF_ORDER[verb]
}

/** The order verbs that go to a neighbouring territory, from the most to the least demanding border. */
const NEIGHBOR_VERBS = ['A', 'S', 'M'] as const

/**
 * The verbs (A, S, M) of the orders an army can send towards each neighbour of
 * `territory`, read from the border kinds the engine published. A neighbour no
 * order reaches (a mountain border) is left out.
 */
export function ordersTowardsNeighbors(territory: Territory): Map<string, string[]> {
  const orders = new Map<string, string[]>()
  for (const verb of NEIGHBOR_VERBS) {
    for (const id of neighborsOf(territory, reachOfOrder(verb))) {
      orders.set(id, [...(orders.get(id) ?? []), verb])
    }
  }
  return orders
}
