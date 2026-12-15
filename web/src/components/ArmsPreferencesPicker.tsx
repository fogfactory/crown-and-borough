import { useState } from 'react'

import { ArmyIcon, ShieldIcon } from '@/components/ArmsIcons'
import { NoblePawnIcon } from '@/components/NobleHolder'
import { ArmsZoneList, zonesOf } from '@/components/ArmsZoneList'
import { Alert } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import { errorText } from '@/lib/api-error'
import { colourOf, type ResolvedArms } from '@/lib/heraldry'
import { METAL_COLORS, NEUTRAL_ARMY_COLOR, TINCTURE_INFO } from '@/lib/map-palette'
import { MEUBLE_BOX, MEUBLE_PATHS } from '@/lib/meubles'
import {
  CHARGE_CHOICES,
  MEUBLES,
  TINCTURES,
  type ArmsPreferences,
  type Charge,
  type Meuble,
  type Metal,
  type Tincture,
  METALS,
} from '@/types'

export const NO_ARMS_PREFERENCES: ArmsPreferences = {
  tinctures: [],
  tincturesLast: [],
  charges: [],
  chargesLast: [],
  chargeColor: '',
  meuble: '',
  meubleColor: '',
}

/**
 * The preferences as sent and compared. The absence of a charge sorts last
 * unless it is ranked, so a `none` among the last charges says nothing more
 * than leaving it out: it is left out, and an untouched state is all empty.
 */
export function canonicalArmsPreferences(preferences: ArmsPreferences): ArmsPreferences {
  return {
    ...preferences,
    chargesLast: preferences.chargesLast.filter((id) => id !== 'none'),
  }
}

export function sameArmsPreferences(a: ArmsPreferences, b: ArmsPreferences): boolean {
  const x = canonicalArmsPreferences(a)
  const y = canonicalArmsPreferences(b)
  return (
    x.tinctures.join(',') === y.tinctures.join(',') &&
    x.tincturesLast.join(',') === y.tincturesLast.join(',') &&
    x.charges.join(',') === y.charges.join(',') &&
    x.chargesLast.join(',') === y.chargesLast.join(',') &&
    x.chargeColor === y.chargeColor &&
    x.meuble === y.meuble &&
    x.meubleColor === y.meubleColor
  )
}

/** The values the preview draws: the first ranked, else the first indifferent. */
function firstWishes(preferences: ArmsPreferences): {
  tincture: Tincture | undefined
  charge: Charge | 'none' | undefined
} {
  const tinctures = zonesOf(TINCTURES, {
    ranked: preferences.tinctures,
    last: preferences.tincturesLast,
  })
  const charges = zonesOf(
    CHARGE_CHOICES,
    { ranked: preferences.charges, last: preferences.chargesLast },
    'none',
  )
  return {
    tincture: tinctures.ranked[0] ?? tinctures.indifferent[0],
    charge: charges.ranked[0] ?? charges.indifferent[0],
  }
}

/**
 * The shield of the first wish of each list (the first indifferent card when
 * nothing is ranked).
 * The metal deduced from the field (the one the game will take) stands in for
 * an indifferent choice, and for a charge colour equal to the field.
 */
function previewArms(preferences: ArmsPreferences): ResolvedArms {
  const { tincture, charge } = firstWishes(preferences)
  const info = tincture ? TINCTURE_INFO[tincture] : null
  const derived = METAL_COLORS[info?.metal ?? 'argent']
  // A colour equal to the field cannot serve: the contrast metal is drawn.
  const fill = (colour: Metal | Tincture | '') =>
    colour === '' || colour === tincture ? derived : colourOf(colour, derived)
  const chargeFill = fill(preferences.chargeColor)
  const meuble = preferences.meuble
  return {
    field: info?.color ?? NEUTRAL_ARMY_COLOR,
    charge: charge && charge !== 'none' ? { kind: charge, metal: chargeFill } : null,
    ...(meuble && meuble !== 'none'
      ? {
          meuble: {
            kind: meuble,
            metal: fill(preferences.meubleColor),
          },
        }
      : {}),
  }
}

/** A piece of the house drawn as on the map, larger, with its label. */
function PreviewPiece({
  label,
  piece,
  children,
}: {
  label: string
  piece: string
  children: React.ReactNode
}) {
  return (
    <div className="flex flex-col items-center gap-1" data-preview-piece={piece}>
      <div className="text-5xl leading-none">{children}</div>
      <span className="text-center text-xs text-ink-700">{label}</span>
    </div>
  )
}

function MeubleSwatch({ kind }: { kind: Meuble }) {
  return (
    <svg
      viewBox={`0 0 ${MEUBLE_BOX} ${MEUBLE_BOX}`}
      className="size-5 shrink-0 text-ink-900"
      aria-hidden="true"
    >
      <path d={MEUBLE_PATHS[kind]} fill="currentColor" />
    </svg>
  )
}

