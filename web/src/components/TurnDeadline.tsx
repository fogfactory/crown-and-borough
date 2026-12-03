import { IconClock } from '@tabler/icons-react'

import { useLanguage } from '@/i18n/LanguageContext'
import { formatCountdown, formatDeadline } from '@/lib/rhythm'

interface TurnDeadlineProps {
  /** The deadline of the turn; see `useCountdown`. */
  deadline: Date
  remainingMs: number
  passed: boolean
}

/**
 * The next deadline of a game with a rhythm, for every player and observer:
 * the absolute local date and time with the time left, then, once passed, the
 * state of the automatic resolution.
 */
export function TurnDeadline({ deadline, remainingMs, passed }: TurnDeadlineProps) {
  const { language, t } = useLanguage()
  const date = formatDeadline(deadline, language)
  return (
    <p
      data-turn-deadline={passed ? 'passed' : 'pending'}
      role="status"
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
