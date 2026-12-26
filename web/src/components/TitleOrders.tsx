import { cloneElement } from 'react'

import {
  OrderLauncher,
  type OrderFieldOption,
  type OrderLauncherProps,
} from '@/components/OrderDialog'
import { NoblePawnIcon } from '@/components/NobleHolder'
import { neighborsOf, reachOfOrder } from '@/lib/borders'
import { religiousTitlesByHolder } from '@/lib/lineage'
import { nobleAttributesByCode } from '@/lib/noble-attributes'
import { NEUTRAL_ARMY_COLOR } from '@/lib/map-palette'
import { houseNameOf } from '@/lib/player-label'
import {
  CALAMITY_KINDS,
  formatCardLabel,
  RITUAL_LETTERS,
  shortCode,
} from '@/lib/card-hand'
import { constitutedBishoprics, parseDraftTaxLine } from '@/lib/projected-tax'
import { royalIssuerOf } from '@/lib/royal'
import { SEASON_LABEL_KEYS } from '@/lib/season'
import { appendDraftLine, draftLines } from '@/lib/winter-draft'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey, Translate } from '@/i18n/messages'
import { NobleRef, useMapLinks } from '@/components/MapLinks'
import type { RulesSection } from '@/components/RulesPanel'
import { SectionHeading } from '@/components/SectionHeading'
import {
  NEUTRAL_PLAYER_ID,
  type CardKind,
  type Dignity,
  type FiefEdge,
  type FiefTitle,
  type Noble,
  type PlayerId,
  type Region,
  type RitualDignity,
  type StateData,
  type Territory,
} from '@/types'
import { playerArms } from '@/lib/heraldry'

/** Texts of the ritual launcher of each dignity; the Astrologue strikes a forecast calamity and has no region hint. */
const RITUAL_TEXT_KEYS: Record<
  RitualDignity,
  { help: MessageKey; hint?: MessageKey; comment: MessageKey }
> = {
  witch: {
    help: 'orders.ritualHelp',
    hint: 'orders.hint.ritualRegion',
    comment: 'orders.comment.ritualCalamity',
  },
  enchantress: {
    help: 'orders.ritualEnchantressHelp',
    hint: 'orders.hint.ritualEnchantressRegion',
    comment: 'orders.comment.ritualEnchantress',
  },
  astrologer: {
    help: 'orders.ritualAstrologerHelp',
    comment: 'orders.comment.ritualAstrologer',
  },
}

const PLAYABLE_KINDS: CardKind[] = [
  'fair_weather',
  'abundant_harvest',
  'revolt',
  'seigneurial_tax',
  'tunnel',
  'ambush',
  'slaughter',
  'reinforcement',
  'assassination',
  'justice',
]

/** Key of the orders issued by the whole house rather than one titled noble. */
const HOUSE = 'house'

/** A button label without its trailing order code: « Excommunier (X E) » → « Excommunier ». */
function shortOrderLabel(label: string): string {
  return label.replace(/\s*\([A-Z](?: [A-Z])*\)$/, '')
}

/** The house of a noble as its display name, never the bare « P2 ». */
function houseOf(state: StateData, owner: PlayerId): string {
  return houseNameOf(state.players, owner)
}

/** A noble option: « Name (CODE) · House », the house under its display name. */
function nobleOptionIn(state: StateData) {
  return (noble: Noble): OrderFieldOption => ({
    value: noble.code,
    label: `${noble.name} (${noble.code}) · ${houseOf(state, noble.owner)}`,
  })
}

/** A territory option; the order dialog writes its commune name. */
function codeOption(code: string): OrderFieldOption {
  return { value: code, label: code, territory: true }
}

function regionOptions(regions: Region[]): OrderFieldOption[] {
  return regions.map((region) => ({
    value: region.seed,
    label: region.name ? `${region.name} (${region.seed})` : region.seed,
  }))
}

/** « Baronnie de Rochevent (RVE) », for a fief option of a form. */
function fiefOptionLabel(
  fief: { capital: string; title: FiefTitle },
  territoryName: (id: string) => string | undefined,
  t: Translate,
): string {
  const name = territoryName(fief.capital)
  return t('map.fiefLabel', {
    title: t(`fief.title.${fief.title}` as MessageKey),
    capital: name ? `${name} (${fief.capital})` : fief.capital,
  })
}

function nobleName(state: StateData, code: string): string {
  return (
    state.nobles.find((noble) => noble.code === code)?.name ??
    state.deceased?.find((noble) => noble.code === code)?.name ??
    code
  )
}

const FIEF_TITLE_BY_SIZE: Array<[number, MessageKey]> = [
  [6, 'fief.title.duchy'],
  [5, 'fief.title.marquisate'],
  [4, 'fief.title.county'],
  [3, 'fief.title.barony'],
]

function fiefTitleKey(size: number): MessageKey {
  return (FIEF_TITLE_BY_SIZE.find(([min]) => size >= min) ?? FIEF_TITLE_BY_SIZE[3])[1]
}

/** True when every territory of the group is reachable from the first one over the edges. */
function groupConnected(group: string[], edges: FiefEdge[]): boolean {
  const inGroup = new Set(group)
  const seen = new Set([group[0]])
  const queue = [group[0]]
  while (queue.length > 0) {
    const current = queue.shift() as string
    for (const { from, to } of edges) {
      const next = from === current ? to : to === current ? from : null
      if (next && inGroup.has(next) && !seen.has(next)) {
        seen.add(next)
        queue.push(next)
      }
    }
  }
  return seen.size === inGroup.size
}

const MARRIAGE_BLOCKING_DIGNITIES: Dignity[] = ['d_arc', 'abbess', 'herbalist', 'd_eon']

/**
 * Orders granted by the titles of the player (pope, bishop, astrologer,
 * fiefs), each configured in a dialog that appends a commented line. Only the
 * orders the server reports as possible (winterAids) are offered.
 */
