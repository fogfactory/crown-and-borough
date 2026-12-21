import type { MessageKey } from '@/i18n/messages'
import type {
  Chronicle,
  ChronicleAlliance,
  ChronicleAward,
  ChronicleAwardKind,
  ChronicleHighlight,
  ChronicleHighlightKind,
  ChroniclePoint,
  ChronicleTurn,
  Player,
  PlayerId,
  ReportHeader,
} from '@/types'

export type ChronicleBoardId = 'arms' | 'court' | 'lands' | 'fortunes'

/** The boards of distinctions, in display order, with the awards each holds. */
export const CHRONICLE_BOARDS: Array<{
  id: ChronicleBoardId
  kinds: ChronicleAwardKind[]
}> = [
  { id: 'arms', kinds: ['sword_of_honor', 'field_of_mars', 'unbreached_rampart'] },
  { id: 'court', kinds: ['rising_star', 'last_breath', 'gallant', 'masked_lady'] },
  { id: 'lands', kinds: ['land_of_plenty', 'wandering_banner', 'cursed_fief'] },
  { id: 'fortunes', kinds: ['phoenix', 'wheel_of_fortune', 'kingmaker'] },
]

/** The awards of each board, in board order; the absent awards and empty boards are left out. */
export function boardAwards(
  awards: readonly ChronicleAward[],
): Array<{ id: ChronicleBoardId; awards: ChronicleAward[] }> {
  return CHRONICLE_BOARDS.map(({ id, kinds }) => ({
    id,
    awards: kinds.flatMap((kind) => awards.filter((award) => award.kind === kind)),
  })).filter((board) => board.awards.length > 0)
}

export const HIGHLIGHT_KINDS: ChronicleHighlightKind[] = [
  'battle',
  'fief_conquered',
  'marriage',
  'marriage_dissolved',
  'election',
  'death',
  'execution',
  'calamity',
  'elimination',
  'fief_founded',
  'annexation',
  'hostage_captured',
  'claim',
  'bastard',
  'dignity',
  'troop_loss',
  'prosperity',
  'tax',
]

export interface HighlightGroup {
  key: string
  header: ReportHeader
  highlights: ChronicleHighlight[]
}

/** Highlights grouped by year and season, in the order of the reports. */
export function groupHighlights(
  highlights: readonly ChronicleHighlight[],
): HighlightGroup[] {
  const groups: HighlightGroup[] = []
  for (const highlight of [...highlights].sort((a, b) => a.turn - b.turn)) {
    const key = `${highlight.header.year}-${highlight.header.season}`
    const last = groups.at(-1)
    if (last?.key === key) {
      last.highlights.push(highlight)
    } else {
      groups.push({ key, header: highlight.header, highlights: [highlight] })
    }
  }
  return groups
}

/** The header of a report index, for the awards that only carry the index. */
export function headerOfTurn(
  chronicle: Pick<Chronicle, 'turns'>,
  index: number,
): ReportHeader | null {
  return chronicle.turns.find((turn) => turn.index === index)?.header ?? null
}

export type ChronicleMetric = keyof Pick<
  ChroniclePoint,
  'score' | 'territories' | 'marriages' | 'troops' | 'resources' | 'nobles'
>

/** Metrics of the chart; influence is the `score` series. */
export const CHRONICLE_METRICS: ChronicleMetric[] = [
  'score',
  'territories',
  'marriages',
  'troops',
  'resources',
  'nobles',
]

export interface AllianceBand {
  players: [PlayerId, PlayerId]
  /** First and last turn positions (indexes into `turns`) of the band. */
  from: number
  to: number
}

function pairKey(alliance: ChronicleAlliance): string {
  return [...alliance.players].sort().join('+')
}

/**
 * The periods during which a pair of houses is allied: runs of consecutive
 * turns where `alliances` holds the same pair. The pairs are the head
 * alliances the reports record.
 */
