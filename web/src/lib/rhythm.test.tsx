import { act, render, renderHook, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { TurnDeadline } from '@/components/TurnDeadline'
import { LanguageProvider } from '@/i18n/LanguageContext'
import { translate } from '@/i18n/messages'
import {
  defaultRhythmDraft,
  filterTimezones,
  isValidTimezone,
  timezoneOptions,
  formatCountdown,
  formatRhythm,
  rhythmPayload,
  useCountdown,
  validateRhythmDraft,
  type RhythmDraft,
} from '@/lib/rhythm'

const tEn = (
  key: Parameters<typeof translate>[1],
  values?: Record<string, string | number>,
) => translate('en', key, values)
const tFr = (
  key: Parameters<typeof translate>[1],
  values?: Record<string, string | number>,
) => translate('fr', key, values)

const draft = (changes: Partial<RhythmDraft>): RhythmDraft => ({
  ...defaultRhythmDraft('Europe/Paris'),
  ...changes,
})

afterEach(() => {
  vi.useRealTimers()
})

describe('time zones', () => {
  it('lists IANA zones including UTC and the browser zone', () => {
    const zones = timezoneOptions()
    expect(zones).toContain('Europe/Paris')
    expect(zones).toContain('UTC')
    expect(zones).toContain(defaultRhythmDraft().timezone)
  })

  it('filters by typed text, ignoring case, spaces and underscores', () => {
    expect(filterTimezones('new york')).toEqual(['America/New_York'])
    expect(filterTimezones('PARIS')).toContain('Europe/Paris')
    expect(filterTimezones('')).toEqual(timezoneOptions())
    expect(filterTimezones('zzzz')).toEqual([])
  })

  it('accepts only listed zones, spelled exactly', () => {
    expect(isValidTimezone('Europe/Paris')).toBe(true)
    expect(isValidTimezone('europe/paris')).toBe(false)
    expect(isValidTimezone('+01:00')).toBe(false)
    expect(isValidTimezone('')).toBe(false)
  })
})

describe('rhythm draft', () => {
  it('has no rhythm by default and sends none', () => {
    const initial = defaultRhythmDraft('Europe/Paris')
    expect(initial.kind).toBe('none')
    expect(validateRhythmDraft(initial)).toBeNull()
    expect(rhythmPayload(initial)).toBeUndefined()
  })

  it('defaults the time zone from the browser', () => {
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
    expect(defaultRhythmDraft().timezone).toBe(zone || 'UTC')
  })

  it('builds the daily payload with only the daily fields', () => {
    const payload = rhythmPayload(
      draft({
        kind: 'daily',
        everyDays: 3,
        timeOfDay: '18:30',
        timezone: ' Europe/Paris ',
      }),
    )
    expect(payload).toEqual({
      mode: 'daily',
      everyDays: 3,
      timeOfDay: '18:30',
      timezone: 'Europe/Paris',
    })
  })

  it('builds the sliding payload in hours, converting days', () => {
    expect(
      rhythmPayload(draft({ kind: 'sliding', duration: 36, unit: 'hours' })),
    ).toEqual({
      mode: 'sliding',
      maxHours: 36,
    })
    expect(rhythmPayload(draft({ kind: 'sliding', duration: 2, unit: 'days' }))).toEqual({
      mode: 'sliding',
      maxHours: 48,
    })
  })

  it.each([
    [{ everyDays: 0 }, 'everyDays'],
    [{ everyDays: 8 }, 'everyDays'],
    [{ everyDays: 1.5 }, 'everyDays'],
    [{ timeOfDay: '' }, 'timeOfDay'],
    [{ timeOfDay: '24:00' }, 'timeOfDay'],
    [{ timeOfDay: '9:00' }, 'timeOfDay'],
    [{ timezone: '' }, 'timezone'],
    [{ timezone: 'Mars/Olympus' }, 'timezone'],
  ])('rejects a daily rhythm with %j', (changes, field) => {
    expect(validateRhythmDraft(draft({ kind: 'daily', ...changes }))?.field).toBe(field)
  })

  it('accepts the bounds of the daily rhythm', () => {
    expect(
      validateRhythmDraft(draft({ kind: 'daily', everyDays: 7, timeOfDay: '23:59' })),
    ).toBeNull()
    expect(
      validateRhythmDraft(draft({ kind: 'daily', everyDays: 1, timeOfDay: '00:00' })),
    ).toBeNull()
  })

  it.each([
    [{ duration: 0, unit: 'hours' as const }, 'rhythm.error.durationHours'],
    [{ duration: 721, unit: 'hours' as const }, 'rhythm.error.durationHours'],
    [{ duration: 2.5, unit: 'hours' as const }, 'rhythm.error.durationHours'],
    [{ duration: 31, unit: 'days' as const }, 'rhythm.error.durationDays'],
    [{ duration: 0, unit: 'days' as const }, 'rhythm.error.durationDays'],
  ])('rejects a sliding rhythm with %j', (changes, message) => {
    expect(validateRhythmDraft(draft({ kind: 'sliding', ...changes }))?.message).toBe(
      message,
    )
  })

  it('accepts the bounds of the sliding rhythm', () => {
    expect(validateRhythmDraft(draft({ kind: 'sliding', duration: 1 }))).toBeNull()
    expect(validateRhythmDraft(draft({ kind: 'sliding', duration: 720 }))).toBeNull()
    expect(
      validateRhythmDraft(draft({ kind: 'sliding', duration: 30, unit: 'days' })),
    ).toBeNull()
  })

  it('ignores the daily fields when the rhythm is sliding', () => {
    expect(
      validateRhythmDraft(draft({ kind: 'sliding', timezone: 'nowhere', everyDays: 99 })),
    ).toBeNull()
  })
})

describe('rhythm text', () => {
  it('reads a daily rhythm with its time zone', () => {
    const daily = {
      mode: 'daily' as const,
      everyDays: 1,
      timeOfDay: '18:00',
      timezone: 'Europe/Paris',
    }
    expect(formatRhythm(daily, tEn)).toBe('Every day at 18:00 (Europe/Paris)')
    expect(formatRhythm({ ...daily, everyDays: 3 }, tFr)).toBe(
      'Tous les 3 jours à 18:00 (Europe/Paris)',
    )
  })

  it('reads a sliding rhythm in hours or whole days', () => {
    expect(formatRhythm({ mode: 'sliding', maxHours: 1 }, tEn)).toBe(
      'Each turn lasts at most 1 hour',
    )
    expect(formatRhythm({ mode: 'sliding', maxHours: 36 }, tEn)).toBe(
      'Each turn lasts at most 36 hours',
    )
    expect(formatRhythm({ mode: 'sliding', maxHours: 48 }, tFr)).toBe(
      'Chaque tour dure 2 jours au plus',
    )
  })

  it('formats the time left in its coarsest units', () => {
    expect(formatCountdown(2 * 86_400_000 + 3 * 3_600_000, tEn)).toBe('2 d 3 h')
    expect(formatCountdown(3_600_000 + 5 * 60_000, tFr)).toBe('1 h 5 min')
    expect(formatCountdown(59_000 + 60_000, tEn)).toBe('1 min 59 s')
    expect(formatCountdown(-5, tEn)).toBe('0 min 0 s')
  })
})

describe('useCountdown', () => {
  it('is empty without a deadline', () => {
    const { result } = renderHook(() => useCountdown(undefined))
    expect(result.current).toEqual({ deadline: null, remainingMs: 0, passed: false })
  })

  it('counts down, then reports the deadline passed, with fake timers', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-01-01T10:00:00Z'))
    const { result } = renderHook(() => useCountdown('2030-01-01T10:00:05Z'))
    expect(result.current.passed).toBe(false)
    expect(result.current.remainingMs).toBe(5000)

    act(() => {
      vi.advanceTimersByTime(3000)
    })
    expect(result.current.remainingMs).toBe(2000)
    expect(result.current.passed).toBe(false)

    act(() => {
      vi.advanceTimersByTime(2000)
    })
    expect(result.current.passed).toBe(true)
    // Nothing is scheduled once the deadline passed.
    expect(vi.getTimerCount()).toBe(0)
  })

  it('ticks once a minute while the deadline is far', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-01-01T10:00:00Z'))
    renderHook(() => useCountdown('2030-01-03T10:00:00Z'))
    const spy = vi.spyOn(globalThis, 'setTimeout')
    act(() => {
      vi.advanceTimersByTime(60_000)
    })
    const delays = spy.mock.calls.map((call) => call[1])
    expect(delays).toContain(60_000)
    expect(delays.every((delay) => (delay ?? 0) >= 60_000)).toBe(true)
  })

  it('shows the deadline and its countdown, then the engaged resolution', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-01-01T10:00:00Z'))
    function Harness() {
      const countdown = useCountdown('2030-01-01T10:00:10Z')
      return countdown.deadline ? (
        <TurnDeadline
          deadline={countdown.deadline}
          remainingMs={countdown.remainingMs}
          passed={countdown.passed}
        />
      ) : null
    }
    render(
      <LanguageProvider initialLanguage="en">
        <Harness />
      </LanguageProvider>,
    )
    const status = screen.getByRole('status')
    expect(status).toHaveAttribute('data-turn-deadline', 'pending')
    expect(status).toHaveTextContent('Next deadline:')
    expect(status).toHaveTextContent('0 min 10 s left')

    act(() => {
      vi.advanceTimersByTime(4000)
    })
    expect(status).toHaveTextContent('0 min 6 s left')

    act(() => {
      vi.advanceTimersByTime(7000)
    })
    expect(status).toHaveAttribute('data-turn-deadline', 'passed')
    expect(status).toHaveTextContent('Automatic resolution engaged')
  })
})
