import { useId, useMemo, useState, type ComponentType } from 'react'
import {
  IconAxe,
  IconBuildingCastle,
  IconBuildingFortress,
  IconCoins,
  IconCrown,
  IconFeather,
  IconFlag,
  IconFlame,
  IconHeart,
  IconHeartBroken,
  IconLink,
  IconMapPlus,
  IconMask,
  IconScale,
  IconShieldOff,
  IconCut,
  IconSkull,
  IconSparkles,
  IconStar,
  IconSwordOff,
  IconHome,
  IconSwords,
  IconWheel,
  IconWall,
  IconWheat,
  IconUsers,
  IconTrendingDown,
  IconTrendingUp,
  IconSword,
  IconMapPin,
} from '@tabler/icons-react'

import { ShieldIcon } from '@/components/ArmsIcons'
import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import { SHIELD_PATH, playerArms } from '@/lib/heraldry'
import {
  awardCitation,
  boardAwards,
  chronicleWhen,
  groupHighlights,
  headerOfTurn,
  HIGHLIGHT_KINDS,
  playersById,
  taxKind,
  calamityKind,
  type CitationNames,
} from '@/lib/chronicle'
import type {
  Chronicle,
  ChronicleAward,
  ChronicleAwardKind,
  ChronicleEvent,
  ChronicleHighlight,
  ChronicleHighlightKind,
  ChronicleLaureate,
  ChronicleUnion,
  Player,
} from '@/types'

type Icon = ComponentType<{ className?: string; 'aria-hidden'?: boolean }>

/** How the chronicle words the codes of the response. */
export interface ChronicleNames {
  house: (player: string | undefined) => string
  noble: (code: string | undefined) => string
  territory: (id: string | undefined) => string
}

const AWARD_ICONS: Record<ChronicleAwardKind, Icon> = {
  sword_of_honor: IconSword,
  field_of_mars: IconSwords,
  unbreached_rampart: IconWall,
  rising_star: IconStar,
  last_breath: IconSkull,
  gallant: IconHeart,
  masked_lady: IconMask,
  land_of_plenty: IconWheat,
  wandering_banner: IconFlag,
  cursed_fief: IconFlame,
  phoenix: IconTrendingUp,
  wheel_of_fortune: IconWheel,
  kingmaker: IconCrown,
}

const HIGHLIGHT_ICONS: Record<ChronicleHighlightKind, Icon> = {
  battle: IconSwords,
  fief_conquered: IconBuildingCastle,
  marriage: IconHeart,
  marriage_dissolved: IconHeartBroken,
  election: IconCrown,
  death: IconSkull,
  execution: IconAxe,
  calamity: IconFlame,
  elimination: IconShieldOff,
  fief_founded: IconBuildingFortress,
  annexation: IconMapPlus,
  hostage_captured: IconLink,
  claim: IconScale,
  bastard: IconCut,
  dignity: IconSparkles,
  troop_loss: IconSwordOff,
  prosperity: IconHome,
  tax: IconCoins,
}

/** A fleuron for the corners of a trophy card (inline, ink on parchment). */
function Fleuron({ className }: { className: string }) {
  return (
    <svg
      viewBox="0 0 16 16"
      aria-hidden="true"
      className={`pointer-events-none absolute size-5 text-brass-700/70 ${className}`}
    >
      <path
        d="M1 15 V6 C1 3 3 1 6 1 H15 M1 15 H5 M4 12 C4 8 6 6 10 6 M4 12 C7 12 9 10 9 8"
        fill="none"
        stroke="currentColor"
        strokeWidth="1"
        strokeLinecap="round"
      />
      <circle cx="3.2" cy="3.2" r="1" fill="currentColor" />
    </svg>
  )
}

/** The seal of an award: a laurel ring around the pictogram of its kind. */
function AwardSeal({ kind }: { kind: ChronicleAwardKind }) {
  const Glyph = AWARD_ICONS[kind]
  return (
    <span
      aria-hidden="true"
      className="relative flex size-12 shrink-0 items-center justify-center text-ink-900"
    >
      <svg viewBox="-12 -12 24 24" className="absolute inset-0 size-full text-brass-700">
        <circle r="11" fill="var(--color-brass-300)" fillOpacity="0.35" />
        <circle r="11" fill="none" stroke="currentColor" strokeWidth="0.8" />
        <circle
          r="9.2"
          fill="none"
          stroke="currentColor"
          strokeWidth="0.4"
          strokeDasharray="1 1"
        />
        {[-50, -25, 0, 25, 50].map((angle) => (
          <g key={angle} transform={`rotate(${angle + 180}) translate(0 -10)`}>
            <ellipse rx="1" ry="2" fill="currentColor" fillOpacity="0.55" />
          </g>
        ))}
      </svg>
      <Glyph className="relative size-6" aria-hidden={true} />
    </span>
  )
}

