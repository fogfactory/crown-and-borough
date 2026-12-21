import type { DraftError } from '@/lib/draft-errors'
import { assignSupportSlots, buildIntentions, type Intention } from '@/lib/intent-overlay'
import { formatOrderLabel } from '@/lib/order-label'
import { stripNobleHeader } from '@/lib/order-text'
import { draftOrdersByNoble } from '@/lib/transfer-preview'
import type {
  ArmyHypothesisInput,
  CardHypothesisInput,
  CombatSpecialInput,
  CombatChainInput,
  CardKind,
  CombatSimulation,
  TurnReport,
  MapData,
  MySubmissionResponse,
  OrdersPreviewError,
  PlayerId,
  SimulatedChain,
  StateData,
} from '@/types'

/**
 * Whether the combat simulator is offered: a regular season of a running game,
 * to a viewer who plays a house (the player, or the observer viewing as one).
 */
export function combatSimulationAvailable(
  state: StateData | null,
  options: { gameOver: boolean; player: PlayerId | null; spectator: boolean },
): boolean {
  return (
    state !== null &&
    options.player !== null &&
    !options.spectator &&
    !options.gameOver &&
    !state.finished &&
    state.phase === 'regular' &&
    state.season !== 'winter'
  )
}

/** The territory and its neighbours: the zone the simulator shows and edits. */
export function simulationZone(map: MapData, territoryId: string): string[] {
  const territory = map.territories.find((item) => item.id === territoryId)
  const neighbours = territory?.borders.map((border) => border.id) ?? []
  return [territoryId, ...neighbours.filter((id) => id !== territoryId)]
}

/** What the viewer already holds about the chains of this turn. */
export interface KnownOrders {
  state: StateData
  /** Chain drafts of the viewer by noble, without their header. */
  chainDrafts: Record<string, string>
  /** The viewer's submission held by the server (sealed or sketched). */
  submission: MySubmissionResponse | null
  player: PlayerId
}

function mentions(text: string, territoryId: string): boolean {
  const code = territoryId.toUpperCase()
  return text.split('\n').some((line) =>
    line
      .split('#', 1)[0]
      .toUpperCase()
      .split(/[^\p{L}\d]+/u)
      .includes(code),
  )
}

/**
 * Chain text, in the usual format, of every order the viewer knows to be
 * active this turn that involves `territoryId`: the viewer's own drafts (else
 * their submitted chains) and the chains of other houses the state shows them
 * (a hostage noble's). Each chain starts with its noble's code; chains are
 * separated by a blank line.
 */
export function knownOrdersText(known: KnownOrders, territoryId: string): string {
  const { state, chainDrafts, submission, player } = known
  const blocks: string[] = []
  const nobleAt = (code: string) => state.nobles.find((noble) => noble.code === code)
  const involves = (code: string, body: string) =>
    nobleAt(code)?.location === territoryId || mentions(body, territoryId)

  const own = new Map<string, string>()
  for (const chain of submission?.chains ?? []) {
    own.set(chain.noble, stripNobleHeader(chain.noble, chain.text))
  }
  for (const [code, draft] of Object.entries(chainDrafts)) {
    if (draft.trim() !== '') own.set(code, stripNobleHeader(code, draft))
    else own.delete(code)
  }
  for (const [code, body] of own) {
    const noble = nobleAt(code)
    if (noble?.owner !== player || body.trim() === '' || !involves(code, body)) continue
    blocks.push(`${code}\n${body}`)
  }

  for (const territory of state.territories) {
    const chain = territory.army?.chain
    if (!chain?.noble || chain.visibility === 'hidden' || own.has(chain.noble)) continue
    if (nobleAt(chain.noble)?.owner === player) continue
    const orders = (chain.orders ?? []).slice(chain.currentIndex ?? 0)
    if (orders.length === 0) continue
    const body = orders.map((order) => formatOrderLabel(order)).join('\n')
    if (involves(chain.noble, body) || territory.id === territoryId) {
      blocks.push(`${chain.noble}\n${body}`)
    }
  }
  return blocks.join('\n\n')
}

/** A chain read from the textarea. */
export interface ParsedChain extends CombatChainInput {
  /** 1-based line of the textarea where the chain begins (its header, if typed). */
  startLine: number
  /**
   * 1-based line of the textarea that each line of `text` comes from: the
   * server counts the header as line 1, a header that was not typed being
   * virtual (it maps to the first line of orders).
   */
  lineNumbers: number[]
}

/** An order line that belongs to no chain, and why. */
export interface StrayLine {
  line: number
  /** `noNoble`: the origin holds no noble; `noHeader`: no origin to read. */
  reason: 'noNoble' | 'noHeader'
}

/**
 * Splits the text of the simulator into chains. A line that holds only a noble
 * code (a comment may follow) opens the chain of that noble, and the lines
 * that follow belong to it. Without a header, a line opens a chain when its
 * origin territory (its first word) holds a noble no chain uses yet, the
 * viewer's own first, and the current chain does not mention that territory
 * yet: the header is then virtual, `text` holds it all the same. Any other
 * line continues the current chain; before any chain it is returned in
 * `strays`.
 */
