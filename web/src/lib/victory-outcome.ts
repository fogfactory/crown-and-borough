import type { Player, PlayerId, ScoreBreakdown, VictoryStatus } from '@/types'

/**
 * What a house stands for in the victory race: the final outcome once the game
 * is finished, "Reached" while it runs and its goal is met, null otherwise.
 */
export type VictoryOutcome = 'Major' | 'Minor' | 'Failure' | 'Reached' | null

export interface OutcomeInput {
  finished?: boolean
  winners?: readonly PlayerId[]
  minorWinner?: PlayerId | null
  victory?: VictoryStatus
  scores?: Record<string, ScoreBreakdown>
}

export const EMPTY_SCORE: ScoreBreakdown = {
  titles: 0,
  alliance: 0,
  hostages: 0,
  total: 0,
}

/**
 * Outcome of a house. A house is covered by a major victory directly or
 * through the spouse sharing its joint win.
 */
export function outcomeOf(player: PlayerId, input: OutcomeInput): VictoryOutcome {
  const goal = input.victory?.players[player]
  if (input.finished) {
    if (
      input.winners?.includes(player) ||
      (goal?.partner !== undefined && input.winners?.includes(goal.partner))
    ) {
      return 'Major'
    }
    return input.minorWinner === player ? 'Minor' : 'Failure'
  }
  const total = input.scores?.[player]?.total ?? 0
  return goal && goal.required >= 1 && total >= goal.required ? 'Reached' : null
}

export interface RankedHouse {
  player: Player
  score: ScoreBreakdown
  outcome: VictoryOutcome
}

const OUTCOME_RANK: Record<string, number> = { Major: 0, Minor: 1 }

/** Houses ordered by outcome (major, minor, failure), then total score, then name. */
export function rankHouses(
  players: readonly Player[],
  input: OutcomeInput,
): RankedHouse[] {
  return players
    .map((player) => ({
      player,
      score: input.scores?.[player.id] ?? EMPTY_SCORE,
      outcome: outcomeOf(player.id, input),
    }))
    .sort((a, b) => {
      const byOutcome =
        (OUTCOME_RANK[a.outcome ?? ''] ?? 2) - (OUTCOME_RANK[b.outcome ?? ''] ?? 2)
      if (byOutcome !== 0) return byOutcome
      if (a.score.total !== b.score.total) return b.score.total - a.score.total
      return (a.player.name || a.player.id).localeCompare(b.player.name || b.player.id)
    })
}
