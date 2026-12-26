import type { Player } from '@/types'

/** The nobles of a house against its cap, and the cap bonus its bastards could still add. */
export interface NobleFigure {
  count: number
  limit: number
  /** Cap bonus not used yet: what the bastards still to come would add. */
  spare: number
}

export function nobleFigure(player: Player | undefined): NobleFigure | null {
  if (
    player?.nobleCount === undefined ||
    player.nobleLimit === undefined ||
    player.nobleLimitMax === undefined
  ) {
    return null
  }
  return {
    count: player.nobleCount,
    limit: player.nobleLimit,
    spare: Math.max(player.nobleLimitMax - player.nobleLimit, 0),
  }
}
