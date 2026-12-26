import { useId, useMemo, type ReactNode } from 'react'
import { IconBook, IconSnowflake } from '@tabler/icons-react'
import { ownerName } from '@/lib/game-progress'

import { Button } from '@/components/ui/button'
import { OrderLauncher } from '@/components/OrderDialog'
import { OrderEditor, type OrderEditorTone } from '@/components/OrderEditor'
import {
  buildCodeIndex,
  chainSuggester,
  sheetSuggester,
  SPECIAL_SLOTS,
  WINTER_SLOTS,
  type CodeSuggester,
  type CodeSuggestion,
} from '@/lib/order-suggestions'
import {
  AppeasementOrders,
  SpecialCardOrders,
  assassinationLauncher,
  justiceLauncher,
  TitleOrdersSection,
} from '@/components/TitleOrders'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import type { RulesSection } from '@/components/RulesPanel'
import { SectionHeading } from '@/components/SectionHeading'
import { RegionRef, useMapLinks } from '@/components/MapLinks'
import { richTranslate } from '@/lib/rich-text'
import {
  CALAMITY_KINDS,
  formatCardLabel,
  formatCardName,
  nobleCardName,
  shortCode,
} from '@/lib/card-hand'
import { isSettlement } from '@/lib/supply'
import { DeckContents, type DeckCard } from '@/components/DeckContents'
import { HandFan, type FanCard } from '@/components/HandFan'
import { nobleCardFace, specialCardFace } from '@/components/CardFaces'
import { SEASON_LABEL_KEYS } from '@/lib/season'
import {
  mapPreviewErrors,
  mapPreviewWarnings,
  type DraftError,
  type DraftErrors,
  type DraftWarnings,
} from '@/lib/draft-errors'
import type { OrdersBody, OrdersDrafts } from '@/lib/orders-body'
import { TroopCapCard } from '@/components/TroopCapCard'
import { NobleCount } from '@/components/NobleCount'
import { nobleFigure } from '@/lib/noble-figure'
import { troopCardOf, troopFigure } from '@/lib/troop-cap'
import { WinterBalance } from '@/components/WinterBalance'
import { WinterLineDetails } from '@/components/WinterLineDetails'
import { appendDraftLine, draftLines } from '@/lib/winter-draft'
import {
  draftGiftCount,
  giftBlocker,
  giftTargets,
  handOverflow,
  parseGiftLine,
} from '@/lib/gift'
import { houseNameOf } from '@/lib/player-label'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey, Translate } from '@/i18n/messages'
import { DEFAULT_HAND_LIMIT } from '@/types'
import type {
  CardKind,
  OrdersStatus,
  Dignity,
  Noble,
  NobleCard,
  OrdersPreview,
  PlayerId,
  Region,
  Territory,
  StateData,
  VoiceSource,
} from '@/types'

interface OrdersPanelProps {
  state: StateData
  player: PlayerId
  chainDrafts: Record<string, string>
  winterDraft: string
  /** Server dry run of the drafts; null until the first preview arrives. */
  preview?: OrdersPreview | null
  /** Body the drafts send now, and the body `preview` answered. */
  ordersBody?: OrdersBody | null
  previewedBody?: OrdersBody | null
  /** Regions of the map (seed villages), for the orders that name one. */
  regions?: Region[]
  /** Map territories, for the commune names of the Tax card targets. */
  mapTerritories?: Territory[]
  specialDraft: string
  /** The winter sheet the server holds, and its status (sketch or seal); unset in hotseat. */
  savedWinter?: string
  sheetStatus?: OrdersStatus
  draftDiffers?: {
    chains?: Record<string, boolean>
    winter?: boolean
    special?: boolean
  }
  onChainChange: (noble: string, text: string) => void
  onWinterChange: (text: string) => void
  onSpecialChange: (text: string) => void
  onOpenRules: (section: RulesSection) => void
  onRestoreFromServer?: (target?: string) => void
}

// Dignities a married lady cannot receive (the others suit a married lady).
const MARRIAGE_EXCLUDED_DIGNITIES: Dignity[] = ['d_arc', 'abbess', 'herbalist', 'd_eon']

// A lady dignity needs a lady; the bastard is open to any noble.
// Dignities only their owner knows (the others see a lady without them).
const HIDDEN_DIGNITIES: Dignity[] = [
  'd_eon',
  'correspondent',
  'spy',
  'poisoner',
  'witch',
  'enchantress',
]

function isHiddenDignity(dignity: Dignity): boolean {
  return HIDDEN_DIGNITIES.includes(dignity)
}

function canReceiveDignity(noble: Noble, dignity: Dignity): boolean {
  const held = noble.dignities ?? []
  if (held.includes(dignity)) return false
  if (dignity === 'bastard') return true
  // A lady carries at most one visible and one hidden dignity of the ladies.
  if (
    held.some(
      (other) =>
        other !== 'bastard' &&
        other !== 'cardinal' &&
        isHiddenDignity(other) === isHiddenDignity(dignity),
    )
  ) {
    return false
  }
  if (noble.sex !== 'female') return false
  return !noble.spouse || !MARRIAGE_EXCLUDED_DIGNITIES.includes(dignity)
}

// The cardinal card goes on one of the player's own bishops, not yet cardinal
// (it is no lady dignity: any sex is fine).
// A bishop already promised the title by a draft line (`N C XXX` purchase or
// another `D N XXX CAR`) is left out: the engine rejects it as already cardinal.
function canReceiveCardinalCard(
  state: StateData,
  noble: Noble,
  player: PlayerId,
  winterDraft: string,
): boolean {
  if (
    noble.owner !== player ||
    !(state.bishoprics ?? []).some((bishopric) => bishopric.bishop === noble.code) ||
    (state.cardinals ?? []).includes(noble.code)
  ) {
    return false
  }
  return !draftLines(winterDraft).some((line) => {
    const fields = line.split(/\s+/)
    return (
      (fields[0] === 'N' && fields[1] === 'C' && fields[2] === noble.code) ||
      (fields[0] === 'D' &&
        fields[1] === 'N' &&
        fields[2] === noble.code &&
        fields[3] === 'CAR')
    )
  })
}

function ownedNobles(state: StateData, player: PlayerId): Noble[] {
  return state.nobles.filter((noble) => noble.owner === player)
}

function hasEmittingNobleOf(state: StateData, player: PlayerId): boolean {
  return ownedNobles(state, player).some((noble) => noble.status !== 'dungeon')
}

// Nobles of other players married to one of the player's living nobles: the
// possible targets of a claim.
function claimTargets(state: StateData, player: PlayerId): Noble[] {
  const byCode = new Map(state.nobles.map((noble) => [noble.code, noble]))
  const targets = new Map<string, Noble>()
  for (const marriage of state.marriages ?? []) {
    const spouseA = byCode.get(marriage.nobleA)
    const spouseB = byCode.get(marriage.nobleB)
    if (!spouseA || !spouseB) continue
    for (const [mine, other] of [
      [spouseA, spouseB],
      [spouseB, spouseA],
    ]) {
      if (mine.owner === player && other.owner !== player) targets.set(other.code, other)
    }
  }
  return [...targets.values()]
}

/**
 * The heirs that can claim each target: the player's nobles that are not
 * bastards, hold no claim yet and were placed while the target was married to
 * one of the player's nobles. The targets are those of `claimTargets`.
 */
function claimHeirsByTarget(state: StateData, player: PlayerId): Map<string, Noble[]> {
  const byCode = new Map(state.nobles.map((noble) => [noble.code, noble]))
  const claiming = new Set(
    (state.claims ?? []).filter((claim) => !claim.ended).map((claim) => claim.heir),
  )
  const candidates = state.nobles.filter(
    (noble) =>
      noble.owner === player &&
      !(noble.dignities ?? []).includes('bastard') &&
      !claiming.has(noble.code),
  )
  const heirs = new Map<string, Noble[]>()
  for (const target of claimTargets(state, player)) {
    const marriages = (state.marriages ?? []).filter((marriage) => {
      const spouse =
        marriage.nobleA === target.code
          ? marriage.nobleB
          : marriage.nobleB === target.code
            ? marriage.nobleA
            : undefined
      return spouse !== undefined && byCode.get(spouse)?.owner === player
    })
    heirs.set(
      target.code,
      candidates.filter((heir) =>
        marriages.some((marriage) => marriage.turn <= (heir.placedTurn ?? 0)),
      ),
    )
  }
  return heirs
}