export function allianceBands(turns: readonly ChronicleTurn[]): AllianceBand[] {
  const bands: AllianceBand[] = []
  const open = new Map<string, AllianceBand>()
  turns.forEach((turn, position) => {
    const present = new Set<string>()
    for (const alliance of turn.alliances) {
      const key = pairKey(alliance)
      present.add(key)
      const band = open.get(key)
      if (band) {
        band.to = position
      } else {
        const created: AllianceBand = {
          players: [...alliance.players].sort() as [PlayerId, PlayerId],
          from: position,
          to: position,
        }
        open.set(key, created)
        bands.push(created)
      }
    }
    for (const key of [...open.keys()]) {
      if (!present.has(key)) open.delete(key)
    }
  })
  return bands
}

/**
 * The alliance bands a metric draws: alliances only matter on influence (the
 * `score` series); the other metrics show plain per-house curves.
 */
export function metricBands(
  turns: readonly ChronicleTurn[],
  metric: ChronicleMetric,
): AllianceBand[] {
  return metric === 'score' ? allianceBands(turns) : []
}

/** The value of a house at a turn, or null when the turn does not list it. */
export function metricValue(
  turn: ChronicleTurn,
  player: PlayerId,
  metric: ChronicleMetric,
): number | null {
  return turn.players.find((point) => point.player === player)?.[metric] ?? null
}

/** Upper bound of the y axis: the next round figure above the maximum. */
export function niceMax(value: number): number {
  if (value <= 4) return 4
  const magnitude = 10 ** Math.floor(Math.log10(value))
  for (const step of [1, 1.2, 1.6, 2, 2.4, 3, 4, 5, 6, 8, 10]) {
    if (value <= step * magnitude) return step * magnitude
  }
  return 10 * magnitude
}

type Translate = (key: MessageKey, values?: Record<string, string | number>) => string

/** "Spring of year 1": the season and the year of a report. */
export function chronicleWhen(t: Translate, header: ReportHeader): string {
  return t('chronicle.when', { season: t(`season.${header.season}`), year: header.year })
}

/** The categories of dated labels the chart can draw over the turn axis. */
export type ChronicleLabelCategory =
  | 'fief_founded'
  | 'hostage'
  | 'marriage'
  | 'annexation'
  | 'conquest'
  | 'prosperity'
  | 'claim'
  | 'bastard'
  | 'sacrifice'
  | 'slaughter'
  | 'plague'
  | 'bad_weather'
  | 'bad_harvest'
  | 'tax'
  | 'bishop'
  | 'cardinal'
  | 'pope'
  | 'king'
  | 'dignity'

/** The label categories each metric of the chart shows, in chip order. */
export const METRIC_LABEL_CATEGORIES: Record<ChronicleMetric, ChronicleLabelCategory[]> =
  {
    score: ['fief_founded', 'hostage', 'marriage'],
    territories: ['annexation', 'conquest', 'prosperity'],
    marriages: ['marriage', 'claim', 'bastard'],
    troops: ['sacrifice', 'slaughter', 'plague'],
    resources: ['bad_weather', 'bad_harvest', 'tax'],
    nobles: ['bishop', 'cardinal', 'pope', 'king', 'dignity'],
  }

/** The prosperity reasons that make a new village appear (the others lift an old one). */
export const NEW_VILLAGE_REASONS = [
  'prosperity_fief',
  'prosperity_controlled',
  'prosperity_free',
]

/** The players by id, built once for the many lookups of a render. */
export function playersById(players: readonly Player[]): ReadonlyMap<string, Player> {
  return new Map(players.map((player) => [player.id, player]))
}

/** The calamity card behind a calamity highlight (plague, bad weather or famine). */
export function calamityKind(
  highlight: ChronicleHighlight,
): 'plague' | 'bad_weather' | 'famine' {
  const kind = highlight.data?.cardKind
  return kind === 'plague' || kind === 'famine' ? kind : 'bad_weather'
}

/** The kind of a tax highlight: a tithe, a royal tax, else a seigneurial tax. */
export function taxKind(
  highlight: ChronicleHighlight,
): 'seigneurial' | 'tithe' | 'royal' {
  const tax = highlight.data?.tax
  return tax === 'tithe' || tax === 'royal' ? tax : 'seigneurial'
}