function ColourSwatch({ color }: { color: string }) {
  return (
    <span
      aria-hidden="true"
      className="size-4 shrink-0 rounded-full border border-ink-900/30"
      style={{ backgroundColor: color }}
    />
  )
}

function ChargeSwatch({ kind }: { kind: Charge }) {
  return (
    <ShieldIcon
      id={`arms-pick-charge-${kind}`}
      arms={{
        field: NEUTRAL_ARMY_COLOR,
        charge: { kind, metal: METAL_COLORS.argent },
      }}
      className="h-6 w-5 shrink-0"
    />
  )
}

/**
 * A single choice, as radio buttons (an arrow key moves through them): the
 * empty value is "indifferent". Not ranked, and not exclusive: houses may
 * make the same choice.
 */
function RadioChoice<T extends string>({
  legend,
  name,
  options,
  value,
  onChange,
  note,
  compact = false,
}: {
  legend: string
  name: string
  options: Array<{ value: T | ''; label: string; swatch?: React.ReactNode }>
  value: T | ''
  onChange: (value: T | '') => void
  note?: string
  compact?: boolean
}) {
  return (
    <fieldset className="space-y-2" data-arms-axis={name}>
      <legend className="font-display text-base font-semibold text-ink-900">
        {legend}
      </legend>
      <div className={`flex flex-wrap ${compact ? 'gap-1' : 'gap-2'}`}>
        {options.map((option) => (
          <label
            key={option.value || 'indifferent'}
            className={`flex cursor-pointer items-center gap-1.5 rounded-md border border-line bg-paper-50 text-ink-900 hover:bg-paper-100 has-[:checked]:border-brass-700 has-[:checked]:bg-paper-200 has-[:checked]:font-semibold has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-brass-700 ${compact ? 'px-1.5 py-0.5 text-xs' : 'px-2 py-1 text-sm'}`}
          >
            <input
              type="radio"
              name={name}
              className="sr-only"
              value={option.value}
              checked={value === option.value}
              onChange={() => onChange(option.value)}
            />
            {option.swatch}
            <span>{option.label}</span>
          </label>
        ))}
      </div>
      {note && <p className="text-xs text-ink-500">{note}</p>}
    </fieldset>
  )
}

/**
 * The wishes of a house for its arms (tinctures and charges sorted into ranked,
 * indifferent and not-selected zones, "none" being a charge card, a charge
 * colour, one meuble and its colour), a preview of the first of each, and what
 * the zones mean. The value is the caller's: this picker reports every change.
 */
