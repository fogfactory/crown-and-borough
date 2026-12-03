import { useEffect, useState } from 'react'

import type { MessageKey, Translate } from '@/i18n/messages'
import type { GameRhythm } from '@/types'

// Bounds of the backend (internal/rhythm): the form mirrors them.
export const MIN_EVERY_DAYS = 1
export const MAX_EVERY_DAYS = 7
const MIN_MAX_HOURS = 1
const MAX_MAX_HOURS = 720

export type RhythmKind = 'none' | 'daily' | 'sliding'
export type DurationUnit = 'hours' | 'days'

/** The rhythm section of the creation form, as typed. */
export interface RhythmDraft {
  kind: RhythmKind
  everyDays: number
  timeOfDay: string
  timezone: string
  duration: number
  unit: DurationUnit
}

export type RhythmDraftField = 'everyDays' | 'timeOfDay' | 'timezone' | 'duration'

export interface RhythmDraftError {
  field: RhythmDraftField
  message: MessageKey
}

/** The time zone of the browser, "UTC" when it cannot tell. */
export function detectTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

export function defaultRhythmDraft(timezone = detectTimezone()): RhythmDraft {
  return {
    kind: 'none',
    everyDays: 1,
    timeOfDay: '18:00',
    timezone,
    duration: 24,
    unit: 'hours',
  }
}

// Shown when the browser cannot list the IANA zones.
const FALLBACK_TIMEZONES = [
  'UTC',
  'Africa/Cairo',
  'Africa/Johannesburg',
  'Africa/Lagos',
  'America/Argentina/Buenos_Aires',
  'America/Chicago',
  'America/Denver',
  'America/Los_Angeles',
  'America/Mexico_City',
  'America/New_York',
  'America/Sao_Paulo',
  'America/Toronto',
  'Asia/Dubai',
  'Asia/Hong_Kong',
  'Asia/Kolkata',
  'Asia/Seoul',
  'Asia/Shanghai',
  'Asia/Singapore',
  'Asia/Tokyo',
  'Australia/Sydney',
  'Europe/Berlin',
  'Europe/Istanbul',
  'Europe/Lisbon',
  'Europe/London',
  'Europe/Madrid',
  'Europe/Moscow',
  'Europe/Paris',
  'Europe/Rome',
  'Pacific/Auckland',
]

/** The IANA zones the browser knows, "UTC" and the browser zone included. */
function knownTimezones(): string[] {
  let zones: string[] = []
  try {
    const supported = (
      Intl as unknown as { supportedValuesOf?: (key: string) => string[] }
    ).supportedValuesOf
    if (typeof supported === 'function') zones = supported('timeZone')
  } catch {
    zones = []
  }
  if (zones.length === 0) zones = FALLBACK_TIMEZONES
  return Array.from(new Set([...zones, 'UTC', detectTimezone()])).sort((a, b) =>
    a.localeCompare(b),
  )
}

let cachedTimezones: string[] | null = null
let timezoneSet: Set<string> | null = null
let normalizedTimezones: Map<string, string> | null = null

/** The zones offered by the time zone combobox, sorted. */
export function timezoneOptions(): string[] {
  cachedTimezones ??= knownTimezones()
  return cachedTimezones
}

const normalizeZone = (value: string) =>
  value
    .toLowerCase()
    .replace(/[\s_]+/g, ' ')
    .trim()

/** The zones matching what was typed (case, "_" and spaces ignored); all when empty. */
export function filterTimezones(query: string, zones = timezoneOptions()): string[] {
  const wanted = normalizeZone(query)
  if (wanted === '') return zones
  // The normalized spelling of each listed zone is computed once.
  if (zones === cachedTimezones) {
    normalizedTimezones ??= new Map(zones.map((zone) => [zone, normalizeZone(zone)]))
    const normalized = normalizedTimezones
    return zones.filter((zone) => normalized.get(zone)?.includes(wanted))
  }
  return zones.filter((zone) => normalizeZone(zone).includes(wanted))
}

/** Only a listed IANA zone, spelled exactly, is valid (the server is case-sensitive). */
export function isValidTimezone(timezone: string): boolean {
  if (timezone.trim() === '') return false
  try {
    new Intl.DateTimeFormat('en', { timeZone: timezone })
  } catch {
    return false
  }
  timezoneSet ??= new Set(timezoneOptions())
  return timezoneSet.has(timezone.trim())
}

const TIME_OF_DAY = /^([01]\d|2[0-3]):[0-5]\d$/

/** The first problem of the draft, mirroring the server validation; null when sound. */
export function validateRhythmDraft(draft: RhythmDraft): RhythmDraftError | null {
  if (draft.kind === 'daily') {
    if (
      !Number.isInteger(draft.everyDays) ||
      draft.everyDays < MIN_EVERY_DAYS ||
      draft.everyDays > MAX_EVERY_DAYS
    ) {
      return { field: 'everyDays', message: 'rhythm.error.everyDays' }
    }
    if (!TIME_OF_DAY.test(draft.timeOfDay)) {
      return { field: 'timeOfDay', message: 'rhythm.error.timeOfDay' }
    }
    if (!isValidTimezone(draft.timezone)) {
      return { field: 'timezone', message: 'rhythm.error.timezone' }
    }
  }
  if (draft.kind === 'sliding') {
    const hours = slidingHours(draft)
    if (
      !Number.isInteger(draft.duration) ||
      hours < MIN_MAX_HOURS ||
      hours > MAX_MAX_HOURS
    ) {
      return {
        field: 'duration',
        message:
          draft.unit === 'days'
            ? 'rhythm.error.durationDays'
            : 'rhythm.error.durationHours',
      }
    }
  }
  return null
}