export function TitleOrdersSection({
  state,
  player,
  winterDraft,
  onWinterChange,
  onOpenRules,
}: {
  state: StateData
  player: PlayerId
  winterDraft: string
  onWinterChange: (text: string) => void
  onOpenRules?: (section: RulesSection) => void
}) {
  const { t } = useLanguage()
  const links = useMapLinks()
  const territoryName = (id: string) => links?.territoryName(id)
  const nobleOption = nobleOptionIn(state)
  const aids = state.winterAids
  // Every order below is a winter order: nothing is offered in the other seasons.
  if (state.season !== 'winter' || !aids) return null
  const add = (line: string) => onWinterChange(appendDraftLine(winterDraft, line))
  const lines = draftLines(winterDraft)
  const byCode = new Map(state.nobles.map((noble) => [noble.code, noble]))
  const toOption = (code: string): OrderFieldOption => {
    const noble = byCode.get(code)
    return noble ? nobleOption(noble) : { value: code, label: code }
  }
  const own = state.nobles.filter((noble) => noble.owner === player)
  // A power button names the title or the dignity that grants the power: a
  // religious title leads ("Pape Rainaud"), a dignity carries the noble in
  // parentheses ("Astrologue (Dame Hugon)").
  const firstNameOf = (code: string) =>
    byCode.get(code)?.firstName ?? nobleName(state, code)
  const titleHolder = (code: string, title: 'pope' | 'bishop' | 'cardinal') =>
    t(`orders.holder.${title}`, { name: firstNameOf(code) })
  const dignityHolder = (code: string, dignity: RitualDignity) => {
    const honorific = byCode.get(code)?.name.split(' ')[0] ?? ''
    return `${t(`dignity.${dignity}`)} (${[honorific, firstNameOf(code)].filter(Boolean).join(' ')})`
  }

  const liftedInDraft = new Set(
    lines.filter((line) => line.startsWith('X L ')).map((line) => line.slice(4)),
  )
  const excommunicable = aids.excommunicable.filter(
    (target) => !target.blocker || liftedInDraft.has(target.blocker),
  )
  const canExcommunicate =
    excommunicable.length > 0 && !lines.some((line) => line.startsWith('X E '))
  const liftable = aids.liftable.filter((code) => !liftedInDraft.has(code))

  const vacantFiefs = (state.fiefs ?? []).filter(
    (fief) => fief.owner === player && !fief.holder,
  )
  // One cardinal bid per winter: the launcher disappears once a draft line has it.
  const hasCardinalBid = lines.some((line) => line === 'N C' || line.startsWith('N C '))
  const buyable = hasCardinalBid ? [] : aids.buyableCardinals
  const sites = aids.fiefSites
  const castles = [...new Set(sites.flatMap((site) => site.castles))].sort()

  // Each order goes under the noble who issues it (charte § Poste de
  // commandement); orders of the whole house (marriages, trials, new fiefs)
  // close the list. Under a holder, a button keeps its action only, the full
  // label and the order code going to its tooltip.
  const groups = new Map<string, React.ReactElement<OrderLauncherProps>[]>()
  const pushFor = (
    holder: string | undefined,
    launcher: React.ReactElement<OrderLauncherProps>,
  ) => {
    const key = holder || HOUSE
    const full = String(launcher.props.label)
    const short = shortOrderLabel(holder ? (full.split(' · ').at(-1) ?? full) : full)
    groups.set(key, [
      ...(groups.get(key) ?? []),
      cloneElement(launcher, { label: short, tooltip: full }),
    ])
  }
  const sameHolder = (fiefs: { holder: string }[]) =>
    fiefs.every((fief) => fief.holder === fiefs[0]?.holder) ? fiefs[0]?.holder : undefined

  if (canExcommunicate) {
    pushFor(
      state.pope,
      <OrderLauncher
        key="x-e"
        label={`${titleHolder(state.pope ?? '', 'pope')} · ${t('orders.excommunicate')}`}
        title={t('orders.excommunicate')}
        fields={[
          {
            key: 'noble',
            label: t('orders.field.excommunicated'),
            options: excommunicable.map((target) => toOption(target.code)),
          },
        ]}
        buildOrder={(values) =>
          values.noble
            ? {
                line: `X E ${values.noble}`,
                comment: t('orders.comment.excommunicate', {
                  name: nobleName(state, values.noble),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  const canMarry = (noble: Noble) =>
    noble.status === 'free' &&
    !noble.spouse &&
    !noble.religiousTitle &&
    !(noble.dignities ?? []).some((dignity) =>
      MARRIAGE_BLOCKING_DIGNITIES.includes(dignity),
    )
  const fiances = own.filter(
    (noble) =>
      canMarry(noble) && !lines.some((line) => line.startsWith(`M N ${noble.code} `)),
  )
  if (fiances.length > 0) {
    pushFor(
      undefined,
      <OrderLauncher
        key="m-n"
        label={t('orders.marriage')}
        title={t('orders.marriage')}
        description={t('orders.marriageHelp')}
        fields={[
          {
            key: 'noble',
            label: t('orders.field.fiance'),
            options: fiances.map(nobleOption),
          },
          {
            key: 'spouse',
            label: t('orders.field.spouse'),
            options: (values) =>
              state.nobles
                .filter((other) => {
                  const mine = byCode.get(values.noble ?? '')
                  return (
                    mine !== undefined &&
                    canMarry(other) &&
                    other.owner !== player &&
                    other.sex !== mine.sex
                  )
                })
                .map(nobleOption),
          },
        ]}
        buildOrder={(values) =>
          values.noble && values.spouse
            ? {
                line: `M N ${values.noble} ${values.spouse}`,
                comment: t('orders.comment.marriage', {
                  name: nobleName(state, values.noble),
                  spouse: nobleName(state, values.spouse),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  for (const marriage of aids.dissolvable ?? []) {
    if (
      lines.some(
        (line) => line === `X D ${marriage.noble}` || line === `X D ${marriage.spouse}`,
      )
    )
      continue
    const label =
      byCode.get(marriage.noble)?.owner === player && state.pope !== marriage.noble
        ? t('orders.dissolveRequest')
        : t('orders.dissolve')
    pushFor(
      undefined,
      <OrderLauncher
        key={`x-d-${marriage.noble}`}
        label={`${nobleName(state, marriage.noble)} & ${nobleName(state, marriage.spouse)} · ${label}`}
        title={label}
        description={t('orders.dissolveHelp')}
        fields={[]}
        buildOrder={() => ({
          line: `X D ${marriage.noble}`,
          comment: t('orders.comment.dissolve', {
            name: nobleName(state, marriage.noble),
            spouse: nobleName(state, marriage.spouse),
          }),
        })}
        onConfirm={add}
      />,
    )
  }

  if (liftable.length > 0) {
    pushFor(
      state.pope,
      <OrderLauncher
        key="x-l"
        label={`${titleHolder(state.pope ?? '', 'pope')} · ${t('orders.liftExcommunication')}`}
        title={t('orders.liftExcommunication')}
        fields={[
          {
            key: 'noble',
            label: t('orders.field.excommunicated'),
            options: liftable.map(toOption),
          },
        ]}
        buildOrder={(values) =>
          values.noble
            ? {
                line: `X L ${values.noble}`,
                comment: t('orders.comment.lift', {
                  name: nobleName(state, values.noble),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  for (const code of buyable) {
    // A bid on an opponent's bishop is an order of the house, not of that noble.
    pushFor(
      byCode.get(code)?.owner === player ? code : undefined,
      <OrderLauncher
        key={`n-c-${code}`}
        label={`${titleHolder(code, 'bishop')} · ${t('orders.buyCardinal')}`}
        title={t('orders.buyCardinal')}
        description={t('orders.buyCardinalHelp', { cost: aids.cardinalCost })}
        hint={() => t('orders.hint.minBid', { cost: aids.cardinalCost })}
        fields={[
          {
            key: 'bid',
            label: t('orders.field.bid'),
            placeholder: String(aids.cardinalCost),
            maxLength: 4,
          },
        ]}
        buildOrder={(values) => {
          const bid = (values.bid ?? '').trim()
          if (bid !== '' && (!/^\d+$/.test(bid) || Number(bid) < aids.cardinalCost))
            return null
          return {
            line: bid === '' ? `N C ${code}` : `N C ${code} ${Number(bid)}`,
            comment: t('orders.comment.buyCardinal', { name: nobleName(state, code) }),
          }
        }}
        onConfirm={add}
      />,
    )
  }

  for (const code of aids.inquirers) {
    if (lines.some((line) => line.startsWith(`Q ${code} `))) continue
    const title = state.pope === code ? 'pope' : 'cardinal'
    pushFor(
      code,
      <OrderLauncher
        key={`q-${code}`}
        label={`${titleHolder(code, title)} · ${t('orders.inquiry')}`}
        title={t('orders.inquiry')}
        description={t('orders.inquiryHelp')}
        hint={(values) =>
          values.noble
            ? t('orders.hint.cost', { cost: aids.inquiryCosts[values.noble] ?? 0 })
            : ''
        }
        fields={[
          {
            key: 'noble',
            label: t('orders.field.investigated'),
            options: state.nobles
              .filter((noble) => noble.code !== code)
              .map((noble) => ({
                ...nobleOption(noble),
                label: `${nobleOption(noble).label} — ${aids.inquiryCosts[noble.code] ?? 0} R`,
              }))
              // The lineage of the dead can be inquired into, at the cost of
              // the title they bore.
              .concat(
                (state.deceased ?? []).map((noble) => ({
                  value: noble.code,
                  label: `✝ ${noble.name} (${noble.code}) · ${houseOf(state, noble.owner)} — ${aids.inquiryCosts[noble.code] ?? 0} R`,
                })),
              ),
          },
        ]}
        buildOrder={(values) =>
          values.noble
            ? {
                line: `Q ${code} ${values.noble}`,
                comment: t('orders.comment.inquiry', {
                  name: nobleName(state, values.noble),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  // A J line names the backing cardinal; a second cardinal, of the same player
  // or of another, must file the same trial for it to take place.
  const judges = aids.trialJudges.filter(
    (code) => !lines.some((line) => line.startsWith(`J ${code} `)),
  )
  if (judges.length > 0) {
    pushFor(
      undefined,
      <OrderLauncher
        key="trial"
        label={t('orders.trial')}
        title={t('orders.trial')}
        description={t('orders.trialHelp')}
        hint={(values) =>
          values.noble
            ? t('orders.hint.trialSecond', { name: nobleName(state, values.noble) })
            : ''
        }
        fields={[
          {
            key: 'cardinal',
            label: t('orders.field.trialCardinal'),
            options: judges.map((code) => ({
              value: code,
              label: titleHolder(code, state.pope === code ? 'pope' : 'cardinal'),
            })),
          },
          {
            key: 'noble',
            label: t('orders.field.tried'),
            options: state.nobles
              .filter((noble) => !judges.includes(noble.code))
              .map((noble) => nobleOption(noble)),
          },
        ]}
        buildOrder={(values) =>
          values.cardinal && values.noble
            ? {
                line: `J ${values.cardinal} ${values.noble}`,
                comment: t('orders.comment.trial', {
                  name: nobleName(state, values.noble),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  // T F: found a new fief on free territories, or, with an existing fief as
  // origin, split a group of its territories off it (strictly lower rank).
  const splitSites = aids.splitSites ?? []
  if ((sites.length > 0 || splitSites.length > 0) && own.length > 0) {
    const NEW_FIEF = 'new'
    const isNew = (values: Record<string, string>) =>
      !values.origin || values.origin === NEW_FIEF
    const originSite = (values: Record<string, string>) =>
      isNew(values)
        ? undefined
        : splitSites.find((site) => site.capital === values.origin)
    // The castles that can be the capital, and the site whose territories can join it.
    const castlesFor = (values: Record<string, string>): string[] =>
      isNew(values) ? castles : (originSite(values)?.castles ?? [])
    const siteOf = (values: Record<string, string>) =>
      isNew(values)
        ? sites.find((site) => site.castles.includes(values.capital))
        : originSite(values)
    const evaluate = (values: Record<string, string>) => {
      // A capital left over from another origin does not count.
      const site = castlesFor(values).includes(values.capital)
        ? siteOf(values)
        : undefined
      const picked = new Set((values.territories ?? '').split(' '))
      const codes = site
        ? [
            values.capital,
            ...site.territories.filter(
              (code) => picked.has(code) && code !== values.capital,
            ),
          ]
        : []
      const split = originSite(values)
      let problem: string | null = null
      if (!site || codes.length < 3) problem = t('orders.hint.fiefTooSmall')
      else if (!groupConnected(codes, site.edges))
        problem = t('orders.hint.fiefNotConnected')
      else if (split && codes.length > split.maxGroup) {
        problem = t('orders.hint.splitTooLarge', { max: split.maxGroup })
      }
      const perTerritory = split
        ? (aids.splitCostPerTerritory ?? 0)
        : aids.fiefCostPerTerritory
      return { codes, problem, split, cost: codes.length * perTerritory }
    }
    pushFor(
      undefined,
      <OrderLauncher
        key="t-f"
        label={t('orders.foundFief')}
        title={t('orders.foundFief')}
        description={t('orders.foundFiefHelp')}
        hint={(values) => {
          const { codes, problem, cost } = evaluate(values)
          return (
            problem ??
            t('orders.hint.fiefCost', {
              title: t(fiefTitleKey(codes.length)),
              count: codes.length,
              cost,
            })
          )
        }}
        fields={[
          {
            key: 'noble',
            label: t('orders.field.holder'),
            options: own.map(nobleOption),
          },
          {
            key: 'origin',
            label: t('orders.field.splitOrigin'),
            options: [
              ...(sites.length > 0
                ? [{ value: NEW_FIEF, label: t('orders.option.newFief') }]
                : []),
              ...splitSites.map((site): OrderFieldOption => ({
                value: site.capital,
                label: site.capital,
                territory: true,
                note: t(`fief.title.${site.title}` as MessageKey),
              })),
            ],
          },
          {
            key: 'capital',
            label: t('orders.field.capital'),
            options: (values) => castlesFor(values).map(codeOption),
          },
          {
            key: 'territories',
            label: t('orders.field.fiefTerritories'),
            multi: true,
            options: (values) =>
              (siteOf(values)?.territories ?? [])
                .filter((code) => code !== values.capital)
                .map(codeOption),
          },
        ]}
        buildOrder={(values) => {
          const { codes, problem, split } = evaluate(values)
          if (!values.noble || problem) return null
          return {
            line: `T F ${values.noble} ${codes.join(' ')}`,
            comment: t(split ? 'orders.comment.splitFief' : 'orders.comment.foundFief', {
              capital: split?.capital ?? codes[0],
              name: nobleName(state, values.noble),
            }),
          }
        }}
        onConfirm={add}
      />,
    )
  }

  // T X: annex a free territory the player holds next to one of their fiefs.
  const annexFiefs = (aids.ownFiefs ?? []).filter((fief) => fief.annexable.length > 0)
  if (annexFiefs.length > 0) {
    const annexCost = aids.annexCostPerTerritory ?? 0
    const annexedInDraft = new Set(
      lines.filter((line) => line.startsWith('T X ')).map((line) => line.split(/\s+/)[4]),
    )
    const annexable = (capital: string | undefined) =>
      (annexFiefs.find((fief) => fief.capital === capital)?.annexable ?? []).filter(
        (code) => !annexedInDraft.has(code),
      )
    pushFor(
      sameHolder(annexFiefs),
      <OrderLauncher
        key="t-x"
        label={t('orders.annexTerritory')}
        title={t('orders.annexTerritory')}
        description={t('orders.annexTerritoryHelp')}
        hint={(values) =>
          values.territory
            ? t('orders.hint.annexCost', { territory: values.territory, cost: annexCost })
            : ''
        }
        fields={[
          {
            key: 'fief',
            label: t('orders.field.fief'),
            options: annexFiefs
              .filter((fief) => annexable(fief.capital).length > 0)
              .map((fief) => codeOption(fief.capital)),
          },
          {
            key: 'territory',
            label: t('orders.field.annexedTerritory'),
            options: (values) => annexable(values.fief).map(codeOption),
          },
        ]}
        buildOrder={(values) => {
          const fief = annexFiefs.find((candidate) => candidate.capital === values.fief)
          if (!fief || !values.territory) return null
          return {
            line: `T X ${fief.holder} ${fief.capital} ${values.territory}`,
            comment: t('orders.comment.annexTerritory', {
              territory: values.territory,
              capital: fief.capital,
            }),
          }
        }}
        onConfirm={add}
      />,
    )
  }

  // T R: raise a fief by one rank, once per winter and per fief.
  const rankFiefs = (aids.ownFiefs ?? []).filter(
    (fief) =>
      fief.nextTitle &&
      !lines.some((line) => line.startsWith(`T R ${fief.holder} ${fief.capital}`)),
  )
  if (rankFiefs.length > 0) {
    pushFor(
      sameHolder(rankFiefs),
      <OrderLauncher
        key="t-r"
        label={t('orders.changeRank')}
        title={t('orders.changeRank')}
        description={t('orders.changeRankHelp')}
        hint={(values) => {
          const fief = rankFiefs.find((candidate) => candidate.capital === values.fief)
          if (!fief?.nextTitle) return ''
          return t('orders.hint.rankCost', {
            from: t(`fief.title.${fief.title}` as MessageKey),
            to: t(`fief.title.${fief.nextTitle}` as MessageKey),
            count: fief.territories.length,
            cost: fief.rankCost,
          })
        }}
        fields={[
          {
            key: 'fief',
            label: t('orders.field.fief'),
            options: rankFiefs.map((fief) => ({
              value: fief.capital,
              label: fiefOptionLabel(fief, territoryName, t),
            })),
          },
        ]}
        buildOrder={(values) => {
          const fief = rankFiefs.find((candidate) => candidate.capital === values.fief)
          if (!fief?.nextTitle) return null
          return {
            line: `T R ${fief.holder} ${fief.capital}`,
            comment: t('orders.comment.changeRank', {
              capital: fief.capital,
              title: t(`fief.title.${fief.nextTitle}` as MessageKey),
            }),
          }
        }}
        onConfirm={add}
      />,
    )
  }

  // T C: give up a claim an heir of the house stakes (free).
  const renounceableClaims = (state.claims ?? []).filter(
    (claim) =>
      !claim.ended &&
      byCode.get(claim.heir)?.owner === player &&
      !lines.includes(`T C ${claim.heir}`),
  )
  if (renounceableClaims.length > 0) {
    pushFor(
      undefined,
      <OrderLauncher
        key="t-c"
        label={t('orders.renounceClaim')}
        title={t('orders.renounceClaim')}
        description={t('orders.renounceClaimHelp')}
        fields={[
          {
            key: 'heir',
            label: t('orders.field.heir'),
            options: renounceableClaims.map((claim) => ({
              value: claim.heir,
              label: t('orders.option.claimOn', {
                heir: nobleName(state, claim.heir),
                target: nobleName(state, claim.target),
              }),
            })),
          },
        ]}
        buildOrder={(values) =>
          values.heir
            ? {
                line: `T C ${values.heir}`,
                comment: t('orders.comment.renounceClaim', {
                  heir: nobleName(state, values.heir),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  // T D: give up an exiled title, or give back a usurped one (free).
  const contested = (state.fiefs ?? []).flatMap((fief) => {
    const entries: Array<{ fief: typeof fief; noble: string; usurper: boolean }> = []
    if (fief.exiled && byCode.get(fief.exiled)?.owner === player) {
      entries.push({ fief, noble: fief.exiled, usurper: false })
    }
    if (fief.exiled && fief.holder && byCode.get(fief.holder)?.owner === player) {
      entries.push({ fief, noble: fief.holder, usurper: true })
    }
    return entries.filter(
      (entry) => !lines.includes(`T D ${entry.noble} ${entry.fief.capital}`),
    )
  })
  if (contested.length > 0) {
    pushFor(
      undefined,
      <OrderLauncher
        key="t-d"
        label={t('orders.renounceTitle')}
        title={t('orders.renounceTitle')}
        description={t('orders.renounceTitleHelp')}
        fields={[
          {
            key: 'title',
            label: t('orders.field.contestedTitle'),
            options: contested.map((entry) => ({
              value: `${entry.noble}|${entry.fief.capital}`,
              label: t(entry.usurper ? 'orders.option.usurped' : 'orders.option.exiled', {
                noble: nobleName(state, entry.noble),
                fief: fiefOptionLabel(entry.fief, territoryName, t),
              }),
            })),
          },
        ]}
        buildOrder={(values) => {
          const [noble, capital] = (values.title ?? '').split('|')
          if (!noble || !capital) return null
          return {
            line: `T D ${noble} ${capital}`,
            comment: t('orders.comment.renounceTitle', {
              noble: nobleName(state, noble),
              capital,
            }),
          }
        }}
        onConfirm={add}
      />,
    )
  }

  // W X, W R, W F, W G: royal orders of the king, or of the regent in his stead.
  const royal = aids.royal
  if (royal) {
    const allFiefs = state.fiefs ?? []
    const fiefOptions = (fiefs: typeof allFiefs): OrderFieldOption[] =>
      fiefs.map((fief) => ({
        value: fief.capital,
        label: `${fiefOptionLabel(fief, territoryName, t)} · ${houseOf(state, fief.owner)}`,
      }))
    const usedInDraft = (prefix: string) =>
      lines.filter((line) => line.startsWith(prefix)).length >= royal.ordersPerWinter
    // Territories of a fief other than the annexing one: the ones an accord opens.
    const annexableFrom = (capital: string | undefined) =>
      allFiefs
        .filter((fief) => fief.capital !== capital)
        .flatMap((fief) => fief.territories.filter((code) => code !== fief.capital))
    if (allFiefs.length > 1 && !usedInDraft('W X ')) {
      pushFor(
        royal.issuer,
        <OrderLauncher
          key="w-x"
          label={t('orders.royalAnnex')}
          title={t('orders.royalAnnex')}
          description={t('orders.royalAnnexHelp')}
          fields={[
            {
              key: 'fief',
              label: t('orders.field.fief'),
              options: fiefOptions(allFiefs),
            },
            {
              key: 'territory',
              label: t('orders.field.annexedTerritory'),
              options: (values) => annexableFrom(values.fief).map(codeOption),
            },
          ]}
          buildOrder={(values) =>
            values.fief && values.territory
              ? {
                  line: `W X ${royal.issuer} ${values.fief} ${values.territory}`,
                  comment: t('orders.comment.royalAnnex', {
                    capital: values.fief,
                    territory: values.territory,
                  }),
                }
              : null
          }
          onConfirm={add}
        />,
      )
    }
    if (allFiefs.length > 0 && !usedInDraft('W R ')) {
      pushFor(
        royal.issuer,
        <OrderLauncher
          key="w-r"
          label={t('orders.royalRank')}
          title={t('orders.royalRank')}
          description={t('orders.royalRankHelp')}
          fields={[
            {
              key: 'fief',
              label: t('orders.field.fief'),
              options: fiefOptions(allFiefs),
            },
          ]}
          buildOrder={(values) =>
            values.fief
              ? {
                  line: `W R ${royal.issuer} ${values.fief}`,
                  comment: t('orders.comment.royalRank', { capital: values.fief }),
                }
              : null
          }
          onConfirm={add}
        />,
      )
    }
    if (!usedInDraft('W F ')) {
      pushFor(
        royal.issuer,
        <OrderLauncher
          key="w-f"
          label={t('orders.royalFound')}
          title={t('orders.royalFound')}
          description={t('orders.royalFoundHelp')}
          fields={[
            {
              key: 'capital',
              label: t('orders.field.capital'),
              options: state.territories.map((territory) => codeOption(territory.id)),
            },
          ]}
          buildOrder={(values) =>
            values.capital
              ? {
                  line: `W F ${royal.issuer} ${values.capital}`,
                  comment: t('orders.comment.royalFound', { capital: values.capital }),
                }
              : null
          }
          onConfirm={add}
        />,
      )
    }
    if (vacantFiefs.length > 0 && !usedInDraft('W G ')) {
      pushFor(
        royal.issuer,
        <OrderLauncher
          key="w-g"
          label={t('orders.royalGrant')}
          title={t('orders.royalGrant')}
          description={t('orders.royalGrantHelp')}
          fields={[
            {
              key: 'fief',
              label: t('orders.field.fief'),
              options: fiefOptions(vacantFiefs),
            },
            {
              key: 'noble',
              label: t('orders.field.grantee'),
              options: state.nobles.map(nobleOption),
            },
          ]}
          buildOrder={(values) =>
            values.fief && values.noble
              ? {
                  line: `W G ${royal.issuer} ${values.fief} ${values.noble}`,
                  comment: t('orders.comment.royalGrant', {
                    capital: values.fief,
                    name: nobleName(state, values.noble),
                  }),
                }
              : null
          }
          onConfirm={add}
        />,
      )
    }
  }

  if (vacantFiefs.length > 0 && own.length > 0) {
    pushFor(
      undefined,
      <OrderLauncher
        key="t-a"
        label={t('orders.assignFief')}
        title={t('orders.assignFief')}
        fields={[
          {
            key: 'noble',
            label: t('orders.field.holder'),
            options: own.map(nobleOption),
          },
          {
            key: 'fief',
            label: t('orders.field.fief'),
            options: vacantFiefs.map((fief) => codeOption(fief.capital)),
          },
        ]}
        buildOrder={(values) =>
          values.noble && values.fief
            ? {
                line: `T A ${values.noble} ${values.fief}`,
                comment: t('orders.comment.assignFief', {
                  capital: values.fief,
                  name: nobleName(state, values.noble),
                }),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }

  // A noble performs one ritual per winter, whatever her dignities: the
  // launchers of a noble disappear once the sheet has one for her.
  const rituals = aids.rituals.filter(
    (option) =>
      !lines.some(
        (line) => /^D [SEA] /.test(line) && line.split(/\s+/)[2] === option.noble,
      ),
  )
  for (const ritual of rituals) {
    const letter = RITUAL_LETTERS[ritual.dignity]
    // The Astrologue strikes a calamity of the forecast, the others call one.
    const kinds =
      ritual.dignity === 'astrologer'
        ? CALAMITY_KINDS.filter((kind) => (state.calamityForecast ?? []).includes(kind))
        : CALAMITY_KINDS
    if (kinds.length === 0) continue
    const texts = RITUAL_TEXT_KEYS[ritual.dignity]
    const holder = dignityHolder(ritual.noble, ritual.dignity)
    pushFor(
      ritual.noble,
      <OrderLauncher
        key={`d-${letter}-${ritual.noble}`}
        label={`${holder} · ${t('orders.ritual')}`}
        title={t('orders.ritualTitle', { holder })}
        description={t(texts.help)}
        hint={texts.hint ? () => t(texts.hint!, { region: ritual.region }) : undefined}
        fields={[
          {
            key: 'choice',
            label: t('orders.field.ritualChoice'),
            options: kinds.map((kind) => ({
              value: shortCode(kind),
              label: t(`card.${kind}` as MessageKey),
            })),
          },
        ]}
        buildOrder={(values) => {
          const kind = kinds.find((candidate) => shortCode(candidate) === values.choice)
          return kind
            ? {
                line: `D ${letter} ${ritual.noble} ${values.choice}`,
                comment: t(texts.comment, { card: t(`card.${kind}` as MessageKey) }),
              }
            : null
        }}
        onConfirm={add}
      />,
    )
  }

  if (groups.size === 0) return null
  const attributes = nobleAttributesByCode(state)
  const religious = religiousTitlesByHolder(state)
  // Titles in short text: royal and religious ones, then the fiefs held.
  const titlesOf = (code: string) =>
    [
      ...(religious.get(code) ?? []).map((held) =>
        t(`lineage.religious.${held.title}` as MessageKey, { seat: held.seat ?? '' }),
      ),
      ...(state.fiefs ?? [])
        .filter((fief) => fief.holder === code)
        .map((fief) => fiefOptionLabel(fief, territoryName, t)),
    ].join(' · ')
  const holders = [...groups.keys()].filter((key) => key !== HOUSE)
  const house = groups.get(HOUSE)
  return (
    <section className="space-y-3 rounded-lg border border-winter-700/30 bg-winter-100 p-3">
      <SectionHeading
        tone="winter"
        title={t('orders.titlesTitle')}
        topic={t('orders.titlesTitle')}
        summary={t('orders.titlesSummary')}
        help={t('orders.titlesDescription')}
        rulesSection="winter-orders"
        onOpenRules={onOpenRules}
        titleClassName="font-display text-base font-semibold text-winter-700"
      />
      {holders.map((code) => {
        const noble = byCode.get(code)
        const ownerPlayer = state.players.find(
          (candidate) => candidate.id === noble?.owner,
        )
        const color = ownerPlayer?.color
        const titles = titlesOf(code)
        return (
          <div key={code} data-holder-orders={code} className="space-y-1.5">
            <p className="flex flex-wrap items-center gap-x-1.5 text-sm text-ink-900">
              {noble && (
                <NoblePawnIcon
                  noble={noble}
                  color={color ?? NEUTRAL_ARMY_COLOR}
                  attributes={attributes.get(code)}
                  arms={ownerPlayer ? playerArms(ownerPlayer) : undefined}
                />
              )}
              <NobleRef code={code} name={noble?.name} className="font-semibold" />
              {titles && <span className="text-xs text-ink-500">· {titles}</span>}
            </p>
            <div className="flex flex-wrap gap-1.5">{groups.get(code)}</div>
          </div>
        )
      })}
      {house && (
        <div data-holder-orders="house" className="space-y-1.5">
          <p className="text-sm font-semibold text-ink-900">{t('orders.houseOrders')}</p>
          <div className="flex flex-wrap gap-1.5">{house}</div>
        </div>
      )}
    </section>
  )
}

/** The calamity each bonus card cancels in the region it targets. */
const CANCELED_CALAMITY: Partial<Record<CardKind, CardKind>> = {
  fair_weather: 'bad_weather',
  abundant_harvest: 'famine',
}

/** Calamities announced on a region that the card would cancel. */
function canceledIn(kind: CardKind, state: StateData, seed: string) {
  const canceled = CANCELED_CALAMITY[kind]
  return canceled
    ? (state.announcements ?? []).filter(
        (announcement) => announcement.kind === canceled && announcement.region === seed,
      )
    : []
}

/**
 * Territories a Révolte can target: the ones the server reports, plus every
 * territory of a fief or bishopric taxed by a tax line of the sheet being
 * written (`P TX XXX`).
 */
function revoltOptions(
  state: StateData,
  regions: Region[],
  draft: string,
  t: Translate,
): OrderFieldOption[] {
  const targets = new Set(state.revoltTargets ?? [])
  const constituted = new Set(
    constitutedBishoprics(state).map((bishopric) => bishopric.region),
  )
  for (const raw of draftLines(draft)) {
    const line = parseDraftTaxLine(raw)
    if (!line) continue
    const fief = line.tithe
      ? undefined
      : (state.fiefs ?? []).find((entry) => entry.capital === line.target)
    if (fief) {
      for (const code of fief.territories) targets.add(code)
      continue
    }
    // A tithe opens the bishopric it names, or every bishopric for the pope's
    // untargeted one.
    const papal =
      !line.target &&
      state.nobles.some(
        (noble) => noble.code === line.issuer && noble.religiousTitle === 'pope',
      )
    for (const region of regions) {
      if (!constituted.has(region.seed)) continue
      if (papal || region.seed === line.target) {
        for (const code of region.territories) targets.add(code)
      }
    }
  }
  return [...targets].sort().map((code) => ({
    ...codeOption(code),
    note: starvingArmyAt(state, code) ? t('orders.hint.revoltArmyShort') : undefined,
  }))
}

/**
 * The player army starving on `code`, which a Révolte played there targets
 * instead of the territory (gdd.md section 5).
 */
function starvingArmyAt(state: StateData, code: string) {
  const army = state.territories.find((entry) => entry.id === code)?.army
  return army?.starving && army.owner !== NEUTRAL_PLAYER_ID ? army : undefined
}

/**
 * The target field of a card played with `P KIND TARGET`, with its hint and
 * order comment when they differ from the defaults (none, playSpecial).
 */
interface SpecialTargetField {
  label: string
  options: OrderFieldOption[]
  hint?: (target: string) => string | null
  commentKey?: (target: string) => MessageKey
}

function specialTargetField(
  kind: CardKind,
  state: StateData,
  regions: Region[],
  t: Translate,
  draft: string,
): SpecialTargetField {
  switch (kind) {
    case 'revolt':
      return {
        label: t('orders.field.territory'),
        options: revoltOptions(state, regions, draft, t),
        hint: (target) => {
          const army = starvingArmyAt(state, target)
          return army ? t('orders.hint.revoltArmy', { size: army.size }) : null
        },
        commentKey: (target) =>
          starvingArmyAt(state, target)
            ? 'orders.comment.revoltArmy'
            : 'orders.comment.playSpecial',
      }
    case 'seigneurial_tax':
      return {
        label: t('orders.field.fief'),
        options: (state.fiefs ?? []).map((fief) => codeOption(fief.capital)),
      }
    case 'reinforcement':
      return {
        label: t('orders.field.territory'),
        options: state.territories
          .filter((entry) => entry.army)
          .map((entry) => codeOption(entry.id)),
        commentKey: () => 'orders.comment.reinforcement',
      }
    default: {
      // Regions where the card cancels an announced calamity come first.
      const options = regionOptions(regions).map((option) =>
        canceledIn(kind, state, option.value).length > 0
          ? { ...option, label: `${option.label} · ${t('orders.hint.cancelsShort')}` }
          : option,
      )
      return {
        label: t('orders.field.region'),
        options: [
          ...options.filter((option) =>
            option.label.includes(t('orders.hint.cancelsShort')),
          ),
          ...options.filter(
            (option) => !option.label.includes(t('orders.hint.cancelsShort')),
          ),
        ],
        hint: (seed) => cancelHint(kind, state, t, seed),
      }
    }
  }
}

function cancelHint(
  kind: CardKind,
  state: StateData,
  t: Translate,
  seed: string,
): string | null {
  if (!CANCELED_CALAMITY[kind]) return null
  const canceled = canceledIn(kind, state, seed)
  if (canceled.length === 0) return t('orders.hint.cancelsNone')
  return t('orders.hint.cancels', {
    list: canceled
      .map((announcement) =>
        t('orders.hint.cancelItem', {
          card: t(`card.${announcement.kind}` as MessageKey),
          season: t(SEASON_LABEL_KEYS[announcement.season]),
          year: announcement.year,
        }),
      )
      .join(', '),
  })
}

/**
 * The special cards of the hand: play one (`P KIND TER`) in the action sheet.
 */
export function SpecialCardOrders({
  state,
  player,
  mapTerritories = [],
  regions,
  draft,
  onChange,
  only,
}: {
  state: StateData
  /** Map territories, for the commune names shown in the Tax card targets. */
  mapTerritories?: Territory[]
  /** Lets the Tax card offer the player's clerics as tithe issuers. */
  player?: PlayerId
  regions: Region[]
  draft: string
  onChange: (text: string) => void
  /** Offers this card only (the card picked in the hand fan). */
  only?: CardKind
}) {
  const { t } = useLanguage()
  const hand = (state.specialHand ?? []).filter(
    (kind) => PLAYABLE_KINDS.includes(kind) && (!only || kind === only),
  )
  // The card picked in the hand fan says so when it cannot be played now.
  const nothingToPlay = only ? (
    <span className="text-xs italic text-ink-500">{t('hand.noTarget')}</span>
  ) : null
  if (hand.length === 0) return nothingToPlay
  const lines = draftLines(draft)
  const used = (kind: CardKind, prefix: string) =>
    lines.filter((line) => line.startsWith(`${prefix} ${shortCode(kind)}`)).length
  const copies = (kind: CardKind) => hand.filter((card) => card === kind).length

  const launchers = [...new Set(hand)].map((kind) => {
    const card = formatCardLabel(kind, t)
    if (kind === 'seigneurial_tax') {
      const launcher = taxLauncher({
        state,
        player,
        mapTerritories,
        t,
        lines,
        add: (line) => onChange(appendDraftLine(draft, line)),
      })
      return launcher ? (
        <span key={kind} className="contents">
          {launcher}
        </span>
      ) : null
    }
    if (kind === 'tunnel') {
      return (
        <span key={kind} className="contents">
          {tunnelLaunchers({
            state,
            player,
            mapTerritories,
            t,
            lines,
            copies: copies(kind),
            add: (line) => onChange(appendDraftLine(draft, line)),
          })}
        </span>
      )
    }
    if (kind === 'ambush' || kind === 'slaughter') {
      return (
        <span key={kind} className="contents">
          {attackCardLauncher({
            kind,
            state,
            mapTerritories,
            t,
            lines,
            copies: copies(kind),
            add: (line) => onChange(appendDraftLine(draft, line)),
          })}
        </span>
      )
    }
    if (kind === 'assassination') {
      const launcher = assassinationLauncher({
        state,
        player,
        t,
        lines,
        copies: copies(kind),
        add: (line) => onChange(appendDraftLine(draft, line)),
      })
      return launcher ? (
        <span key={kind} className="contents">
          {launcher}
        </span>
      ) : null
    }
    if (kind === 'justice') {
      const launcher = justiceLauncher({
        state,
        t,
        lines,
        copies: copies(kind),
        add: (line) => onChange(appendDraftLine(draft, line)),
      })
      return launcher ? (
        <span key={kind} className="contents">
          {launcher}
        </span>
      ) : null
    }
    const target = specialTargetField(kind, state, regions, t, draft)
    if (target.options.length === 0) return null
    return (
      <OrderLauncher
        key={kind}
        label={t('orders.playSpecialCard', { card })}
        title={t('orders.playSpecialCard', { card })}
        disabled={used(kind, 'P') >= copies(kind)}
        hint={(values) => target.hint?.(values.target) ?? null}
        fields={[{ key: 'target', label: target.label, options: target.options }]}
        buildOrder={(values) =>
          values.target
            ? {
                line: `P ${shortCode(kind)} ${values.target}`,
                comment: t(
                  target.commentKey?.(values.target) ?? 'orders.comment.playSpecial',
                  {
                    card,
                    target: values.target,
                  },
                ),
              }
            : null
        }
        onConfirm={(line) => onChange(appendDraftLine(draft, line))}
      />
    )
  })
  if (launchers.every((launcher) => launcher === null)) return nothingToPlay
  return <div className="flex flex-wrap gap-1.5">{launchers}</div>
}

/** Issuer values: `tax:HHH` (lord), `tax:` (vacant fief, no noble), `tithe:HHH` (cleric). */
const VACANT_FIEF = 'tax:'

/**
 * The Tax card, always played through a noble of the player: the holder of a
 * fief taxes it (`P TX HHH XXX`, seigneurial tax), a cleric tithes a bishopric
 * (`P DI HHH XXX`: a bishop their own, a cardinal or the pope any). One noble
 * can be both lord and bishop, so the issuer entry also fixes the kind of tax.
 */
function taxLauncher({
  state,
  player,
  mapTerritories,
  t,
  lines,
  add,
}: {
  state: StateData
  player?: PlayerId
  mapTerritories: Territory[]
  t: Translate
  lines: string[]
  add: (line: string) => void
}) {
  const copies = (state.specialHand ?? []).filter(
    (card) => card === 'seigneurial_tax',
  ).length
  const used = lines.filter((line) => /^P (?:TX|ST|DI|TT) /.test(line)).length
  const card = formatCardLabel('seigneurial_tax', t)
  const communeName = (code: string, fallback?: string) =>
    mapTerritories.find((territory) => territory.id === code)?.name ?? fallback ?? code
  const ofName = (name: string) =>
    t(/^[AEIOUYÀÂÉÈÊÎÔÛ]/i.test(name) ? 'orders.tax.ofVowel' : 'orders.tax.of', { name })
  const ownFiefs = (state.fiefs ?? []).filter((fief) => fief.owner === player)
  const fiefOption = (fief: (typeof ownFiefs)[number]): OrderFieldOption => ({
    value: fief.capital,
    label: t('orders.tax.fief', {
      code: fief.capital,
      title: t(`fief.title.${fief.title}` as MessageKey),
      name: ofName(communeName(fief.capital)),
    }),
  })
  const nobleLabel = (noble: Noble) => `${noble.firstName ?? noble.name} (${noble.code})`
  const bishoprics = state.bishoprics ?? []
  const clerics = state.nobles.filter(
    (noble) =>
      noble.owner === player &&
      noble.status !== 'dungeon' &&
      (noble.religiousTitle === 'bishop' ||
        noble.religiousTitle === 'cardinal' ||
        noble.religiousTitle === 'pope'),
  )
  const bishopricOptions = (cleric: Noble | undefined): OrderFieldOption[] =>
    bishoprics
      .filter(
        (bishopric) =>
          cleric?.religiousTitle === 'cardinal' ||
          cleric?.religiousTitle === 'pope' ||
          bishopric.bishop === cleric?.code,
      )
      .map((bishopric) => ({
        value: bishopric.region,
        label: t('orders.tax.bishopric', {
          code: bishopric.region,
          name: ofName(communeName(bishopric.region, bishopric.name)),
        }),
      }))
  const issuers: OrderFieldOption[] = []
  const lordCodes = [
    ...new Set(ownFiefs.map((fief) => fief.holder).filter(Boolean)),
  ] as string[]
  for (const code of lordCodes) {
    const lord = state.nobles.find((noble) => noble.code === code)
    if (!lord) continue
    issuers.push({
      value: `tax:${code}`,
      label: t('orders.issuer.lord', { noble: nobleLabel(lord) }),
    })
  }
  if (ownFiefs.some((fief) => !fief.holder)) {
    issuers.push({ value: VACANT_FIEF, label: t('orders.issuer.vacantFief') })
  }
  const hasLord = issuers.length > 0
  // The king, or the regent in his place, may tax any fief he does not hold
  // himself (politique.md "Pouvoirs royaux").
  const royalIssuer = royalIssuerOf(state)
  const royalFiefs = (state.fiefs ?? []).filter(
    (fief) =>
      !(fief.owner === player && (!fief.holder || fief.holder === royalIssuer?.code)),
  )
  if (royalIssuer && royalIssuer.owner === player && royalFiefs.length > 0) {
    issuers.push({
      value: `royal:${royalIssuer.code}`,
      label: t('orders.issuer.royal', { noble: nobleLabel(royalIssuer) }),
    })
  }
  for (const cleric of clerics) {
    if (bishopricOptions(cleric).length === 0) continue
    issuers.push({
      value: `tithe:${cleric.code}`,
      label: t(
        cleric.religiousTitle === 'bishop'
          ? 'orders.issuer.ownBishopric'
          : cleric.religiousTitle === 'pope'
            ? 'orders.issuer.allBishoprics'
            : 'orders.issuer.anyBishopric',
        {
          noble: `${nobleLabel(cleric)} (${t(`orders.holder.${cleric.religiousTitle}` as MessageKey, { name: '' }).trim()})`,
        },
      ),
    })
  }
  const hasTithe = issuers.some((issuer) => issuer.value.startsWith('tithe:'))
  const hasRoyal = issuers.some((issuer) => issuer.value.startsWith('royal:'))
  const help: MessageKey = hasRoyal
    ? 'orders.taxHelp.royal'
    : hasLord
      ? hasTithe
        ? 'orders.taxHelp.both'
        : 'orders.taxHelp.lord'
      : 'orders.taxHelp.tithe'
  if (issuers.length === 0) return null
  const targetOptions = (values: Record<string, string>) => {
    const [kind, code] = (values.issuer ?? '').split(':')
    if (kind === 'tithe')
      return bishopricOptions(clerics.find((cleric) => cleric.code === code))
    if (kind === 'royal') return royalFiefs.map(fiefOption)
    return ownFiefs.filter((fief) => (fief.holder ?? '') === code).map(fiefOption)
  }
  // The pope's tithe names no bishopric: it covers all of them.
  const isPope = (values: Record<string, string>) => {
    const [kind, code] = (values.issuer ?? '').split(':')
    return (
      kind === 'tithe' &&
      clerics.find((cleric) => cleric.code === code)?.religiousTitle === 'pope'
    )
  }
  const lineFor = (values: Record<string, string>) => {
    const [kind, code] = values.issuer.split(':')
    if (kind === 'tithe' && isPope(values)) return `P DI ${code}`
    return kind === 'tithe'
      ? `P DI ${code} ${values.target}`
      : code
        ? `P TX ${code} ${values.target}`
        : `P TX ${values.target}`
  }
  return (
    <OrderLauncher
      label={t('orders.playSpecialCard', { card })}
      title={t('orders.playSpecialCard', { card })}
      description={t(help)}
      disabled={used >= copies}
      fields={[
        { key: 'issuer', label: t('orders.field.issuer'), options: issuers },
        {
          key: 'target',
          label: t('orders.field.taxTarget'),
          options: targetOptions,
          hidden: isPope,
        },
      ]}
      buildOrder={(values) =>
        values.target || isPope(values)
          ? {
              line: lineFor(values),
              comment: t('orders.comment.playSpecial', {
                card,
                target: isPope(values) ? t('orders.tax.allBishoprics') : values.target,
              }),
            }
          : null
      }
      onConfirm={add}
    />
  )
}

/**
 * The origin and target options of a card played on an attack: an origin holds
 * an army (the player's own, which must then plan that attack, or another
 * player's, whose attack is only advised), a target is a territory next to the
 * chosen origin.
 */
function attackFieldOptions(
  state: StateData,
  mapTerritories: Territory[],
  /** The orders whose reach the targets may use: attacks only unless told. */
  verbs: Array<'A' | 'S' | 'M'> = ['A'],
) {
  const origins = state.territories
    .filter((territory) => territory.army && territory.army.owner !== NEUTRAL_PLAYER_ID)
    .map((territory) => codeOption(territory.id))
  const allTargets = state.territories
    .map((territory) => codeOption(territory.id))
    .sort((a, b) => a.value.localeCompare(b.value))
  const targets = (values: Record<string, string>) => {
    const origin = mapTerritories.find((territory) => territory.id === values.origin)
    return origin
      ? allTargets.filter((option) =>
          verbs.some((verb) =>
            neighborsOf(origin, reachOfOrder(verb)).includes(option.value),
          ),
        )
      : allTargets
  }
  return { origins, targets }
}

/**
 * The Tunnel card has two forms: `P SO NNN` frees one of the player's detained
 * nobles, `P SO AAA - BBB` designates the player's attack, support or
 * manoeuvre from AAA to BBB: it goes through the bad weather of both, and an
 * attack ignores the fortifications of BBB.
 */
function tunnelLaunchers({
  state,
  player,
  mapTerritories,
  t,
  lines,
  copies,
  add,
}: {
  state: StateData
  player?: PlayerId
  mapTerritories: Territory[]
  t: Translate
  lines: string[]
  copies: number
  add: (line: string) => void
}) {
  const nobleOption = nobleOptionIn(state)
  const card = formatCardLabel('tunnel', t)
  const prefix = `P ${shortCode('tunnel')}`
  const spent = lines.filter((line) => line.startsWith(prefix)).length >= copies
  const detained = state.nobles.filter(
    (noble) => noble.owner === player && noble.status !== 'free',
  )
  const { origins, targets } = attackFieldOptions(state, mapTerritories, ['A', 'S', 'M'])
  return (
    <>
      {detained.length > 0 && (
        <OrderLauncher
          label={t('orders.playTunnelEscape', { card })}
          title={t('orders.playTunnelEscape', { card })}
          disabled={spent}
          fields={[
            {
              key: 'noble',
              label: t('orders.field.tunnelNoble'),
              options: detained.map(nobleOption),
            },
          ]}
          buildOrder={(values) =>
            values.noble
              ? {
                  line: `${prefix} ${values.noble}`,
                  comment: t('orders.comment.tunnelEscape', {
                    card,
                    target: values.noble,
                  }),
                }
              : null
          }
          onConfirm={add}
        />
      )}
      {origins.length > 0 && (
        <OrderLauncher
          label={t('orders.playTunnelAttack', { card })}
          title={t('orders.playTunnelAttack', { card })}
          disabled={spent}
          fields={[
            { key: 'origin', label: t('orders.field.tunnelFrom'), options: origins },
            {
              key: 'target',
              label: t('orders.field.tunnelTo'),
              options: targets,
            },
          ]}
          buildOrder={(values) =>
            values.origin && values.target
              ? {
                  line: `${prefix} ${values.origin} - ${values.target}`,
                  comment: t('orders.comment.tunnelAttack', {
                    card,
                    origin: values.origin,
                    target: values.target,
                  }),
                }
              : null
          }
          onConfirm={add}
        />
      )}
    </>
  )
}

/**
 * The Assassination card, `P AS HHH NNN`: the free noble HHH of the player
 * commissions the death of the noble NNN of another player.
 */
export function assassinationLauncher({
  state,
  player,
  t,
  lines,
  copies,
  add,
  label,
}: {
  state: StateData
  player?: PlayerId
  t: Translate
  lines: string[]
  copies: number
  add: (line: string) => void
  /** Text of the button; defaults to the "play" label. */
  label?: string
}) {
  const nobleOption = nobleOptionIn(state)
  const card = formatCardLabel('assassination', t)
  const prefix = `P ${shortCode('assassination')}`
  const commissioners = state.nobles.filter(
    (noble) => noble.owner === player && noble.status === 'free',
  )
  const victims = state.nobles.filter((noble) => noble.owner !== player)
  if (commissioners.length === 0 || victims.length === 0) return null
  return (
    <OrderLauncher
      label={label ?? t('orders.playAssassination', { card })}
      title={t('orders.playAssassination', { card })}
      disabled={lines.filter((line) => line.startsWith(prefix)).length >= copies}
      fields={[
        {
          key: 'commissioner',
          label: t('orders.field.commissioner'),
          options: commissioners.map(nobleOption),
        },
        {
          key: 'victim',
          label: t('orders.field.assassinationTarget'),
          options: victims.map(nobleOption),
        },
      ]}
      buildOrder={(values) =>
        values.commissioner && values.victim
          ? {
              line: `${prefix} ${values.commissioner} ${values.victim}`,
              comment: t('orders.comment.assassination', {
                card,
                commissioner: values.commissioner,
                target: values.victim,
              }),
            }
          : null
      }
      onConfirm={add}
    />
  )
}

/**
 * The Justice card, `P JU HHH`: any noble, of any player, is tried; they are
 * executed if they commissioned an assassination.
 */
export function justiceLauncher({
  state,
  t,
  lines,
  copies,
  add,
  label,
}: {
  state: StateData
  t: Translate
  lines: string[]
  copies: number
  add: (line: string) => void
  /** Text of the button; defaults to the "play" label. */
  label?: string
}) {
  const nobleOption = nobleOptionIn(state)
  const card = formatCardLabel('justice', t)
  const prefix = `P ${shortCode('justice')}`
  // The King is never tried: the order would be rejected.
  const targets = state.nobles.filter((noble) => noble.code !== state.king)
  if (targets.length === 0) return null
  return (
    <OrderLauncher
      label={label ?? t('orders.playJustice', { card })}
      title={t('orders.playJustice', { card })}
      disabled={lines.filter((line) => line.startsWith(prefix)).length >= copies}
      fields={[
        {
          key: 'target',
          label: t('orders.field.justiceTarget'),
          options: targets.map(nobleOption),
        },
      ]}
      buildOrder={(values) =>
        values.target
          ? {
              line: `${prefix} ${values.target}`,
              comment: t('orders.comment.justice', { card, target: values.target }),
            }
          : null
      }
      onConfirm={add}
    />
  )
}

const PLAY_ATTACK_CARD_KEYS = {
  ambush: 'orders.playAmbush',
  slaughter: 'orders.playSlaughter',
} as const

const COMMENT_ATTACK_CARD_KEYS = {
  ambush: 'orders.comment.ambush',
  slaughter: 'orders.comment.slaughter',
} as const

/**
 * The Ambush card, `P EM AAA BBB`, and the Slaughter card, `P BO AAA BBB`,
 * designate the attack from AAA to BBB (the player's own, or another player's
 * as advice). Ambush: if it wins and the defending army retreats with a noble,
 * the first noble of its owner's line of succession is captured. Slaughter: the
 * adversaries of the attack lose troops.
 */
function attackCardLauncher({
  kind,
  state,
  mapTerritories,
  t,
  lines,
  copies,
  add,
}: {
  kind: 'ambush' | 'slaughter'
  state: StateData
  mapTerritories: Territory[]
  t: Translate
  lines: string[]
  copies: number
  add: (line: string) => void
}) {
  const card = formatCardLabel(kind, t)
  const prefix = `P ${shortCode(kind)}`
  const { origins, targets } = attackFieldOptions(state, mapTerritories)
  if (origins.length === 0) return null
  return (
    <OrderLauncher
      label={t(PLAY_ATTACK_CARD_KEYS[kind], { card })}
      title={t(PLAY_ATTACK_CARD_KEYS[kind], { card })}
      disabled={lines.filter((line) => line.startsWith(prefix)).length >= copies}
      fields={[
        { key: 'origin', label: t('orders.field.tunnelOrigin'), options: origins },
        { key: 'target', label: t('orders.field.tunnelDestination'), options: targets },
      ]}
      buildOrder={(values) =>
        values.origin && values.target
          ? {
              line: `${prefix} ${values.origin} ${values.target}`,
              comment: t(COMMENT_ATTACK_CARD_KEYS[kind], {
                card,
                origin: values.origin,
                target: values.target,
              }),
            }
          : null
      }
      onConfirm={add}
    />
  )
}

/** Region seed of a territory, from the bishoprics (a region is a bishopric). */
function regionSeedOf(state: StateData, territory: string): string | undefined {
  return state.bishoprics?.find((bishopric) => bishopric.territories.includes(territory))
    ?.region
}

/**
 * Revolt appeasement of the player's clerics (pope, cardinal, bishop, abbess),
 * played in the action sheet without a card: the free rite (`P AG HHH TER`) in
 * the region where the cleric stands, and the safe paid appeasement
 * (`P AP HHH TER`) of a bishop in their bishopric, a cardinal or the pope.
 */
export function AppeasementOrders({
  state,
  player,
  draft,
  onChange,
}: {
  state: StateData
  player: PlayerId
  draft: string
  onChange: (text: string) => void
}) {
  const { t } = useLanguage()
  const costBase = state.appeasementCostBase ?? 2
  const rebels = state.territories.filter((entry) => entry.army?.owner === 'NEUTRAL')
  if (state.season === 'winter' || rebels.length === 0) return null
  const lines = draftLines(draft)
  const add = (line: string) => onChange(appendDraftLine(draft, line))
  const clerics = state.nobles.filter(
    (noble) =>
      noble.owner === player &&
      noble.status !== 'dungeon' &&
      (noble.religiousTitle || (noble.dignities ?? []).includes('abbess')) &&
      !lines.some(
        (line) => /^P (?:AG|FQ|AP|PQ) /.test(line) && line.split(/\s+/)[2] === noble.code,
      ),
  )
  const rebelOption = (entry: StateData['territories'][number]): OrderFieldOption => ({
    value: entry.id,
    label: t('orders.appease.rebels', {
      territory: entry.id,
      count: entry.army?.size ?? 0,
    }),
  })
  const holder = (noble: Noble) =>
    t(`orders.holder.${noble.religiousTitle ?? 'abbess'}` as MessageKey, {
      name: noble.firstName ?? noble.name,
    })

  const launchers: React.ReactNode[] = []
  for (const noble of clerics) {
    const here = regionSeedOf(state, noble.location)
    const ritual = rebels.filter(
      (entry) => here && regionSeedOf(state, entry.id) === here,
    )
    const title = noble.religiousTitle
    const ownRegions = new Set(
      (state.bishoprics ?? [])
        .filter((bishopric) => bishopric.bishop === noble.code)
        .map((bishopric) => bishopric.region),
    )
    const paid = rebels.filter((entry) =>
      title === 'cardinal' || title === 'pope'
        ? true
        : title === 'bishop' && ownRegions.has(regionSeedOf(state, entry.id) ?? ''),
    )
    if (ritual.length === 0 && paid.length === 0) continue
    // The rite is always listed: greyed out, with its condition, when the noble
    // does not stand in the region of a revolt.
    const modes: OrderFieldOption[] = []
    if (ritual.length > 0) modes.push({ value: 'rite', label: t('orders.appease.rite') })
    if (paid.length > 0) modes.push({ value: 'paid', label: t('orders.appease.paid') })
    if (ritual.length === 0) {
      modes.push({
        value: 'rite',
        label: t('orders.appease.riteUnavailable'),
        disabled: true,
      })
    }
    launchers.push(
      <OrderLauncher
        key={`appease-${noble.code}`}
        label={`${holder(noble)} · ${t('orders.appease')}`}
        title={t('orders.appease')}
        description={t('orders.appeaseHelp')}
        hint={(values) => {
          if (values.mode !== 'paid') return t('orders.appease.riteHelp')
          const size =
            state.territories.find((entry) => entry.id === values.territory)?.army
              ?.size ?? 0
          return size > 0
            ? t('orders.appease.paidHint', { cost: costBase ** size })
            : null
        }}
        fields={[
          { key: 'mode', label: t('orders.field.appeaseMode'), options: modes },
          {
            key: 'territory',
            label: t('orders.field.territory'),
            options: (values) =>
              (values.mode === 'paid' ? paid : ritual).map(rebelOption),
          },
        ]}
        buildOrder={(values) =>
          values.territory
            ? {
                line: `P ${values.mode === 'paid' ? 'AP' : 'AG'} ${noble.code} ${values.territory}`,
                comment: t(
                  values.mode === 'paid'
                    ? 'orders.comment.appeasePaid'
                    : 'orders.comment.appeaseRite',
                  { name: noble.name, territory: values.territory },
                ),
              }
            : null
        }
        onConfirm={add}
      />,
    )
  }
  if (launchers.length === 0) return null
  return <div className="flex flex-wrap gap-1.5">{launchers}</div>
}