export { appendDraftLine }

function chainPlaceholder(): string {
  return 'XXX A YYY'
}

function RulesButton({
  section,
  onOpenRules,
}: {
  section: RulesSection
  onOpenRules: (section: RulesSection) => void
}) {
  const { t } = useLanguage()

  return (
    <Button
      type="button"
      variant="outline"
      className="w-full border-line bg-paper-50 text-ink-700 hover:bg-paper-100 hover:text-ink-900"
      onClick={() => onOpenRules(section)}
    >
      <IconBook aria-hidden="true" className="size-4" />
      {t('orders.rulesShortcut')}
    </Button>
  )
}

function OrderError({ error }: { error: string | null }) {
  if (!error) return null

  return (
    <p
      role="alert"
      className="rounded-md border border-vermilion-700/30 bg-vermilion-100 px-3 py-2 text-xs text-vermilion-700"
    >
      {error}
    </p>
  )
}

export function PreviewErrors({
  errors,
  label,
  id,
}: {
  errors: DraftError[]
  label: string
  id?: string
}) {
  const { t } = useLanguage()
  if (errors.length === 0) return null

  return (
    <ul
      id={id}
      role="alert"
      aria-label={label}
      className="max-h-32 list-disc space-y-1 overflow-y-auto rounded-md border border-vermilion-700/30 bg-vermilion-100 px-3 py-2 pl-7 text-xs text-vermilion-700"
    >
      {errors.map((error, index) => (
        <li key={`${error.line ?? 0}-${index}`}>
          {error.line
            ? t('error.line', { line: error.line, message: error.message })
            : error.message}
        </li>
      ))}
    </ul>
  )
}

/**
 * Non-blocking notices of a draft: the orders are accepted, but may not run as
 * written (`warning`), will be rejected by the engine (`error`), or only call
 * for attention (`note`). The reason of a winter line is worded here.
 */
export function PreviewWarnings({
  warnings,
  label,
}: {
  warnings: DraftError[]
  label: string
}) {
  const { t } = useLanguage()
  if (warnings.length === 0) return null

  return (
    <ul
      role="status"
      aria-label={label}
      className="max-h-32 list-disc space-y-1 overflow-y-auto rounded-md border border-warning-700/40 bg-warning-100 px-3 py-2 pl-7 text-xs text-warning-700"
    >
      {warnings.map((warning, index) => {
        const message = warning.reason
          ? t(`reports.reason.${warning.reason}` as MessageKey)
          : warning.message
        return (
          <li
            key={`${warning.line ?? 0}-${index}`}
            className={
              warning.level === 'error'
                ? 'font-semibold'
                : warning.level === 'note'
                  ? 'italic text-ink-500'
                  : undefined
            }
          >
            {warning.line ? t('error.line', { line: warning.line, message }) : message}
          </li>
        )
      })}
    </ul>
  )
}

/**
 * Frames and selects on the map each territory code the player finishes
 * typing or chooses (charte-graphique.md § Saisie des ordres). A chosen code
 * tells its kind; a typed one that also names a noble may mean the noble and
 * is left alone.
 */
function useFollowOnMap():
  ((code: string, kind?: CodeSuggestion['kind']) => void) | undefined {
  const links = useMapLinks()
  return useMemo(
    () =>
      links
        ? (code: string, kind?: CodeSuggestion['kind']) => {
            const territory = kind
              ? kind === 'territory'
              : links.hasTerritory(code) && !links.nobleName(code)
            if (territory) links.follow(code)
          }
        : undefined,
    [links],
  )
}

/** An orders editor with the errors of its draft, underlined on their line and explained under it. */
function EditorZone({
  value,
  onChange,
  errors,
  errorsLabel,
  tone,
  disabled,
  placeholder,
  ariaLabel,
  className,
  suggest,
  footer,
}: {
  footer?: ReactNode
  value: string
  onChange: (value: string) => void
  errors: DraftError[]
  errorsLabel: string
  tone?: OrderEditorTone
  disabled?: boolean
  placeholder: string
  ariaLabel: string
  className?: string
  suggest?: CodeSuggester
}) {
  const errorsId = useId()
  const follow = useFollowOnMap()
  const errorLines = errors.flatMap((error) => (error.line ? [error.line] : []))
  return (
    <div className="space-y-1.5">
      <OrderEditor
        value={value}
        onChange={onChange}
        errorLines={errorLines}
        errorsId={errorsId}
        invalid={errors.length > 0}
        tone={tone}
        disabled={disabled}
        placeholder={placeholder}
        aria-label={ariaLabel}
        className={className}
        lineNumbers
        suggest={suggest}
        onCodeTyped={follow}
        footer={footer}
      />
      <PreviewErrors id={errorsId} errors={errors} label={errorsLabel} />
    </div>
  )
}

