import { useState } from 'react'

import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { alertToneClassName } from '@/components/ui/alert'
import { useLanguage } from '@/i18n/LanguageContext'

const OBSERVER_VALUE = '__observer__'

export interface ViewAsHouse {
  id: string
  name: string
}

export interface ViewAsControlsProps {
  /** Houses an observer can view the game as: the ones a member plays. */
  houses: ViewAsHouse[]
  /** The house viewed, null for the observer's own full view. */
  house: string | null
  /** The observer acts as the house instead of only seeing what it sees. */
  write: boolean
  onHouseChange: (house: string | null) => void
  onWriteChange: (write: boolean) => void
}

/**
 * The observer host's view switch, a section of the game menu: their own full
 * view, or the view of one house, read-only by default. Acting as the house
 * (orders, chat) is a separate step, confirmed in place beforehand.
 */
export function ViewAsControls({
  houses,
  house,
  write,
  onHouseChange,
  onWriteChange,
}: ViewAsControlsProps) {
  const { t } = useLanguage()
  const [confirming, setConfirming] = useState(false)
  const houseName =
    houses.find((candidate) => candidate.id === house)?.name ?? house ?? ''

  return (
    <section className="space-y-2" data-view-as-controls>
      <p className="text-2xs font-semibold uppercase tracking-[0.2em] text-ink-500">
        {t('viewAs.label')}
      </p>
      <Select
        value={house ?? OBSERVER_VALUE}
        onValueChange={(value) => {
          setConfirming(false)
          onHouseChange(value === OBSERVER_VALUE ? null : value)
        }}
      >
        <SelectTrigger
          aria-label={t('viewAs.select')}
          className="w-full border-line bg-paper-50 text-ink-900"
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent position="popper" aria-label={t('viewAs.select')}>
          <SelectItem value={OBSERVER_VALUE}>{t('viewAs.observer')}</SelectItem>
          {houses.map((candidate) => (
            <SelectItem key={candidate.id} value={candidate.id}>
              {candidate.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {house && (
        <>
          <p className="text-xs text-ink-700">
            {write ? t('viewAs.writeDescription') : t('viewAs.readDescription')}
          </p>
          {write ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="w-full"
              onClick={() => onWriteChange(false)}
            >
              {t('viewAs.backToReadOnly')}
            </Button>
          ) : confirming ? (
            <div className="space-y-2 rounded-md border border-warning-700/40 bg-warning-100 p-2 text-xs text-warning-700">
              <p>{t('viewAs.confirmDescription', { house: houseName })}</p>
              <div className="flex gap-2">
                <Button
                  type="button"
                  size="sm"
                  onClick={() => {
                    setConfirming(false)
                    onWriteChange(true)
                  }}
                >
                  {t('viewAs.confirm')}
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  onClick={() => setConfirming(false)}
                >
                  {t('viewAs.cancel')}
                </Button>
              </div>
            </div>
          ) : (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="w-full"
              onClick={() => setConfirming(true)}
            >
              {t('viewAs.takeControl', { house: houseName })}
            </Button>
          )}
        </>
      )}
    </section>
  )
}

/** One-line reminder in the top bar of the house being viewed or acted as. */
export function ViewAsBadge({ houseName, write }: { houseName: string; write: boolean }) {
  const { t } = useLanguage()
  return (
    <span
      role="status"
      className={`max-w-40 truncate rounded-full border px-2 py-1 text-xs font-semibold ${alertToneClassName[write ? 'error' : 'info']}`}
    >
      {write
        ? t('viewAs.writeBanner', { house: houseName })
        : t('viewAs.readBanner', { house: houseName })}
    </span>
  )
}
