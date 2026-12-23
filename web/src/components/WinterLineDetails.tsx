import { useState, type ReactNode } from 'react'

import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import {
  lightOnHover,
  TerritoryLabel,
  territoryText,
  useMapLinks,
} from '@/components/MapLinks'
import { joinNodes, richTranslate } from '@/lib/rich-text'
import { CapitalHelp, GridFigure } from '@/components/WinterBalance'
import type { RulesSection } from '@/components/RulesPanel'
import {
  winterConservation,
  winterLineMarks,
  winterLinesMarks,
  winterPayments,
  type LinePayment,
} from '@/lib/winter-payment'
import {
  groupByGrid,
  lineState,
  stateClass,
  winterBalance,
  type WinterBalanceRow,
} from '@/lib/winter-balance'
import { cn } from '@/lib/utils'
import type { OrdersPreview, OrdersStatus, WinterStockStep } from '@/types'

/** A focusable row that lights its stocks on the map, tinted while hovered or focused. */
const HOVER_ROW =
  'rounded px-1 hover:bg-winter-100 focus:bg-winter-100 focus:outline focus:outline-1 focus:outline-ink-900'

/** The items of a fold grouped by grid: a titled list per grid, then the items no grid carries. */
function GridGroups<T>({
  groups,
  heading,
  renderItem,
}: {
  groups: Array<{ row: WinterBalanceRow | null; items: T[] }>
  heading: (row: WinterBalanceRow, items: T[]) => ReactNode
  renderItem: (item: T) => ReactNode
}) {
  return (
    <>
      {groups.map((group) => (
        <div key={group.row?.grid ?? 'other'}>
          {group.row && heading(group.row, group.items)}
          <ul className="space-y-1">{group.items.map(renderItem)}</ul>
        </div>
      ))}
    </>
  )
}

/** A boxed section of the winter sheet that opens and closes, closed at first. */
export function Fold({
  id,
  summary,
  children,
}: {
  id: string
  summary: string
  children: React.ReactNode
}) {
  const [open, setOpen] = useState(false)
  return (
    <details
      data-winter-fold={id}
      open={open}
      onToggle={(event) => setOpen(event.currentTarget.open)}
      className="group rounded-md border border-winter-700/30 bg-paper-50 px-2 py-1.5 text-xs text-winter-700"
    >
      <summary className="flex cursor-pointer select-none items-center justify-between font-semibold">
        <span>{summary}</span>
        <span aria-hidden="true" className="transition-transform group-open:rotate-90">
          ›
        </span>
      </summary>
      <div className="mt-1 space-y-1">{children}</div>
    </details>
  )
}

/** What a stock does at the end of the winter, as a sentence of its moves. */
function movesOf(t: ReturnType<typeof useLanguage>['t'], stock: WinterStockStep): string {
  const moves: string[] = []
  if (stock.repatriated < 0) {
    moves.push(t('orders.winterMoveSent', { amount: -stock.repatriated }))
  } else if (stock.repatriated > 0) {
    moves.push(t('orders.winterMoveReceived', { amount: stock.repatriated }))
  }
  if (stock.handout > 0) {
    moves.push(t('orders.winterMoveHandout', { amount: stock.handout }))
  } else if (stock.handout < 0) {
    moves.push(t('orders.winterMoveHandedOut', { amount: -stock.handout }))
  }
  return moves.join(', ')
}

/**
 * Under the winter sheet, two folds: "Qui paie chaque ligne" says for each line
 * that spends or asks for a stock which stocks pay it (cell, amount taken,
 * nearest first, what each has left) or, when the engine refuses it, which
 * stocks could have; hovering or focusing a line asks the map for its payment
 * lines and its `-X (Y)` icons. "Conservation de fin d'hiver" follows each stock
 * through the repatriation, the handout and the division by the winter stock
 * divisor, with the totals (charte-graphique.md, "Feuille d'ordres d'hiver").
 */
