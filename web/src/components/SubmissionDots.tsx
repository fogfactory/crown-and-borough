import type { CSSProperties } from 'react'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { useLanguage } from '@/i18n/LanguageContext'
import { cn } from '@/lib/utils'
import type { OrdersStatus } from '@/types'

export interface SubmissionDotPlayer {
  id: string
  name: string
  color: string
  submitted: boolean
  /** Public orders status; a draft (sketch) shows as half-filled. Derived from `submitted` when absent. */
  ordersStatus?: OrdersStatus
  /** Whether the current turn is still awaiting this player. Defaults to
   * true: a caller that hasn't fetched this yet should still show a player
   * as waiting rather than falsely as having nothing to submit. */
  required?: boolean
  isYou?: boolean
}

type DotStatus = 'submitted' | 'sketched' | 'waiting' | 'notRequired'

function statusOf(player: SubmissionDotPlayer): DotStatus {
  if (player.submitted || player.ordersStatus === 'submitted') return 'submitted'
  if (player.ordersStatus === 'draft') return 'sketched'
  return (player.required ?? true) ? 'waiting' : 'notRequired'
}

const STATUS_LABEL_KEY: Record<
  DotStatus,
  'online.submitted' | 'online.sketched' | 'online.waiting' | 'online.notRequired'
> = {
  submitted: 'online.submitted',
  sketched: 'online.sketched',
  waiting: 'online.waiting',
  notRequired: 'online.notRequired',
}

function dotStyle(status: DotStatus, color: string): CSSProperties | undefined {
  switch (status) {
    case 'submitted':
      return { backgroundColor: color }
    case 'sketched':
      return {
        borderColor: color,
        background: `linear-gradient(90deg, ${color} 50%, transparent 50%)`,
      }
    case 'waiting':
      return { borderColor: color }
    default:
      return undefined
  }
}

/**
 * Compact per-player orders status: one dot per player, filled when the
 * orders are sealed, half-filled for a sketch, hollow while the turn still waits for them, and
 * muted when they have nothing to submit this turn (eliminated, no free or
 * hostage noble, no playable card outside winter).
 */
export function SubmissionDots({ players }: { players: SubmissionDotPlayer[] }) {
  const { t } = useLanguage()

  if (players.length === 0) {
    return null
  }

  return (
    <TooltipProvider delayDuration={100}>
      <div
        role="group"
        aria-label={t('app.submissionStatus')}
        className="flex items-center gap-1"
      >
        {players.map((player) => {
          const status = statusOf(player)
          return (
            <Tooltip key={player.id}>
              <TooltipTrigger asChild>
                <span
                  role="img"
                  aria-label={`${player.name} · ${t(STATUS_LABEL_KEY[status])}`}
                  className={cn(
                    'size-2.5 rounded-full border',
                    status === 'submitted' && 'border-ink-900/30',
                    status === 'sketched' && 'border-dotted',
                    status === 'waiting' && 'border-dashed opacity-80',
                    status === 'notRequired' && 'border-ink-500/50 opacity-60',
                  )}
                  style={dotStyle(status, player.color)}
                />
              </TooltipTrigger>
              <TooltipContent>
                <span>
                  {player.name}
                  {player.name !== player.id ? ` (${player.id})` : ''}
                  {player.isYou ? ` · ${t('online.you')}` : ''} ·{' '}
                  {t(STATUS_LABEL_KEY[status])}
                </span>
              </TooltipContent>
            </Tooltip>
          )
        })}
      </div>
    </TooltipProvider>
  )
}