/** The label category of a highlight, or null when no label tells it. */
export function labelCategory(
  highlight: ChronicleHighlight,
): ChronicleLabelCategory | null {
  const data = highlight.data ?? {}
  switch (highlight.kind) {
    case 'fief_founded':
      return 'fief_founded'
    case 'hostage_captured':
      return 'hostage'
    case 'marriage':
    case 'marriage_dissolved':
      return 'marriage'
    case 'annexation':
      return 'annexation'
    case 'prosperity':
      return NEW_VILLAGE_REASONS.includes(String(data.reason)) ? 'prosperity' : null
    case 'fief_conquered':
      return 'conquest'
    case 'claim':
      return 'claim'
    case 'bastard':
      return 'bastard'
    case 'calamity':
      // The plague is a loss of troops, told on the troops chart; only what
      // moves the resources is marked here.
      switch (calamityKind(highlight)) {
        case 'bad_weather':
          return 'bad_weather'
        case 'famine':
          return 'bad_harvest'
        default:
          return null
      }
    case 'tax':
      return 'tax'
    case 'troop_loss':
      return data.cause === 'sacrifice' ||
        data.cause === 'slaughter' ||
        data.cause === 'plague'
        ? data.cause
        : null
    case 'election':
      return (highlight.nobles?.length ?? 0) > 0 &&
        (data.election === 'bishop' ||
          data.election === 'pope' ||
          data.election === 'king')
        ? data.election
        : null
    case 'dignity':
      return data.dignity === 'cardinal' ? 'cardinal' : 'dignity'
    default:
      return null
  }
}

/**
 * The houses a highlight tells of, for the shields of its cartouche: both spouses
 * of a marriage, the captor then the victim of a hostage, the conqueror then the
 * loser of a fief, the houses a calamity hit (none when the report names none),
 * the house the fact is about otherwise.
 */
function labelPlayers(highlight: ChronicleHighlight): PlayerId[] {
  if (highlight.kind === 'calamity') return [...new Set(highlight.players)]
  if (highlight.kind === 'marriage' || highlight.kind === 'marriage_dissolved') {
    return highlight.players
  }
  const data = highlight.data ?? {}
  const text = (value: unknown) => (typeof value === 'string' ? [value] : [])
  const houses =
    highlight.kind === 'fief_conquered'
      ? [...text(data.conqueror), ...text(data.previousOwner)]
      : highlight.kind === 'hostage_captured'
        ? [...text(data.house), ...text(data.victim)]
        : text(data.house)
  return houses.length > 0 ? houses : highlight.players.slice(0, 1)
}

export interface ChartLabel {
  /** Position of the turn in `turns` (the x axis). */
  position: number
  category: ChronicleLabelCategory
  /** The houses the label shows the shields of; none for a fact no house owns. */
  players: PlayerId[]
  highlight: ChronicleHighlight
}

/**
 * The labels of a metric, in turn order: one per highlight of a category of the
 * metric. Categories in `hidden` are left out.
 */
export function chartLabels(
  chronicle: Pick<Chronicle, 'turns' | 'highlights'>,
  metric: ChronicleMetric,
  hidden: ReadonlySet<ChronicleLabelCategory> = new Set(),
): ChartLabel[] {
  const categories = METRIC_LABEL_CATEGORIES[metric]
  const labels: ChartLabel[] = []
  for (const highlight of chronicle.highlights) {
    const category = labelCategory(highlight)
    if (category === null || !categories.includes(category) || hidden.has(category)) {
      continue
    }
    const position = chronicle.turns.findIndex((turn) => turn.index === highlight.turn)
    if (position < 0) continue
    labels.push({ position, category, players: labelPlayers(highlight), highlight })
  }
  return labels.sort((a, b) => a.position - b.position)
}

/**
 * What the reader chose to see of the chart labels: all of them hidden, or the
 * categories switched off. Kept by the dialog while it is open.
 */
export interface ChronicleLabelPrefs {
  hideAll: boolean
  hidden: ChronicleLabelCategory[]
}

/** A rectangle of the chart, in SVG units. */
export interface Box {
  x: number
  y: number
  w: number
  h: number
}

export type Point = readonly [number, number]

export interface LabelSlot {
  label: ChartLabel
  /** Horizontal extent of the cartouche. */
  start: number
  end: number
  /** Top edge of the cartouche. */
  top: number
  /** The cartouche sits to the right or to the left of the bar of its turn. */
  side: 'right' | 'left'
}