/** An écu carrying the three-letter code of a territory. */
function TerritoryShield({ code }: { code: string }) {
  return (
    <svg viewBox="-10 -11 20 22" aria-hidden="true" className="h-9 w-8 shrink-0">
      <path
        d={SHIELD_PATH}
        fill="var(--color-paper-50)"
        stroke="var(--color-ink-700)"
        strokeWidth="0.8"
      />
      <text
        y="2"
        textAnchor="middle"
        fontSize="4.6"
        fontWeight="700"
        fill="var(--color-ink-900)"
      >
        {code}
      </text>
    </svg>
  )
}

/** A house in a row of shields: absent for the free (or abandoned) side. */
interface ShieldSpec {
  house: string | undefined
  /** Marks the winner of a combat. */
  winner?: boolean
}

/** The shields of a fact; `arrow` joins them as a passing of hands. */
interface ShieldGroup {
  specs: ShieldSpec[]
  arrow?: boolean
}

type PlayerById = ReadonlyMap<string, Player>

/** Most shields shown in a row; the others fold into a "+N". */
const MAX_SHIELDS = 6

/** A group of the given houses in order; `winner`'s shield is marked. */
function shieldGroup(
  houses: ReadonlyArray<string | undefined>,
  arrow = false,
  winner?: string,
): ShieldGroup {
  return {
    specs: houses.map((house) => ({
      house,
      winner: winner !== undefined && house === winner ? true : undefined,
    })),
    arrow,
  }
}

/**
 * A row of the shields of houses, each named for assistive technologies and on
 * hover (the text beside it still says the houses). A house missing from the
 * players has no shield and is dropped before the arrows are drawn, so an arrow
 * never points at nothing.
 */
function ShieldRow({
  group,
  playerById,
  names,
  testId = '',
}: {
  group: ShieldGroup
  playerById: PlayerById
  names: ChronicleNames
  testId?: string
}) {
  const { t } = useLanguage()
  const base = useId().replace(/:/g, '')
  const known = group.specs.flatMap((spec) => {
    const player = spec.house === undefined ? undefined : playerById.get(spec.house)
    return spec.house === undefined || player ? [{ spec, player }] : []
  })
  const shown = known.slice(0, MAX_SHIELDS)
  const extra = known.length - shown.length
  if (shown.length === 0) return null
  return (
    <span
      data-chronicle-shields={testId}
      className="inline-flex shrink-0 flex-wrap items-center gap-1"
    >
      {shown.map(({ spec, player }, index) => {
        const label =
          spec.house === undefined
            ? t('chronicle.shield.none')
            : spec.winner
              ? t('chronicle.shield.winner', { house: names.house(spec.house) })
              : names.house(spec.house)
        return (
          <span
            key={`${spec.house ?? 'none'}-${index}`}
            className="inline-flex items-center gap-1"
          >
            {group.arrow && index > 0 && (
              <span aria-hidden="true" className="text-xs text-ink-500">
                →
              </span>
            )}
            <span
              role="img"
              aria-label={label}
              title={label}
              data-chronicle-shield={spec.house ?? 'none'}
              data-chronicle-shield-winner={spec.winner ? '' : undefined}
              className={`inline-flex rounded-sm ${spec.winner ? 'ring-2 ring-brass-700 ring-offset-1 ring-offset-paper-50' : ''}`}
            >
              {player ? (
                <ShieldIcon
                  id={`chronicle-s-${base}-${index}`}
                  arms={playerArms(player)}
                  className="h-5 w-[1.1rem] shrink-0"
                />
              ) : (
                <svg
                  viewBox="-10 -11 20 22"
                  aria-hidden="true"
                  className="h-5 w-[1.1rem] shrink-0"
                >
                  <path
                    d={SHIELD_PATH}
                    fill="none"
                    stroke="var(--color-ink-500)"
                    strokeWidth="1"
                    strokeDasharray="2 1.5"
                  />
                </svg>
              )}
            </span>
          </span>
        )
      })}
      {extra > 0 && <span className="text-2xs text-ink-500">+{extra}</span>}
    </span>
  )
}

/** A captioned row of shields. */
function ShieldLine({
  label,
  group,
  playerById,
  names,
  testId,
}: {
  label: string
  group: ShieldGroup
  playerById: PlayerById
  names: ChronicleNames
  testId: string
}) {
  return (
    <p className="mt-2 flex flex-wrap items-center gap-2 text-xs text-ink-700">
      <span className="text-2xs font-semibold uppercase tracking-[0.15em] text-ink-500">
        {label}
      </span>
      <ShieldRow group={group} playerById={playerById} names={names} testId={testId} />
    </p>
  )
}

