import { useState } from 'react'
import { IconCrown, IconX } from '@tabler/icons-react'
import { Dialog } from 'radix-ui'

import { ShieldIcon } from '@/components/ArmsIcons'
import {
  ChronicleHighlights,
  type ChronicleNames,
} from '@/components/ChronicleHighlights'
import { ChronicleCurves, ChronicleHouses } from '@/components/ChronicleHouses'
import { LineageTapestry, type LineageData } from '@/components/LineageDialog'
import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import type { ChronicleLabelPrefs } from '@/lib/chronicle'
import { playerArms } from '@/lib/heraldry'
import { useChronicle, type ChronicleLoader } from '@/lib/use-chronicle'
import { playerDisplayName } from '@/lib/player-label'
import { rankHouses, type OutcomeInput, type VictoryOutcome } from '@/lib/victory-outcome'
import type { Player, PlayerId, ScoreBreakdown } from '@/types'

type ChronicleTab = 'ranking' | 'highlights' | 'curves' | 'houses' | 'lineage'

/** Tabs in display order. */
const TABS: Array<{ id: ChronicleTab; label: MessageKey }> = [
  { id: 'ranking', label: 'chronicle.tabRanking' },
  { id: 'highlights', label: 'chronicle.tabHighlights' },
  { id: 'curves', label: 'chronicle.tabCurves' },
  { id: 'houses', label: 'chronicle.tabHouses' },
  { id: 'lineage', label: 'chronicle.tabLineage' },
]

export interface ChronicleDialogProps extends OutcomeInput {
  open: boolean
  onOpenChange: (open: boolean) => void
  players: Player[]
  /** The crowned houses; the single winner of a game ended before winners existed. */
  crowned?: readonly string[]
  /** Index of the latest turn report, for the "Turn reports" action. */
  latestReportIndex?: number | null
  /** Final state the lineage tapestry draws; without it the tab is hidden. */
  lineage?: Omit<LineageData, 'players' | 'scores' | 'victory'>
  /**
   * Reads `GET /games/{id}/chronicle`; without it the highlights and houses
   * tabs are hidden. Called at each opening unless `cacheKey` holds it.
   */
  loadChronicle?: ChronicleLoader
  /**
   * Identifies the chronicle of a finished game (game and reader): it is read
   * once per key, not at each opening. Leave unset while the game runs.
   */
  cacheKey?: string
  /** Name of a territory from its code; the code itself when missing. */
  territoryName?: (id: string) => string | undefined
  /** House the lineage is focused on at first (the viewer's own). */
  viewer?: PlayerId | null
  /** Closes the modal and leaves the final map visible. */
  onViewMap: () => void
  onOpenReport?: (index: number) => void
}

const OUTCOME_TONE: Record<string, string> = {
  Major: 'text-brass-700',
  Minor: 'text-ink-700',
  Failure: 'text-vermilion-700',
}

function outcomeLabel(outcome: VictoryOutcome): MessageKey | null {
  return outcome === 'Major' || outcome === 'Minor' || outcome === 'Failure'
    ? (`score.outcome${outcome}` as MessageKey)
    : null
}

/**
 * End-of-game chronicle (charte-graphique.md § Fin de partie): a full-screen
 * modal with the crowned house and the final ranking.
 */
