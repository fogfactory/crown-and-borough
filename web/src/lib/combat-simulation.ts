import type { DraftError } from '@/lib/draft-errors'
import { assignSupportSlots, buildIntentions, type Intention } from '@/lib/intent-overlay'
import { formatOrderLabel } from '@/lib/order-label'
import { ATTACK_CARDS } from '@/lib/order-suggestions'
import { stripNobleHeader } from '@/lib/order-text'
import { draftOrdersByNoble } from '@/lib/transfer-preview'
import type {
  ArmyHypothesisInput,
  CombatChainInput,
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
 * (a hostage noble's). A chain is its orders alone, with no noble's code: the
 * army on the origin of its first order carries it. Chains are separated by a
 * blank line.
 */
export function knownOrdersText(known: KnownOrders, territoryId: string): string {
  const { state, chainDrafts, submission, player } = known
  const blocks: string[] = []
  const nobleAt = (code: string) => state.nobles.find((noble) => noble.code === code)
  const involves = (code: string, body: string) =>
    nobleAt(code)?.location === territoryId || mentions(body, territoryId)

  const own = new Map<string, string>()
  // A submission of an earlier turn says nothing about this one.
  const current = submission && submission.turn === state.turn ? submission : null
  for (const chain of current?.chains ?? []) {
    own.set(chain.noble, stripNobleHeader(chain.noble, chain.text))
  }
  for (const [code, draft] of Object.entries(chainDrafts)) {
    if (draft.trim() !== '') own.set(code, stripNobleHeader(code, draft))
    else own.delete(code)
  }
  for (const [code, body] of own) {
    const noble = nobleAt(code)
    if (noble?.owner !== player || body.trim() === '' || !involves(code, body)) continue
    blocks.push(body)
  }

  for (const territory of state.territories) {
    const chain = territory.army?.chain
    // The chain in progress of any army the viewer knows, their own included:
    // unless a draft or a submission of its noble replaces it this turn.
    if (!chain?.noble || chain.visibility === 'hidden' || own.has(chain.noble)) continue
    const orders = (chain.orders ?? []).slice(chain.currentIndex ?? 0)
    if (orders.length === 0) continue
    const body = orders.map((order) => formatOrderLabel(order)).join('\n')
    if (involves(chain.noble, body) || territory.id === territoryId) {
      blocks.push(body)
    }
  }
  return blocks.join('\n\n')
}

/** A chain read from the textarea. */
export interface ParsedChain extends CombatChainInput {
  /** 1-based line of the textarea where the chain begins. */
  startLine: number
  /**
   * 1-based line of the textarea that each line of `text` comes from, the
   * server counting a virtual header as line 1 (it maps to the first line of
   * the chain): `lineNumbers[n - 1]` is the line of the server's line `n`.
   */
  lineNumbers: number[]
}

/**
 * Whether a line is a card order (specs/ordres-speciaux.md): a card play
 * (`P BO BLA FGR`) or a discard (`D C ...`), a comment aside.
 */
export function isCardLine(line: string): boolean {
  return /^(P|D\s+C)(\s|$)/i.test(line.split('#', 1)[0].trim())
}

/** An order line that belongs to no chain: it starts with no territory. */
export interface StrayLine {
  line: number
}

/**
 * The territories the army of a chain may stand on once `line` (an order of
 * the chain) is done: its origin, and the destinations of an attack or a
 * maneuver.
 */
export function orderExits(line: string): string[] {
  const words = line
    .split('#', 1)[0]
    .replace(/[()]/g, ' ')
    .trim()
    .toUpperCase()
    .split(/\s+/)
  const [origin, symbol, ...rest] = words
  if (!origin) return []
  if (symbol === 'A' && rest[0]) return [origin, rest[0]]
  if (symbol === 'M') return [origin, ...rest.map((word) => word.split(/[/+*]/, 1)[0])]
  return [origin]
}

/**
 * Splits the text of the simulator into chains, one per army: the orders belong
 * to the army standing on the territory they start from, whatever noble (or
 * none) commands it. A line goes on with the current chain when it starts
 * where the army of that chain may stand after its previous order (the target
 * of its attack, say: the orders of a chain are the successive seasons of one
 * army); any other line opens the chain of the army on its origin. A line that
 * holds only a noble code (a comment may follow) is an optional header: it
 * closes the current chain, and says nothing of who gives the orders. An empty
 * line before such a line tells two chains apart where the text is ambiguous
 * (`TTC A CHP`, then `CHP A BVA` for the army that stands on CHP): after it, a
 * line that starts on a territory holding another army opens that army's chain.
 * The chain
 * is keyed by its first territory and belongs to the house of the army there
 * (the viewer's when there is none); `text` holds the order lines without
 * header. A line with no territory before any chain is returned in `strays`.
 * The card lines (`isCardLine`) are no part of the chains: they come back in
 * `special`, the text with every other line blank, so that line numbers stay
 * those of `text`; in the chains they are blank lines.
 */
export function parseChainsText(
  state: StateData,
  text: string,
  viewer: PlayerId = '',
): { chains: ParsedChain[]; strays: StrayLine[]; special: string } {
  const nobles = new Set(state.nobles.map((noble) => noble.code.toUpperCase()))
  const territories = new Set(state.territories.map((item) => item.id.toUpperCase()))
  const typed = text.replace(/\r\n/g, '\n').split('\n')
  const specialLines: string[] = []
  const lines: string[] = []
  typed.forEach((line) => {
    const card = isCardLine(line)
    specialLines.push(card ? line : '')
    lines.push(card ? '' : line)
  })
  const special = specialLines.join('\n').trimEnd()
  const contentOf = (line: string) => line.split('#', 1)[0].trim()

  type Draft = ParsedChain & { lines: string[] }
  const chains: Draft[] = []
  const strays: StrayLine[] = []
  let current: Draft | undefined
  // Last line with content of the current chain.
  let lastContent: string | undefined
  // A line the typist left empty (a card line blanked above is not one).
  let afterBlank = false
  lines.forEach((line, index) => {
    const number = index + 1
    const content = contentOf(line)
    if (typed[index].trim() === '') afterBlank = true
    if (nobles.has(content.toUpperCase())) {
      current = undefined
      lastContent = undefined
      return
    }
    if (content !== '') {
      const origin = content.split(/\s+/, 1)[0].toUpperCase()
      const standsAnArmy = state.territories.some(
        (item) => item.id.toUpperCase() === origin && item.army,
      )
      const continues =
        lastContent !== undefined &&
        orderExits(lastContent).includes(origin) &&
        !(afterBlank && standsAnArmy && origin !== current?.noble)
      afterBlank = false
      if (!continues && territories.has(origin)) {
        const owner = state.territories.find((item) => item.id.toUpperCase() === origin)
          ?.army?.owner
        current = {
          noble: origin,
          player: owner ?? viewer,
          text: '',
          startLine: number,
          lineNumbers: [number],
          lines: [],
        }
        lastContent = undefined
        chains.push(current)
      } else if (!current) {
        strays.push({ line: number })
        return
      }
    }
    if (current) {
      current.lines.push(line)
      current.lineNumbers.push(number)
      if (content !== '') lastContent = line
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
    special,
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
}

function placeMessage(
  chains: ParsedChain[],
  message: {
    noble?: string
    line?: number
    message: string
    level?: DraftError['level']
    source?: string
  },
): DraftError {
  const base: DraftError = { message: message.message, level: message.level }
  if (message.source === 'special') {
    return message.line ? { ...base, line: message.line } : base
  }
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
 * the header, virtual or typed, as line 1), the others stay lineless. Those of
 * the card orders (source `special`) carry the line of the typed text, which is
 * the line of the textarea.
 */
export function placeSimulationNotes(
  chains: ParsedChain[],
  answer: Pick<CombatSimulation, 'errors' | 'warnings'>,
): SimulationNotes {
  const place = (list: Array<OrdersPreviewError & { level?: DraftError['level'] }>) =>
    list.map((item) => placeMessage(chains, item))
  return { errors: place(answer.errors), warnings: place(answer.warnings) }
}

/** Most a signed delta of a hypothesis goes up to, either way. */
export const HYPOTHESIS_LIMITS = { nobles: 8, troops: 99, modifier: 99 } as const

/** Fields of one hypothesis card: signed deltas, and the house of a new army. */
export interface HypothesisRow {
  territory: string
  owner: string
  nobles: number
  troops: number
  attack: number
  support: number
}

export function emptyHypothesisRow(territory: string): HypothesisRow {
  return { territory, owner: '', nobles: 0, troops: 0, attack: 0, support: 0 }
}

/** Whether the card changes anything: all deltas at zero is no hypothesis. */
export function hypothesisActive(row: HypothesisRow): boolean {
  return row.nobles !== 0 || row.troops !== 0 || row.attack !== 0 || row.support !== 0
}

/** Hypotheses of the cards that change something. */
export function hypothesesRequest(rows: HypothesisRow[]): ArmyHypothesisInput[] {
  return rows.filter(hypothesisActive).map((row) => ({
    territory: row.territory,
    ...(row.owner ? { owner: row.owner } : {}),
    nobles: row.nobles,
    ...(row.troops ? { troops: row.troops } : {}),
    ...(row.attack ? { attackModifier: row.attack } : {}),
    ...(row.support ? { supportModifier: row.support } : {}),
  }))
}

/** A card played on an attack, read from a card line: `P BO A B`, `P SO A - B`. */
export interface AttackCardPlay {
  card: string
  origin: string
  target: string
}

/** The plays of attack cards (slaughter, ambush, tunnel) of the card lines. */
export function attackCardPlays(special: string): AttackCardPlay[] {
  return special.split('\n').flatMap((line) => attackCardPlay(line) ?? [])
}

/** The play of attack card a single line makes, if it is one. */
export function attackCardPlay(line: string): AttackCardPlay | undefined {
  const [verb, card, origin, target, ...rest] = line
    .split('#', 1)[0]
    .trim()
    .toUpperCase()
    .split(/[\s-]+/)
  return verb === 'P' && card in ATTACK_CARDS && origin && target && rest.length === 0
    ? { card, origin, target }
    : undefined
}

/**
 * Puts on the attack intentions the code of the cards that the card lines
 * (`special`) play on them; a card naming no drawn attack is left out (the
 * server reports it on its line).
 */
export function withAttackCards(
  intentions: Intention[],
  special: string,
  skip: (intention: Intention) => boolean = () => false,
): Intention[] {
  const plays = attackCardPlays(special)
  if (plays.length === 0) return intentions
  return intentions.map((intention) => {
    if (intention.type !== 'attack' || skip(intention)) return intention
    const cards = plays
      .filter(
        (play) =>
          play.origin === intention.position && play.target === intention.targets?.[0],
      )
      .map((play) => play.card)
    return cards.length > 0 ? { ...intention, cards: [...new Set(cards)] } : intention
  })
}

/**
 * The intents of the typed chains of every house, as the simulation answered
 * them: one colour per house, the supports of the houses placed side by side.
 * The chains start from `state`, where their armies stand before the season
 * resolves, whatever map is drawn under them. The attacks that a card line
 * (`special`) names carry the code of the card (`withAttackCards`).
 */
export function simulationIntentions(
  map: MapData,
  state: StateData,
  chains: SimulatedChain[],
  special = '',
): Intention[] {
  const houses = [...new Set(chains.map((chain) => chain.player))]
  return assignSupportSlots(
    withAttackCards(
      houses.flatMap((house) =>
        buildIntentions(
          map,
          state,
          house,
          draftOrdersByNoble(chains.filter((chain) => chain.player === house)),
          {
            includeInstalled: false,
            byArmy: true,
            source: 'draft',
            color: state.players.find((player) => player.id === house)?.color,
          },
        ),
      ),
      special,
    ),
  )
}

/** The card line that plays `card` on the attack `origin` to `target`, as typed. */
export function attackCardLine(card: string, origin: string, target: string): string {
  return `P ${card} ${origin}${ATTACK_CARDS[card]?.dash ? ' - ' : ' '}${target}`
}

/**
 * Appends the card line to the text, or removes the lines that play the same
 * card on the same attack when it is already there.
 */
export function toggleAttackCard(
  text: string,
  card: string,
  origin: string,
  target: string,
): string {
  const lines = text.split('\n')
  const kept = lines.filter((line) => {
    const play = attackCardPlay(line)
    return !(play?.card === card && play.origin === origin && play.target === target)
  })
  if (kept.length < lines.length) return kept.join('\n')
  const base = text === '' || text.endsWith('\n') ? text : `${text}\n`
  return `${base}${attackCardLine(card, origin, target)}`
}
