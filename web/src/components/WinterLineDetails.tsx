import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import { useMapLinks } from '@/components/MapLinks'
import { mobilizableMarks, winterPayments } from '@/lib/winter-payment'
import type { OrdersPreview } from '@/types'

/**
 * Under the winter sheet: for each line that spends or asks for a stock, which
 * stocks pay it (cell, amount taken, nearest first, what each has left and
 * keeps at the end of the winter) or, when the engine refuses it, which stocks
 * could have. Hovering or focusing a line lights on the map the grid it can
 * mobilize and the stocks that pay it (charte-graphique.md, "Feuille d'ordres
 * d'hiver").
 */
export function WinterLineDetails({ preview }: { preview: OrdersPreview | null }) {
  const { t } = useLanguage()
  const links = useMapLinks()
  if (!preview) return null
  const payments = winterPayments(preview.winter, preview.winterCost?.stocks)
  if (payments.length === 0) return null
  const lineOf = (line: number) => preview.winter.find((entry) => entry.line === line)

  return (
    <section
      data-winter-payments
      aria-label={t('orders.winterPaymentsAria')}
      className="space-y-1 rounded-md border border-winter-700/30 bg-paper-50 px-2 py-1.5 text-xs text-winter-700"
    >
      <p className="font-semibold">{t('orders.winterPaymentsTitle')}</p>
      <ul className="space-y-1">
        {payments.map((payment) => {
          const line = lineOf(payment.line)
          const light = () => line && links?.highlight(mobilizableMarks(line))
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
              {payment.sources.length > 0 ? (
                <>
                  <span className="font-semibold">
                    {t('orders.winterPaymentLine', { line: payment.line })}
                  </span>{' '}
                  {payment.sources
                    .map((source) =>
                      t('orders.winterPaymentSource', {
                        territory: source.territory,
                        amount: source.amount,
                        left: source.left,
                        kept: source.kept,
                      }),
                    )
                    .join(' · ')}
                </>
              ) : (
                <>
                  <span className="font-semibold">
                    {t('orders.winterPaymentLine', { line: payment.line })}
                  </span>{' '}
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
    </section>
  )
}