function slidingHours(draft: RhythmDraft): number {
  return draft.unit === 'days' ? draft.duration * 24 : draft.duration
}

/**
 * The `rhythm` of the creation request: only the fields of the chosen mode
 * (the server refuses the other mode's), undefined for a game without deadline.
 */
export function rhythmPayload(draft: RhythmDraft): GameRhythm | undefined {
  if (draft.kind === 'daily') {
    return {
      mode: 'daily',
      everyDays: draft.everyDays,
      timeOfDay: draft.timeOfDay,
      timezone: draft.timezone.trim(),
    }
  }
  if (draft.kind === 'sliding') {
    return { mode: 'sliding', maxHours: slidingHours(draft) }
  }
  return undefined
}

/** The rhythm in a sentence, for the lobby and the invitation. */
export function formatRhythm(rhythm: GameRhythm, t: Translate): string {
  if (rhythm.mode === 'daily') {
    const everyDays = rhythm.everyDays ?? 1
    const when = {
      time: rhythm.timeOfDay ?? '',
      timezone: rhythm.timezone ?? '',
    }
    return everyDays === 1
      ? t('rhythm.dailyOne', when)
      : t('rhythm.dailyMany', { ...when, days: everyDays })
  }
  const hours = rhythm.maxHours ?? 0
  if (hours >= 24 && hours % 24 === 0) {
    const days = hours / 24
    return t(days === 1 ? 'rhythm.slidingDayOne' : 'rhythm.slidingDays', { days })
  }
  return t(hours === 1 ? 'rhythm.slidingHourOne' : 'rhythm.slidingHours', { hours })
}

const SECOND = 1000
const MINUTE = 60 * SECOND
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

/** The time left, in the two coarsest units that matter. */
export function formatCountdown(remainingMs: number, t: Translate): string {
  const left = Math.max(0, remainingMs)
  if (left >= DAY) {
    return t('rhythm.countdownDays', {
      days: Math.floor(left / DAY),
      hours: Math.floor((left % DAY) / HOUR),
    })
  }
  if (left >= HOUR) {
    return t('rhythm.countdownHours', {
      hours: Math.floor(left / HOUR),
      minutes: Math.floor((left % HOUR) / MINUTE),
    })
  }
  return t('rhythm.countdownMinutes', {
    minutes: Math.floor(left / MINUTE),
    seconds: Math.floor((left % MINUTE) / SECOND),
  })
}

/** The deadline as an absolute local date and time. */
export function formatDeadline(deadline: Date, language: string): string {
  let formatter = deadlineFormatters.get(language)
  if (!formatter) {
    formatter = new Intl.DateTimeFormat(language, {
      dateStyle: 'medium',
      timeStyle: 'short',
    })
    deadlineFormatters.set(language, formatter)
  }
  return formatter.format(deadline)
}

// Building an Intl formatter is the costly part, and the label re-renders each
// second in the last hour: one formatter per language.
const deadlineFormatters = new Map<string, Intl.DateTimeFormat>()

/**
 * Whether the deadline is passed, and the time left: re-rendered once a
 * minute while the deadline is far, every second in its last hour, and not at
 * all once passed or without a deadline. Clock only: it never calls the server.
 */
export function useCountdown(deadlineISO: string | undefined): {
  deadline: Date | null
  remainingMs: number
  passed: boolean
} {
  const deadlineMs = parseDeadline(deadlineISO)?.getTime() ?? null
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    if (deadlineMs === null) return
    let timer: ReturnType<typeof setTimeout> | undefined
    const tick = () => {
      const current = Date.now()
      setNow(current)
      const left = deadlineMs - current
      if (left <= 0) return
      // Land on the next second or minute boundary of the countdown.
      const step = left > HOUR ? MINUTE : SECOND
      timer = setTimeout(tick, Math.min(step, left) || step)
    }
    tick()
    return () => clearTimeout(timer)
  }, [deadlineMs])

  if (deadlineMs === null) return { deadline: null, remainingMs: 0, passed: false }
  const remainingMs = deadlineMs - now
  return { deadline: new Date(deadlineMs), remainingMs, passed: remainingMs <= 0 }
}

/** The deadline as a Date, null when absent or unreadable. */
export function parseDeadline(deadlineISO: string | undefined): Date | null {
  if (!deadlineISO) return null
  const deadline = new Date(deadlineISO)
  return Number.isNaN(deadline.getTime()) ? null : deadline
}

// The longest delay a timer accepts (about 24.8 days).
const MAX_TIMER_MS = 2 ** 31 - 1

/**
 * Whether the deadline is passed. Unlike `useCountdown` it renders once, when
 * the deadline is reached, so a page can lock itself without re-rendering every
 * second.
 */
export function useDeadlinePassed(deadlineISO: string | undefined): boolean {
  const deadlineMs = parseDeadline(deadlineISO)?.getTime() ?? null
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    if (deadlineMs === null) return
    let timer: ReturnType<typeof setTimeout> | undefined
    const wait = () => {
      const left = deadlineMs - Date.now()
      if (left <= 0) {
        setNow(Date.now())
        return
      }
      timer = setTimeout(wait, Math.min(left, MAX_TIMER_MS))
    }
    wait()
    return () => clearTimeout(timer)
  }, [deadlineMs])

  return deadlineMs !== null && deadlineMs - now <= 0
}
