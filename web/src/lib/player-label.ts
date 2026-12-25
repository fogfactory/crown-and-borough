import type { Player, PlayerId } from '@/types'

export type PlayerName = Pick<Player, 'id' | 'name'>

/** The house name of a player in a state's list, never the bare « P2 ». */
export function houseNameOf(players: readonly PlayerName[], playerID: PlayerId): string {
  return playerDisplayName(playerID, [players], playerID)
}

/**
 * The house name to show for a player id, as the house chose it (even "P1").
 * An id with no known house never shows as itself: it yields `fallback`.
 */
export function playerDisplayName(
  playerID: PlayerId | null | undefined,
  playerLists: readonly (readonly PlayerName[])[],
  fallback: string,
): string {
  if (!playerID) return fallback

  let placeholder: string | undefined
  for (const players of playerLists) {
    const player = players.find((candidate) => candidate.id === playerID)
    if (!player) continue
    if (player.name.trim() && player.name !== player.id) return player.name
    placeholder ??= player.name
  }

  return placeholder || fallback
}
