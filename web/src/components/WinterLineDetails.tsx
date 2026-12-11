import { useState } from 'react'

import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import { useMapLinks } from '@/components/MapLinks'
import { winterConservation, winterLineMarks, winterPayments } from '@/lib/winter-payment'
import type { OrdersPreview, WinterStockStep } from '@/types'

/** A boxed section of the winter sheet that opens and closes, closed at first. */
function Fold({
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
export function WinterLineDetails({ preview }: { preview: OrdersPreview | null }) {
  const { t } = useLanguage()
  const links = useMapLinks()
  if (!preview) return null
  const payments = winterPayments(preview.winter, preview.winterCost?.stocks)
  const conservation = winterConservation(
    preview.winterCost?.stocks,
    preview.winterCost?.divisor,
  )
  if (payments.length === 0 && !conservation) return null

  return (
    <div className="space-y-1.5">
      {payments.length > 0 && (
        <Fold
          id="payments"
          summary={t('orders.winterPaymentsSummary', { count: payments.length })}
        >
          <ul
            data-winter-payments
            aria-label={t('orders.winterPaymentsAria')}
            className="space-y-1"
          >
            {payments.map((payment) => {
              const light = () => links?.highlight(winterLineMarks(payment.line))
              return (
                <li
                  key={payment.line}
                  data-winter-payment={payment.line}
                  tabIndex={0}
                  onMouseEnter={light}
                  onFocus={light}
                  onMouseLeave={() => links?.highlight(null)}
                  onBlur={() => links?.highlight(null)}
                  className="rounded px-1 py-0.5 hover:bg-winter-100 focus:bg-winter-100 focus:outline focus:outline-1 focus:outline-ink-900"
                >
                  <span className="font-semibold">
                    {t('orders.winterPaymentLine', { line: payment.line })}
                  </span>{' '}
                  {payment.sources.length > 0 ? (
                    payment.sources
                      .map((source) =>
                        t('orders.winterPaymentSource', {
                          territory: source.territory,
                          amount: source.amount,
                          left: source.left,
                        }),
                      )
                      .join(' · ')
                  ) : (
                    <>
                      {payment.reason
                        ? t(`reports.reason.${payment.reason}` as MessageKey)
                        : ''}{' '}
                      {payment.mobilizable.length > 0
                        ? t('orders.winterPaymentCouldPay', {
                            sources: payment.mobilizable
                              .map((source) => `${source.territory} ${source.stock} R`)
                              .join(' · '),
                          })
                        : t('orders.winterPaymentNone')}
                    </>
                  )}
                </li>
              )
            })}
          </ul>
        </Fold>
      )}
      {conservation && (
        <Fold
          id="conservation"
          summary={t('orders.winterConservationSummary', { kept: conservation.kept })}
        >
          <ul data-winter-conservation className="space-y-1">
            {conservation.rows.map((stock) => {
              const moves = movesOf(t, stock)
              return (
                <li key={stock.territory} data-winter-conservation-row={stock.territory}>
                  <span className="font-semibold">{stock.territory} :</span>{' '}
                  {t('orders.winterConservationRow', {
                    afterSheet: stock.afterSheet,
                    moves: moves ? ` (${moves})` : '',
                    before: stock.beforeConservation,
                    divisor: conservation.divisor,
                    after: stock.after,
                  })}
                </li>
              )
            })}
          </ul>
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
        </Fold>
      )}
    </div>
  )
}
