import type { Translate } from '@/i18n/messages'
import { SEASONS } from '@/lib/chat'
import { playerDisplayName, type PlayerName } from '@/lib/player-label'
import { SEASON_LABEL_KEYS } from '@/lib/season'
import type { PlayerId, Season, StateData, TurnPhase } from '@/types'

/** Where a game stands on the calendar, as the server states it. */
export interface CalendarPosition {
  /** Calendar year, 1-based; the server counts it, the turn number does not give it. */
  year?: number
  season: Season
  yearCount?: number
  finished?: boolean
}

/** Year currently played, clamped to the configured game length once finished. */
export function internalYear(state: CalendarPosition): number {
  const year = state.year ?? 1
  if (state.finished && state.yearCount && year > state.yearCount) {
    return state.yearCount
  }
  return year
}

/**
 * Turn of the calendar, from the year and the season: the candidacy turns
 * the turn number counts are not part of it.
 */
export function calendarTurn(state: CalendarPosition): number {
  return (internalYear(state) - 1) * 4 + SEASONS.indexOf(state.season) + 1
}

/**
 * Name of the turn: the call to candidacies on the candidacy turn, whose
 * season is the winter it precedes, the season otherwise.
 */
export function turnLabel(
  position: { season: Season; phase?: TurnPhase },
  t: Translate,
): string {
  return position.phase === 'candidacy'
    ? t('app.candidacyTurn')
    : t(SEASON_LABEL_KEYS[position.season])
}

export function remainingYears(state: CalendarPosition, fallbackYearCount = 10): number {
  if (state.finished) return 0
  const yearCount = state.yearCount ?? fallbackYearCount
  return Math.max(0, yearCount - internalYear(state) + 1)
}

export function remainingTurns(state: CalendarPosition, fallbackYearCount = 10): number {
  const yearCount = state.yearCount ?? fallbackYearCount
  return Math.max(0, yearCount * 4 - calendarTurn(state) + 1)
}

/** Number of turns in the whole game (four seasons a year). */
export function totalTurns(state: CalendarPosition, fallbackYearCount = 10): number {
  return (state.yearCount ?? fallbackYearCount) * 4
}

export function ownerName(
  owner: PlayerId | null,
  state: StateData,
  preferredPlayers: readonly PlayerName[] = [],
  fallback?: string,
): string {
  return playerDisplayName(owner, [preferredPlayers, state.players], fallback ?? '')
}
