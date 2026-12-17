import { useState, type ComponentType } from 'react'
import {
  IconAxe,
  IconBuildingCastle,
  IconBuildingFortress,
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
  NEW_VILLAGE_REASONS,
  type CitationNames,
} from '@/lib/chronicle'
import type {
  Chronicle,
  ChronicleAward,
  ChronicleAwardKind,
  ChronicleHighlight,
  ChronicleHighlightKind,
  ChronicleLaureate,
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

function Laureate({
  award,
  players,
  names,
}: {
  award: ChronicleAward
  players: Player[]
  names: ChronicleNames
}) {
  const { laureate } = award
  const player = players.find((candidate) => candidate.id === laureate.player)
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

function AwardCard({
  award,
  chronicle,
  players,
  names,
  onOpenReport,
}: {
  award: ChronicleAward
  chronicle: Chronicle
  players: Player[]
  names: ChronicleNames
  onOpenReport?: (index: number) => void
}) {
  const { t } = useLanguage()
  const header = headerOfTurn(chronicle, award.turn)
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
            {t(`chronicle.award.${award.kind}.name`)}
          </h4>
        </div>
      </div>
      <div className="mt-3">
        <Laureate award={award} players={players} names={names} />
      </div>
      <p className="mt-2 font-display text-sm italic text-ink-700">
        {awardCitation(t, award, header, citationNames)}
      </p>
      {award.category === 'personage' && (award.runnersUp?.length ?? 0) > 0 && (
        <div className="mt-3 border-t border-line/60 pt-2">
          <p className="text-2xs font-semibold uppercase tracking-[0.15em] text-ink-500">
            {t('chronicle.alsoCited')}
          </p>
          <ul className="mt-1 space-y-1">
            {award.runnersUp?.map((runner, index) => {
              const house = players.find((p) => p.id === runner.laureate.player)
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

/** The calamity card behind a calamity highlight (plague, bad weather or famine). */
export function calamityKind(
  highlight: ChronicleHighlight,
): 'plague' | 'bad_weather' | 'famine' {
  const kind = highlight.data?.cardKind
  return kind === 'plague' || kind === 'famine' ? kind : 'bad_weather'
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
      return `chronicle.highlight.calamity.${calamityKind(highlight)}`
    case 'dignity':
      return data.revealed === true
        ? 'chronicle.highlight.dignity_revealed'
        : 'chronicle.highlight.dignity'
    case 'prosperity': {
      const reason = String(data.reason)
      return `chronicle.highlight.prosperity.${NEW_VILLAGE_REASONS.includes(reason) ? 'founded' : reason.replace('prosperity_', '')}` as MessageKey
    }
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
  const boards = boardAwards(chronicle.awards)
  const kinds = HIGHLIGHT_KINDS.filter((candidate) =>
    chronicle.highlights.some((highlight) => highlight.kind === candidate),
  )
  const groups = groupHighlights(
    chronicle.highlights.filter((highlight) => kind === null || highlight.kind === kind),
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
                      players={players}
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
