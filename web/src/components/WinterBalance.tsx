import type { ReactNode } from 'react'

import { HelpPopover } from '@/components/HelpPopover'
import { lightOnHover, TerritoryLabel, useMapLinks } from '@/components/MapLinks'
import type { RulesSection } from '@/components/RulesPanel'
import { useLanguage } from '@/i18n/LanguageContext'
import {
  savedState,
  stateClass,
  winterBalance,
  type WinterBalanceRow,
} from '@/lib/winter-balance'
import { richTranslate } from '@/lib/rich-text'
import { winterLinesMarks } from '@/lib/winter-payment'
import { NobleCount } from '@/components/NobleCount'
import type { NobleFigure } from '@/lib/noble-figure'
import { cn } from '@/lib/utils'
import type { OrdersPreview, OrdersStatus } from '@/types'

interface WinterBalanceProps {
  /** The dry run of the sheet, the editor text and the server version. */
  preview?: OrdersPreview | null
  winterDraft?: string
  /** The winter sheet the server holds; undefined when it keeps none (hotseat). */
  savedWinter?: string
  /** Status of the server sheet: `draft` is the sketch, `submitted` the seal. */
  sheetStatus?: OrdersStatus
  /** Troops after the simulated winter against the cap; `vanish` would be demobilized. */
  troops?: { total: number; cap: number; vanish: number } | null
  /** The nobles of the house against their cap. */
  nobles?: NobleFigure | null
  onOpenRules?: (section: RulesSection) => void
}

function Amount({
  value,
  className,
  label,
}: {
  value: number
  className?: string
  label?: string
}) {
  return (
    <span className={className}>
      {value}
      {label && <span className="sr-only"> {label}</span>}
    </span>
  )
}

/** The spending of a row: the drafted part in italics, the rest by the sheet's state. */
function SpentFigure({
  row,
  sheetStatus,
}: {
  row: WinterBalanceRow
  sheetStatus?: OrdersStatus
}) {
  const { t } = useLanguage()
  const state = savedState(sheetStatus)
  const parts: ReactNode[] = []
  if (row.draftSpent > 0) {
    parts.push(
      <Amount
        key="draft"
        value={row.draftSpent}
        className={stateClass('draft')}
        label={t('treasury.stateDraft')}
      />,
    )
  }
  if (row.savedSpent > 0 || parts.length === 0) {
    const sketched = state === 'sketch' && row.savedSpent > 0
    parts.push(
      <Amount
        key="saved"
        value={row.savedSpent}
        className={row.savedSpent > 0 ? stateClass(state) : undefined}
        label={sketched ? t('treasury.stateSketch') : undefined}
      />,
    )
  }
  return parts.flatMap((part, index) => (index === 0 ? [part] : [' + ', part]))
}

/** `X/Y R` of a row: what it spent, in the state of the sheet, over what it holds. */
function RowFigure({
  row,
  sheetStatus,
  bare = false,
}: {
  row: WinterBalanceRow
  sheetStatus?: OrdersStatus
  /** Without the unit, for a figure that already says it counts resources. */
  bare?: boolean
}) {
  const { t } = useLanguage()
  return (
    <>
      <SpentFigure row={row} sheetStatus={sheetStatus} />
      {t(row.given ? 'treasury.winterRestGiven' : 'treasury.winterRest', {
        unit: bare ? '' : ' R',
        available: row.available,
        given: row.given,
      })}
    </>
  )
}

/** The "?" of the capital grid: what it pays, with a link to the grid rules. */
export function CapitalHelp({
  topic,
  onOpenRules,
}: {
  topic: string
  onOpenRules?: (section: RulesSection) => void
}) {
  const { t } = useLanguage()
  return (
    <HelpPopover
      topic={topic}
      help={t('treasury.capitalHelp')}
      rulesSection="supply-network"
      onOpenRules={onOpenRules}
    />
  )
}

/** `Grille de ABC : X/Y R`, the spending of a grid in the state of the sheet. */
export function GridFigure({
  row,
  sheetStatus,
}: {
  row: WinterBalanceRow
  sheetStatus?: OrdersStatus
}) {
  const { t } = useLanguage()
  return (
    <>
      {richTranslate(
        t,
        row.capital ? 'treasury.winterGridCapital' : 'treasury.winterGrid',
        {
          grid: <TerritoryLabel id={row.grid ?? ''} />,
        },
      )}{' '}
      <RowFigure row={row} sheetStatus={sheetStatus} />
    </>
  )
}

/** One line under the sheet: the troops against their cap and the resources spent. */
export function WinterBalance({
  preview,
  winterDraft,
  savedWinter,
  sheetStatus,
  troops,
  nobles,
  onOpenRules,
}: WinterBalanceProps) {
  const { t } = useLanguage()
  const links = useMapLinks()
  const balance = winterBalance(preview, winterDraft ?? '', savedWinter)
  if (!balance && !troops && !nobles) return null
  const total = balance?.total
  // With several grids, the one of the capital: what the orders that name no
  // grid draw on.
  const capital = balance?.rows.find((row) => row.capital)
  const spentOf = (row: WinterBalanceRow) => row.draftSpent + row.savedSpent
  const over =
    (total !== undefined && spentOf(total) > total.available) ||
    (capital !== undefined && spentOf(capital) > capital.available) ||
    (troops?.vanish ?? 0) > 0
  return (
    <div className="flex items-center justify-between gap-2">
      <p
        role="status"
        aria-live="polite"
        aria-label={t('treasury.winterBalance')}
        data-winter-total
        tabIndex={0}
        {...lightOnHover(links, winterLinesMarks(total?.lines ?? []))}
        className={cn(
          'flex min-w-0 flex-1 flex-wrap gap-x-3 text-xs font-semibold',
          over ? 'text-vermilion-700' : 'text-success-700',
        )}
      >
        {troops && (
          <span
            title={
              troops.vanish > 0
                ? t('orders.troopCapOver', {
                    total: troops.total,
                    cap: troops.cap,
                    vanish: troops.vanish,
                  })
                : undefined
            }
          >
            {t('orders.troopCap', { total: troops.total, cap: troops.cap })}
            {troops.vanish > 0 && ` (−${troops.vanish})`}
          </span>
        )}
        {nobles && <NobleCount figure={nobles} />}
        {total && (
          <span>
            {t('treasury.winterResources')}{' '}
            <RowFigure row={total} sheetStatus={sheetStatus} bare />
            {capital && (
              <>
                {' '}
                ({t('treasury.capital')}{' '}
                <RowFigure row={capital} sheetStatus={sheetStatus} bare />)
              </>
            )}
          </span>
        )}
      </p>
      {capital && <CapitalHelp topic={t('treasury.capital')} onOpenRules={onOpenRules} />}
    </div>
  )
}