export function parseChainsText(
  state: StateData,
  text: string,
  viewer: PlayerId = '',
): { chains: ParsedChain[]; strays: StrayLine[] } {
  const owners = new Map(state.nobles.map((noble) => [noble.code.toUpperCase(), noble]))
  const territories = new Set(state.territories.map((item) => item.id.toUpperCase()))
  const lines = text.replace(/\r\n/g, '\n').split('\n')
  const contentOf = (line: string) => line.split('#', 1)[0].trim()
  const used = new Set<string>()
  for (const line of lines) {
    const noble = owners.get(contentOf(line).toUpperCase())
    if (noble) used.add(noble.code)
  }
  const nobleAt = (territory: string) => {
    const standing = state.nobles
      .filter(
        (noble) =>
          noble.status !== 'dungeon' &&
          !used.has(noble.code) &&
          noble.location?.toUpperCase() === territory,
      )
      .sort((a, b) => Number(b.owner === viewer) - Number(a.owner === viewer))
    return standing[0]
  }

  type Draft = ParsedChain & { lines: string[]; typed: boolean }
  const chains: Draft[] = []
  const strays: StrayLine[] = []
  lines.forEach((line, index) => {
    const number = index + 1
    const content = contentOf(line)
    const header = owners.get(content.toUpperCase())
    const current = chains[chains.length - 1]
    if (header) {
      chains.push({
        noble: header.code,
        player: header.owner,
        text: '',
        startLine: number,
        lineNumbers: [number],
        lines: [header.code],
        typed: true,
      })
      return
    }
    // Lines under a typed header belong to it, as they always did. A territory
    // the chain already went through (the target of an attack, say) holds
    // nobles that are not its own: the line goes on with the chain.
    if (content !== '' && !current?.typed) {
      const origin = content.split(/\s+/, 1)[0].toUpperCase()
      const noble =
        current && mentions(current.lines.join('\n'), origin)
          ? undefined
          : nobleAt(origin)
      if (noble) {
        used.add(noble.code)
        chains.push({
          noble: noble.code,
          player: noble.owner,
          text: '',
          startLine: number,
          lineNumbers: [number, number],
          lines: [noble.code, line],
          typed: false,
        })
        return
      }
    }
    if (current) {
      current.lines.push(line)
      current.lineNumbers.push(number)
    } else if (content !== '') {
      strays.push({
        line: number,
        reason: territories.has(content.split(/\s+/, 1)[0].toUpperCase())
          ? 'noNoble'
          : 'noHeader',
      })
    }
  })
  return {
    chains: chains.map((chain) => ({
      noble: chain.noble,
      player: chain.player,
      startLine: chain.startLine,
      lineNumbers: chain.lineNumbers,
      text: chain.lines.join('\n').trimEnd(),
    })),
    strays,
  }
}

/**
 * Whether the simulated report holds nothing: the server keeps only what
 * relates to combat (battles, orders, movements, nobles taken, sacrifices and
 * combat cards), so an empty one means that nothing came to blows.
 */
export function combatReportEmpty(report: TurnReport): boolean {
  return [
    report.combats,
    report.orders,
    report.movements,
    report.moves,
    report.nobles,
    report.seasonEffects,
    report.cards,
  ].every((part) => (part ?? []).length === 0)
}

/** Errors and warnings of a simulation, placed on the lines of the textarea. */
export interface SimulationNotes {
  errors: DraftError[]
  warnings: DraftError[]
  /** Notes of the typed special orders, by house, on the lines of its text. */
  special: Record<PlayerId, { errors: DraftError[]; warnings: DraftError[] }>
}

function placeMessage(
  chains: ParsedChain[],
  message: {
    noble?: string
    line?: number
    message: string
    level?: DraftError['level']
  },
): DraftError {
  const base: DraftError = { message: message.message, level: message.level }
  if (!message.noble || !message.line) return base
  // The last chain of a noble wins on the server, as it does here.
  const chain = [...chains].reverse().find((item) => item.noble === message.noble)
  if (!chain) return base
  return {
    ...base,
    line:
      chain.lineNumbers[message.line - 1] ?? chain.lineNumbers.at(-1) ?? chain.startLine,
  }
}

/**
 * Sorts the errors and warnings of an answer: the ones that name a noble and a
 * line of its chain go on the matching line of the textarea (the server counts
 * the header, virtual or typed, as line 1), the others stay lineless. Those of the special orders
 * are grouped by house (`viewer` when the answer names none): their line is the
 * line of that house's text.
 */
