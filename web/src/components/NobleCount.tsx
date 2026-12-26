import { useLanguage } from '@/i18n/LanguageContext'
import type { NobleFigure } from '@/lib/noble-figure'

/** `Nobles: x/y (+z)`: the nobles of the house, its cap and the cap bonus still unused. */
export function NobleCount({
  figure,
  className,
}: {
  figure: NobleFigure
  className?: string
}) {
  const { t } = useLanguage()
  return (
    <span className={className} data-noble-count>
      {t('orders.nobleCount', {
        count: figure.count,
        limit: figure.limit,
        spare: figure.spare,
      })}
    </span>
  )
}