/** The houses of a combat event, the winner first and marked. */
function combatShields(event: ChronicleEvent): ShieldGroup {
  const houses = event.houses ?? []
  const { winner } = event
  return shieldGroup(
    winner !== undefined && houses.includes(winner)
      ? [winner, ...houses.filter((house) => house !== winner)]
      : houses,
    false,
    winner,
  )
}

/** The houses of an award event, or none when the event tells no house. */
function eventShields(event: ChronicleEvent): ShieldGroup | undefined {
  switch (event.kind) {
    case 'handover':
    case 'occupation':
      return shieldGroup([event.from, event.to], true)
    case 'election':
      return shieldGroup([event.winner])
    case 'victory':
    case 'combat':
      return combatShields(event)
    default:
      return undefined
  }
}

/** The houses that fought on a territory, the most frequent first. */
function belligerents(award: ChronicleAward): ShieldGroup {
  const counts = new Map<string, number>()
  for (const event of eventsOf(award)) {
    for (const house of event.houses ?? [])
      counts.set(house, (counts.get(house) ?? 0) + 1)
  }
  return shieldGroup(
    [...counts.entries()]
      .sort((a, b) => b[1] - a[1] || (a[0] < b[0] ? -1 : 1))
      .map(([house]) => house),
  )
}

/** The successive holders of a territory: who held it first, then each taker. */
function holderChain(award: ChronicleAward): ShieldGroup {
  const events = eventsOf(award)
  const chain: Array<string | undefined> = []
  const push = (house: string | undefined) => {
    if (chain.length === 0 || chain[chain.length - 1] !== house) chain.push(house)
  }
  if (events.length > 0) push(events[0].from)
  for (const event of events) push(event.to)
  return shieldGroup(chain, true)
}

function Laureate({
  award,
  playerById,
  names,
}: {
  award: ChronicleAward
  playerById: PlayerById
  names: ChronicleNames
}) {
  const { laureate } = award
  const player =
    laureate.player === undefined ? undefined : playerById.get(laureate.player)
  const label =
    laureate.territory !== undefined
      ? names.territory(laureate.territory)
      : laureate.noble !== undefined || laureate.nobleName !== undefined
        ? (laureate.nobleName ?? names.noble(laureate.noble))
        : names.house(laureate.player)
  return (
    <div className="flex items-center gap-2" data-chronicle-laureate>
      {laureate.territory !== undefined && <TerritoryShield code={laureate.territory} />}
      {player && (
        <ShieldIcon
          id={`chronicle-award-${award.kind}`}
          arms={playerArms(player)}
          className="h-8 w-7 shrink-0"
        />
      )}
      <span className="min-w-0 font-display text-base font-semibold text-ink-900">
        {label}
        {laureate.territory !== undefined && player && (
          <span className="block text-xs font-normal text-ink-500">
            {names.house(laureate.player)}
          </span>
        )}
      </span>
    </div>
  )
}

function laureateName(laureate: ChronicleLaureate, names: ChronicleNames): string {
  return laureate.nobleName ?? names.noble(laureate.noble)
}

type Translate = ReturnType<typeof useLanguage>['t']

const DEATH_CAUSES = new Set([
  'assassination',
  'sacrifice',
  'slaughter',
  'execution',
  'famine',
  'revolt',
  'martyr',
  'natural',
])
const DEATH_CAUSES_WITH_AUTHOR = new Set(['assassination', 'slaughter', 'execution'])

/** The death cause of a highlight or award, in words; empty when it is unknown. */
function causeWord(t: Translate, cause: unknown): string {
  return typeof cause === 'string' && DEATH_CAUSES.has(cause)
    ? t(`chronicle.cause.${cause}` as MessageKey)
    : ''
}

/** The office an election fills (king, pope or bishop). */
function officeWord(t: Translate, election: unknown): string {
  return election === 'king' || election === 'pope' || election === 'bishop'
    ? t(`chronicle.office.${election}`)
    : ''
}

function eventsOf(award: ChronicleAward): ChronicleEvent[] {
  const events = award.data?.events
  return Array.isArray(events) ? (events as ChronicleEvent[]) : []
}

function unionsOf(award: ChronicleAward): ChronicleUnion[] {
  const unions = award.data?.marriages
  return Array.isArray(unions) ? (unions as ChronicleUnion[]) : []
}

function housesWord(
  houses: readonly string[] | undefined,
  names: ChronicleNames,
): string {
  return (houses ?? []).map((house) => names.house(house)).join(', ')
}

/** The houses against which a house fought: the other houses of the combat. */
function opponentsOf(event: ChronicleEvent, names: ChronicleNames): string {
  const others = (event.houses ?? []).filter((house) => house !== event.winner)
  return housesWord(others.length > 0 ? others : event.houses, names)
}

/** Whether the winner of the combat attacked or defended. */
function modeOf(t: Translate, event: ChronicleEvent): string {
  return t(
    event.winner !== undefined && (event.attackers ?? []).includes(event.winner)
      ? 'chronicle.event.mode.attack'
      : 'chronicle.event.mode.defense',
  )
}