export function placeSimulationNotes(
  chains: ParsedChain[],
  answer: Pick<CombatSimulation, 'errors' | 'warnings'>,
  viewer: PlayerId = '',
): SimulationNotes {
  const notes: SimulationNotes = { errors: [], warnings: [], special: {} }
  const sort = (
    list: Array<OrdersPreviewError & { level?: DraftError['level'] }>,
    kind: 'errors' | 'warnings',
  ) => {
    for (const item of list) {
      if (item.source === 'special') {
        const house = (notes.special[item.player ?? viewer] ??= {
          errors: [],
          warnings: [],
        })
        house[kind].push({
          message: item.message,
          level: item.level,
          ...(item.line ? { line: item.line } : {}),
        })
      } else {
        notes[kind].push(placeMessage(chains, item))
      }
    }
  }
  sort(answer.errors, 'errors')
  sort(answer.warnings, 'warnings')
  return notes
}

/** Kinds of card the simulator can assume in a hand. */
export const HYPOTHETICAL_CARD_KINDS = [
  'slaughter',
  'ambush',
  'tunnel',
  'reinforcement',
  'assassination',
  'revolt',
] as const satisfies readonly CardKind[]

export type HypotheticalCardKind = (typeof HYPOTHETICAL_CARD_KINDS)[number]

/** Most cards one entry assumes (the server refuses more). */
export const MAX_HYPOTHETICAL_COUNT = 8

/** Adds `count` cards of `kind` to the house, merging with its entry of that kind. */
export function addHypotheticalCards(
  cards: CardHypothesisInput[],
  entry: { player: PlayerId; kind: HypotheticalCardKind; count: number },
): CardHypothesisInput[] {
  const count = Math.max(0, Math.floor(entry.count))
  if (count === 0) return cards
  const found = cards.find(
    (card) => card.player === entry.player && card.kind === entry.kind,
  )
  if (!found) {
    return [...cards, { ...entry, count: Math.min(count, MAX_HYPOTHETICAL_COUNT) }]
  }
  return cards.map((card) =>
    card === found
      ? { ...card, count: Math.min(card.count + count, MAX_HYPOTHETICAL_COUNT) }
      : card,
  )
}

/** The typed special orders of the houses that wrote something, in the order of `houses`. */
export function specialRequest(
  texts: Record<PlayerId, string>,
  houses: PlayerId[],
): CombatSpecialInput[] {
  return houses.flatMap((player) => {
    const text = (texts[player] ?? '').replace(/\r\n/g, '\n').trimEnd()
    return text.trim() === '' ? [] : [{ player, text }]
  })
}

/** Fields of one hypothesis row, as typed. */
export interface HypothesisRow {
  territory: string
  owner: string
  addNobles: string
  removeNobles: string
  troops: string
  attack: string
  support: string
}

export function emptyHypothesisRow(territory: string): HypothesisRow {
  return {
    territory,
    owner: '',
    addNobles: '',
    removeNobles: '',
    troops: '',
    attack: '',
    support: '',
  }
}

function signedInteger(value: string): number {
  const parsed = Number.parseInt(value.trim(), 10)
  return Number.isFinite(parsed) ? parsed : 0
}

function codes(value: string): string[] {
  return value
    .split(/[\s,;]+/)
    .map((code) => code.trim().toUpperCase())
    .filter((code) => code !== '')
}

/** Hypotheses of the filled rows; a row with nothing typed is no hypothesis. */
export function hypothesesRequest(rows: HypothesisRow[]): ArmyHypothesisInput[] {
  const hypotheses: ArmyHypothesisInput[] = []
  for (const row of rows) {
    const add = codes(row.addNobles)
    const remove = codes(row.removeNobles)
    const troops = signedInteger(row.troops)
    const attackModifier = signedInteger(row.attack)
    const supportModifier = signedInteger(row.support)
    if (
      add.length === 0 &&
      remove.length === 0 &&
      troops === 0 &&
      attackModifier === 0 &&
      supportModifier === 0
    ) {
      continue
    }
    hypotheses.push({
      territory: row.territory,
      ...(row.owner ? { owner: row.owner } : {}),
      nobles: { add, remove },
      ...(troops ? { troops } : {}),
      ...(attackModifier ? { attackModifier } : {}),
      ...(supportModifier ? { supportModifier } : {}),
    })
  }
  return hypotheses
}

/**
 * The intents of the typed chains of every house, as the simulation answered
 * them: one colour per house, the supports of the houses placed side by side.
 * The chains start from `state`, where their armies stand before the season
 * resolves, whatever map is drawn under them.
 */
export function simulationIntentions(
  map: MapData,
  state: StateData,
  chains: SimulatedChain[],
): Intention[] {
  const houses = [...new Set(chains.map((chain) => chain.player))]
  return assignSupportSlots(
    houses.flatMap((house) =>
      buildIntentions(
        map,
        state,
        house,
        draftOrdersByNoble(chains.filter((chain) => chain.player === house)),
        {
          includeInstalled: false,
          source: 'draft',
          color: state.players.find((player) => player.id === house)?.color,
        },
      ),
    ),
  )
}