export interface LabelOverflow {
  position: number
  start: number
  end: number
  top: number
  side: 'right' | 'left'
  /** The labels of the turn that no cartouche holds: the "+N". */
  labels: ChartLabel[]
}

export interface LabelLayout {
  slots: LabelSlot[]
  overflow: LabelOverflow[]
}

export interface LabelLayoutOptions {
  /** Most cartouches drawn on one turn; the others fold into "+N". */
  perTurn?: number
  /** Height of a cartouche and gap between two cartouches of a stack. */
  height?: number
  gap?: number
  /** Width of the "+N" cartouche. */
  moreWidth?: number
  /** Space kept between a bar and its cartouches. */
  lead?: number
  /** Vertical step of the candidate positions. */
  step?: number
}

/** The text of a label cut to `max` characters. */
export function truncateLabel(text: string, max = 16): string {
  return text.length > max ? `${text.slice(0, max - 1).trimEnd()}…` : text
}

/** Length of the part of the segment `a`-`b` that lies inside `box`. */
export function segmentLengthInBox(a: Point, b: Point, box: Box): number {
  let enter = 0
  let leave = 1
  const dx = b[0] - a[0]
  const dy = b[1] - a[1]
  const clip = (p: number, q: number) => {
    if (p === 0) return q >= 0
    const r = q / p
    if (p < 0) {
      if (r > leave) return false
      if (r > enter) enter = r
    } else {
      if (r < enter) return false
      if (r < leave) leave = r
    }
    return true
  }
  const inside =
    clip(-dx, a[0] - box.x) &&
    clip(dx, box.x + box.w - a[0]) &&
    clip(-dy, a[1] - box.y) &&
    clip(dy, box.y + box.h - a[1])
  return inside ? (leave - enter) * Math.hypot(dx, dy) : 0
}

/** Total length of the polylines `curves` that lies inside `box`. */
export function curveOverlap(curves: readonly (readonly Point[])[], box: Box): number {
  let total = 0
  for (const curve of curves) {
    for (let index = 1; index < curve.length; index += 1) {
      total += segmentLengthInBox(curve[index - 1], curve[index], box)
    }
  }
  return total
}

const boxesOverlap = (a: Box, b: Box, margin = 0) =>
  a.x < b.x + b.w + margin &&
  b.x < a.x + a.w + margin &&
  a.y < b.y + b.h + margin &&
  b.y < a.y + a.h + margin

/**
 * Places the cartouches of the labels on the plot, each turn's stack anchored
 * to its bar. The cartouches of a turn (at most `perTurn`, the rest folding
 * into one "+N" cartouche) form a vertical stack on one side of the bar; every
 * candidate (left or right of the bar, every `step` of height inside `plot`) is
 * scored by the length of `curves` it would hide, with a prohibitive cost for
 * covering another cartouche and a small one for crossing another turn's bar,
 * and the cheapest wins (the top, then the right side, on a tie). Turns with
 * the biggest stacks are placed first; a turn whose stack finds no free room
 * draws fewer cartouches, down to the lone "+N", and none when even that does
 * not fit (its events stay in the tooltip of the turn). `x` gives the abscissa of a turn and
 * `width` the width of a cartouche; stacks are clamped inside `plot`.
 */
