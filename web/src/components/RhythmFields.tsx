import { TimezoneCombobox } from '@/components/TimezoneCombobox'
import { Input, fieldClassName } from '@/components/ui/input'
import { useLanguage } from '@/i18n/LanguageContext'
import {
  MAX_EVERY_DAYS,
  MIN_EVERY_DAYS,
  type DurationUnit,
  type RhythmDraft,
  type RhythmDraftError,
  type RhythmKind,
} from '@/lib/rhythm'

interface RhythmFieldsProps {
  value: RhythmDraft
  onChange: (next: RhythmDraft) => void
  /** The first problem of the draft, shown under the fields. */
  error: RhythmDraftError | null
}

const HOURS = Array.from({ length: 24 }, (_, hour) => String(hour).padStart(2, '0'))
const MINUTES = Array.from({ length: 12 }, (_, step) => String(step * 5).padStart(2, '0'))

interface TimeOfDayPickerProps {
  value: string
  onChange: (next: string) => void
  hourLabel: string
  minuteLabel: string
}

/** A 24-hour time of day: an hour and a minute (steps of five) as two selects. */
function TimeOfDayPicker({
  value,
  onChange,
  hourLabel,
  minuteLabel,
}: TimeOfDayPickerProps) {
  const [hour = '18', minute = '00'] = value.split(':')
  const minutes = MINUTES.includes(minute) ? MINUTES : [...MINUTES, minute].sort()
  return (
    <span className="flex items-center gap-2">
      <select
        aria-label={hourLabel}
        value={hour}
        onChange={(event) => onChange(`${event.target.value}:${minute}`)}
        className={fieldClassName}
      >
        {HOURS.map((option) => (
          <option key={option} value={option}>
            {option}
          </option>
        ))}
      </select>
      <span aria-hidden="true">:</span>
      <select
        aria-label={minuteLabel}
        value={minute}
        onChange={(event) => onChange(`${hour}:${event.target.value}`)}
        className={fieldClassName}
      >
        {minutes.map((option) => (
          <option key={option} value={option}>
            {option}
          </option>
        ))}
      </select>
    </span>
  )
}

/** The rhythm section of the creation form: none, daily or sliding. */
export function RhythmFields({ value, onChange, error }: RhythmFieldsProps) {
  const { t } = useLanguage()
  const patch = (changes: Partial<RhythmDraft>) => onChange({ ...value, ...changes })
  const kinds: { kind: RhythmKind; label: string }[] = [
    { kind: 'none', label: t('home.rhythmNone') },
    { kind: 'daily', label: t('home.rhythmDaily') },
    { kind: 'sliding', label: t('home.rhythmSliding') },
  ]
  return (
    <fieldset className="space-y-3 rounded-lg border border-line/70 bg-paper-100 px-3 py-3 text-sm">
      <legend className="px-1 font-semibold text-ink-700">{t('home.rhythm')}</legend>
      <p className="text-xs text-ink-500">{t('home.rhythmDescription')}</p>
      {kinds.map(({ kind, label }) => (
        <label key={kind} className="flex items-center gap-2">
          <input
            type="radio"
            name="rhythm-kind"
            checked={value.kind === kind}
            onChange={() => patch({ kind })}
            className="size-4 accent-brass-700"
          />
          <span>{label}</span>
        </label>
      ))}
      {value.kind === 'daily' && (
        <div className="grid gap-3 sm:grid-cols-3">
          <label className="block space-y-1.5">
            <span className="font-semibold text-ink-700">{t('rhythm.everyDays')}</span>
            <Input
              type="number"
              min={MIN_EVERY_DAYS}
              max={MAX_EVERY_DAYS}
              value={value.everyDays}
              onChange={(event) => patch({ everyDays: Number(event.target.value) })}
            />
          </label>
          <div
            role="group"
            aria-label={t('rhythm.timeOfDay')}
            className="block space-y-1.5"
          >
            <span className="font-semibold text-ink-700">{t('rhythm.timeOfDay')}</span>
            <TimeOfDayPicker
              value={value.timeOfDay}
              onChange={(timeOfDay) => patch({ timeOfDay })}
              hourLabel={t('rhythm.hour')}
              minuteLabel={t('rhythm.minute')}
            />
          </div>
          <TimezoneCombobox
            value={value.timezone}
            onChange={(timezone) => patch({ timezone })}
          />
        </div>
      )}
      {value.kind === 'sliding' && (
        <label className="block space-y-1.5">
          <span className="font-semibold text-ink-700">{t('rhythm.duration')}</span>
          <span className="flex gap-2">
            <Input
              type="number"
              min={1}
              value={value.duration}
              onChange={(event) => patch({ duration: Number(event.target.value) })}
              className="w-28"
            />
            <select
              aria-label={t('rhythm.unit')}
              value={value.unit}
              onChange={(event) => patch({ unit: event.target.value as DurationUnit })}
              className={fieldClassName}
            >
              <option value="hours">{t('rhythm.unitHours')}</option>
              <option value="days">{t('rhythm.unitDays')}</option>
            </select>
          </span>
        </label>
      )}
      {error && value.kind !== 'none' && (
        <p role="alert" className="text-xs font-semibold text-vermilion-700">
          {t(error.message)}
        </p>
      )}
    </fieldset>
  )
}
