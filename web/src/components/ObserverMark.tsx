import { IconEye } from '@tabler/icons-react'

import { useLanguage } from '@/i18n/LanguageContext'

/** Eye next to a game name: the account observes the game and plays no house. */
export function ObserverMark() {
  const { t } = useLanguage()
  return (
    <IconEye
      role="img"
      aria-label={t('online.observerMark')}
      className="inline-block size-5 shrink-0 align-[-0.15em] text-brass-700"
    />
  )
}
