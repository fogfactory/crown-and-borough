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

/** What the citation templates may name; every placeholder always has a value. */
export interface CitationNames {
  house: (player: PlayerId | undefined) => string
  noble: (award: ChronicleAward) => string
  territory: (id: string | undefined) => string
}

/** The sentence of an award, from its i18n template. */
export function awardCitation(
  t: Translate,
  award: ChronicleAward,
  header: ReportHeader | null,
  names: CitationNames,
): string {
  const data = award.data ?? {}
  const number = (value: unknown) => (typeof value === 'number' ? value : 0)
  const season = header ? t(`season.${header.season}`) : ''
  return t(`chronicle.award.${award.kind}.citation`, {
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
  })
}