export function ChronicleDialog({
  open,
  onOpenChange,
  players,
  crowned,
  latestReportIndex,
  lineage,
  loadChronicle,
  cacheKey,
  territoryName,
  viewer,
  onViewMap,
  onOpenReport,
  ...outcome
}: ChronicleDialogProps) {
  const { t } = useLanguage()
  const [tab, setTab] = useState<ChronicleTab>('ranking')
  const [focus, setFocus] = useState<PlayerId | null>(viewer ?? null)
  // The chart labels the reader hid stay hidden from one tab to the other.
  const [labelPrefs, setLabelPrefs] = useState<ChronicleLabelPrefs>({
    hideAll: false,
    hidden: [],
  })
  const chronicle = useChronicle(open, loadChronicle, cacheKey)
  const tabs = TABS.filter(
    (item) =>
      (item.id !== 'lineage' || lineage) &&
      ((item.id !== 'highlights' && item.id !== 'curves' && item.id !== 'houses') ||
        loadChronicle),
  )
  const nameOf = (id: string) =>
    playerDisplayName(id, [players], t('reports.unknownPlayer'))
  const names: ChronicleNames = {
    house: (id) => (id ? nameOf(id) : t('reports.unknownPlayer')),
    noble: (code) =>
      lineage?.nobles.find((noble) => noble.code === code)?.name ??
      lineage?.deceased?.find((noble) => noble.code === code)?.name ??
      code ??
      '?',
    territory: (id) => (id ? (territoryName?.(id) ?? id) : '?'),
  }
  const winners = players.filter((player) => crowned?.includes(player.id))
  const ranked = rankHouses(players, outcome)
  const scoreRows: Array<[keyof ScoreBreakdown, MessageKey]> = [
    ['titles', 'score.titles'],
    ['alliance', 'score.alliance'],
    ['hostages', 'score.hostages'],
  ]

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-ink-900/50" />
        <Dialog.Content
          aria-describedby={undefined}
          className="fixed inset-2 z-50 flex flex-col overflow-hidden rounded-xl border border-line bg-paper-50 shadow-xl sm:inset-6"
        >
          <header className="flex items-center gap-4 border-b border-line/60 px-4 py-3">
            <Dialog.Title className="font-display text-lg font-semibold text-ink-900">
              {t('chronicle.title')}
            </Dialog.Title>
            <Dialog.Close asChild>
              <button
                type="button"
                aria-label={t('chronicle.close')}
                className="ml-auto rounded-lg p-1.5 text-ink-700 hover:bg-paper-100"
              >
                <IconX aria-hidden="true" className="size-5" />
              </button>
            </Dialog.Close>
          </header>
          <div
            role="tablist"
            aria-label={t('chronicle.tabs')}
            className="flex gap-1 border-b border-line/60 px-4"
          >
            {tabs.map((item) => (
              <button
                key={item.id}
                type="button"
                role="tab"
                id={`chronicle-tab-${item.id}`}
                aria-selected={tab === item.id}
                aria-controls={`chronicle-panel-${item.id}`}
                onClick={() => setTab(item.id)}
                className={`-mb-px border-b-2 px-3 py-2 text-sm font-semibold ${
                  tab === item.id
                    ? 'border-brass-700 text-ink-900'
                    : 'border-transparent text-ink-500 hover:text-ink-900'
                }`}
              >
                {t(item.label)}
              </button>
            ))}
          </div>
          <div className="flex min-h-0 flex-1 flex-col">
            {tab === 'lineage' && lineage && (
              <div
                role="tabpanel"
                id="chronicle-panel-lineage"
                aria-labelledby="chronicle-tab-lineage"
                className="flex min-h-0 flex-1 flex-col"
              >
                <LineageTapestry
                  {...lineage}
                  players={players}
                  scores={outcome.scores}
                  victory={outcome.victory}
                  focus={focus}
                  onFocus={setFocus}
                />
              </div>
            )}
            {(tab === 'highlights' || tab === 'curves' || tab === 'houses') &&
              loadChronicle && (
                <div
                  role="tabpanel"
                  id={`chronicle-panel-${tab}`}
                  aria-labelledby={`chronicle-tab-${tab}`}
                  className="min-h-0 flex-1 overflow-y-auto px-4 py-4"
                >
                  {chronicle.status === 'ready' ? (
                    tab === 'highlights' ? (
                      <ChronicleHighlights
                        chronicle={chronicle.chronicle}
                        players={players}
                        names={names}
                        onOpenReport={onOpenReport}
                      />
                    ) : tab === 'curves' ? (
                      <ChronicleCurves
                        chronicle={chronicle.chronicle}
                        players={players}
                        names={names}
                        labelPrefs={labelPrefs}
                        onLabelPrefs={setLabelPrefs}
                      />
                    ) : (
                      <ChronicleHouses
                        chronicle={chronicle.chronicle}
                        players={players}
                        names={names}
                      />
                    )
                  ) : chronicle.status === 'error' ? (
                    <div className="mx-auto max-w-md space-y-3 text-center" role="alert">
                      <p className="font-display italic text-vermilion-700">
                        {t('chronicle.loadError')}
                      </p>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={chronicle.retry}
                      >
                        {t('chronicle.retry')}
                      </Button>
                    </div>
                  ) : (
                    <p
                      role="status"
                      className="text-center font-display italic text-ink-500"
                    >
                      {t('chronicle.loading')}
                    </p>
                  )}
                </div>
              )}
            {tab === 'ranking' && (
              <div
                role="tabpanel"
                id="chronicle-panel-ranking"
                aria-labelledby="chronicle-tab-ranking"
                className="min-h-0 flex-1 overflow-y-auto px-4 py-4"
              >
                <div className="mx-auto max-w-3xl space-y-4">
                  <section
                    data-chronicle-crown
                    className="rounded-lg border border-brass-700/50 bg-brass-300/30 px-4 py-3 text-center"
                  >
                    {winners.length > 0 ? (
                      <>
                        <p className="flex items-center justify-center gap-1.5 text-2xs font-semibold uppercase tracking-[0.2em] text-brass-700">
                          <IconCrown aria-hidden="true" className="size-4" />
                          {t('chronicle.crowned')}
                        </p>
                        <ul className="mt-2 flex flex-wrap items-center justify-center gap-x-6 gap-y-2">
                          {winners.map((player) => (
                            <li key={player.id} className="flex items-center gap-2">
                              <ShieldIcon
                                id={`chronicle-crown-${player.id}`}
                                arms={playerArms(player)}
                                className="h-8 w-9 shrink-0"
                              />
                              <span className="font-display text-xl font-semibold text-ink-900">
                                {nameOf(player.id)}
                              </span>
                            </li>
                          ))}
                        </ul>
                      </>
                    ) : (
                      <p className="font-display italic text-ink-700">
                        {t('chronicle.noWinner')}
                      </p>
                    )}
                  </section>
                  <ol className="space-y-2">
                    {ranked.map(({ player, score, outcome: result }, index) => {
                      const goal = outcome.victory?.players[player.id]
                      const label = outcomeLabel(result)
                      return (
                        <li
                          key={player.id}
                          data-chronicle-house={player.id}
                          className="rounded-md border border-line bg-paper-50 p-3"
                        >
                          <div className="flex items-center gap-2">
                            <span
                              className="w-6 shrink-0 text-center text-sm font-semibold text-ink-500"
                              title={t('chronicle.rank', { rank: index + 1 })}
                            >
                              {index + 1}
                            </span>
                            <ShieldIcon
                              id={`chronicle-arms-${player.id}`}
                              arms={playerArms(player)}
                            />
                            <span className="min-w-0 flex-1 truncate text-sm font-semibold">
                              {nameOf(player.id)}
                            </span>
                            {label && (
                              <span
                                data-testid={`chronicle-outcome-${player.id}`}
                                className={`shrink-0 text-xs font-semibold ${OUTCOME_TONE[result ?? ''] ?? ''}`}
                              >
                                {t(label)}
                              </span>
                            )}
                            <span
                              data-chronicle-total
                              title={t('chronicle.total')}
                              className="shrink-0 text-2xl font-bold leading-none text-ink-900"
                            >
                              {score.total}
                            </span>
                          </div>
                          <dl className="mt-2 grid grid-cols-[1fr_auto] gap-x-3 gap-y-1 pl-8 text-xs">
                            {scoreRows
                              .filter(
                                ([key]) =>
                                  (key !== 'alliance' && key !== 'hostages') ||
                                  (score[key] ?? 0) > 0,
                              )
                              .map(([key, labelKey]) => (
                                <div key={key} className="contents">
                                  <dt className="text-ink-500">{t(labelKey)}</dt>
                                  <dd className="text-right font-medium">
                                    {score[key] ?? 0}
                                  </dd>
                                </div>
                              ))}
                            {goal?.mode === 'alliance' && goal.partner && (
                              <div className="contents">
                                <dt className="text-ink-500">
                                  {t('score.ally', { partner: nameOf(goal.partner) })}
                                </dt>
                                <dd className="text-right font-medium">
                                  {score.ally ?? 0}
                                </dd>
                              </div>
                            )}
                          </dl>
                        </li>
                      )
                    })}
                  </ol>
                </div>
              </div>
            )}
          </div>
          <footer className="flex flex-wrap justify-end gap-2 border-t border-line/60 px-4 py-3">
            {onOpenReport && latestReportIndex != null && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => onOpenReport(latestReportIndex)}
              >
                {t('chronicle.reports')}
              </Button>
            )}
            <Button type="button" size="sm" onClick={onViewMap}>
              {t('chronicle.viewMap')}
            </Button>
          </footer>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
