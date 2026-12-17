import { ChronicleDialog } from '@/components/ChronicleDialog'
import { lineageDataOf } from '@/components/LineageDialog'
import type { ChronicleLoader } from '@/lib/use-chronicle'
import type { PlayerId, ScoreBreakdown, StateData } from '@/types'

interface GameChronicleDialogProps {
  /** Final state of the finished game: houses, outcome and lineage come from it. */
  state: StateData
  /** Winner the game summary announces, for a state that carries no winners. */
  winner?: PlayerId | null
  /** Scores of the game summary, ranked when the state carries none. */
  summaryScores?: Record<string, ScoreBreakdown>
  /** Identifies the game and the reader: the chronicle is read once per key. */
  cacheKey: string
  open: boolean
  onOpenChange: (open: boolean) => void
  latestReportIndex: number | null
  viewer: PlayerId | null
  loadChronicle: ChronicleLoader
  territoryName: (id: string) => string | undefined
  /** Leaves the final map visible; the dialog has been closed. */
  onShowMap: () => void
  /** Opens the report of the index; the dialog has been closed. */
  onShowReport: (index: number) => void
}

/**
 * The chronicle of a finished game, for both the hotseat and the online page:
 * the props they share (outcome, lineage, closing before the map or a report
 * opens) are derived here from the final state.
 */
export function GameChronicleDialog({
  state,
  winner,
  summaryScores,
  onOpenChange,
  onShowMap,
  onShowReport,
  ...rest
}: GameChronicleDialogProps) {
  return (
    <ChronicleDialog
      {...rest}
      onOpenChange={onOpenChange}
      players={state.players}
      crowned={state.winners?.length ? state.winners : winner ? [winner] : []}
      finished
      winners={state.winners}
      minorWinner={state.minorWinner}
      victory={state.victory}
      scores={state.scores ?? summaryScores}
      lineage={lineageDataOf(state)}
      onViewMap={() => {
        onOpenChange(false)
        onShowMap()
      }}
      onOpenReport={(index) => {
        onOpenChange(false)
        onShowReport(index)
      }}
    />
  )
}