export function placeLabels(
  labels: readonly ChartLabel[],
  width: (label: ChartLabel) => number,
  x: (position: number) => number,
  plot: Box,
  curves: readonly (readonly Point[])[],
  options: LabelLayoutOptions = {},
): LabelLayout {
  const {
    perTurn = 3,
    height = 16,
    gap = 3,
    moreWidth = 26,
    lead = 6,
    step = 4,
  } = options
  const positions = [...new Set(labels.map((label) => label.position))]
  const bars = positions.map(x)
  const placed: Box[] = []
  const stacks = positions.map((position) => {
    const turnLabels = labels.filter((candidate) => candidate.position === position)
    return {
      position,
      drawn: turnLabels.slice(0, perTurn),
      folded: turnLabels.slice(perTurn),
    }
  })
  const size = (stack: (typeof stacks)[number]) =>
    stack.drawn.length + (stack.folded.length > 0 ? 1 : 0)
  const order = [...stacks].sort((a, b) => size(b) - size(a) || a.position - b.position)

  const results = new Map<
    number,
    { side: 'right' | 'left'; boxes: Box[]; drawn: number }
  >()
  for (const stack of order) {
    const bar = x(stack.position)
    // A turn that finds no free room for its stack draws fewer cartouches, down
    // to the lone "+N", and none when even that does not fit.
    for (
      let drawn = stack.drawn.length;
      drawn >= 0 && !results.has(stack.position);
      drawn -= 1
    ) {
      const folded = stack.folded.length + stack.drawn.length - drawn
      const widths = [
        ...stack.drawn.slice(0, drawn).map(width),
        ...(folded > 0 ? [moreWidth] : []),
      ]
      const widest = Math.max(...widths)
      const blockHeight = widths.length * height + (widths.length - 1) * gap
      const lastTop = Math.max(plot.y, plot.y + plot.h - blockHeight)
      let best: { cost: number; side: 'right' | 'left'; boxes: Box[] } | null = null
      for (const side of ['right', 'left'] as const) {
        const wanted = side === 'right' ? bar + lead : bar - lead - widest
        const start = Math.min(
          Math.max(wanted, plot.x),
          Math.max(plot.x, plot.x + plot.w - widest),
        )
        // A side too short for the stack would cover the bar of its own turn.
        const crossesOwnBar = side === 'right' ? start < bar : start + widest > bar
        for (let top = plot.y; top <= lastTop + 1e-6; top += step) {
          const boxes = widths.map((w, index) => ({
            x: side === 'right' ? start : start + widest - w,
            y: top + index * (height + gap),
            w,
            h: height,
          }))
          let cost = crossesOwnBar ? 1e5 : 0
          for (const box of boxes) {
            cost += curveOverlap(curves, box)
            if (placed.some((other) => boxesOverlap(box, other, 2))) cost += 1e7
            cost +=
              25 *
              bars.filter(
                (other) =>
                  other !== bar && other > box.x + 1 && other < box.x + box.w - 1,
              ).length
          }
          cost += (top - plot.y) * 1e-4
          if (best === null || cost < best.cost - 1e-9) best = { cost, side, boxes }
        }
      }
      if (best !== null && best.cost < 1e7) {
        placed.push(...best.boxes)
        results.set(stack.position, { side: best.side, boxes: best.boxes, drawn })
      }
    }
  }

  const slots: LabelSlot[] = []
  const overflow: LabelOverflow[] = []
  for (const stack of stacks) {
    const result = results.get(stack.position)
    if (!result) continue
    const { side, boxes, drawn } = result
    const box = (index: number) => ({
      start: boxes[index].x,
      end: boxes[index].x + boxes[index].w,
      top: boxes[index].y,
      side,
    })
    stack.drawn
      .slice(0, drawn)
      .forEach((label, index) => slots.push({ label, ...box(index) }))
    if (boxes.length > drawn) {
      overflow.push({
        position: stack.position,
        ...box(drawn),
        labels: [...stack.drawn.slice(drawn), ...stack.folded],
      })
    }
  }
  return { slots, overflow }
}

export interface CrestPlacement {
  key: string
  /** The value the crest stands for: where its curve ends. */
  y: number
  /** Vertical centre of the crest once the crests are stacked apart. */
  center: number
}

/**
 * Spreads crests of height `size` apart in a column so that none overlaps. The
 * crests keep their order by `y` (ties in input order); the ones that would
 * overlap form a stack centred on the mean of their `y`, pushed back inside
 * `bounds` when it overflows. Returned in input order.
 */
