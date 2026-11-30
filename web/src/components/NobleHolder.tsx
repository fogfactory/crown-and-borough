import { NOBLE_PAWN_VIEWBOX, NoblePawn } from '@/components/MapHeraldry'
import { NobleRef } from '@/components/MapLinks'
import { useLanguage } from '@/i18n/LanguageContext'
import { playerArms, type ResolvedArms } from '@/lib/heraldry'
import type { NobleAttributes } from '@/lib/noble-attributes'
import type { Noble, Player } from '@/types'
import { NEUTRAL_ARMY_COLOR } from '@/lib/map-palette'

/** A noble's pawn with its title attributes, sized for a line of text. */
export function NoblePawnIcon({
  noble,
  color,
  attributes,
  arms,
  captorColor,
  label,
}: {
  noble: Pick<Noble, 'status'>
  color: string
  attributes?: NobleAttributes
  /** Arms of the noble's owner, for a fief holder's surcoat. */
  arms?: ResolvedArms
  /** Tincture of the captor, for a hostage's sash. */
  captorColor?: string
  /** Accessible name; the pawn is decorative without it. */
  label?: string
}) {
  return (
    <svg
      // Room for a mitre or a crown over a tiara, the crosier, the sceptre and
      // the ball and chain.
      viewBox={NOBLE_PAWN_VIEWBOX}
      className="inline-block h-[1.5em] w-[1.2em] shrink-0 align-[-0.35em]"
      role={label ? 'img' : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    >
      <NoblePawn
        color={color}
        status={noble.status}
        attributes={attributes}
        arms={arms}
        captorColor={captorColor}
      />
    </svg>
  )
}

/**
 * A title holder line: pawn, name and code, then the owner's tincture as a
 * pastille (the owner's name stays readable for screen readers and on
 * hover), or "vacant".
 */
export function NobleHolder({
  code,
  nobles,
  players,
  attributes,
}: {
  code: string | undefined
  nobles: Noble[]
  players: Player[]
  attributes: Map<string, NobleAttributes>
}) {
  const { t } = useLanguage()
  const noble = code ? nobles.find((candidate) => candidate.code === code) : undefined
  if (!noble)
    return <span className="italic text-ink-500">{t('map.hierarchyVacant')}</span>
  const owner = players.find((player) => player.id === noble.owner)
  const ownerName = owner?.name ?? noble.owner
  return (
    <span className="inline-flex flex-wrap items-center gap-x-1.5">
      <NoblePawnIcon
        noble={noble}
        color={owner?.color ?? NEUTRAL_ARMY_COLOR}
        attributes={attributes.get(noble.code)}
        arms={owner ? playerArms(owner) : undefined}
      />
      <NobleRef code={noble.code} name={noble.name} />
      <span
        title={ownerName}
        aria-hidden="true"
        data-owner-pastille={noble.owner}
        className="size-2.5 shrink-0 rounded-full border border-ink-900/30"
        style={{ backgroundColor: owner?.color ?? NEUTRAL_ARMY_COLOR }}
      />
      <span className="sr-only">· {ownerName}</span>
      {noble.status === 'dungeon' && (
        <span className="text-ink-500">· {t('crown.dungeon')}</span>
      )}
    </span>
  )
}