export function ArmsPreferencesPicker({
  value,
  onChange,
}: {
  value: ArmsPreferences
  onChange: (value: ArmsPreferences) => void
}) {
  const { t } = useLanguage()
  const tinctureName = (id: Tincture) => t(`arms.tincture.${id}` as MessageKey)
  const chargeName = (id: Charge | 'none') =>
    id === 'none' ? t('lobby.armsNoCharge') : t(`arms.charge.${id}` as MessageKey)
  const metalName = (id: Metal) => t(`arms.metal.${id}` as MessageKey)
  const metalColor = (id: Metal) => METAL_COLORS[id]
  const meubleName = (id: Meuble | 'none') =>
    id === 'none' ? t('lobby.armsNoMeuble') : t(`arms.meuble.${id}` as MessageKey)
  const preview = previewArms(value)
  const shown = firstWishes(value)
  const wished = value.tinctures.length > 0 || value.charges.length > 0
  const first = {
    field: shown.tincture ? tinctureName(shown.tincture) : t('lobby.armsZoneLast'),
    charge: shown.charge ? chargeName(shown.charge) : t('lobby.armsZoneLast'),
    meuble: value.meuble ? meubleName(value.meuble) : t('lobby.armsIndifferent'),
  }

  const colourChoice = (axis: 'charge' | 'meuble') => {
    const key = axis === 'charge' ? 'chargeColor' : 'meubleColor'
    return (
      <RadioChoice<Metal | Tincture>
        legend={t(axis === 'charge' ? 'lobby.armsChargeColor' : 'lobby.armsMeubleColor')}
        name={`arms-${axis}-colour`}
        value={value[key]}
        onChange={(colour) => onChange({ ...value, [key]: colour })}
        note={t('lobby.armsColorNote')}
        compact
        options={[
          { value: '', label: t('lobby.armsIndifferent') },
          ...METALS.map((id) => ({
            value: id,
            label: metalName(id),
            swatch: <ColourSwatch color={metalColor(id)} />,
          })),
          ...TINCTURES.map((id) => ({
            value: id,
            label: tinctureName(id),
            swatch: <ColourSwatch color={TINCTURE_INFO[id].color} />,
          })),
        ]}
      />
    )
  }

  return (
    <section
      className="space-y-4 rounded-lg border border-line bg-paper-50 p-3"
      aria-labelledby="arms-wishes-title"
    >
      <div>
        <h2
          id="arms-wishes-title"
          className="font-display text-xl font-semibold text-ink-900"
        >
          {t('lobby.armsTitle')}
        </h2>
        <p className="mt-1 text-xs text-ink-500">{t('lobby.armsDescription')}</p>
      </div>
      <div className="grid gap-4 md:grid-cols-[1fr_auto]">
        <div className="space-y-4">
          <ArmsZoneList<Tincture>
            legend={t('lobby.armsTinctures')}
            catalog={TINCTURES}
            state={{ ranked: value.tinctures, last: value.tincturesLast }}
            label={tinctureName}
            swatch={(id) => <ColourSwatch color={TINCTURE_INFO[id].color} />}
            onChange={({ ranked, last }) =>
              onChange({ ...value, tinctures: ranked, tincturesLast: last })
            }
          />
          <ArmsZoneList<Charge | 'none'>
            legend={t('lobby.armsCharges')}
            catalog={CHARGE_CHOICES}
            state={{ ranked: value.charges, last: value.chargesLast }}
            lastByDefault="none"
            label={chargeName}
            swatch={(id) => (id === 'none' ? null : <ChargeSwatch kind={id} />)}
            onChange={({ ranked, last }) =>
              onChange({ ...value, charges: ranked, chargesLast: last })
            }
          />
          {colourChoice('charge')}
          <RadioChoice<Meuble | 'none'>
            legend={t('lobby.armsMeubles')}
            name="arms-meuble"
            value={value.meuble}
            onChange={(meuble) => onChange({ ...value, meuble })}
            note={value.meuble === '' ? t('lobby.armsMeubleIndifferentNote') : undefined}
            compact
            options={[
              { value: '', label: t('lobby.armsIndifferent') },
              { value: 'none', label: t('lobby.armsNoMeuble') },
              ...MEUBLES.map((id) => ({
                value: id,
                label: meubleName(id),
                swatch: <MeubleSwatch kind={id} />,
              })),
            ]}
          />
          {colourChoice('meuble')}
        </div>
        <figure className="flex flex-col items-center gap-2 md:w-60" data-arms-preview>
          <figcaption className="text-center text-sm font-semibold text-ink-900">
            {wished ? t('lobby.armsPreviewTitle') : t('lobby.armsPreviewNoRanking')}
          </figcaption>
          <ShieldIcon
            id="arms-wish-preview"
            arms={preview}
            className="h-32 w-28"
            furnished
          />
          <div className="grid w-full grid-cols-3 items-end gap-2" data-arms-pieces>
            <PreviewPiece label={t('lobby.armsPieceNoble')} piece="noble">
              <NoblePawnIcon
                noble={{ status: 'free' }}
                color={preview.field}
                arms={preview}
              />
            </PreviewPiece>
            <PreviewPiece label={t('lobby.armsPieceFief')} piece="fief">
              <NoblePawnIcon
                noble={{ status: 'free' }}
                color={preview.field}
                arms={preview}
                attributes={{ crown: 'county', crosier: false, excommunicated: false }}
              />
            </PreviewPiece>
            <PreviewPiece label={t('lobby.armsPieceArmy')} piece="army">
              <ArmyIcon
                id="arms-wish-army"
                arms={preview}
                size={5}
                className="h-14 w-14 shrink-0"
              />
            </PreviewPiece>
          </div>
          <p className="sr-only" data-arms-preview-text>
            {t('lobby.armsPreviewLabel', first)}
          </p>
          <p className="text-center text-xs text-ink-500">{t('lobby.armsPreviewNote')}</p>
        </figure>
      </div>
    </section>
  )
}

/** The wishes of a member of the lobby, saved with a button. */
export function ArmsPreferencesForm({
  saved,
  onSave,
}: {
  saved: ArmsPreferences
  onSave: (preferences: ArmsPreferences) => Promise<void>
}) {
  const { t } = useLanguage()
  const [value, setValue] = useState(saved)
  const [syncedFrom, setSyncedFrom] = useState(saved)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  // The picker follows the saved wishes, not every render of the lobby.
  if (!sameArmsPreferences(syncedFrom, saved)) {
    setSyncedFrom(saved)
    setValue(saved)
  }
  const dirty = !sameArmsPreferences(value, saved)

  const save = async () => {
    setSaving(true)
    setError(null)
    try {
      await onSave(canonicalArmsPreferences(value))
    } catch (failure) {
      setError(errorText(failure, t, t('error.serverUnavailable')))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-3">
      <ArmsPreferencesPicker value={value} onChange={setValue} />
      <div className="flex flex-wrap items-center gap-3">
        <Button type="button" disabled={saving || !dirty} onClick={() => void save()}>
          {saving ? t('lobby.armsSaving') : t('lobby.armsSave')}
        </Button>
        <p className="text-sm text-ink-500" role="status">
          {dirty
            ? ''
            : sameArmsPreferences(saved, NO_ARMS_PREFERENCES)
              ? t('lobby.armsUnsaved')
              : t('lobby.armsSaved')}
        </p>
      </div>
      {error && <Alert role="alert">{error}</Alert>}
    </div>
  )
}