/** The first title or combat that made a noble rise, in words. */
function featWord(t: Translate, feat: ChronicleEvent, names: ChronicleNames): string {
  const when = chronicleWhen(t, feat.header)
  const territory = names.territory(feat.territory)
  if (feat.kind !== 'title') {
    return t('chronicle.feat.victory', {
      territory,
      opponents: opponentsOf(feat, names),
      when,
    })
  }
  const source = feat.source ?? 'assignment'
  let title = t('chronicle.feat.titleUnknown')
  if (source === 'election') {
    if (feat.title === 'king' || feat.title === 'pope' || feat.title === 'bishop')
      title = t(`chronicle.office.${feat.title}`)
  } else if (feat.title !== undefined && feat.title !== '') {
    title = t('chronicle.feat.titleOf', {
      title: t(`fief.title.${feat.title}` as MessageKey),
    })
  }
  return t(`chronicle.feat.title.${source}`, { title, territory, when })
}

/** How a noble died: the cause, where and by which house, as far as known. */
function deathWord(t: Translate, award: ChronicleAward, names: ChronicleNames): string {
  const { cause, territory, by } = award.data ?? {}
  let word = causeWord(t, cause)
  if (typeof territory === 'string') {
    word += t('chronicle.deathPlace', { territory: names.territory(territory) })
  }
  if (
    typeof by === 'string' &&
    typeof cause === 'string' &&
    DEATH_CAUSES_WITH_AUTHOR.has(cause)
  ) {
    word += t(`chronicle.deathBy.${cause}` as MessageKey, { house: names.house(by) })
  }
  return word
}

/** The values the citation of an award takes from its data (the exact facts). */
function citationExtras(
  t: Translate,
  award: ChronicleAward,
  chronicle: Chronicle,
  names: ChronicleNames,
): Record<string, string | number> {
  const data = award.data ?? {}
  switch (award.kind) {
    case 'sword_of_honor': {
      const last = eventsOf(award).at(-1)
      return last
        ? {
            territory: names.territory(last.territory),
            opponents: opponentsOf(last, names),
          }
        : {}
    }
    case 'rising_star': {
      const feat = data.feat as ChronicleEvent | undefined
      return feat ? { feat: featWord(t, feat, names) } : {}
    }
    case 'last_breath':
      return { death: deathWord(t, award, names) }
    case 'wandering_banner':
      return {
        ending:
          award.laureate.player !== undefined
            ? t('chronicle.banner.held', { house: names.house(award.laureate.player) })
            : t('chronicle.banner.free'),
      }
    case 'masked_lady': {
      const dignities = Array.isArray(data.dignities) ? (data.dignities as string[]) : []
      const end =
        data.end === 'revealed' || data.end === 'death' ? data.end : 'end_of_game'
      const until =
        typeof data.until === 'number' ? headerOfTurn(chronicle, data.until) : null
      return {
        dignity: dignities
          .map((dignity) => t(`dignity.${dignity}` as MessageKey))
          .join(', '),
        end: t(`chronicle.maskEnd.${end}`, {
          when: until ? chronicleWhen(t, until) : '?',
        }),
      }
    }
    default:
      return {}
  }
}

/** The facts listed under an award: one sentence and one turn each. */
interface Feat {
  key: string
  turn: number
  text: string
  /** The houses of the fact, shown as shields before the sentence. */
  shields?: ShieldGroup
}

