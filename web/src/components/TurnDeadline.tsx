import { IconClock } from '@tabler/icons-react'

import { useLanguage } from '@/i18n/LanguageContext'
import { formatCountdown, formatDeadline, useCountdown } from '@/lib/rhythm'

interface TurnDeadlineProps {
  /** The deadline of the turn. */
  deadline: Date
  /** The deadline is reached (or the server said so): the countdown is replaced. */
  passed: boolean
}

/**
 * The next deadline of a game with a rhythm, for every player and observer:
 * the absolute local date and time with the time left, then, once passed, the
 * state of the automatic resolution.
 */
export function TurnDeadline({ deadline, passed }: TurnDeadlineProps) {
  const { language, t } = useLanguage()
  // The per-second tick lives here, so only this label re-renders.
  const { remainingMs } = useCountdown(deadline.toISOString())
  const date = formatDeadline(deadline, language)
  return (
    <p
      data-turn-deadline={passed ? 'passed' : 'pending'}
      role="timer"
      title={passed ? t('rhythm.passedHint') : t('rhythm.deadlineLabel')}
      className={`flex min-w-0 items-center gap-1.5 truncate text-sm font-semibold ${passed ? 'text-brass-700' : 'text-ink-700'}`}
    >
      <IconClock aria-hidden="true" className="size-4 shrink-0" />
      <span className="min-w-0 truncate">
        {passed
          ? t('rhythm.passed')
          : t('rhythm.deadlineLine', {
              date,
              remaining: formatCountdown(remainingMs, t),
            })}
      </span>
    </p>
  )
}