export function placeCrests(
  items: readonly { key: string; y: number }[],
  size: number,
  bounds: { min: number; max: number },
): CrestPlacement[] {
  interface Cluster {
    members: number[]
    center: number
  }
  const fit = (cluster: Cluster) => {
    const half = (cluster.members.length * size) / 2
    cluster.center = Math.min(
      Math.max(cluster.center, bounds.min + half),
      Math.max(bounds.min + half, bounds.max - half),
    )
  }
  const sorted = items
    .map((_, index) => index)
    .sort((a, b) => items[a].y - items[b].y || a - b)
  const clusters: Cluster[] = []
  for (const index of sorted) {
    const cluster: Cluster = { members: [index], center: items[index].y }
    fit(cluster)
    clusters.push(cluster)
    while (clusters.length > 1) {
      const last = clusters[clusters.length - 1]
      const before = clusters[clusters.length - 2]
      const touching =
        before.center + (before.members.length * size) / 2 >
        last.center - (last.members.length * size) / 2
      if (!touching) break
      clusters.splice(clusters.length - 2, 2)
      const merged: Cluster = { members: [...before.members, ...last.members], center: 0 }
      merged.center =
        merged.members.reduce((sum, member) => sum + items[member].y, 0) /
        merged.members.length
      fit(merged)
      clusters.push(merged)
    }
  }
  const centers = new Map<number, number>()
  for (const cluster of clusters) {
    const top = cluster.center - (cluster.members.length * size) / 2
    cluster.members.forEach((member, rank) =>
      centers.set(member, top + size * (rank + 0.5)),
    )
  }
  return items.map((item, index) => ({
    key: item.key,
    y: item.y,
    center: centers.get(index) ?? item.y,
  }))
}

export interface SeriesPoint {
  /** Position on the turn axis; fractional where a run is cut. */
  index: number
  value: number
}

/**
 * The runs of a series split at the alliance periods: `allied` runs are the
 * parts inside a band (it spans from half a turn before `from` to half a turn
 * after `to`, like the shaded band), `solid` the others. The segments crossing
 * a band edge are cut there by interpolation, and consecutive runs share their
 * junction point, so the drawn line has no gap.
 */
export function splitByBands(
  points: readonly SeriesPoint[],
  bands: readonly { from: number; to: number }[],
): Array<{ allied: boolean; points: SeriesPoint[] }> {
  const edges = bands.flatMap((band) => [band.from - 0.5, band.to + 0.5])
  const alliedAt = (index: number) =>
    bands.some((band) => index > band.from - 0.5 && index < band.to + 0.5)
  const runs: Array<{ allied: boolean; points: SeriesPoint[] }> = []
  for (let k = 1; k < points.length; k += 1) {
    const from = points[k - 1]
    const to = points[k]
    const cuts = [
      from.index,
      ...edges
        .filter((edge) => edge > from.index && edge < to.index)
        .sort((a, b) => a - b),
      to.index,
    ]
    const at = (index: number): SeriesPoint => ({
      index,
      value:
        to.index === from.index
          ? to.value
          : from.value +
            ((to.value - from.value) * (index - from.index)) / (to.index - from.index),
    })
    for (let c = 1; c < cuts.length; c += 1) {
      const allied = alliedAt((cuts[c - 1] + cuts[c]) / 2)
      const piece = [at(cuts[c - 1]), at(cuts[c])]
      const last = runs[runs.length - 1]
      if (last && last.allied === allied) last.points.push(piece[1])
      else runs.push({ allied, points: piece })
    }
  }
  if (runs.length === 0 && points.length > 0)
    runs.push({ allied: false, points: [...points] })
  return runs
}

/** What the citation templates may name; every placeholder always has a value. */
export interface CitationNames {
  house: (player: PlayerId | undefined) => string
  noble: (award: ChronicleAward) => string
  territory: (id: string | undefined) => string
}

/** The awards whose citation counts something and has a singular template. */
const SINGULAR_AWARDS = [
  'sword_of_honor',
  'rising_star',
  'masked_lady',
  'kingmaker',
] as const
type SingularAward = (typeof SINGULAR_AWARDS)[number]

function hasSingular(kind: ChronicleAwardKind): kind is SingularAward {
  return (SINGULAR_AWARDS as readonly string[]).includes(kind)
}

/**
 * The sentence of an award, from its i18n template. `extra` adds the values
 * the caller words from the award's data (the feats, the cause of a death...).
 * The citation of a lady is the `_female` template where the language agrees
 * in gender.
 */