function CalamityWarnings({ state }: { state: StateData }) {
  const { t } = useLanguage()
  const announcements = state.announcements ?? []
  if (announcements.length === 0) return null

  return (
    // A forecast is not an error: warning tones, not the vermilion of alerts.
    <div
      role="status"
      data-calamity-forecast
      className="space-y-1 rounded-md border border-warning-700/40 bg-warning-100 px-3 py-2 text-xs text-warning-700"
    >
      <p className="font-semibold">{t('orders.calamityWarningTitle')}</p>
      <ul className="list-disc space-y-0.5 pl-4">
        {announcements.map((announcement, index) => (
          <li
            key={`${announcement.year}-${announcement.season}-${announcement.kind}-${index}`}
          >
            {richTranslate(
              t,
              announcement.ritual
                ? 'orders.calamityWarningItemOmens'
                : 'orders.calamityWarningItem',
              {
                card: formatCardLabel(announcement.kind, t),
                season: t(SEASON_LABEL_KEYS[announcement.season]),
                region: <RegionRef id={announcement.region} />,
              },
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}

/** The special-card sheet: appeasement orders and the typed card orders. */
function DeckOrdersSection({
  state,
  player,
  specialDraft,
  errors,
  warnings,
  suggest,
  onSpecialChange,
  onOpenRules,
  differs,
  onRestore,
}: {
  state: StateData
  player: PlayerId
  onOpenRules?: (section: RulesSection) => void
  specialDraft: string
  errors: DraftError[]
  warnings: DraftError[]
  suggest?: CodeSuggester
  onSpecialChange: (text: string) => void
  /** The draft differs from the submitted one, and how to get it back. */
  differs?: boolean
  onRestore?: () => void
}) {
  const { t } = useLanguage()
  const houseNobles = nobleFigure(state.players.find((house) => house.id === player))
  return (
    <section className="space-y-2 rounded-lg border border-line bg-paper-100 p-3">
      <SectionHeading
        title={t('orders.deckTitle')}
        topic={t('orders.deckTitle')}
        summary={t('orders.deckSummary')}
        help={t('orders.deckDescription')}
        rulesSection="action-orders"
        onOpenRules={onOpenRules}
        titleClassName="font-display text-base font-semibold text-ink-700"
      />
      <AppeasementOrders
        state={state}
        player={player}
        draft={specialDraft}
        onChange={onSpecialChange}
      />
      {differs && <DraftDiffersNote t={t} onRestore={onRestore} />}
      <EditorZone
        value={specialDraft}
        onChange={onSpecialChange}
        errors={errors}
        suggest={suggest}
        errorsLabel={t('orders.specialErrorsAria')}
        className="min-h-20"
        placeholder={t('orders.deckPlaceholder')}
        ariaLabel={t('orders.deckAria')}
      />
      <PreviewWarnings warnings={warnings} label={t('orders.specialWarningsAria')} />
      {houseNobles && (
        <p className="text-xs font-semibold text-ink-700" title={t('orders.nobleCountHelp')}>
          <NobleCount figure={houseNobles} />
        </p>
      )}
    </section>
  )
}

/** Number of `D C CODE` lines of the draft discarding this card. */
function draftDiscardCount(lines: string[], code: string): number {
  const discard = new RegExp(`^D\\s+C\\s+${code}(\\s|$)`)
  return lines.filter((line) => discard.test(line)).length
}

/** True when the draft already carries a `T N` draw order. */
export function draftHasNobleDraw(draft: string): boolean {
  return draftLines(draft).some((line) => /^T\s+N$/.test(line))
}

/** Counts the `D C CCC` lines of the draft: each frees a hand slot. */
function draftNobleDiscardCount(draft: string): number {
  return draftLines(draft).filter((line) => /^D\s+C\s+[A-Z]{2,3}$/.test(line)).length
}

/**
 * Hand places the draft frees before the draw: the noble-hand cards it
 * discards or plays, the special cards it plays and the claim cards it plays.
 */
function draftFreedNobleSlots(
  rawDraft: string,
  hand: NobleCard[],
  specialCount: number,
): number {
  // A gift leaves the hand after the draws of the turn: it frees no place for them.
  const lines = draftLines(rawDraft).filter((line) => !parseGiftLine(line))
  const claimCards = hand.filter((card) => card.kind === 'claim').length
  const copies = new Map<string, number>()
  for (const card of hand) {
    if (card.kind !== 'claim') copies.set(card.code, (copies.get(card.code) ?? 0) + 1)
  }
  let others = 0
  for (const [code, count] of copies) {
    others += Math.min(linesMentionCount(lines, code), count)
  }
  const handCodes = new Set(hand.map((card) => card.code))
  // Discards of cards that are not noble cards (special cards) free a place too.
  const otherDiscards = lines.filter((line) => {
    const match = /^D\s+C\s+([A-Z]{2,3})$/.exec(line)
    return match !== null && !handCodes.has(match[1])
  }).length
  // A special card played (`P BO …`) leaves the hand before the draw as well;
  // an appeasement (`P AG`, `P AP`) plays no card.
  const plays = Math.min(
    lines.filter((line) => /^P\s+(?!(AG|AP|FQ|PQ)\b)/i.test(line)).length,
    specialCount,
  )
  return others + otherDiscards + plays + Math.min(claimLineCount(lines), claimCards)
}

/** Counts the `C N HHH CCC` lines of the draft: each consumes a claim card. */
function draftClaimCount(draft: string): number {
  return claimLineCount(draftLines(draft))
}

function claimLineCount(lines: string[]): number {
  return lines.filter((line) => /^C\s+N\s+/.test(line)).length
}

/**
 * Number of draft lines that spend a card of this code. Several cards of the
 * hand can share a code (two bastards): each line spends one copy.
 */
function draftMentionCount(draft: string, code: string): number {
  return linesMentionCount(draftLines(draft), code)
}

function linesMentionCount(lines: string[], code: string): number {
  const upper = code.toUpperCase()
  return lines.filter((line) => {
    const fields = line.split(/\s+/)
    return (
      (fields[0] === 'R' &&
        fields[1] === 'N' &&
        (fields[2] === upper || fields[4] === upper)) ||
      (fields[0] === 'D' && fields[1] === 'N' && fields[3] === upper) ||
      (fields[0] === 'D' && fields[1] === 'C' && fields[2] === upper) ||
      parseGiftLine(line)?.code === upper
    )
  }).length
}

/** The houses a card can be given to, as options of the Give control. */
type GiftHouses = Array<{ value: string; label: string }>

/**
 * The Give control of a card of the hand (`G KIND Pn`): a house to pick, among
 * the others. A gift costs an embassy token and a house sends one a turn, so
 * the button says why it is off when the house has no token or has ordered a gift.
 */
function GiftLauncher({
  state,
  player,
  code,
  cardName,
  draft,
  giftCount,
  houses,
  onChange,
}: {
  state: StateData
  player: PlayerId
  /** The code `G` names: a bonus card code, or the `CCC` code of a noble-deck card. */
  code: string
  cardName: string
  draft: string
  /** Gift lines already in the draft. */
  giftCount: number
  /** The houses a card can be given to, as options. */
  houses: GiftHouses
  onChange: (text: string) => void
}) {
  const { t } = useLanguage()
  const blocker = giftBlocker(state, player, giftCount)
  const houseName = (id: string) => houseNameOf(state.players, id)
  return (
    <>
      <OrderLauncher
        label={t('orders.give')}
        title={t('orders.giveTitle', { card: cardName })}
        tooltip={blocker ? t(blocker) : t('orders.giftHint')}
        disabled={blocker !== undefined}
        fields={[{ key: 'house', label: t('orders.field.house'), options: houses }]}
        buildOrder={(values) =>
          values.house
            ? {
                line: `G ${code} ${values.house}`,
                comment: t('orders.comment.gift', {
                  card: cardName,
                  house: houseName(values.house),
                }),
              }
            : null
        }
        onConfirm={(line) => onChange(appendDraftLine(draft, line))}
      />
      {blocker === 'orders.giftNoToken' && (
        <span data-gift-blocker className="text-xs italic text-warning-700">
          {t(blocker)}
        </span>
      )}
    </>
  )
}

/** Play and discard controls of a noble, claim or dignity card of the hand. */
function NobleCardActions({
  card,
  player,
  state,
  regions,
  winterDraft,
  onWinterChange,
  giftCount,
  giftHouses,
  cardsOnly = false,
}: {
  card: NobleCard
  player: PlayerId
  state: StateData
  regions: Region[]
  winterDraft: string
  onWinterChange: (text: string) => void
  giftCount: number
  giftHouses: GiftHouses
  /** Action seasons: the cards are played and discarded with the special orders. */
  cardsOnly?: boolean
}) {
  const { t } = useLanguage()
  const isClaim = card.kind === 'claim'
  const claimCardCount = (state.nobleHand ?? []).filter((c) => c.kind === 'claim').length
  const used = isClaim
    ? draftClaimCount(winterDraft) >= claimCardCount
    : draftMentionCount(winterDraft, card.code) >=
      (state.nobleHand ?? []).filter((c) => c.code === card.code).length
  const isDignity = card.kind === 'dignity'
  // The Éon card is played with the lady card it hides (`R N CCC XXX EON`),
  // never on its own.
  const isEon = card.dignity === 'd_eon'
  const eonCard =
    card.kind === 'noble' && card.sex === 'female'
      ? (state.nobleHand ?? []).find((other) => other.dignity === 'd_eon')
      : undefined
  const needsRegion = card.dignity === 'abbess'
  // A visible dignity can be played on any eligible noble, an opponent's
  // included (own nobles first); a claim needs one of the player's own nobles as heir.
  const houseName = (id: string) => houseNameOf(state.players, id)
  const nobleOptions = [...state.nobles]
    .filter((noble) => {
      if (isClaim) return false
      const dignity = card.dignity ?? 'bastard'
      if (dignity === 'cardinal')
        return canReceiveCardinalCard(state, noble, player, winterDraft)
      // A hidden dignity goes on one of your own ladies only, so the
      // order cannot be used to probe other players' hidden dignities.
      return (
        canReceiveDignity(noble, dignity) &&
        (noble.owner === player || !isHiddenDignity(dignity))
      )
    })
    .sort((a, b) => Number(b.owner === player) - Number(a.owner === player))
    .map((noble) => ({
      value: noble.code,
      label: `${noble.name} (${noble.code})${noble.owner === player ? '' : ` · ${houseName(noble.owner)}`}`,
    }))
  // A claim is written target first: the heirs offered are those placed while
  // the chosen target was married to one of the player's nobles.
  const heirsByTarget = isClaim ? claimHeirsByTarget(state, player) : null
  const heirsFor = (target?: string) =>
    (heirsByTarget?.get(target ?? '') ?? []).map((noble) => ({
      value: noble.code,
      label: `${noble.name} (${noble.code})`,
    }))
  const claimOptions = isClaim
    ? claimTargets(state, player)
        .filter((noble) => (heirsByTarget?.get(noble.code)?.length ?? 0) > 0)
        .map((noble) => ({
          value: noble.code,
          label: `${noble.name} (${noble.code})`,
        }))
    : []
  const territoryOptions = state.territories
    .filter(
      (territory) =>
        territory.owner === player &&
        territory.army?.owner === player &&
        isSettlement(territory),
    )
    .map((territory) => ({ value: territory.id, label: territory.id, territory: true }))
  const regionOptions = regions.map((region) => ({
    value: region.seed,
    label: region.name ? `${region.name} (${region.seed})` : region.seed,
  }))
  const label = isClaim
    ? t('orders.nobleHandClaim', { code: card.code })
    : isDignity
      ? t('orders.nobleHandDignity', {
          dignity: t(`dignity.${card.dignity ?? 'bastard'}` as MessageKey),
          code: card.code,
        })
      : t('orders.nobleHandNoble', {
          name: card.name ?? card.code,
          code: card.code,
          sex: t(
            card.sex === 'female' ? 'orders.nobleHandFemale' : 'orders.nobleHandMale',
          ),
        })
  const nobleName = (code: string) =>
    state.nobles.find((noble) => noble.code === code)?.name ?? code
  const fields = isClaim
    ? [
        { key: 'target', label: t('orders.field.claimed'), options: claimOptions },
        {
          key: 'heir',
          label: t('orders.field.heir'),
          options: (values: Record<string, string>) => heirsFor(values.target),
        },
      ]
    : isDignity
      ? [
          { key: 'noble', label: t('orders.field.noble'), options: nobleOptions },
          ...(needsRegion
            ? [
                regionOptions.length > 0
                  ? {
                      key: 'region',
                      label: t('orders.field.region'),
                      options: regionOptions,
                    }
                  : {
                      key: 'region',
                      label: t('orders.field.region'),
                      placeholder: t('orders.abbeyRegionPlaceholder'),
                      maxLength: 3,
                    },
              ]
            : []),
        ]
      : [
          {
            key: 'territory',
            label: t('orders.field.territory'),
            options: territoryOptions,
          },
        ]
  const missingOptions = fields.some((field) => field.options?.length === 0)
  const buildOrder = (values: Record<string, string>, withEon = false) => {
    if (isClaim) {
      if (!values.heir || !values.target) return null
      return {
        line: `C N ${values.heir} ${values.target}`,
        comment: t('orders.comment.claim', {
          name: nobleName(values.target),
          heir: nobleName(values.heir),
        }),
      }
    }
    if (isDignity) {
      if (!values.noble) return null
      if (needsRegion && values.region.trim().length !== 3) return null
      return {
        line: `D N ${values.noble} ${card.code}${needsRegion ? ` ${values.region.toUpperCase()}` : ''}`,
        comment: t('orders.comment.dignity', {
          dignity: t(`dignity.${card.dignity ?? 'bastard'}` as MessageKey),
          name: nobleName(values.noble),
        }),
      }
    }
    if (!values.territory) return null
    return {
      line: `R N ${card.code} ${values.territory}${withEon ? ` ${eonCard?.code}` : ''}`,
      comment: t(withEon ? 'orders.comment.recruitEon' : 'orders.comment.recruit', {
        name: card.name ?? card.code,
        territory: values.territory,
      }),
    }
  }
  return (
    <>
      {isEon ? null : missingOptions ? (
        <span className="text-xs italic text-ink-500">{t('hand.noTarget')}</span>
      ) : (
        <OrderLauncher
          label={t('hand.play')}
          title={label}
          disabled={used}
          fields={fields}
          buildOrder={buildOrder}
          onConfirm={(line) => onWinterChange(appendDraftLine(winterDraft, line))}
        />
      )}
      {eonCard && !missingOptions && (
        <OrderLauncher
          label={t('hand.playWithEon')}
          title={t('hand.playWithEonTitle', { name: card.name ?? card.code })}
          disabled={used || draftMentionCount(winterDraft, eonCard.code) > 0}
          fields={fields}
          buildOrder={(values) => buildOrder(values, true)}
          onConfirm={(line) => onWinterChange(appendDraftLine(winterDraft, line))}
        />
      )}
      {cardsOnly && (
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={used}
          title={t('orders.nobleHandDiscardAria', { code: card.code })}
          onClick={() =>
            onWinterChange(
              appendDraftLine(
                winterDraft,
                `D C ${card.code} # ${t('orders.comment.discard', { name: card.name ?? card.code })}`,
              ),
            )
          }
        >
          {t('hand.discard')}
        </Button>
      )}
      {cardsOnly && (
        <GiftLauncher
          state={state}
          player={player}
          code={card.code}
          cardName={card.name ?? card.code}
          draft={winterDraft}
          giftCount={giftCount}
          houses={giftHouses}
          onChange={onWinterChange}
        />
      )}
    </>
  )
}

/**
 * Controls of a special card of the hand: in an action season, the card's own
 * play orders and its discard (`D C KIND`); in winter, only the cards played
 * on the winter sheet.
 */
function SpecialCardActions({
  state,
  player,
  kind,
  copies,
  winterDraft,
  onWinterChange,
  giftCount,
  giftHouses,
  cardsOnly,
  regions,
  mapTerritories,
  specialDraft,
  onSpecialChange,
}: {
  state: StateData
  player: PlayerId
  kind: CardKind
  copies: number
  winterDraft: string
  onWinterChange: (text: string) => void
  giftCount: number
  giftHouses: GiftHouses
  cardsOnly: boolean
  regions: Region[]
  mapTerritories?: Territory[]
  specialDraft?: string
  onSpecialChange?: (text: string) => void
}) {
  const { t } = useLanguage()
  if (cardsOnly) {
    if (specialDraft === undefined || !onSpecialChange) return null
    const card = formatCardLabel(kind, t)
    const code = shortCode(kind)
    const discarded = draftDiscardCount(draftLines(specialDraft), code)
    const cardLabel = copies > 1 ? `${card} ×${copies}` : card
    return (
      <>
        <SpecialCardOrders
          only={kind}
          state={state}
          player={player}
          mapTerritories={mapTerritories}
          regions={regions}
          draft={specialDraft}
          onChange={onSpecialChange}
        />
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={discarded >= copies}
          title={t('orders.discardSpecialCard', { card: cardLabel })}
          onClick={() =>
            onSpecialChange(
              appendDraftLine(
                specialDraft,
                `D C ${code} # ${t('orders.comment.discardSpecial', { card })}`,
              ),
            )
          }
        >
          {t('hand.discard')}
        </Button>
        <GiftLauncher
          state={state}
          player={player}
          code={code}
          cardName={card}
          draft={specialDraft}
          giftCount={giftCount}
          houses={giftHouses}
          onChange={onSpecialChange}
        />
      </>
    )
  }
  // Only the Assassination and Justice cards are played in winter, from the
  // winter sheet: the label is the button that plays them. Nothing is
  // discarded or drawn in winter.
  const launcherProps = {
    state,
    t,
    lines: draftLines(winterDraft),
    copies,
    add: (line: string) => onWinterChange(appendDraftLine(winterDraft, line)),
    label: t('hand.play'),
  }
  if (kind === 'assassination') return assassinationLauncher({ ...launcherProps, player })
  if (kind === 'justice') return justiceLauncher(launcherProps)
  return null
}

/**
 * The hand of cards (charte-graphique.md § Poste de commandement): special,
 * noble, claim and dignity cards as a fan; a picked card shows its play and
 * discard controls. Winter adds the noble draw; the deck and the hand limit
 * are written under the fan.
 */
function HandSection({
  state,
  player,
  regions,
  mapTerritories,
  winterDraft,
  onWinterChange,
  specialDraft,
  onSpecialChange,
  cardsOnly = false,
  onOpenRules,
}: {
  state: StateData
  player: PlayerId
  regions: Region[]
  mapTerritories?: Territory[]
  winterDraft: string
  onWinterChange: (text: string) => void
  /** Action seasons: the special-card sheet, where special cards are played. */
  specialDraft?: string
  onSpecialChange?: (text: string) => void
  /** Action seasons: play, draw and discard with the special orders. */
  cardsOnly?: boolean
  onOpenRules?: (section: RulesSection) => void
}) {
  const { t } = useLanguage()
  const hand = state.nobleHand ?? []
  const deckSize = state.nobleDeckSize ?? 0
  const specialDeckSize = state.specialDeckSize ?? 0
  // Outside winter the card orders of the noble deck, the draw and the
  // discards are typed with the special orders; in winter the card orders share
  // the winter sheet and nothing is drawn nor discarded.
  const cardDraft = cardsOnly ? (specialDraft ?? '') : winterDraft
  const onCardDraftChange = cardsOnly
    ? (onSpecialChange ?? onWinterChange)
    : onWinterChange
  const drawn = draftHasNobleDraw(cardDraft)
  const handLimit = state.handLimit ?? DEFAULT_HAND_LIMIT
  const specialHand = state.specialHand ?? []
  const specialKinds = [...new Set(specialHand)]
  const specialCount = specialHand.length
  // The draw is applied after the other card orders of the draft: the noble
  // cards discarded or played free their places.
  const handFull =
    specialCount + hand.length - draftFreedNobleSlots(cardDraft, hand, specialCount) >=
    handLimit
  const drawDisabled = drawn || deckSize === 0 || handFull
  // A gift can leave the hand above its limit; in an action season the cards
  // still above it at the resolution, after the discards the draft orders, go at
  // random. Winter has no purge nor discard: the excess waits for spring.
  const overflow = handOverflow(
    specialCount + hand.length,
    handLimit,
    draftNobleDiscardCount(cardDraft),
  )
  const lines = draftLines(cardDraft)
  const giftCount = draftGiftCount(cardDraft)
  const giftHouses = useMemo(
    () =>
      giftTargets(state.players, player).map((house) => ({
        value: house.id,
        label: `${house.id} · ${houseNameOf(state.players, house.id)}`,
      })),
    [state.players, player],
  )
  // The deck contents never change with a draft keystroke: build them once per
  // state and language, not on every render.
  const specialDeckCards = useMemo<DeckCard[]>(
    () =>
      (state.specialDeckCards ?? []).map(({ kind, count }) => ({
        key: `deck:special:${kind}`,
        ...specialCardFace(kind, t),
        copies: count,
      })),
    [state.specialDeckCards, t],
  )
  const nobleDeckCards = useMemo<DeckCard[]>(
    () =>
      (state.nobleDeckCards ?? []).map((entry) => ({
        key: `deck:noble:${entry.kind}:${entry.code}`,
        ...nobleCardFace({ ...entry, id: entry.code }, t),
        copies: entry.count,
      })),
    [state.nobleDeckCards, t],
  )

  const seenCopies = new Map<string, number>()
  const cards: FanCard[] = [
    ...specialKinds.map((kind): FanCard => {
      const copies = specialHand.filter((card) => card === kind).length
      const code = shortCode(kind)
      const discarded = draftDiscardCount(lines, code)
      return {
        key: `special:${kind}`,
        ...specialCardFace(kind, t),
        copies,
        discarded: discarded > 0 && discarded >= copies,
        actions: (
          <SpecialCardActions
            state={state}
            player={player}
            kind={kind}
            copies={copies}
            winterDraft={winterDraft}
            onWinterChange={onWinterChange}
            giftCount={giftCount}
            giftHouses={giftHouses}
            cardsOnly={cardsOnly}
            regions={regions}
            mapTerritories={mapTerritories}
            specialDraft={specialDraft}
            onSpecialChange={onSpecialChange}
          />
        ),
      }
    }),
    ...hand.map((card): FanCard => {
      // Copies of a same code are discarded in hand order.
      const rank = seenCopies.get(card.code) ?? 0
      seenCopies.set(card.code, rank + 1)
      return {
        key: `noble:${card.id}`,
        ...nobleCardFace(card, t),
        discarded: draftDiscardCount(lines, card.code) > rank,
        actions: (
          <NobleCardActions
            card={card}
            player={player}
            state={state}
            regions={regions}
            winterDraft={cardDraft}
            onWinterChange={onCardDraftChange}
            giftCount={giftCount}
            giftHouses={giftHouses}
            cardsOnly={cardsOnly}
          />
        ),
      }
    }),
  ]

  return (
    <section className="space-y-2 rounded-lg border border-line bg-paper-100 p-3">
      <SectionHeading
        title={t('orders.handTitle')}
        topic={t('orders.handTitle')}
        summary={t(
          cardsOnly ? 'orders.nobleCardsActionDescription' : 'orders.nobleDeckSummary',
        )}
        help={t('orders.nobleDeckDescription')}
        rulesSection={cardsOnly ? 'action-orders' : 'winter-orders'}
        onOpenRules={onOpenRules}
        titleClassName="font-display text-base font-semibold text-ink-700"
      />
      <CalamityWarnings state={state} />
      {(state.calamityForecast ?? []).length > 0 && (
        <p className="text-xs font-medium text-warning-700">
          {t('orders.calamityForecast', {
            kinds: (state.calamityForecast ?? [])
              .map((kind) => t(`card.${kind}` as MessageKey))
              .join(', '),
          })}
        </p>
      )}
      <HandFan
        cards={cards}
        onOpenRules={onOpenRules}
        label={t('orders.hand')}
        footer={
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink-500">
            <span data-hand-counter className="flex flex-wrap items-center gap-x-1.5">
              <DeckContents
                counter={t('deck.nobles', { count: deckSize })}
                title={t('deck.nobleTitle')}
                cards={nobleDeckCards}
                onOpenRules={onOpenRules}
              />
              <span aria-hidden="true">·</span>
              <DeckContents
                counter={t('deck.events', { count: specialDeckSize })}
                title={t('deck.eventsTitle')}
                cards={specialDeckCards}
                onOpenRules={onOpenRules}
              />
              <span aria-hidden="true">·</span>
              <span
                data-hand-count
                className={overflow > 0 ? 'font-semibold text-warning-700' : undefined}
              >
                {t('deck.hand', { count: specialCount + hand.length, limit: handLimit })}
              </span>
            </span>
            {cardsOnly && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={drawDisabled}
                onClick={() => onCardDraftChange(appendDraftLine(cardDraft, 'T N'))}
              >
                {t('orders.nobleDraw')}
              </Button>
            )}
            {cardsOnly && overflow > 0 && (
              <span role="status" data-hand-overflow className="w-full text-warning-700">
                {t('deck.handOverflow', { count: overflow })}
              </span>
            )}
            {cardsOnly && drawn && <span>{t('orders.nobleDrawUsed')}</span>}
            {cardsOnly && !drawn && deckSize === 0 && (
              <span className="text-warning-700">{t('orders.nobleDeckEmpty')}</span>
            )}
            {cardsOnly && !drawn && deckSize > 0 && handFull && (
              <span className="text-warning-700">{t('orders.nobleHandFull')}</span>
            )}
          </div>
        }
      />
    </section>
  )
}

function voiceSourceLabel(source: VoiceSource, t: Translate): string {
  if (source.kind === 'fief') {
    return t('orders.voiceFief', {
      name: source.nobleName ?? source.noble ?? '',
      votes: source.votes,
    })
  }
  if (source.kind === 'title') {
    return t('orders.voiceTitle', {
      name: source.nobleName ?? source.noble ?? '',
      title: t(`orders.voiceTitle.${source.title ?? 'bishop'}` as MessageKey),
      votes: source.votes,
    })
  }
  if (source.kind === 'abbey') {
    return t('orders.voiceAbbey', {
      name: source.nobleName ?? source.noble ?? '',
      votes: source.votes,
    })
  }
  return t(source.kind === 'seat' ? 'orders.voiceSeat' : 'orders.voiceTerritory', {
    territory: source.territory ?? '',
    votes: source.votes,
  })
}

/**
 * The elections of the winter. During the candidacy turn the section offers the
 * candidacies (K) alone; in winter it offers the votes (V) alone, among the
 * declared candidates.
 */
function OpenElectionsSection({
  state,
  phase,
  winterDraft,
  onWinterChange,
  onOpenRules,
}: {
  state: StateData
  phase: 'candidacy' | 'vote'
  winterDraft: string
  onWinterChange: (value: string) => void
  onOpenRules?: (section: RulesSection) => void
}) {
  const { t } = useLanguage()
  const elections = state.openElections ?? []
  if (elections.length === 0) return null
  const lines = draftLines(winterDraft)

  return (
    <section className="space-y-2 rounded-lg border border-winter-700/30 bg-winter-100 p-3">
      <SectionHeading
        tone="winter"
        title={t('orders.electionsTitle')}
        topic={t('orders.electionsTitle')}
        summary={t('orders.electionsSummary')}
        help={t('orders.electionsTimingNote')}
        rulesSection="winter-orders"
        onOpenRules={onOpenRules}
        titleClassName="font-display text-base font-semibold text-winter-700"
      />
      <TooltipProvider delayDuration={100}>
        {elections.map((election) => {
          const name =
            state.bishoprics?.find((bishopric) => bishopric.region === election.region)
              ?.name ??
            election.region ??
            ''
          const isPope = election.kind === 'pope'
          const isKing = election.kind === 'king'
          const noSeat = isPope || isKing
          const kind = isKing ? 'R' : 'P'
          const seat = election.seat ?? ''
          const orderLine = (verb: 'K' | 'V', code: string) =>
            noSeat ? `${verb} ${kind} ${code}` : `${verb} E ${code} ${seat}`
          // A noble stands once per election: those already in the draft are left out.
          const filable = election.candidates.filter(
            (candidate) => !lines.includes(orderLine('K', candidate.code).toUpperCase()),
          )
          return (
            <details
              key={`${election.kind}-${election.region ?? ''}`}
              open
              className="rounded-md border border-winter-700/30 bg-paper-50 px-2 py-1.5 text-xs text-winter-700"
            >
              <summary className="cursor-pointer font-semibold">
                {isKing
                  ? t('orders.electionKingHeading')
                  : isPope
                    ? t('orders.electionPopeHeading')
                    : t('orders.electionBishopHeading', { name, seat })}
              </summary>
              <div className="mt-1.5 space-y-1.5">
                <p className="text-winter-700">
                  {isKing
                    ? t('orders.electionKingRule', { minVotes: election.minVotes ?? 0 })
                    : isPope
                      ? t('orders.electionPopeRule', { required: election.required ?? 0 })
                      : t('orders.electionBishopRule', { seat })}
                </p>
                <p className="font-mono text-winter-700">
                  {phase === 'candidacy'
                    ? t('orders.electionCandidacyOrder', {
                        order: noSeat ? `K ${kind} NNN` : `K E NNN ${seat}`,
                      })
                    : t('orders.electionVoteOrder', {
                        order: noSeat ? `V ${kind} NNN` : `V E NNN ${seat}`,
                      })}
                </p>
                {isKing && phase === 'vote' && (
                  <p className="text-winter-700">
                    {t('orders.electionKingClergy', {
                      count: election.voiceSources.filter((source) => source.title)
                        .length,
                      cardinal: election.voiceSources.some(
                        (source) =>
                          source.title === 'cardinal' || source.title === 'pope',
                      )
                        ? t('orders.electionKingCardinalYes')
                        : t('orders.electionKingCardinalNo'),
                    })}
                  </p>
                )}
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span
                        tabIndex={0}
                        className="inline-block cursor-help border-b border-dotted border-winter-700 font-medium"
                      >
                        {t('orders.electionVoices', { voices: election.voices })}
                      </span>
                    </TooltipTrigger>
                    <TooltipContent className="flex-col items-start">
                      {election.voiceSources.length === 0 ? (
                        <span>{t('orders.electionNoVoice')}</span>
                      ) : (
                        election.voiceSources.map((source, index) => (
                          <span key={index}>{voiceSourceLabel(source, t)}</span>
                        ))
                      )}
                    </TooltipContent>
                  </Tooltip>
                  {phase === 'candidacy' && (
                    <OrderLauncher
                      label={t('orders.electionCandidacyLaunch')}
                      title={`${t('orders.electionCandidacyLaunch')} · ${
                        isKing
                          ? t('orders.electionKingHeading')
                          : isPope
                            ? t('orders.electionPopeHeading')
                            : name
                      }`}
                      disabled={filable.length === 0}
                      fields={[
                        {
                          key: 'noble',
                          label: t('orders.field.candidate'),
                          options: filable.map((candidate) => ({
                            value: candidate.code,
                            label: `${candidate.name} (${candidate.code})`,
                          })),
                        },
                      ]}
                      buildOrder={(values) => {
                        const candidate = filable.find(
                          (entry) => entry.code === values.noble,
                        )
                        if (!candidate) return null
                        return {
                          line: orderLine('K', candidate.code),
                          comment: t('orders.electionCandidacyComment', {
                            name: candidate.name,
                          }),
                        }
                      }}
                      onConfirm={(line) =>
                        onWinterChange(appendDraftLine(winterDraft, line))
                      }
                    />
                  )}
                </div>
                {phase === 'candidacy' && election.candidates.length === 0 && (
                  <p className="text-winter-700">{t('orders.electionNoCandidate')}</p>
                )}
                {phase === 'vote' && (
                  <>
                    <p data-election-candidates className="text-winter-700">
                      {t('orders.electionDeclared', {
                        candidates: election.eligible
                          .map(
                            (candidate) =>
                              `${candidate.name} (${candidate.code}) · ${ownerName(candidate.owner, state)}`,
                          )
                          .join(', '),
                      })}
                    </p>
                    <div className="flex flex-wrap gap-1.5">
                      <OrderLauncher
                        label={t('orders.electionVoteLaunch')}
                        title={`${t('orders.electionVoteLaunch')} · ${
                          isKing
                            ? t('orders.electionKingHeading')
                            : isPope
                              ? t('orders.electionPopeHeading')
                              : name
                        }`}
                        disabled={election.voices === 0 || election.eligible.length === 0}
                        fields={[
                          {
                            key: 'noble',
                            label: t('orders.field.votedCandidate'),
                            options: election.eligible.map((candidate) => ({
                              value: candidate.code,
                              label: `${candidate.name} (${candidate.code}) · ${
                                state.players.find(
                                  (entry) => entry.id === candidate.owner,
                                )?.name ?? candidate.owner
                              }`,
                            })),
                          },
                        ]}
                        buildOrder={(values) => {
                          const code = values.noble.trim().toUpperCase()
                          if (!/^[A-Z]{3}$/.test(code)) return null
                          return {
                            line: orderLine('V', code),
                            comment: t('orders.comment.vote', {
                              name:
                                state.nobles.find((noble) => noble.code === code)?.name ??
                                code,
                            }),
                          }
                        }}
                        onConfirm={(line) =>
                          onWinterChange(appendDraftLine(winterDraft, line))
                        }
                      />
                    </div>
                  </>
                )}
              </div>
            </details>
          )
        })}
      </TooltipProvider>
    </section>
  )
}

/** Errors of a zone whose sent text changed since the preview: messages without their stale line. */
function withoutLines(errors: DraftError[], stale: boolean): DraftError[] {
  return stale ? errors.map((error) => ({ ...error, line: undefined })) : errors
}

/** Text a body sends for each zone, to tell which zones changed since a preview. */
function sentTexts(body: OrdersBody) {
  return {
    chain: (noble: string) =>
      body.chains.find((chain) => chain.noble === noble)?.text ?? '',
    winter: body.winter[0]?.lines ?? '',
    special: body.special[0]?.text ?? '',
  }
}

/**
 * Preview errors sorted by draft (see `mapPreviewErrors`). A zone whose sent
 * text differs from the body the preview answered keeps its messages but
 * loses their lines, which would point at the wrong line until the next
 * preview arrives.
 */
function usePreviewDraftErrors(
  state: StateData,
  player: PlayerId,
  drafts: OrdersDrafts,
  preview: OrdersPreview | null,
  ordersBody: OrdersBody | null,
  previewedBody: OrdersBody | null,
): DraftErrors {
  const { chainDrafts, winterDraft, specialDraft } = drafts
  return useMemo(() => {
    const errors = mapPreviewErrors(
      state,
      player,
      { chainDrafts, winterDraft, specialDraft },
      preview,
    )
    if (!ordersBody || !previewedBody) return errors
    const now = sentTexts(ordersBody)
    const then = sentTexts(previewedBody)
    const winterStale = now.winter !== then.winter
    return {
      chains: Object.fromEntries(
        Object.entries(errors.chains).map(([noble, list]) => [
          noble,
          withoutLines(list, now.chain(noble) !== then.chain(noble)),
        ]),
      ),
      winter: withoutLines(errors.winter, winterStale),
      special: withoutLines(errors.special, now.special !== then.special),
      other: errors.other,
    }
  }, [
    state,
    player,
    chainDrafts,
    winterDraft,
    specialDraft,
    preview,
    ordersBody,
    previewedBody,
  ])
}

/** Preview warnings sorted by draft, with the same stale-line handling as the errors. */
function usePreviewDraftWarnings(
  state: StateData,
  player: PlayerId,
  drafts: OrdersDrafts,
  preview: OrdersPreview | null,
  ordersBody: OrdersBody | null,
  previewedBody: OrdersBody | null,
): DraftWarnings {
  const { chainDrafts, winterDraft, specialDraft } = drafts
  return useMemo(() => {
    const warnings = mapPreviewWarnings(
      state,
      player,
      { chainDrafts, winterDraft, specialDraft },
      preview,
    )
    if (!ordersBody || !previewedBody) return warnings
    const now = sentTexts(ordersBody)
    const then = sentTexts(previewedBody)
    return {
      chains: Object.fromEntries(
        Object.entries(warnings.chains).map(([noble, list]) => [
          noble,
          withoutLines(list, now.chain(noble) !== then.chain(noble)),
        ]),
      ),
      winter: withoutLines(warnings.winter, now.winter !== then.winter),
      special: withoutLines(warnings.special, now.special !== then.special),
      other: warnings.other,
    }
  }, [
    state,
    player,
    chainDrafts,
    winterDraft,
    specialDraft,
    preview,
    ordersBody,
    previewedBody,
  ])
}

/**
 * Code completion of the order editors, from the map, the known nobles and
 * the cards of the hand: each sheet reads the places of its own orders.
 */
export function useCodeSuggesters(
  state: StateData,
  player: PlayerId,
  mapTerritories: Territory[] | undefined,
  regions: Region[],
): { chain?: CodeSuggester; winter?: CodeSuggester; special?: CodeSuggester } {
  const { t } = useLanguage()
  return useMemo(() => {
    if (!mapTerritories) return {}
    const index = buildCodeIndex({
      territories: mapTerritories,
      state,
      player,
      regions,
      nobleCards: (state.nobleHand ?? []).map((card) => ({
        code: card.code,
        kind: card.kind,
        sex: card.sex,
        dignity: card.dignity,
        name: nobleCardName(card, t),
      })),
      specialCards: [...new Set(state.specialHand ?? [])].map((kind) => ({
        code: shortCode(kind),
        name: formatCardName(kind, t),
      })),
      houses: state.players,
      calamities: CALAMITY_KINDS.map((kind) => ({
        code: shortCode(kind),
        name: formatCardName(kind, t),
      })),
      aids: state.winterAids,
    })
    return {
      chain: chainSuggester(index),
      winter: sheetSuggester(index, WINTER_SLOTS),
      special: sheetSuggester(index, SPECIAL_SLOTS),
    }
  }, [mapTerritories, state, player, regions, t])
}

// A stable default, so the code suggestions are not rebuilt on every render.
const NO_REGIONS: Region[] = []

/** Tells that the local draft differs from the submitted one, with a way back. */
function DraftDiffersNote({ t, onRestore }: { t: Translate; onRestore?: () => void }) {
  return (
    <div className="flex items-center justify-between gap-2 rounded-lg border border-brass-700/40 bg-brass-300/30 px-3 py-2 text-xs text-brass-700">
      <span>{t('orders.draftDiffers')}</span>
      {onRestore && (
        <button
          type="button"
          className="font-semibold underline hover:text-brass-700"
          onClick={onRestore}
        >
          {t('orders.restoreFromServer')}
        </button>
      )}
    </div>
  )
}

export function OrdersPanel({
  state,
  player,
  chainDrafts,
  winterDraft,
  preview = null,
  ordersBody = null,
  previewedBody = null,
  regions = NO_REGIONS,
  mapTerritories,
  specialDraft,
  draftDiffers,
  savedWinter,
  sheetStatus,
  onChainChange,
  onWinterChange,
  onSpecialChange,
  onOpenRules,
  onRestoreFromServer,
}: OrdersPanelProps) {
  const { t } = useLanguage()
  const draftErrors = usePreviewDraftErrors(
    state,
    player,
    { chainDrafts, winterDraft, specialDraft },
    preview,
    ordersBody,
    previewedBody,
  )
  const draftWarnings = usePreviewDraftWarnings(
    state,
    player,
    { chainDrafts, winterDraft, specialDraft },
    preview,
    ordersBody,
    previewedBody,
  )
  const suggesters = useCodeSuggesters(state, player, mapTerritories, regions)

  if (state.phase === 'candidacy') {
    return (
      <section
        data-candidacy-turn
        className="space-y-3 rounded-xl border border-winter-700/30 bg-winter-100/80 p-4 shadow-inner shadow-winter-700/40"
      >
        <SectionHeading
          level="h3"
          tone="winter"
          title={
            <>
              <IconSnowflake aria-hidden="true" className="size-5 text-winter-700" />
              <span>{t('orders.candidacyTitle')}</span>
            </>
          }
          topic={t('orders.candidacyTitle')}
          summary={t('orders.candidacySummary')}
          help={t('orders.candidacyDescription')}
          rulesSection="winter-orders"
          onOpenRules={onOpenRules}
          titleClassName="flex items-center gap-2 font-display text-lg font-bold text-winter-700"
        />
        {draftDiffers?.winter && (
          <DraftDiffersNote
            t={t}
            onRestore={onRestoreFromServer && (() => onRestoreFromServer('winter'))}
          />
        )}
        <OpenElectionsSection
          state={state}
          phase="candidacy"
          winterDraft={winterDraft}
          onWinterChange={onWinterChange}
          onOpenRules={onOpenRules}
        />
        <EditorZone
          value={winterDraft}
          onChange={onWinterChange}
          errors={draftErrors.winter}
          suggest={suggesters.winter}
          errorsLabel={t('orders.candidacyErrorsAria')}
          tone="winter"
          className="min-h-20"
          placeholder={t('orders.candidacyPlaceholder')}
          ariaLabel={t('orders.candidacyAria', { player: ownerName(player, state) })}
        />
        <PreviewWarnings
          warnings={draftWarnings.winter}
          label={t('orders.winterDiagnosticsAria')}
        />
        <RulesButton section="winter-orders" onOpenRules={onOpenRules} />
      </section>
    )
  }

  if (state.phase === 'winter') {
    const troopCard = troopCardOf(state.troopCaps?.[player], preview?.troopCap)
    return (
      <section className="space-y-3 rounded-xl border border-winter-700/30 bg-winter-100/80 p-4 shadow-inner shadow-winter-700/40">
        <SectionHeading
          level="h3"
          tone="winter"
          title={
            <>
              <IconSnowflake aria-hidden="true" className="size-5 text-winter-700" />
              <span>{t('orders.winterTitle')}</span>
            </>
          }
          topic={t('orders.winterTitle')}
          summary={t('orders.winterSummary')}
          help={t('orders.winterDescription')}
          rulesSection="winter-orders"
          onOpenRules={onOpenRules}
          titleClassName="flex items-center gap-2 font-display text-lg font-bold text-winter-700"
        />
        {draftDiffers?.winter && (
          <DraftDiffersNote
            t={t}
            onRestore={onRestoreFromServer && (() => onRestoreFromServer('winter'))}
          />
        )}
        <TitleOrdersSection
          state={state}
          player={player}
          winterDraft={winterDraft}
          onWinterChange={onWinterChange}
          onOpenRules={onOpenRules}
        />
        <OpenElectionsSection
          state={state}
          phase="vote"
          winterDraft={winterDraft}
          onWinterChange={onWinterChange}
          onOpenRules={onOpenRules}
        />
        <HandSection
          state={state}
          player={player}
          regions={regions}
          mapTerritories={mapTerritories}
          winterDraft={winterDraft}
          onWinterChange={onWinterChange}
          onOpenRules={onOpenRules}
        />
        <EditorZone
          value={winterDraft}
          onChange={onWinterChange}
          errors={draftErrors.winter}
          suggest={suggesters.winter}
          errorsLabel={t('orders.winterErrorsAria')}
          tone="winter"
          className="min-h-28"
          placeholder={t('orders.winterPlaceholder')}
          ariaLabel={t('orders.winterAria', { player: ownerName(player, state) })}
          footer={
            <WinterBalance
              preview={preview}
              winterDraft={winterDraft}
              savedWinter={savedWinter}
              sheetStatus={sheetStatus}
              troops={troopFigure(state.troopCaps?.[player], preview?.troopCap)}
              nobles={nobleFigure(state.players.find((house) => house.id === player))}
              onOpenRules={onOpenRules}
            />
          }
        />
        <PreviewWarnings
          warnings={draftWarnings.winter}
          label={t('orders.winterDiagnosticsAria')}
        />
        <WinterLineDetails
          onOpenRules={onOpenRules}
          preview={preview ?? null}
          winterDraft={winterDraft}
          savedWinter={savedWinter}
          sheetStatus={sheetStatus}
        />
        {troopCard && (
          <TroopCapCard
            breakdown={troopCard.breakdown}
            armies={troopCard.armies}
            vanish={troopCard.vanish}
            onOpenRules={onOpenRules}
          />
        )}
        <RulesButton section="winter-orders" onOpenRules={onOpenRules} />
      </section>
    )
  }

  const nobles = ownedNobles(state, player)
  const hasEmittingNoble = hasEmittingNobleOf(state, player)
  return (
    <section className="space-y-3 border-t border-line/50 pt-5">
      <SectionHeading
        level="h3"
        title={t('orders.actionTitle')}
        topic={t('orders.actionTitle')}
        summary={t('orders.actionSummary')}
        help={t('orders.actionDescription')}
        rulesSection="action-orders"
        onOpenRules={onOpenRules}
        titleClassName="font-display text-lg font-semibold"
      />
      <HandSection
        state={state}
        player={player}
        regions={regions}
        mapTerritories={mapTerritories}
        winterDraft={winterDraft}
        onWinterChange={onWinterChange}
        specialDraft={specialDraft}
        onSpecialChange={onSpecialChange}
        cardsOnly
        onOpenRules={onOpenRules}
      />
      <DeckOrdersSection
        state={state}
        player={player}
        specialDraft={specialDraft}
        errors={draftErrors.special}
        warnings={draftWarnings.special}
        suggest={suggesters.special}
        onSpecialChange={onSpecialChange}
        onOpenRules={onOpenRules}
        differs={draftDiffers?.special}
        onRestore={onRestoreFromServer && (() => onRestoreFromServer('special'))}
      />
      {nobles.length === 0 ? (
        <p className="rounded-lg border border-dashed border-line bg-paper-100 p-3 text-sm italic text-ink-500">
          {t('orders.noNobleAvailable')}
        </p>
      ) : (
        nobles.map((noble) => (
          <div key={noble.code} className="space-y-1.5">
            <span className="flex items-center justify-between text-xs font-semibold uppercase tracking-[0.12em] text-ink-500">
              <span>
                {noble.name} ({noble.code})
              </span>
              <span
                className={
                  noble.status === 'dungeon' ? 'text-brass-700' : 'text-success-700'
                }
              >
                {t(`orders.nobleStatus.${noble.status}` as MessageKey)}
              </span>
            </span>
            {draftDiffers?.chains?.[noble.code] && (
              <DraftDiffersNote
                t={t}
                onRestore={onRestoreFromServer && (() => onRestoreFromServer(noble.code))}
              />
            )}
            <EditorZone
              value={chainDrafts[noble.code] ?? ''}
              onChange={(text) => onChainChange(noble.code, text)}
              errors={draftErrors.chains[noble.code] ?? []}
              suggest={suggesters.chain}
              errorsLabel={t('orders.chainErrorsOfAria', {
                noble: `${noble.name} (${noble.code})`,
              })}
              disabled={noble.status === 'dungeon'}
              className="min-h-24"
              placeholder={chainPlaceholder()}
              ariaLabel={t('orders.chainAria', { noble: noble.code })}
            />
            <PreviewWarnings
              warnings={draftWarnings.chains[noble.code] ?? []}
              label={t('orders.chainWarningsOfAria', {
                noble: `${noble.name} (${noble.code})`,
              })}
            />
          </div>
        ))
      )}
      <PreviewErrors errors={draftErrors.other} label={t('orders.chainErrorsAria')} />
      <PreviewWarnings
        warnings={draftWarnings.other}
        label={t('orders.chainWarningsAria')}
      />
      {!hasEmittingNoble && (
        <p className="rounded-lg border border-dashed border-line bg-paper-100 p-3 text-sm italic text-ink-500">
          {t('orders.noEmittingNoble')}
        </p>
      )}
      <RulesButton section="action-orders" onOpenRules={onOpenRules} />
    </section>
  )
}

interface SealOrdersProps {
  state: StateData
  player: PlayerId
  winterDraft: string
  specialDraft: string
  /** What the server holds: nothing (pending), a sketch (draft) or sealed orders (submitted). */
  status: OrdersStatus
  /**
   * The local orders differ from the server version. Left out by a screen
   * that does not track it (hotseat): the seal is then always available.
   */
  hasUnsavedChanges?: boolean
  /** The action in progress, if any. */
  submitting: 'resolve' | 'seal' | 'sketch' | 'unseal' | null
  error: string | null
  /**
   * The turn deadline passed: the automatic resolution is engaged and no
   * order can change, so saving, sealing and breaking the seal are disabled.
   */
  locked?: boolean
  /**
   * The server expects orders from this house this turn. When false (nothing
   * it can do) and nothing is sketched or sealed, the status reads "Optional";
   * sealing stays possible.
   */
  required?: boolean
  /** Without it (hotseat keeps no sketch) the button is not offered. */
  onSketch?: () => void
  onSeal: () => void
  onBreakSeal?: () => void
}

/**
 * Sticky drawer footer (charte-graphique.md § Disposition sur ordinateur):
 * always visible, whatever the bookmark. It saves the sketch, seals the orders
 * and breaks the seal, and tells whether the local orders are unsaved.
 */
export function SealOrders({
  state,
  player,
  winterDraft,
  specialDraft,
  status,
  hasUnsavedChanges: unsaved,
  submitting,
  error,
  locked = false,
  required = true,
  onSketch,
  onSeal,
  onBreakSeal,
}: SealOrdersProps) {
  const { t } = useLanguage()
  const { phase } = state
  const sealed = status === 'submitted'
  const optional = !required && status === 'pending'
  const hasUnsavedChanges = unsaved === true
  const sealedAsShown = sealed && unsaved === false
  const busy = submitting !== null || locked
  const nothingToSeal =
    phase === 'regular' &&
    !hasEmittingNobleOf(state, player) &&
    specialDraft.trim() === '' &&
    winterDraft.trim() === ''
  const sealLabel =
    submitting === 'seal'
      ? t('orders.sending')
      : phase === 'candidacy'
        ? t(sealed ? 'orders.editCandidacy' : 'orders.submitCandidacy')
        : phase === 'winter'
          ? t(sealed ? 'orders.editWinter' : 'orders.submitWinter')
          : t(sealed ? 'orders.edit' : 'orders.submit')

  return (
    <>
      <OrderError error={error} />
      {locked && (
        <p data-orders-locked className="text-xs font-semibold text-brass-700">
          {t('rhythm.passedHint')}
        </p>
      )}
      <p
        role="status"
        data-orders-status={optional ? 'optional' : status}
        className="flex flex-wrap items-center gap-x-2 text-xs text-ink-500"
      >
        <span className="font-semibold">
          {t(
            sealed
              ? 'online.submitted'
              : status === 'draft'
                ? 'online.sketched'
                : optional
                  ? 'online.notRequired'
                  : 'online.waiting',
          )}
        </span>
        {hasUnsavedChanges && (
          <span data-unsaved-changes className="font-semibold text-brass-700">
            · {t('orders.unsavedChanges')}
          </span>
        )}
      </p>
      {sealed && onBreakSeal && !hasUnsavedChanges && (
        <p className="text-xs text-success-700">{t('orders.submittedEditable')}</p>
      )}
      {status === 'draft' && !hasUnsavedChanges && (
        <p className="text-xs text-ink-500">{t('orders.sketchSaved')}</p>
      )}
      <div className="flex flex-wrap gap-2 empty:hidden">
        {onSketch && (
          <Button
            type="button"
            variant="outline"
            className="min-w-0 flex-1"
            disabled={busy || !hasUnsavedChanges}
            onClick={onSketch}
          >
            {submitting === 'sketch' ? t('orders.savingSketch') : t('orders.saveSketch')}
          </Button>
        )}
        {sealed && onBreakSeal && (
          <Button
            type="button"
            variant="outline"
            className="min-w-0 flex-1"
            disabled={busy}
            onClick={onBreakSeal}
          >
            {submitting === 'unseal' ? t('orders.breakingSeal') : t('orders.breakSeal')}
          </Button>
        )}
      </div>
      <Button
        type="button"
        variant={phase === 'regular' ? 'default' : 'outline'}
        className={
          phase === 'regular'
            ? 'w-full'
            : 'w-full border-winter-700 bg-winter-100 text-winter-700 hover:bg-winter-100 hover:text-winter-700'
        }
        disabled={busy || nothingToSeal || sealedAsShown}
        onClick={onSeal}
      >
        {sealLabel}
      </Button>
    </>
  )
}