function awardFeats(t: Translate, award: ChronicleAward, names: ChronicleNames): Feat[] {
  if (award.kind === 'gallant') {
    return unionsOf(award).map((union, index) => ({
      key: `${union.turn}-${union.spouse}-${index}`,
      turn: union.turn,
      shields: shieldGroup([union.house]),
      text: t('chronicle.event.union', {
        when: chronicleWhen(t, union.header),
        spouse: union.spouseName ?? names.noble(union.spouse),
        house: names.house(union.house),
        end: t(`chronicle.union.${union.end}`, {
          until: union.endHeader ? chronicleWhen(t, union.endHeader) : '',
        }),
      }),
    }))
  }
  return eventsOf(award).map((event, index) => {
    const when = chronicleWhen(t, event.header)
    const territory = names.territory(event.territory)
    let text: string
    if (event.kind === 'handover') {
      const how = t(`chronicle.handover.reason.${event.reason ?? 'army'}` as MessageKey)
      const scope =
        event.from === undefined
          ? 'handover_from_free'
          : event.to === undefined
            ? 'handover_to_free'
            : 'handover'
      text = t(`chronicle.event.${scope}` as MessageKey, {
        when,
        territory,
        from: names.house(event.from),
        to: names.house(event.to),
        how,
      })
    } else if (event.kind === 'occupation') {
      text = t('chronicle.event.occupation', {
        when,
        territory,
        from: names.house(event.from),
        to: names.house(event.to),
      })
    } else if (event.kind === 'calamity') {
      const calamity = event.calamity ?? 'bad_weather'
      text = t('chronicle.event.calamity', {
        when,
        calamity: t(`chronicle.highlight.calamity.${calamity}` as MessageKey, {
          territory,
        }),
      })
    } else if (event.kind === 'election') {
      const voices = event.voices ?? 0
      text = t(
        voices === 1 ? 'chronicle.event.election_one' : 'chronicle.event.election',
        {
          when,
          office: officeWord(t, event.office),
          seat:
            event.territory !== undefined ? t('chronicle.event.seat', { territory }) : '',
          candidate: event.candidateName ?? names.noble(event.nobles?.[0]),
          winner: names.house(event.winner),
          house: names.house(award.laureate.player),
          voices,
        },
      )
    } else if (event.kind === 'victory') {
      text = t('chronicle.event.victory', {
        when,
        territory,
        opponents: opponentsOf(event, names),
        mode: modeOf(t, event),
      })
    } else {
      const assault = award.kind === 'unbreached_rampart'
      const scope = assault ? 'assault' : 'combat'
      const ending =
        event.winner !== undefined
          ? 'winner'
          : event.outcome === 'standoff'
            ? 'standoff'
            : 'holds'
      text = t(`chronicle.event.${scope}.${ending}` as MessageKey, {
        when,
        territory,
        houses: housesWord(event.houses, names),
        attackers: housesWord(event.attackers, names),
        winner: names.house(event.winner),
        mode: modeOf(t, event),
      })
    }
    return {
      key: `${event.turn}-${event.territory}-${index}`,
      turn: event.turn,
      text,
      shields: eventShields(event),
    }
  })
}

/**
 * The collapsible list of the feats behind an award, each with its dated link.
 * The list (and its shields) is mounted once the disclosure has been opened.
 */