export function awardCitation(
  t: Translate,
  award: ChronicleAward,
  header: ReportHeader | null,
  names: CitationNames,
  extra: Record<string, string | number> = {},
): string {
  const data = award.data ?? {}
  const number = (value: unknown) => (typeof value === 'number' ? value : 0)
  const season = header ? t(`season.${header.season}`) : ''
  const key =
    award.kind === 'gallant' && award.laureate.sex === 'female'
      ? ('chronicle.award.gallant.citation_female' as const)
      : award.value === 1 && hasSingular(award.kind)
        ? (`chronicle.award.${award.kind}.citation_one` as const)
        : (`chronicle.award.${award.kind}.citation` as const)
  return t(key, {
    noble: names.noble(award),
    house: names.house(award.laureate.player),
    territory: names.territory(award.laureate.territory),
    year: header?.year ?? '?',
    season: season.toLocaleLowerCase(),
    when: header ? chronicleWhen(t, header) : '?',
    value: award.value,
    from: number(data.from),
    to: number(data.to),
    calamities: number(data.calamities),
    handovers: number(data.handovers),
    occupied: number(data.turnsOccupied),
    ...extra,
  })
}

/** A window of the turn axis: the first and last turn positions shown (inclusive). */
export interface TurnRange {
  from: number
  to: number
}

/** The fewest turns a zoom may show (or all of them when the game is shorter). */
export const MIN_ZOOM_SPAN = 3

/** The whole axis of `count` turns. */
export function fullRange(count: number): TurnRange {
  return { from: 0, to: Math.max(count - 1, 0) }
}

export function isFullRange(range: TurnRange, count: number): boolean {
  return range.from <= 0 && range.to >= count - 1
}

/**
 * The range kept inside the axis and at least `MIN_ZOOM_SPAN` turns wide: a
 * window that is too narrow is widened to the right, one that sticks out of the
 * axis is shifted back inside it (and capped to the axis).
 */
export function clampRange(range: TurnRange, count: number): TurnRange {
  if (count <= 0) return { from: 0, to: 0 }
  const minSpan = Math.min(MIN_ZOOM_SPAN, count)
  const wanted = Math.round(Math.abs(range.to - range.from))
  const span = Math.min(Math.max(wanted, minSpan - 1), count - 1)
  const from = Math.min(
    Math.max(Math.round(Math.min(range.from, range.to)), 0),
    count - 1 - span,
  )
  return { from, to: from + span }
}

/**
 * The range after zooming by `factor` (below 1 zooms in, above 1 out), keeping
 * the turn `focus` at the same relative place in the window (the middle by
 * default).
 */
export function zoomRange(
  range: TurnRange,
  count: number,
  factor: number,
  focus?: number,
): TurnRange {
  const span = range.to - range.from + 1
  const pivot = Math.min(
    Math.max(focus ?? (range.from + range.to) / 2, range.from),
    range.to,
  )
  const ratio = span > 1 ? (pivot - range.from) / (span - 1) : 0.5
  const next = Math.max(Math.round(span * factor), 1)
  const widened = next === span ? (factor < 1 ? span - 1 : span + 1) : next
  const from = Math.round(pivot - ratio * (widened - 1))
  return clampRange({ from, to: from + widened - 1 }, count)
}

/** The range moved by `delta` turns, kept inside the axis. */
export function panRange(range: TurnRange, count: number, delta: number): TurnRange {
  const span = range.to - range.from
  const from = Math.min(Math.max(range.from + delta, 0), Math.max(count - 1 - span, 0))
  return clampRange({ from, to: from + span }, count)
}

/** The turn position under the abscissa `at` (viewBox units) of a window of `count` turns. */
export function turnAtX(at: number, left: number, step: number, count: number): number {
  if (count <= 1 || step <= 0) return 0
  return Math.min(Math.max(Math.round((at - left) / step), 0), count - 1)
}

/**
 * The chronicle restricted to the turns of `range`: the series, the alliance
 * bands, the labels and the crests are all computed from what it keeps. The
 * highlights of the turns left out are dropped.
 */
export function visibleChronicle<T extends Pick<Chronicle, 'turns' | 'highlights'>>(
  chronicle: T,
  range: TurnRange,
): T {
  const turns = chronicle.turns.slice(range.from, range.to + 1)
  const kept = new Set(turns.map((turn) => turn.index))
  return {
    ...chronicle,
    turns,
    highlights: chronicle.highlights.filter((highlight) => kept.has(highlight.turn)),
  }
}