export function WinterLineDetails({
  preview,
  winterDraft = '',
  savedWinter,
  sheetStatus,
  onOpenRules,
}: {
  onOpenRules?: (section: RulesSection) => void
  preview: OrdersPreview | null
  /** The editor text and the sheet the server holds, to tell the drafted lines. */
  winterDraft?: string
  savedWinter?: string
  sheetStatus?: OrdersStatus
}) {
  const { t } = useLanguage()
  const links = useMapLinks()
  if (!preview) return null
  const payments = winterPayments(preview.winter, preview.winterCost?.stocks)
  const conservation = winterConservation(
    preview.winterCost?.stocks,
    preview.winterCost?.divisor,
  )

  const balance = winterBalance(preview, winterDraft, savedWinter)
  const rows = balance?.rows ?? []
  const drafted = balance?.drafted ?? new Set<number>()
  const grouped = rows.length > 1

  const renderPayment = (payment: LinePayment) => {
    const state = lineState(drafted.has(payment.line), savedWinter, sheetStatus)
    return (
      <li
        key={payment.line}
        data-winter-payment={payment.line}
        tabIndex={0}
        {...lightOnHover(links, winterLineMarks(payment.line))}
        className={cn('py-0.5', HOVER_ROW, stateClass(state))}
      >
        <span className="font-semibold">
          {t('orders.winterPaymentLine', { line: payment.line })}
        </span>
        {state !== 'sealed' && (
          <span className="sr-only">
            {' '}
            {t(state === 'draft' ? 'treasury.stateDraft' : 'treasury.stateSketch')}
          </span>
        )}{' '}
        {payment.sources.length > 0 ? (
          joinNodes(
            payment.sources.map((source) =>
              richTranslate(t, 'orders.winterPaymentSource', {
                territory: <TerritoryLabel id={source.territory} />,
                amount: source.amount,
                left: source.left,
              }),
            ),
            ' · ',
          )
        ) : (
          <>
            {payment.reason ? t(`reports.reason.${payment.reason}` as MessageKey) : ''}{' '}
            {payment.mobilizable.length > 0
              ? richTranslate(t, 'orders.winterPaymentCouldPay', {
                  sources: joinNodes(
                    payment.mobilizable.map((source) => (
                      <>
                        <TerritoryLabel id={source.territory} /> {source.stock} R
                      </>
                    )),
                    ' · ',
                  ),
                })
              : t('orders.winterPaymentNone')}
          </>
        )}
      </li>
    )
  }

  const renderStock = (stock: WinterStockStep, divisor: number) => {
    const moves = movesOf(t, stock)
    return (
      <li
        key={stock.territory}
        data-winter-conservation-row={stock.territory}
        tabIndex={0}
        {...lightOnHover(links, stock.territory)}
        className={cn('py-0.5', HOVER_ROW)}
      >
        <span className="font-semibold">
          {richTranslate(t, 'orders.winterConservationStock', {
            territory: <TerritoryLabel id={stock.territory} />,
          })}
        </span>{' '}
        {t('orders.winterConservationRow', {
          afterSheet: stock.afterSheet,
          moves: moves ? ` (${moves})` : '',
          before: stock.beforeConservation,
          divisor,
          after: stock.after,
        })}
      </li>
    )
  }

  /** The heading of a grid: hovering it lights what its group holds on the map. */
  const heading = (
    key: string,
    label: ReactNode,
    light: Parameters<NonNullable<typeof links>['highlight']>[0],
    capital?: boolean,
  ) => (
    <div key={`heading-${key}`} className="mt-1 flex items-center justify-between gap-2">
      <p
        data-winter-grid={key}
        tabIndex={0}
        {...lightOnHover(links, light)}
        className={cn('min-w-0 flex-1 font-semibold text-ink-900', HOVER_ROW)}
      >
        {label}
      </p>
      {capital && (
        <CapitalHelp
          topic={t('treasury.winterGridCapital', { grid: territoryText(links, key) })}
          onOpenRules={onOpenRules}
        />
      )}
    </div>
  )

  const paymentGroups = groupByGrid(
    payments,
    grouped ? rows : [],
    (payment) => payment.grid,
  )
  const stockGroups = (stocks: WinterStockStep[]) =>
    groupByGrid(stocks, grouped ? rows : [], (stock) => stock.grid)

  return (
    <div className="-mt-1.5 space-y-1.5">
      <Fold
        id="payments"
        summary={t('orders.winterPaymentsSummary', { count: payments.length })}
      >
        <div data-winter-payments aria-label={t('orders.winterPaymentsAria')}>
          <GridGroups
            groups={paymentGroups}
            renderItem={renderPayment}
            heading={(row) =>
              heading(
                row.grid ?? '',
                <GridFigure row={row} sheetStatus={sheetStatus} />,
                winterLinesMarks(row.lines),
                row.capital,
              )
            }
          />
          {payments.length === 0 && !grouped && (
            <p className="text-ink-500">{t('orders.winterPaymentsEmpty')}</p>
          )}
        </div>
      </Fold>
      <Fold
        id="conservation"
        summary={t('orders.winterConservationSummary', {
          kept: conservation?.kept ?? 0,
        })}
      >
        <div data-winter-conservation>
          {!conservation && !grouped && (
            <p className="text-ink-500">{t('orders.winterConservationEmpty')}</p>
          )}
          <GridGroups
            groups={stockGroups(conservation?.rows ?? [])}
            renderItem={(stock) => renderStock(stock, conservation?.divisor ?? 0)}
            heading={(row, stocks) =>
              heading(
                row.grid ?? '',
                richTranslate(
                  t,
                  row.capital
                    ? 'orders.winterConservationGridCapital'
                    : 'orders.winterConservationGrid',
                  {
                    grid: <TerritoryLabel id={row.grid ?? ''} />,
                    kept: stocks.reduce((sum, stock) => sum + stock.after, 0),
                  },
                ),
                stocks.map((stock) => stock.territory),
                row.capital,
              )
            }
          />
        </div>
        {conservation && (
          <>
            <p data-winter-conservation-total className="font-semibold">
              {t('orders.winterConservationTotal', {
                before: conservation.beforeConservation,
                kept: conservation.kept,
              })}
            </p>
            <p className="text-ink-500">
              {t('orders.winterConservationWhy', {
                before: conservation.beforeConservation,
                divisor: conservation.divisor,
                half: Math.round(conservation.half * 10) / 10,
              })}
            </p>
          </>
        )}
      </Fold>
    </div>
  )
}