function AwardFeats({
  award,
  feats,
  playerById,
  names,
  onOpenReport,
}: {
  award: ChronicleAward
  feats: Feat[]
  playerById: PlayerById
  names: ChronicleNames
  onOpenReport?: (index: number) => void
}) {
  const { t } = useLanguage()
  const [opened, setOpened] = useState(false)
  const holders = useMemo(
    () => (award.kind === 'wandering_banner' ? holderChain(award) : null),
    [award],
  )
  if (feats.length === 0) return null
  const summaryKey = {
    gallant: 'chronicle.unions.summary',
    wandering_banner: 'chronicle.handovers.summary',
    cursed_fief: 'chronicle.ills.summary',
  } as const
  const summary =
    award.kind === 'kingmaker'
      ? t(
          feats.length === 1
            ? 'chronicle.elections.summary_one'
            : 'chronicle.elections.summary',
          { count: feats.length },
        )
      : award.kind === 'gallant' ||
          award.kind === 'wandering_banner' ||
          award.kind === 'cursed_fief'
        ? t(summaryKey[award.kind], { count: feats.length })
        : t(
            feats.length === 1
              ? 'chronicle.events.summary_one'
              : 'chronicle.events.summary',
            { count: feats.length },
          )
  return (
    <details
      data-chronicle-feats
      className="group mt-3 border-t border-line/60 pt-2"
      onToggle={(event) => {
        if (event.currentTarget.open) setOpened(true)
      }}
    >
      <summary className="cursor-pointer rounded text-2xs font-semibold uppercase tracking-[0.15em] text-ink-500 hover:text-ink-900 focus-visible:outline focus-visible:outline-2 focus-visible:outline-brass-700">
        {summary}
      </summary>
      {opened && holders && (
        <ShieldLine
          label={t('chronicle.holders')}
          group={holders}
          playerById={playerById}
          names={names}
          testId="holders"
        />
      )}
      {opened && (
        <ul className="mt-2 space-y-1.5">
          {feats.map((feat) => (
            <li
              key={feat.key}
              data-chronicle-feat
              className="flex items-center gap-2 text-xs text-ink-700"
            >
              {feat.shields && (
                <ShieldRow group={feat.shields} playerById={playerById} names={names} />
              )}
              <span className="min-w-0 flex-1">{feat.text}</span>
              {onOpenReport && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label={`${t('chronicle.rereadTurn')} (${feat.text})`}
                  onClick={() => onOpenReport(feat.turn)}
                >
                  {t('chronicle.rereadTurn')}
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
    </details>
  )
}

function AwardCard({
  award,
  chronicle,
  playerById,
  names,
  onOpenReport,
}: {
  award: ChronicleAward
  chronicle: Chronicle
  playerById: PlayerById
  names: ChronicleNames
  onOpenReport?: (index: number) => void
}) {
  const { t } = useLanguage()
  const header = headerOfTurn(chronicle, award.turn)
  const feats = useMemo(() => awardFeats(t, award, names), [t, award, names])
  const fighters = useMemo(
    () => (award.kind === 'field_of_mars' ? belligerents(award) : null),
    [award],
  )
  const citationNames: CitationNames = {
    house: names.house,
    noble: (item) => laureateName(item.laureate, names),
    territory: names.territory,
  }
  return (
    <article
      data-chronicle-award={award.kind}
      className="relative rounded-md border-[3px] border-double border-brass-700/60 bg-paper-100 px-5 py-4 shadow-sm"
    >
      <Fleuron className="left-0.5 top-0.5" />
      <Fleuron className="right-0.5 top-0.5 rotate-90" />
      <Fleuron className="bottom-0.5 right-0.5 rotate-180" />
      <Fleuron className="bottom-0.5 left-0.5 -rotate-90" />
      <div className="flex items-center gap-3">
        <AwardSeal kind={award.kind} />
        <div className="relative min-w-0 flex-1 px-4 py-1.5 text-center">
          <svg
            viewBox="0 0 100 100"
            preserveAspectRatio="none"
            aria-hidden="true"
            className="absolute inset-0 size-full"
          >
            <polygon
              points="0,0 100,0 97,50 100,100 0,100 3,50"
              fill="var(--color-brass-300)"
              fillOpacity="0.45"
              stroke="var(--color-brass-700)"
              strokeWidth="1"
              vectorEffect="non-scaling-stroke"
            />
          </svg>
          <h4 className="relative font-display text-sm font-semibold uppercase tracking-wide text-ink-900">
            {award.kind === 'gallant' && award.laureate.sex === 'female'
              ? t('chronicle.award.gallant.name_female')
              : t(`chronicle.award.${award.kind}.name`)}
          </h4>
        </div>
      </div>
      <div className="mt-3">
        <Laureate award={award} playerById={playerById} names={names} />
      </div>
      {fighters && (
        <ShieldLine
          label={t('chronicle.belligerents')}
          group={fighters}
          playerById={playerById}
          names={names}
          testId="belligerents"
        />
      )}
      <p className="mt-2 font-display text-sm italic text-ink-700">
        {awardCitation(
          t,
          award,
          header,
          citationNames,
          citationExtras(t, award, chronicle, names),
        )}
      </p>
      <AwardFeats
        award={award}
        feats={feats}
        playerById={playerById}
        names={names}
        onOpenReport={onOpenReport}
      />
      {award.category === 'personage' && (award.runnersUp?.length ?? 0) > 0 && (
        <div className="mt-3 border-t border-line/60 pt-2">
          <p className="text-2xs font-semibold uppercase tracking-[0.15em] text-ink-500">
            {t('chronicle.alsoCited')}
          </p>
          <ul className="mt-1 space-y-1">
            {award.runnersUp?.map((runner, index) => {
              const house =
                runner.laureate.player === undefined
                  ? undefined
                  : playerById.get(runner.laureate.player)
              return (
                <li
                  key={`${runner.laureate.noble ?? index}`}
                  data-chronicle-runner-up
                  className="flex items-center gap-1.5 text-xs text-ink-700"
                >
                  {house && (
                    <ShieldIcon
                      id={`chronicle-runner-${award.kind}-${index}`}
                      arms={playerArms(house)}
                      className="h-4 w-4 shrink-0"
                    />
                  )}
                  {t('chronicle.alsoCitedValue', {
                    noble: laureateName(runner.laureate, names),
                    house: names.house(runner.laureate.player),
                    value: runner.value,
                  })}
                </li>
              )
            })}
          </ul>
        </div>
      )}
      {onOpenReport && (
        <div className="mt-3 flex justify-end">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onOpenReport(award.turn)}
          >
            <IconFeather aria-hidden="true" className="size-4" />
            {header
              ? t('chronicle.reread', { year: header.year })
              : t('chronicle.rereadTurn')}
          </Button>
        </div>
      )}
    </article>
  )
}

const BOARD_ICONS = {
  arms: IconSwords,
  court: IconUsers,
  lands: IconMapPin,
  fortunes: IconTrendingDown,
}

/** The display names of the nobles of a highlight: the report's, else the lineage's. */
function highlightNobles(highlight: ChronicleHighlight, names: ChronicleNames): string[] {
  const reported = highlight.data?.names
  return (highlight.nobles ?? []).map((code, index) => {
    const name = Array.isArray(reported) ? reported[index] : undefined
    return typeof name === 'string' && name !== '' ? name : names.noble(code)
  })
}

/** The houses a highlight tells of: the one it is about, else all of `players`. */
function highlightHouses(highlight: ChronicleHighlight): string[] {
  const { house, conqueror } = highlight.data ?? {}
  if (highlight.kind === 'fief_conquered' && typeof conqueror === 'string') {
    // A conquered fief passes to its conqueror alone; `players` also lists the loser.
    return [conqueror]
  }
  return typeof house === 'string' ? [house] : highlight.players
}

/**
 * The houses of a highlight as shields: the contenders of a battle (the winner
 * marked), the loser then the conqueror of a fief, the captor then the victim
 * of a hostage; otherwise the house the fact is about, else all of `players`.
 */
function highlightShields(highlight: ChronicleHighlight): ShieldGroup {
  const data = highlight.data ?? {}
  const text = (value: unknown) => (typeof value === 'string' ? value : undefined)
  const present = (houses: Array<string | undefined>) =>
    houses.filter((house) => house !== undefined)
  switch (highlight.kind) {
    case 'battle':
      return shieldGroup(highlight.players, false, text(data.winner))
    case 'fief_conquered': {
      const houses =
        text(data.conqueror) === undefined
          ? []
          : present([text(data.previousOwner), text(data.conqueror)])
      return shieldGroup(houses, houses.length > 1)
    }
    case 'hostage_captured':
      return shieldGroup(present([text(data.house), text(data.victim)]), true)
    default:
      return shieldGroup(highlightHouses(highlight))
  }
}

const DIGNITIES = new Set([
  'bastard',
  'd_arc',
  'castellan',
  'abbess',
  'herbalist',
  'astrologer',
  'd_eon',
  'correspondent',
  'spy',
  'poisoner',
  'witch',
  'enchantress',
  'cardinal',
])

/** The name of the dignity of a highlight, or an empty text when it names none. */
export function highlightDignity(
  t: ReturnType<typeof useLanguage>['t'],
  highlight: ChronicleHighlight,
): string {
  const dignity = highlight.data?.dignity
  return typeof dignity === 'string' && DIGNITIES.has(dignity)
    ? t(`dignity.${dignity}` as MessageKey)
    : ''
}

function highlightKey(highlight: ChronicleHighlight, nobles: number): MessageKey {
  const data = highlight.data ?? {}
  switch (highlight.kind) {
    case 'election':
      return nobles === 0
        ? 'chronicle.highlight.election_none'
        : 'chronicle.highlight.election'
    case 'calamity':
      return `chronicle.highlight.calamity.${calamityKind(highlight)}${highlight.players.length > 0 ? '_houses' : ''}` as MessageKey
    case 'execution':
      return data.reason === 'trial' || data.reason === 'justice'
        ? (`chronicle.highlight.execution_${data.reason}` as MessageKey)
        : 'chronicle.highlight.execution'
    case 'battle':
      return typeof data.winner === 'string'
        ? 'chronicle.highlight.battle_winner'
        : 'chronicle.highlight.battle'
    case 'death':
      return DEATH_CAUSES.has(String(data.cause))
        ? 'chronicle.highlight.death_cause'
        : 'chronicle.highlight.death'
    case 'dignity':
      return data.revealed === true
        ? 'chronicle.highlight.dignity_revealed'
        : 'chronicle.highlight.dignity'
    case 'prosperity':
      return 'chronicle.highlight.prosperity.founded'
    case 'tax':
      return `chronicle.highlight.tax.${taxKind(highlight)}` as MessageKey
    case 'troop_loss': {
      const cause =
        data.cause === 'slaughter' || data.cause === 'plague' ? data.cause : 'sacrifice'
      return data.troops === 1
        ? `chronicle.highlight.troop_loss.${cause}_one`
        : `chronicle.highlight.troop_loss.${cause}`
    }
    default:
      return `chronicle.highlight.${highlight.kind}`
  }
}

/** The sentence of a highlight, as the timeline and the chart tooltip word it. */
export function highlightText(
  t: ReturnType<typeof useLanguage>['t'],
  highlight: ChronicleHighlight,
  names: ChronicleNames,
): string {
  const nobles = highlightNobles(highlight, names)
  const troops = highlight.data?.troops
  return t(highlightKey(highlight, nobles.length), {
    nobles: nobles.join(', '),
    heir: nobles[0] ?? '?',
    target: nobles[1] ?? '?',
    houses: highlightHouses(highlight)
      .map((player) => names.house(player))
      .join(', '),
    territory: names.territory(highlight.territory),
    dignity: highlightDignity(t, highlight),
    cause: causeWord(t, highlight.data?.cause),
    office: officeWord(t, highlight.data?.election),
    winner: names.house(
      typeof highlight.data?.winner === 'string' ? highlight.data.winner : undefined,
    ),
    troops: typeof troops === 'number' ? troops : 0,
  })
}

/**
 * "Chronique" tab (charte-graphique.md § Fin de partie): the distinctions of
 * the chronicle on four boards, then the timeline of the highlights. Before the
 * end of the game the response holds no award and only the timeline shows.
 */
export function ChronicleHighlights({
  chronicle,
  players,
  names,
  onOpenReport,
}: {
  chronicle: Chronicle
  players: Player[]
  names: ChronicleNames
  onOpenReport?: (index: number) => void
}) {
  const { t } = useLanguage()
  const [kind, setKind] = useState<ChronicleHighlightKind | null>(null)
  const playerById = useMemo(() => playersById(players), [players])
  const boards = useMemo(() => boardAwards(chronicle.awards), [chronicle.awards])
  const kinds = useMemo(
    () =>
      HIGHLIGHT_KINDS.filter((candidate) =>
        chronicle.highlights.some((highlight) => highlight.kind === candidate),
      ),
    [chronicle.highlights],
  )
  const groups = useMemo(
    () =>
      groupHighlights(
        chronicle.highlights.filter(
          (highlight) => kind === null || highlight.kind === kind,
        ),
      ),
    [chronicle.highlights, kind],
  )
  const shieldsOf = useMemo(
    () =>
      new Map(
        chronicle.highlights.map((highlight) => [highlight, highlightShields(highlight)]),
      ),
    [chronicle.highlights],
  )

  return (
    <div className="mx-auto max-w-4xl space-y-6">
      {boards.length > 0 && (
        <section aria-label={t('chronicle.awardsTitle')} className="space-y-5">
          {boards.map((board) => {
            const BoardIcon = BOARD_ICONS[board.id]
            return (
              <div key={board.id} data-chronicle-board={board.id}>
                <h3 className="mb-2 flex items-center gap-2 border-b border-brass-700/40 pb-1 font-display text-base font-semibold text-ink-900">
                  <BoardIcon aria-hidden="true" className="size-5 text-brass-700" />
                  {t(`chronicle.board.${board.id}`)}
                </h3>
                <div className="grid gap-3 sm:grid-cols-2">
                  {board.awards.map((award) => (
                    <AwardCard
                      key={award.kind}
                      award={award}
                      chronicle={chronicle}
                      playerById={playerById}
                      names={names}
                      onOpenReport={onOpenReport}
                    />
                  ))}
                </div>
              </div>
            )
          })}
        </section>
      )}
      <section aria-label={t('chronicle.timeline')}>
        <h3 className="mb-2 border-b border-brass-700/40 pb-1 font-display text-base font-semibold text-ink-900">
          {t('chronicle.timeline')}
        </h3>
        {kinds.length > 0 && (
          <div
            role="group"
            aria-label={t('chronicle.filterLabel')}
            className="mb-3 flex flex-wrap gap-1.5"
          >
            {[null, ...kinds].map((candidate) => (
              <button
                key={candidate ?? 'all'}
                type="button"
                aria-pressed={kind === candidate}
                onClick={() => setKind(candidate)}
                className={`rounded-full border px-2.5 py-0.5 text-xs ${
                  kind === candidate
                    ? 'border-brass-700 bg-brass-300/50 font-semibold text-ink-900'
                    : 'border-line text-ink-700 hover:bg-paper-100'
                }`}
              >
                {candidate === null
                  ? t('chronicle.filterAll')
                  : t(`chronicle.kind.${candidate}`)}
              </button>
            ))}
          </div>
        )}
        {groups.length === 0 ? (
          <p className="font-display italic text-ink-500">{t('chronicle.noEvents')}</p>
        ) : (
          <ol className="space-y-4">
            {groups.map((group) => (
              <li key={group.key} data-chronicle-group={group.key}>
                <h4 className="label-caps text-ink-500">
                  {chronicleWhen(t, group.header)}
                </h4>
                <ul className="mt-1 space-y-1">
                  {group.highlights.map((highlight, index) => {
                    const Glyph = HIGHLIGHT_ICONS[highlight.kind]
                    return (
                      <li
                        key={`${highlight.turn}-${highlight.kind}-${index}`}
                        data-chronicle-highlight={highlight.kind}
                        className="flex items-center gap-2 rounded-md border border-line-soft bg-paper-50 px-2 py-1.5 text-sm"
                      >
                        <Glyph
                          aria-hidden={true}
                          className="size-5 shrink-0 text-ink-700"
                        />
                        <ShieldRow
                          group={shieldsOf.get(highlight) ?? shieldGroup([])}
                          playerById={playerById}
                          names={names}
                        />
                        <span className="min-w-0 flex-1">
                          {highlightText(t, highlight, names)}
                        </span>
                        {onOpenReport && (
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            aria-label={t('chronicle.rereadTurnFor', {
                              when: chronicleWhen(t, highlight.header),
                            })}
                            onClick={() => onOpenReport(highlight.turn)}
                          >
                            {t('chronicle.rereadTurn')}
                          </Button>
                        )}
                      </li>
                    )
                  })}
                </ul>
              </li>
            ))}
          </ol>
        )}
      </section>
    </div>
  )
}
