export type Terrain = 'plain' | 'forest' | 'hill' | 'mountain' | 'swamp'

export type Season = 'spring' | 'summer' | 'autumn' | 'winter'

/**
 * Kind of turn: a regular season turn, the candidacy turn inserted before a
 * winter with an election (its season is that winter), or the winter itself.
 */
export type TurnPhase = 'regular' | 'candidacy' | 'winter'

export type InfraType = 'mill' | 'supply_depot' | 'castle' | 'village'

export type NobleStatus = 'free' | 'hostage' | 'dungeon'

export type CardKind =
  | 'fair_weather'
  | 'abundant_harvest'
  | 'revolt'
  | 'plague'
  | 'bad_weather'
  | 'famine'
  | 'seigneurial_tax'
  | 'tunnel'
  | 'ambush'
  | 'slaughter'
  | 'reinforcement'
  | 'assassination'
  | 'justice'

export type OrderType = 'attack' | 'support' | 'pillage' | 'maneuver' | 'transfer'

/** `counts` value of a maneuver destination written "+": every troop not sent elsewhere. */
export const MANEUVER_REST = -1

export type LiaisonMode = 'single' | 'loop'

export type Outcome = 'success' | 'failure' | 'invalid'

export type Progression = 'advanced' | 'retried' | 'broken' | 'consumed'

export type EventType =
  | 'movement'
  | 'fusion'
  | 'pillage'
  | 'retreat'
  | 'army_destroyed'
  | 'control_changed'
  | 'noble_movement'
  | 'capture'
  | 'noble_transfer'
  | 'transfer'
  | 'deck_draw'
  | 'deck_discard'
  | 'deck_restore'
  | 'calamity_scheduled'
  | 'deck_order_played'
  | 'calamity_applied'
  | 'calamity_canceled'
  | 'bonus_effect'
  | 'neutral_army_created'
  | 'army_revolt'
  | 'revolt_appeased'
  | 'revolt_noble_death'
  | 'plague_noble_death'
  | 'plague_noble_survived'
  | 'trial'
  | 'tunnel'
  | 'ambush'
  | 'slaughter'
  | 'reinforcement'
  | 'assassination'
  | 'justice'
  | 'assassination_revealed'
  | 'bad_weather_blocked'
  | 'famine_loss'
  | 'bad_weather_loss'
  | 'sacrifice'
  | 'famine'
  | 'card_canceled'
  | 'rumor'
  | 'fief_founded'
  | 'fief_assigned'
  | 'fief_annexed'
  | 'fief_split'
  | 'fief_rank_changed'
  | 'royal_accord'
  | 'fief_granted'
  | 'fief_conquered'
  | 'fief_vacated'
  | 'fief_dissolved'
  | 'fief_member_occupied'
  | 'fief_title_settled'
  | 'title_renounced'
  | 'fief_auto_assigned'
  | 'marriage'
  | 'marriage_refused'
  | 'marriage_dissolved'
  | 'noble_draw'
  | 'noble_discard'
  | 'dignity'
  | 'claim'
  | 'eon_unmasked'
  | 'eon_identity'
  | 'dignity_revealed'
  | 'inquiry'
  | 'trial_filed'
  | 'ritual'
  | 'excommunication'
  | 'excommunication_lifted'

export type PlayerId = string

export const NEUTRAL_PLAYER_ID = 'NEUTRAL'

/** Mirrors balance special_orders.hand_limit. */
export const DEFAULT_HAND_LIMIT = 6

export type GameStatus = 'playing' | 'finished'

export interface ProfileData {
  uid: string
  email: string
  displayName: string
  /** Last deployed version whose release notes the player acknowledged. */
  lastSeenVersion: string
  /** Opt-out from the release notes dialog. */
  hideReleaseNotes: boolean
  /** Email notification settings; absent from responses that predate them,
   * which means every notification is off. */
  notifications?: NotificationPreferences
}

export interface NotificationPreferences {
  /** Email when a new turn starts in one of the player's games. */
  newTurn: boolean
  /** Email when the player's house receives a private message. */
  privateMessage: boolean
  /** Email when another house writes in the public room. */
  publicMessage: boolean
  /** Skip the email when the player was active at the time of the event. */
  reduceWhenActive: boolean
  /** Language of the emails (fr or en); empty until a setting is saved. */
  language: string
}

/** Notification settings to change; omitted fields are left untouched. */
export type NotificationsUpdate = Partial<Omit<NotificationPreferences, 'language'>> & {
  language?: 'en' | 'fr'
}

export const NO_NOTIFICATIONS: NotificationPreferences = {
  newTurn: false,
  privateMessage: false,
  publicMessage: false,
  reduceWhenActive: false,
  language: '',
}

/** Release notes preferences to change; omitted fields are left untouched. */
export interface ReleaseNotesUpdate {
  lastSeenVersion?: string
  hideReleaseNotes?: boolean
}

/** Where a house stands for the current turn: nothing recorded, a draft, sealed orders. */
export type OrdersStatus = 'pending' | 'draft' | 'submitted'

export interface GameSlot {
  id: PlayerId
  name: string
  color: string
  /** The house sealed its orders (a draft does not count). */
  submitted: boolean
  /** Pending (En attente), draft (Esquissé) or sealed (Scellé): public, without the content. */
  ordersStatus: OrdersStatus
  /** Whether the current turn is still awaiting this player, per the server
   * (an eliminated player, or one with nothing left to submit this turn, is
   * never required even before they act). */
  required: boolean
  actorId?: string
  /** The account behind the house; absent in incognito games. */
  accountName?: string
  /** The house submitted orders: an incognito game keeps its name. */
  nameLocked?: boolean
}

/** A seed put to the vote of a lobby. */
export interface SeedCandidate {
  index: number
  seed: string
}

/** The pace the creator chose: a deadline at a time of day, or a duration per turn. */
export interface GameRhythm {
  mode: 'daily' | 'sliding'
  /** Daily mode: a deadline every this many days (1 to 7). */
  everyDays?: number
  /** Daily mode: "HH:MM" in `timezone`. */
  timeOfDay?: string
  /** Daily mode: IANA time zone of the creator. */
  timezone?: string
  /** Sliding mode: duration of a turn, in hours (1 to 720). */
  maxHours?: number
}

/** What an invitation lets a future member see of a game. */
export interface JoinPreview {
  name: string
  players: number
  seated: number
  started: boolean
  member: boolean
  seedCandidates: SeedCandidate[]
  /** Absent without a rhythm. */
  rhythm?: GameRhythm
}

/**
 * Wishes for the arms. Tinctures and charges (`none` stands for no charge)
 * sort into three zones: ranked (in order), last resort (`…Last`) and, for
 * whatever is named in neither, indifferent; one choice each for the charge colour,
 * the meuble (`none` for no meuble) and the meuble metal. Empty means
 * indifferent.
 */
export interface ArmsPreferences {
  /** Ranked tinctures, best first; the whole catalogue may be named. */
  tinctures: Tincture[]
  /** Tinctures only given when nothing else is free. */
  tincturesLast: Tincture[]
  charges: Array<Charge | 'none'>
  chargesLast: Array<Charge | 'none'>
  chargeColor: Metal | Tincture | ''
  meuble: Meuble | 'none' | ''
  meubleColor: Metal | Tincture | ''
}

/** The caller's own part of a game whose lobby is open. */
export interface GameLobby {
  /** Seeds put to the vote; empty when the creator imposed the seed. */
  seedCandidates: SeedCandidate[]
  /** Own ranking, candidate indexes best first; empty without a vote. */
  seedRanking: number[]
  /** House name entered so far. */
  houseName: string
  /** Own wishes for the arms, best first; an empty list means indifferent. */
  armsPreferences: ArmsPreferences
  /** The creator has not confirmed their own name and vote: the game waits. */
  awaitingCreator: boolean
}

export interface GameSummary {
  id: string
  name: string
  seed: string
  status: GameStatus
  winner?: PlayerId | null
  winners?: PlayerId[]
  minorWinner?: PlayerId | null
  currentPlayer?: PlayerId
  canInvite?: boolean
  inviteAvailable?: boolean
  spectator?: boolean
  /** Incognito game: houses carry placeholder names the players replace. */
  incognito?: boolean
  /** Incognito game only: every slot is taken, houses are drawn. */
  started?: boolean
  /** Incognito game only: how many slots are taken. */
  seated?: number
  /** Open lobby, as the caller sees it (REST detail only). */
  lobby?: GameLobby
  /** The game announces to a Discord webhook: its name and turn leave for a
   * third party (REST detail only; the URL is never exposed). */
  discordWebhook?: boolean
  /** Pace of the game; absent when the game has no deadline. */
  rhythm?: GameRhythm
  /** When the current turn resolves by itself (ISO, UTC); absent without a rhythm. */
  turnDeadline?: string
  players: GameSlot[]
  turn: number
  /** Calendar year (1-based); the turn number also counts the candidacy turns. */
  year?: number
  season: Season
  phase?: TurnPhase
  yearCount?: number
  scores?: Record<PlayerId, ScoreBreakdown>
  revision: number
  updatedAt?: string
}

export interface GameViewDocument {
  gameId: string
  uid: string
  revision: number
  turn: number
  season: Season
  state: StateData
  updatedAt?: string
}

export type Point = [number, number]

export interface Army {
  owner: PlayerId
  size: number
  chain: Chain | null
  /**
   * Set by last turn's ravitaillement when this army's demand went unmet: it
   * fights at no more than starvingStrength this turn, until ravitaillement
   * re-evaluates it at this same turn's own end (issue #208).
   */
  starving?: boolean
  /** Force ceiling of a starving army (absent when zero). */
  starvingStrength?: number
}

/** What a maneuver sends to one destination, as planned by the server. */
export interface ManeuverLeg {
  target: string
  troops: number
  /** Nobles travelling with the troops. */
  nobles?: string[]
  /** A `*` takes nobles that are not known yet (later orders of a chain). */
  anyNobles?: boolean
  /** The order sheet (the chain) follows this group. */
  carriesChain?: boolean
}

export interface Order {
  type: OrderType
  position: string
  targets?: string[]
  /** Troops per target of a maneuver (M); MANEUVER_REST stands for "+". */
  counts?: number[]
  /** The legs of a maneuver: the origin first when troops stay, then each destination. */
  legs?: ManeuverLeg[]
  nobleAssignments?: Record<string, string[]>
  liaison: LiaisonMode
  amount?: number
  /** Troops an attack wagers (sacrifice). */
  stake?: number
  /** Cells of a transfer from its position to its destination, set at reception. */
  path?: string[]
}

export interface Chain {
  visibility?: 'known' | 'hidden'
  noble?: string
  currentIndex?: number
  orders?: Order[]
}

export interface Infrastructure {
  type: InfraType
  level: number
  /** Only ever true on a village fortified by `C C` (#193). */
  fortified?: boolean
  /** A pillaged castle or an unfortified level-0 village. */
  ruined?: boolean
}

export interface Noble {
  id: string
  code: string
  name: string
  /** First name alone, for short labels. */
  firstName?: string
  owner: PlayerId
  location: string
  status: NobleStatus
  sex?: 'male' | 'female'
  /** Turn the noble was recruited; sent to its owner only (0 or absent for a founder). */
  placedTurn?: number
  /** Code of the spouse while the marriage is active (both spouses alive). */
  spouse?: string
  /** Permanent public distinctions the noble carries. */
  dignities?: Dignity[]
  /** Highest religious title held, if any. */
  religiousTitle?: ReligiousTitle
  /** Private identity replaced by a D'Éon; sent to its owner only. */
  secret?: { code: string; name: string; sex: 'male' | 'female' }
  /**
   * Codes of the nobles whose assassination this noble commissioned; sent only
   * to the viewers who know the link (the card's player and those who
   * inquired on the victim or on this noble).
   */
  commissioned?: string[]
}

export type ReligiousTitle = 'bishop' | 'cardinal' | 'pope'

/** A bishopric is a region of the map; `bishop` is a noble code, absent when vacant. */
export type ForecastEffectKind =
  | 'famine'
  | 'famine_canceled'
  | 'abundant_harvest'
  | 'bad_weather'
  | 'bad_weather_canceled'
  | 'fair_weather'

export interface ForecastEffect {
  kind: ForecastEffectKind
  region: string
  /** R of territory, village and mill income the effect adds (+) or costs (−) the viewer. */
  income?: number
  /** Terrain rations the effect adds (+) or costs (−) the viewer. */
  rations?: number
}

export interface Bishopric {
  region: string
  name: string
  territories: string[]
  bishop?: string
  /** Codes of the abbesses whose abbey stands in the bishopric. */
  abbesses?: string[]
}

/** A noble the pope can excommunicate; `blocker` must be lifted first. */
export interface ExcommunicationTarget {
  code: string
  blocker?: string
}

/** Connected controlled territories where a fief can be founded. */
export interface FiefSite {
  territories: string[]
  castles: string[]
  edges: FiefEdge[]
}

/** A crossable border inside a fief site, with `from` < `to`. */
export interface FiefEdge {
  from: string
  to: string
}

/** One of the viewer's fiefs with a titulaire, and what `T X` / `T R` can do for it. */
export interface FiefAid {
  capital: string
  holder: string
  title: FiefTitle
  territories: string[]
  /** Free territories next to the fief held by an army of the viewer alone. */
  annexable: string[]
  /** Title a `T R` would confer; absent when the fief cannot rise. */
  nextTitle?: FiefTitle
  rankCost: number
}

/** Territories a split `T F` can detach from one fief of the viewer (never its capital). */
export interface SplitSite {
  capital: string
  title: FiefTitle
  /** Largest group a `T F` can detach from this fief. */
  maxGroup: number
  territories: string[]
  castles: string[]
  edges: FiefEdge[]
}

/** Winter orders that can succeed for the viewer, with their prices. */
export interface WinterAids {
  excommunicable: ExcommunicationTarget[]
  liftable: string[]
  buyableCardinals: string[]
  cardinalCost: number
  /** The viewer's cardinals and pope able to order an inquiry. */
  inquirers: string[]
  /** R an inquiry costs, per noble code. */
  inquiryCosts: Record<string, number>
  /** The viewer's cardinals able to back a trial (`J`) order. */
  trialJudges: string[]
  /** Active marriages the viewer can ask to dissolve (`X D noble`). */
  dissolvable?: { noble: string; spouse: string }[]
  fiefSites: FiefSite[]
  fiefCostPerTerritory: number
  ownFiefs?: FiefAid[]
  annexCostPerTerritory?: number
  /** The viewer's fiefs a split `T F` can cut a group from. */
  splitSites?: SplitSite[]
  splitCostPerTerritory?: number
  rankCostPerTerritory?: number
  /** The viewer's ladies able to perform a ritual (one entry per ritual dignity), with the region it would hit. */
  rituals: Array<{ noble: string; dignity: RitualDignity; region: string }>
  /** Present when the viewer holds the royal powers (king's player, or regent's). */
  royal?: { issuer: string; ordersPerWinter: number }
}

/** A candidacy declared for an election, public. */
export interface Candidacy {
  kind: 'bishop' | 'pope' | 'king'
  region?: string
  /** Seed village the orders name (bishop elections only). */
  seat?: string
  /** Trigram of the candidate. */
  noble: string
  nobleName: string
  owner: PlayerId
}

/** An election the winter announces, read for the viewing player. */
export interface OpenElection {
  kind: 'bishop' | 'pope' | 'king'
  region?: string
  /** Seed village the orders name (bishop elections only). */
  seat?: string
  /** Voices an absolute majority needs; absent for a relative majority. */
  required?: number
  /** Least voices a winner needs (royal election only). */
  minVotes?: number
  /** The viewer's own voices in this election. */
  voices: number
  /** What gives the viewer those voices. */
  voiceSources: VoiceSource[]
  /**
   * The viewer's nobles who may stand (candidacy turn), or who stand
   * (winter, the candidacies they declared).
   */
  candidates: Array<{ code: string; name: string; owner: PlayerId }>
  /**
   * Candidacy turn: every noble who may stand. Winter: the declared
   * candidates only, the pool a vote can name.
   */
  eligible: Array<{ code: string; name: string; owner: PlayerId }>
}

export interface VoiceSource {
  kind: 'seat' | 'territory' | 'title' | 'abbey' | 'fief'
  territory?: string
  noble?: string
  nobleName?: string
  title?: 'bishop' | 'cardinal' | 'pope'
  votes: number
}

export interface Excommunication {
  noble: string
  reason: 'ex_officio' | 'papal'
  turn: number
}

/** A permanent distinction played on a noble (bastard and the dignities of the ladies). */
export type Dignity =
  | 'bastard'
  | 'd_arc'
  | 'castellan'
  | 'abbess'
  | 'herbalist'
  | 'astrologer'
  | 'd_eon'
  | 'correspondent'
  | 'spy'
  | 'poisoner'
  | 'witch'
  | 'enchantress'
  | 'cardinal'

/** The dignities that order a winter ritual (`D S`, `D E`, `D A`). */
export type RitualDignity = 'witch' | 'enchantress' | 'astrologer'

export type NobleCardKind = 'noble' | 'dignity' | 'claim'

/** One card of the viewer's own noble hand (never other players' hands). */
export interface NobleCard {
  id: string
  kind: NobleCardKind
  /** Code typed in `R N CCC XXX` / `D N NNN CCC`. */
  code: string
  /** Set on noble cards only. */
  name?: string
  sex?: 'male' | 'female'
  /** Set on dignity cards only. */
  dignity?: Dignity
}

export interface Territory {
  id: string
  name: string
  terrain: Terrain
  village: boolean
  points: Point[]
  /** The border with each neighbor, tagged with what it allows. */
  borders: MapBorder[]
}

/**
 * What a border allows: `none` is a plain border (attack, support and
 * manoeuvre), a marsh allows support and manoeuvre, a lake manoeuvre only and
 * mountains nothing.
 */
export type BorderKind = 'none' | 'marsh' | 'lake' | 'mountains'

export interface MapBorder {
  id: string
  kind: BorderKind
}

export interface Region {
  id: string
  /** Name of the bishopric: the commune of its seed territory. */
  name?: string
  seed: string
  territories: string[]
}

export type FiefTitle = 'barony' | 'county' | 'marquisate' | 'duchy'

/**
 * A fief is addressed by its capital's trigram: no internal fief id is ever
 * exposed by the server (titres.md, issue #194). `territories` lists the
 * whole group in constitution order, capital first. `holder` is the
 * titulaire noble's code, absent when the fief is vacant. `projectedIncome`
 * sums the next action turn's territory income forecast over every member
 * territory: the fief's own income projection, distinct from the capital
 * territory's own `projectedIncome` since it also receives every other
 * member's income (titres.md, #196).
 */
export interface Fief {
  capital: string
  title: FiefTitle
  territories: string[]
  owner: PlayerId
  holder?: string
  /** Code of the noble a usurpation ousted (`holder` is then the usurper); its title has no game effect. */
  exiled?: string
  /** Vacant fief returned to the crown player; only a `W G` order grants it. */
  crown?: boolean
  projectedIncome?: number
}

/**
 * A vertex shared by two territories that have no frontier in common: they
 * touch only at that point. A lake contact lets an army manoeuvre from one to
 * the other (a shortcut), a mountains contact allows nothing.
 */
export interface CornerContact {
  point: Point
  /** Territory codes, sorted. */
  between: [string, string]
  /** The most restrictive kind among the pairs touching at the vertex. */
  kind: 'lake' | 'mountains'
}

export interface MapData {
  territories: Territory[]
  regions?: Region[]
  /** Absent or null on maps stored before the field existed. */
  cornerContacts?: CornerContact[] | null
  /**
   * Mean territory area, in map pixels, the annotations are designed for.
   * Absent on maps stored before the field existed (1000x700, 52 territories).
   */
  referenceMeanTerritoryArea?: number
}

/** A candidate map of the lobby: the territories holding the start castles, as a set. */
export type CandidateMapData = MapData & { starts: string[] }

export const TINCTURES = [
  'gules',
  'azure',
  'vert',
  'purpure',
  'sable',
  'tenne',
  'celeste',
  'murrey',
  'pers',
  'rose',
  'sanguine',
  'turquoise',
] as const
export type Tincture = (typeof TINCTURES)[number]
export const METALS = ['or', 'argent'] as const
export type Metal = (typeof METALS)[number]
export const CHARGES = [
  'bend',
  'fess',
  'chevron',
  'cross',
  'saltire',
  'pale',
  'chief',
  'bordure',
  'canton',
  'pile',
  'lozenge',
  'pall',
] as const
export type Charge = (typeof CHARGES)[number]
export const MEUBLES = [
  'eagle',
  'hawk',
  'steelwing',
  'dove',
  'ermine',
  'bat',
  'fleur_de_lis',
  'bowen_knot',
  'triquetra',
  'gothic_cross',
  'scales',
  'horseshoe',
  'cornucopia',
  'barbed_sun',
  'lion',
  'dragon',
  'stag',
  'wolf',
  'bear',
  'boar',
  'unicorn',
  'tower',
] as const
export type Meuble = (typeof MEUBLES)[number]

/** What a lobby wish may name: the catalogues plus the explicit "none", and the colours of a charge or a meuble. */
export const CHARGE_CHOICES: readonly (Charge | 'none')[] = [...CHARGES, 'none']
export const MEUBLE_CHOICES: readonly (Meuble | 'none')[] = [...MEUBLES, 'none']
export const COLOUR_CHOICES: readonly (Metal | Tincture)[] = [...METALS, ...TINCTURES]

/**
 * A house's coat of arms: a field of a tincture, a charge, a meuble on the
 * shield. `metal` is the metal deduced from the field: the charge takes it
 * unless `chargeColor` says otherwise, and the meuble unless `meubleColor`
 * does. `charge` is absent for a plain field and `meuble` for a house without
 * one (every game created before meubles existed).
 */
export interface Arms {
  field: Tincture
  metal: Metal
  charge?: Charge
  /** A metal or a tincture; absent: the charge is drawn in `metal`. */
  chargeColor?: Metal | Tincture
  meuble?: Meuble
  /** A metal or a tincture; absent: the meuble is drawn in `metal`. */
  meubleColor?: Metal | Tincture
}

export interface Player {
  id: PlayerId
  name: string
  color: string
  /** Absent from games created before arms existed. */
  arms?: Arms
  /** Embassy tokens of the house, public: a card gift (`G KIND Pn`) spends one. */
  embassyTokens?: number
  /** Nobles of the house, its current cap (raised by its bastards) and the highest cap. */
  nobleCount?: number
  nobleLimit?: number
  nobleLimitMax?: number
  capitalTerritory?: string
  /** Territory income projected for the next action turn (never in winter). */
  projectedIncome?: number
  /**
   * Mill production projected for the next action turn, credited to the
   * player's own settlements and self-supplied mills (never in winter).
   * Since issue #195, each mill credits exactly one destination (its
   * adjacent castle under the same control, else its adjacent village, else
   * itself), so this is the sum of what the player's own territories will
   * receive.
   */
  projectedMillIncome?: number
  /** Rent of the king or of the queen the player receives each action turn. */
  projectedRoyalRent?: number
  /** Codes of the player's living nobles in line-of-succession order. */
  succession?: string[]
  /**
   * Net rations every army the player controls will draw from stock or the
   * supply network beyond what its own territory already produces for it,
   * projected for the next action turn (never populated in winter).
   */
  projectedConsumption?: number
  /**
   * Armies behind projectedConsumption, largest first: only those drawing
   * rations from a stock or the supply network. Their rations sum to
   * projectedConsumption.
   */
  consumingArmies?: ArmyConsumption[]
  /**
   * Armies that would starve next action turn if nothing changes before
   * resolution: an estimate only because orders aren't submitted yet and an
   * undrawn calamity card is never reflected (see ArmyRisk).
   */
  armiesAtRisk?: ArmyRisk[]
}

/** One army drawing rations from a stock or the supply network. */
export interface ArmyConsumption {
  territoryId: string
  size: number
  rations: number
}

/**
 * One army the famine risk forecast flags as starving, addressed by its
 * territory like the rest of the app addresses armies. Deficit is the
 * ration shortfall that goes unmet, not a troop count. suppliedStrength is
 * the size the army's rations can feed; expectedLoss is what it sheds this
 * turn when it was already starving (all of its troops when suppliedStrength
 * is zero).
 */
export interface ArmyRisk {
  territoryId: string
  size: number
  deficit: number
  suppliedStrength: number
  expectedLoss: number
  /** Infrastructure an already starving army pillages on its territory. */
  pillageInfrastructure?: InfraType
  /** The pillage covers the demand and spares every troop. */
  savedByPillage?: boolean
}

export interface ScoreBreakdown {
  /** Absent on report snapshots recorded before issue #251. */
  titles?: number
  /** Marriage influence bonus; absent before issue #252. */
  alliance?: number
  /** Bonus from the titles of the hostages held. */
  hostages?: number
  /** Share brought by the active-head spouse's house. */
  ally?: number
  total: number
}

export interface PlayerVictory {
  mode: 'solo' | 'alliance'
  required: number
  partner?: PlayerId
}

export interface VictoryStatus {
  soloThreshold: number
  allianceThreshold: number
  players: Record<PlayerId, PlayerVictory>
}

export interface TerritoryState {
  id: string
  owner: PlayerId | null
  resources: number
  army: Army | null
  infrastructures: Infrastructure[]
  /** Territory income this territory would yield next action turn. */
  projectedIncome?: number
  /** Where that income would land: the owner's capital or its fallback. */
  incomeDestination?: string
  /** Present only on a mill's own territory: its projected production. */
  millProduction?: number
  /**
   * Present only on a mill's own territory: where that production would
   * land (the nearest village or castle in range under the same control,
   * else itself, in which case this equals `id`).
   */
  millDestination?: string
}

export type MarriageCategory = 'head' | 'secondary'

/** A concluded marriage; it outlives its spouses but is inactive once one dies. */
export interface Marriage {
  nobleA: string
  nobleB: string
  turn: number
  /** False once a spouse has died. */
  active?: boolean
  /** Only set for an active alliance. */
  category?: MarriageCategory
  weight?: number
  /** Players for whom this marriage is the active head. */
  activeHeadFor?: PlayerId[]
  /** For each house this is the active head of: the marriage that would take over if it ended. */
  headSuccessors?: Array<{
    player: PlayerId
    marriage?: { nobleA: string; nobleB: string }
  }>
}

/** A pretension staked by `heir` on the titles of `target`. */
export interface Claim {
  heir: string
  target: string
  spouse: string
  turn: number
  wifeSide?: boolean
  /** Position among the claims on the same target; 1 inherits first (0 once ended). */
  rank: number
  /** The claim ended: kept, like an ended marriage, with how and when. */
  ended?: boolean
  endedTurn?: number
  outcome?: 'honoured' | 'lapsed' | 'renounced'
}

export interface StateData {
  turn: number
  /** Houses the current turn waits for. */
  required?: PlayerId[]
  season: Season
  /** Kind of turn; on the candidacy turn the season is the winter it precedes. */
  phase: TurnPhase
  year?: number
  yearCount?: number
  scores?: Record<PlayerId, ScoreBreakdown>
  victory?: VictoryStatus
  finished?: boolean
  winner?: PlayerId | null
  winners?: PlayerId[]
  minorWinner?: PlayerId | null
  players: Player[]
  territories: TerritoryState[]
  nobles: Noble[]
  fiefs?: Fief[]
  marriages?: Marriage[]
  deceased?: DeceasedNoble[]
  claims?: Claim[]
  bishoprics?: Bishopric[]
  cardinals?: string[]
  pope?: string
  /** Code of the noble who holds the crown; absent while the throne is vacant. */
  king?: string
  /** Code of the queen, a dowager queen included. */
  queen?: string
  /** The queen is not the spouse of the king in place (widow of a former king). */
  queenDowager?: boolean
  excommunicated?: Excommunication[]
  specialHand?: CardKind[]
  /** Winter only: next calamities of the draw pile, revealed by a free astrologue (up to 4). */
  calamityForecast?: CardKind[]
  /** Candidacies declared during the candidacy turn, public and binding. */
  candidacies?: Candidacy[]
  /**
   * Candidacy turn: the elections called, with the nobles who may stand.
   * Winter: the elections with at least one declared candidate.
   */
  openElections?: OpenElection[]
  /** Outside winter: the territories a Révolte card can be played on. */
  revoltTargets?: string[]
  /** Outside winter: the paid appeasement of a rebel army of n troops costs base^n R. */
  appeasementCostBase?: number
  /** Winter only: the possible winter orders of the viewer. */
  winterAids?: WinterAids
  /** Troop cap, troop total and (winter) troops marked per army, of every house. */
  troopCaps?: Record<PlayerId, TroopCapStatus>
  nobleHand?: NobleCard[]
  /** Cards left in the shared noble draw pile. */
  nobleDeckSize?: number
  /** Cards left in the shared special draw pile (bonus cards and calamities). */
  specialDeckSize?: number
  /** Whole content of the special deck (pile, discard, hands), by card kind. */
  specialDeckCards?: Array<{ kind: CardKind; count: number }>
  /** Whole content of the noble deck (pile, discard, hands, cards in play, reserve): each distinct card and its copies. */
  nobleDeckCards?: Array<Omit<NobleCard, 'id'> & { count: number }>
  /** Shared hand limit (special + noble cards); the client falls back to DEFAULT_HAND_LIMIT when absent. */
  handLimit?: number
  activeRegionEffects?: ActiveRegionEffect[]
  /**
   * Weather effects behind the income, mill and ration forecast (the
   * calamity of the season, what the drafted bonus cards cancel or add).
   */
  forecastEffects?: ForecastEffect[]
  announcements?: AnnouncementReport[]
  /** Grid and supply line layers of the next action turn; absent in winter. */
  supplyGrid?: SupplyGrid
}

/** Projected supply network, for every player (action turns only). */
export interface SupplyGrid {
  grids: Array<{
    owner: PlayerId
    /** Castles, villages, supply depots and the capital of the grid. */
    nodes: string[]
    /** Nodes and the bare territories of the owner that link them. */
    cells: string[]
    /** Links of two cells; `via` lists the uncontrolled territories a link crosses. */
    links: Array<{ a: string; b: string; via?: string[] }>
  }>
  /** Adjacent nodes that carry no supply: two players' nodes, or a node and a neutral settlement. */
  inactive: Array<{ a: string; b: string; via?: string[] }>
  /**
   * Cells that would belong to `owner`'s grid but for the army of `by`;
   * `neighbors` are the cells of the grid the army separates from it.
   */
  cuts: Array<{
    owner: PlayerId
    node: string
    by: PlayerId
    /** The cell carries a node of `owner`: it stays one, cut off from every grid. */
    isNode: boolean
    neighbors: string[]
  }>
  mills: Array<{ mill: string; destination: string }>
  lines: ArmySupplyLine[]
}

/** The supply of the army standing on `army`. */
export interface ArmySupplyLine {
  owner: PlayerId
  army: string
  /** Rations the army asks of the grid, its local rations counted; 0 when they suffice. */
  need: number
  /** Part of `need` the stocks in reach cannot cover. */
  missing: number
  /** Stocks taken from; a zero amount marks the nearest stock of an army with no need. */
  draws: Array<PathedStock & { amount: number }>
  /** Stocks out of reach because an army of `by` holds `at`, on the `path` from `source` to the army. */
  cuts: Array<PathedStock & { at: string; by: PlayerId }>
}

/** A stock an army reaches along the cells of `path`, from `source` to the army. */
export interface PathedStock {
  source: string
  path: string[]
}

export interface ActiveRegionEffect {
  kind: CardKind
  regionSeed: string
  season: Season
  year: number
}

export interface AnnouncementReport {
  kind: CardKind
  season: Season
  region: string
  year: number
  ritual?: boolean
}

export interface WinterCosts {
  castle: number
  millLevels: number[]
  troop: number
  supplyDepot: number
}

export interface SupplyLine {
  kind: 'army' | 'source'
  territory: string
  armyOwner: PlayerId
  armySize: number
  terrainProduction: number
  /** Terrain rations removed by the current season's famine. */
  famineRations?: number
  /** Rations added by a regional bonus card. */
  bonusRations?: number
  localProduction: number
  rations: number
  totalDemand: number
  demand: number
  source: string | null
  distance: number
  reachable: string[]
  /** Reachable with every enemy army ignored (contains `reachable`). */
  potential?: string[]
  selfSupplied: boolean
}

export interface TransferLine {
  kind: 'transfer'
  source: string
  target: string
  armyOwner: PlayerId
  recipientArmy?: string
  path: string[]
  reachable: boolean
  reason?: string
  /** Cells of the path where an army of a third player would take the stock. */
  interceptions?: string[]
  distance?: number
  reachableTerritories: string[]
}

export interface ChainSubmission {
  player: PlayerId
  noble: string
  text: string
}

export interface WinterSubmission {
  player: PlayerId
  lines: string
}

export interface DeckSubmission {
  text: string
}

export interface OrdersInput {
  chains: ChainSubmission[]
  winter: WinterSubmission[]
  special: DeckSubmission[]
}

export interface SubmittedChain {
  noble: string
  text: string
}

export interface SubmittedWinter {
  lines: string
}

export interface MySubmissionResponse {
  turn: number
  season: Season
  status: OrdersStatus
  chains: SubmittedChain[]
  winter?: SubmittedWinter
  /** The special-card sheet, outside winter (in winter it is part of `winter`). */
  special?: { text: string }[]
}

export interface SubmittedPlayerOrders {
  player: PlayerId
  chains: SubmittedChain[]
  winter?: SubmittedWinter
  /** Server dry run of this submission, used to draw the observer overlay. */
  preview?: OrdersPreview
}

/** Error found by the server in a draft; line numbers include the noble header. */
export interface OrdersPreviewError {
  player?: PlayerId
  noble?: string
  line?: number
  /** Draft that holds the error. */
  source: 'chain' | 'winter' | 'special'
  code: string
  message: string
}

/**
 * Notice of a draft the server accepts. `error`: the engine will reject the
 * line; `warning`: the order may not run as written; `note`: a possibly
 * intended situation. On a winter line `code` is the engine rejection reason.
 */
export interface OrdersPreviewWarning extends OrdersPreviewError {
  level: 'warning' | 'note' | 'error'
}

/** Order lines of one drafted chain that the server could parse. */
export interface ChainPreview {
  noble: string
  orders: Order[]
}

export type WinterLineStatus = 'applied' | 'rejected' | 'invalid' | 'discard'

/**
 * Simulated outcome of one winter line. `reason` is an engine rejection
 * reason; `message` explains a line that does not parse.
 */
export interface WinterLinePreview {
  line: number
  status: WinterLineStatus
  type?: WinterOrderType
  territory?: string
  /** Present only for `found_fief`: the whole group, capital first. */
  territories?: string[]
  source?: string
  target?: string
  amount?: number
  infrastructure?: 'mill' | 'castle' | 'supply_depot'
  level?: number
  noble?: string
  cost?: number
  /** Where `cost` is taken from, in payment order (the `-X (line)` icons). */
  debits?: Array<{ territory: string; amount: number }>
  /** Stocks that can pay the line, nearest to its territory first. */
  payers?: string[]
  reason?: string
  message?: string
  /** Index in `winterCost.grids` of the grid that pays the line (several grids only). */
  grid?: number
}

/** One stock through the end of the simulated winter. */
export interface WinterStockStep {
  territory: string
  before: number
  afterSheet: number
  /** Moved by the repatriation: negative when sent to the capital, positive when received. */
  repatriated: number
  /** Moved by the handout: positive when received, negative when given. */
  handout: number
  /** The stock the conservation divides. */
  beforeConservation: number
  /** What the conservation keeps. */
  after: number
  /** Index in `winterCost.grids` of the grid holding the stock (several grids only). */
  grid?: number
}

/** Server dry run of the current player's draft (`POST .../orders/preview`). */
export interface OrdersPreview {
  errors: OrdersPreviewError[]
  /** Non-blocking notices: the submission is accepted but may not run as written. */
  warnings?: OrdersPreviewWarning[]
  chains: ChainPreview[]
  winter: WinterLinePreview[]
  /** Card orders (`R N`, `C N`, `D N`) and malformed lines of the special orders, outside winter. */
  special?: WinterLinePreview[]
  /** Winter only: the troop cap once the drafted sheet has run; `vanish` troops would disappear. */
  troopCap?: {
    cap: number
    total: number
    vanish: number
    /** Troops that would vanish, by army territory. */
    marked?: Record<string, number>
    /** The cap term by term; `breakdown.total` is `cap`. */
    breakdown?: TroopCapBreakdown
    /** Armies that would vanish, in the order of the list frozen at the opening of winter. */
    armies?: TroopCapMarkedArmy[]
  }
  winterCost?: {
    spent: number
    given?: number
    available: number
    /** Player stock after the simulated winter's conservation. */
    conserved: number
    /** Each stock through the end of the simulated winter. */
    stocks?: WinterStockStep[]
    /** The winter stock divisor: a stock keeps its half, rounded up. */
    divisor?: number
    /** Every supply grid when there are several; `available` is the total of all of them. */
    grids?: Array<{
      /** Names the grid: its best-ranked node. */
      root: string
      nodes: string[]
      /** The grid of the player's capital. */
      capital?: boolean
      spent: number
      given?: number
      available: number
      /** What each sheet line takes from the grid. */
      lines?: Array<{ line: number; spent?: number }>
    }>
  }
}

export interface SubmittedOrdersResponse {
  turn: number
  season: Season
  submissions: SubmittedPlayerOrders[]
}

export interface OrdersResponse {
  status: 'draft' | 'pending' | 'resolved'
  player?: PlayerId
  submitted: PlayerId[]
  remaining: PlayerId[]
  report?: TurnReport
  state: StateData
  /** Houses the turn after this response waits for (as `required` of the state). */
  required?: PlayerId[]
  revision?: number
  resolved?: boolean
  forced?: boolean
  rhythm?: GameRhythm
  /** Deadline of the turn the game is at after this response. */
  turnDeadline?: string
}

export interface ReceptionReport {
  player: PlayerId
  noble: string
  /** Full display name of the noble; `noble` is its trigram. */
  nobleName?: string
  received: boolean
  reason?: string
  reasonKey?: string
  reasonArgs?: unknown[]
}

export interface ReportHeader {
  year: number
  season: Season
  /** Absolute turn, candidacy turns included. */
  turn: number
  phase: TurnPhase
}

export interface ReportArmy {
  id: string
  owner: PlayerId
  territory: string
  size: number
}

export interface ReportNoble {
  kind?: EventType
  noble: string
  code?: string
  name?: string
  owner?: PlayerId
  army?: string
  territory?: string
  source?: string
  destination?: string
  previousStatus?: NobleStatus
  status?: NobleStatus
  captor?: PlayerId
}

export interface ReportInfrastructure {
  id: string
  type: InfraType
  level: number
  territory: string
}

export interface PlayerReport {
  id: PlayerId
  name: string
  scoreBefore?: ScoreBreakdown
  scoreAfter?: ScoreBreakdown
  resourcesBefore: number
  resourcesAfter: number
  controlledBefore: number
  controlledAfter: number
  armies: ReportArmy[]
  nobles: ReportNoble[]
  infrastructures: ReportInfrastructure[]
}

/**
 * `fief` and `title` are set together, distinguishing a fief's income line
 * from a player's non-fief income to the same `destination`: a fief whose
 * capital happens to also be the player's own capital still gets its own
 * line (titres.md, #196). `fief` is the trigram of the fief's capital,
 * equal to `destination` for that line.
 */
export interface IncomeReport {
  owner: PlayerId
  /** Seed of the region a line outside any fief groups. */
  region?: string
  /** Members of a fief line, capital first. */
  fiefTerritories?: string[]
  /** Villages of level 1 and above, with the income each brings. */
  villageIncome?: Array<{ territory: string; level: number; amount: number }>
  /** What the territories bring, villages apart; absent when zero. */
  territoryAmount?: number
  /** Territories whose rent was lost to an occupation, with what each would have paid. */
  lostRents?: Array<{ territory: string; amount: number }>
  /** 'rent' for a fief's line, 'occupation' for an occupation income line. */
  kind?: 'rent' | 'occupation'
  destination?: string
  fief?: string
  title?: FiefTitle
  territories: number
  villages: number
  base: number
  bonus?: number
  suppressed?: number
  credited: number
  stockAfter?: number
  lost?: boolean
  /** Royal flow: royal tax supplement or the king's / queen's rent. */
  source?: 'royal_tax' | 'royal_rent_king' | 'royal_rent_queen'
  /** For a royal tax supplement, the capital of the taxed fief. */
  taxed?: string
}

/**
 * One mill's harvest-and-weather-adjusted production and its single
 * beneficiary this turn (see issue #195): the adjacent castle or village
 * under the mill's own control, or the mill's own territory when none
 * qualifies (in which case `destination` equals `territory`). `suppressed`
 * is the production lost to bad weather instead.
 */
export interface MillReport {
  territory: string
  owner?: PlayerId
  /** Capital of the fief holding the mill, and the seed of its region. */
  fief?: string
  region?: string
  level: number
  destination: string
  production: number
  bonus?: number
  suppressed?: number
  /** Production handed over to the players tithing the mill's bishopric. */
  tithed?: number
}

/** Mill production a tithing player collects at its capital. */
export interface TitheIncomeReport {
  region: string
  owner: PlayerId
  capital: string
  amount: number
}

export interface ProductionReport {
  territory: string
  region?: string
  owner?: PlayerId
  terrainRations: number
  bonusRations?: number
  suppressedRations?: number
  baseProduction?: number
  millProduction?: number
  bonusProduction?: number
  suppressedProduction?: number
  produced: number
  sentToRations?: Record<string, number>
  stockBefore?: number
  stockConsumed?: number
  stockAfter?: number
}

export interface ConsumptionReport {
  army: string
  owner: PlayerId
  territory: string
  source?: string
  size: number
  demand: number
  receivedLocal: number
  receivedTransfer: number
  totalReceived: number
  missing: number
  famine?: boolean
  /** First consecutive deficit: a bare warning, no pillage or troop lost yet. */
  warned?: boolean
  savedByPillage?: boolean
  troopsLost?: number
  /** Size the rations the army reached could feed. */
  suppliedStrength?: number
  /** The army reached no ration and disappeared. */
  destroyed?: boolean
  pillageInfrastructure?: InfraType
  resourceCredit?: number
  creditTerritory?: string
}

export interface CombatContender {
  army?: string
  owner?: PlayerId
  force?: number
  /** Part of the force that comes from the supports received. */
  supported?: number
  nobleBonus?: number
  /** Part of the force wagered by the attacker (sacrifice). */
  stake?: number
  defender?: boolean
  /** The attack was carried by a tunnel card: it ignored the target's fortifications. */
  tunnel?: boolean
  /** On the defender: the force a tunneled attack faced, without the fortification bonus. */
  tunnelForce?: number
}

export interface CombatReport {
  visibility?: 'exact' | 'general'
  territory: string
  baseDefense?: number
  defense?: number
  castleBonus?: number
  contenders?: CombatContender[]
  supporters?: string[]
  winner?: string
  dislodged?: string
  cutSupporters?: string[]
  reason?: string
  standoff?: boolean
  outcome?: string
}

/** Report of a transfer another army may intercept. */
interface TransferInterception {
  /** Cell where an intercepted transfer laid its stock. */
  interceptedAt?: string
}

/**
 * One transfer order of the turn, as a ledger entry. A delivered one debits
 * `source` and credits `target`, or `interceptedAt` when an army of another
 * house took the stock on the way. A failed one moved nothing (`amount` 0) and
 * carries its `reason`. A house that only receives (the recipient, the
 * interceptor) gets the arrival without `source`, `army`, `chain` nor
 * `requested`.
 */
export interface TransferReport extends TransferInterception {
  chain?: string
  order?: string
  army?: string
  owner: PlayerId
  source?: string
  target?: string
  /** The house the stock was addressed to; absent for a neutral army or an uncontrolled node. */
  recipient?: PlayerId
  requested?: number
  amount: number
  partial?: boolean
  outcome: Outcome
  reason?: string
  interceptorArmy?: string
  interceptorOwner?: PlayerId
}

export interface OrderReport extends TransferInterception {
  visibility?: 'known' | 'hidden'
  army?: string
  chain?: string
  order?: string
  owner?: PlayerId
  noble?: string
  nobleName?: string
  type?: OrderType
  source?: string
  target?: string
  targets?: string[]
  counts?: number[]
  amount?: number
  nobleAssignments?: Record<string, string[]>
  liaison?: LiaisonMode
  outcome: Outcome
  reason?: string
  progression?: Progression
  indexBefore?: number
  indexAfter?: number
}

/**
 * What an army did when it attacked or maneuvered, as the viewer may know it.
 * A `general` entry only says that a contested fight happened and how it
 * ended: no army, owner or origin.
 */
export interface ArmyMovement {
  visibility: 'exact' | 'general'
  /** Conquest of a contested territory, a move nobody opposed, or a failure. */
  kind: 'victory' | 'move' | 'failure'
  army?: string
  owner?: PlayerId
  legs: Array<{ from?: string; to: string }>
  /** Territory of the contested fight behind the move. */
  combat?: string
  reason?: string
}

export interface MoveReport extends TransferInterception {
  kind: EventType
  army?: string
  otherArmy?: string
  armies?: string[]
  territory?: string
  source?: string
  target?: string
  destination?: string
  orderType?: OrderType
  outcome?: Outcome
  reason?: string
  resolved?: boolean
  infrastructure?: string
  infrastructureType?: InfraType
  resourceCredit?: number
  creditTerritory?: string
  resourceAmount?: number
  partial?: boolean
  previousOwner?: PlayerId
  owner?: PlayerId
  destinationKind?: string
  troopsMerged?: number
}

export interface TroopCapBreakdown {
  /** Nobles counted (free or hostage), `perNoble` each. */
  nobles: Array<{ code: string; status: string }>
  /** Nobles in a dungeon, counted for nobody. */
  excluded?: string[]
  perNoble: number
  /** Cells held through a fief or the capital castle, `perTerritory` each. */
  territories: string[]
  perTerritory: number
  ranks?: Array<{ fief: string; capital: string; title: string; bonus: number }>
  /** Guards of the king, the queen (or regent) and the pope the house owns. */
  guards?: Array<{
    kind: 'king' | 'queen' | 'regent' | 'pope'
    noble: string
    amount: number
  }>
  total: number
}

/** An army the end of winter would demobilize; a null distance is unreachable (infinite). */
export interface TroopCapMarkedArmy {
  territory: string
  marked: number
  size: number
  /** A free noble of the house stands on the army: touched last, keeps one troop. */
  led?: boolean
  /** Troops of the army stay. */
  partial?: boolean
  /** Raised during winter: ranked after the frozen list, with no distances. */
  born?: boolean
  grid: number | null
  fief: number | null
  house: number | null
}

export interface TroopCapStatus {
  cap: number
  total: number
  /** Winter only: the troops marked for demobilization, by army territory. */
  marked?: Record<string, number>
  /** Winter only: the cap term by term, before any order is drafted. */
  breakdown?: TroopCapBreakdown
  /** Winter only: the armies that would be demobilized, in order. */
  armies?: TroopCapMarkedArmy[]
}

export interface WinterInvestmentReport {
  kind: string
  player: PlayerId
  outcome: Outcome
  cost: number
  source?: string
  target?: string
  amount?: number
  territory?: string
  infrastructure?: string
  type?: InfraType
  level?: number
  noble?: string
  nobleCode?: string
  nobleName?: string
  /** Present only for the fief winter events (`fief_founded`, `fief_assigned`, `fief_annexed`, `fief_split`, `fief_rank_changed`, `fief_auto_assigned`, `fief_granted`). */
  title?: FiefTitle
  territories?: string[]
  reason?: string
  /** Troops of a `recruit`, `troops_demobilized` or `troops_disbanded` entry. */
  troops?: number
  army?: string
  order?: WinterOrder
  /** A rejected card or appeasement order, which has no winter order: the card and the kind of order. */
  cardKind?: CardKind
  deckType?: 'discard_card' | 'play_card' | 'give_card' | 'appease_rite' | 'appease_paid'
  /** Present only for `dignity`. */
  dignity?: Dignity
  /** Present only for `claim`: the noble whose titles the heir claims. */
  claimTarget?: string
  claimTargetName?: string
  /** Present only for `eon_identity` (private to its owner): the lady behind the male noble `nobleCode`. */
  secretCode?: string
  secretName?: string
}

export type WinterOrderType =
  | 'recruit_noble'
  | 'recruit_troop'
  | 'demobilize_troop'
  | 'build'
  | 'elect_capital'
  | 'transfer_noble'
  | 'hostage'
  | 'dungeon'
  | 'transfer'
  | 'found_fief'
  | 'assign_fief'
  | 'annex_territory'
  | 'change_rank'
  | 'royal_annex'
  | 'royal_rank'
  | 'royal_found'
  | 'royal_grant'
  | 'marriage'
  | 'draw_noble'
  | 'play_dignity'
  | 'discard_noble_card'
  | 'claim'
  | 'renounce_claim'
  | 'renounce_title'
  | 'ritual'
  | 'buy_cardinal'
  | 'inquiry'
  | 'trial'
  | 'dissolve_marriage'

export interface WinterOrder {
  id?: string
  type: WinterOrderType
  /** Noble or dignity card code for `recruit_noble` / `play_dignity` / `discard_noble_card`. */
  cardCode?: string
  /** Present only for `recruit_noble`: the D'Éon card is played with the noble card (`R N CCC XXX EON`). */
  eon?: boolean
  territory?: string
  infrastructureType?: InfraType
  nobleCode?: string
  /** Optional new status of a `transfer_noble` order. */
  status?: NobleStatus
  /** Present only for `marriage` and `claim`: the other player's noble. */
  spouseCode?: string
  targetCode?: string
  source?: string
  target?: string
  amount?: number
  /** Present only for `found_fief`: the whole group, capital first. */
  territories?: string[]
  /** Present only for `ritual`: the dignity that performs it and the calamity kind it targets. */
  dignity?: RitualDignity
  calamity?: CardKind
}

export interface WinterStockReport {
  territory: string
  owner?: PlayerId
  stockBefore: number
  stockAfter: number
}

export interface CardReport {
  kind: CardKind
  eventType: EventType
  player?: PlayerId
  region?: string
  season?: Season
  outcome: Outcome
  reason?: string
  /** A calamity bent by a ritual: worded differently, without saying why. */
  ritual?: boolean
  /** Assassination played: the victim, and the commissioner (author only). */
  noble?: string
  nobleName?: string
  commissioner?: string
  commissionerName?: string
}

export interface RumorReport {
  key: string
  level?: number
}

export interface SeasonEffectReport {
  kind: EventType
  cardKind?: CardKind
  region?: string
  season?: Season
  owner?: PlayerId
  army?: string
  noble?: string
  nobleName?: string
  territory?: string
  target?: string
  troops?: number
  sizeBefore?: number
  sizeAfter?: number
  /** Number of slaughter cards a slaughter effect settles. */
  cards?: number
  productionLost?: number
  rationsLost?: number
  reason?: string
  cost?: number
  dignity?: Dignity
  /** Player whose army held the noble a tunnel card freed. */
  holder?: PlayerId
  /** Owner of the noble an assassination killed. */
  victimOwner?: PlayerId
  /** Noble who commissioned an assassination: only its two owners are told. */
  commissioner?: string
  commissionerName?: string
}

/** One resource a capital handed to an empty node of its grid at the end of the winter. */
export interface WinterHandoutReport {
  owner?: PlayerId
  source: string
  destination: string
  amount: number
}

export interface WinterReport {
  investments: WinterInvestmentReport[]
  stocks: WinterStockReport[]
  handouts?: WinterHandoutReport[]
  cards?: CardReport[]
  rumors?: RumorReport[]
}

/**
 * One fief lifecycle change outside its constitution or attribution (those,
 * plus the default attribution of a still-vacant fief at the end of winter,
 * are recorded in `winter.investments` alongside the other investment
 * orders): a conquered fief transferred to a new owner, a fief left vacant
 * by the death of its titulaire, a fief dissolved for losing its capital's
 * castle, or a non-capital member newly occupied by an army (including a
 * NEUTRAL revolt) whose owner differs from the fief's. For that last kind,
 * `territory` is the occupied member (distinct from `capital`, which still
 * identifies the fief) and `occupant` is the occupying army's owner.
 */
export interface FiefReport {
  kind: EventType
  owner: PlayerId
  previousOwner?: PlayerId
  capital: string
  title: FiefTitle
  territories: string[]
  territory?: string
  occupant?: PlayerId
  noble?: string
  nobleName?: string
  /** Display name of the noble a usurpation ousted (or the fallen usurper of a restoration). */
  exiledName?: string
  /** Noble a renounced claim bore on. */
  targetName?: string
  reason?: string
}

/**
 * A marriage concluded this winter (`outcome: 'success'`) or a failed
 * negotiation (`outcome: 'failure'`: `noble`'s owner proposed, `spouse`'s owner
 * did not answer in kind). Public: every player receives it.
 */
export interface MarriageReport {
  outcome: 'success' | 'failure' | 'dissolved'
  noble: string
  nobleCode: string
  nobleName: string
  owner: PlayerId
  spouse: string
  spouseCode: string
  spouseName: string
  spouseOwner: PlayerId
}

export interface TurnReport {
  header: ReportHeader
  players: PlayerReport[]
  receptions: ReceptionReport[]
  income?: IncomeReport[]
  mills?: MillReport[]
  tithes?: TitheIncomeReport[]
  production: ProductionReport[]
  consumption: ConsumptionReport[]
  combats: CombatReport[]
  orders: OrderReport[]
  transfers?: TransferReport[]
  movements?: ArmyMovement[]
  moves: MoveReport[]
  nobles: ReportNoble[]
  seasonEffects?: SeasonEffectReport[]
  rumors?: RumorReport[]
  cards?: CardReport[]
  winter?: WinterReport
  fiefs?: FiefReport[]
  marriages?: MarriageReport[]
  elections?: ElectionReport[]
  /** Candidacy turn: who stands for what, public. */
  candidacies?: CandidacyReport[]
  discards?: OrderDiscard[]
  /** Houses that had no sealed orders when the turn resolved; public. */
  noOrders?: PlayerId[]
  /** Hands of the houses holding a spy of the viewer hostage, at the end of the turn; private. */
  spiedHands?: SpiedHand[]
  /** Card gifts and hand overflow discards of the viewer's house (the observer reads all); private. */
  gifts?: GiftReport[]
}

/** Event types of a gift entry of the report. */
export type GiftEventType =
  | 'card_given'
  | 'card_received'
  | 'card_gift_rejected'
  | 'hand_overflow_discard'

/**
 * What happened to a card of a hand outside the plays. `player` is the house
 * told, `other` the house on the other side of a gift. The card is `kind` for
 * a bonus card, else `cardCode`, `cardType` and `cardName` for a noble-deck card.
 */
export interface GiftReport {
  eventType: GiftEventType
  player: PlayerId
  other?: PlayerId
  kind?: CardKind
  cardCode?: string
  cardType?: NobleCardKind
  cardName?: string
  /** Why a gift was rejected (`no_embassy_token`, `card_not_in_hand`, `gift_limit_received`…). */
  reason?: string
}

/** The hand of a house seen through a spy. */
export interface SpiedHand {
  player: PlayerId
  specialHand: CardKind[]
  nobleHand: NobleCard[]
}

/** An order of a sketch the forced resolution did not read. */
export interface OrderDiscard {
  player: PlayerId
  /** `line`: one line or chain was left out; `draft`: the whole sketch was not read. */
  scope: 'line' | 'draft'
  source?: 'chain' | 'winter' | 'special'
  noble?: string
  line?: number
  code: string
  /** The engine error, in the language asked from the API (English by default). */
  message: string
  messageKey?: string
  messageArgs?: unknown[]
}

/** A candidacy of the report: the noble is its ID, `nobleCode` its trigram. */
export interface CandidacyReport extends Omit<Candidacy, 'noble'> {
  noble: string
  nobleCode: string
}

export interface ElectionCandidateReport {
  noble: string
  nobleCode: string
  nobleName: string
  owner: PlayerId
  votes: number
  /** The voices include the blessing of the clergy (royal election only). */
  anointed?: boolean
}

/** Public ballot of a house: its voices and the candidate noble (none: it voted for nobody). */
export interface ElectionBallotReport {
  player: PlayerId
  noble?: string
  voices: number
}

/** Public outcome of one winter election: totals and who voted for whom. */
export interface ElectionReport {
  kind: 'bishop' | 'pope' | 'king'
  region?: string
  seat?: string
  result: 'elected' | 'tie' | 'no_candidate' | 'no_majority' | 'no_anointment'
  winner?: string
  required?: number
  minVotes?: number
  cast: number
  candidates: ElectionCandidateReport[]
  /** Absent from reports saved before the ballots were published. */
  ballots?: ElectionBallotReport[]
}

/** A noble that has left the game (still named by the lineage and its marriages). */
export interface DeceasedNoble {
  code: string
  name: string
  owner: PlayerId
  sex?: 'male' | 'female'
  cause: 'natural' | 'execution' | 'assassination' | 'martyr' | 'famine' | 'revolt'
  turn: number
  /** Code of the noble who commissioned this assassination, for the viewers who know it. */
  commissioner?: string
  /** Victims of the assassinations this dead noble commissioned, for the viewers who know them. */
  commissioned?: string[]
}

export type VictoryProjectionStatus = 'major' | 'minor' | 'failure' | 'ongoing'

export interface VictoryReading {
  score: ScoreBreakdown
  victory: PlayerVictory
  status: VictoryProjectionStatus
  /** Score still to gain to reach the required threshold; 0 once reached. */
  missing: number
  /** The victory status only comes at the next winter (the state is not in winter). */
  atWinter?: boolean
}

/** Answer of POST /api/games/{id}/victory/simulate. */
export interface VictorySimulation {
  current: Record<PlayerId, VictoryReading>
  projected: Record<PlayerId, VictoryReading>
  /** The hypothetical state, served like state.json. */
  state: StateData
  /** Actions (counted from 1) that went through although the game would refuse them. */
  warnings?: SimulationWarning[]
}

export interface SimulationWarning {
  action: number
  code: 'pope_in_dungeon'
  noble?: string
}

/**
 * One hypothetical change; nobles are given by code and fiefs by their
 * capital. A kill may add `alsoKill` (a second noble dying in the same
 * settlement) and `garrison` (a noble assumed on the capital of the claimed
 * fiefs) or `noGarrison` (nobody does).
 */
export type SimulationAction =
  | {
      type: 'kill'
      noble: string
      alsoKill?: string
      garrison?: string
      noGarrison?: boolean
    }
  | { type: 'crown' | 'renounce_claim' | 'bastard' | 'pope'; noble: string }
  | { type: 'found_fief'; noble: string; title?: FiefTitle }
  | { type: 'dethrone' }
  | { type: 'recruit'; owner: string; sex?: 'male' | 'female' }
  | { type: 'rank' | 'restore'; fief: string }
  | { type: 'conquer' | 'renounce_title'; noble: string; fief: string }
  | { type: 'marry' | 'divorce' | 'claim'; noble: string; other: string }

export type DiscordEvent = 'newTurn' | 'publicMessage'
export type DiscordLanguage = 'fr' | 'en'

/** One message template per announced event; empty means the default one. */
export interface DiscordTemplates {
  newTurn: string
  publicMessage: string
}

/**
 * What the host reads of the Discord webhook of a game. The URL itself is
 * never returned: `configured` is all the client knows of it.
 */
export interface DiscordWebhookStatus {
  configured: boolean
  language?: DiscordLanguage
  templates: DiscordTemplates
  /** Discord refused the webhook: it is not used until a new URL or a
   * successful test. */
  disabled: boolean
  disabledReason?: 'webhook_gone'
  /** Templates used where none is written, by language. */
  defaults: Record<DiscordLanguage, DiscordTemplates>
}

export interface DiscordWebhookSave {
  /** Only when adding or replacing the webhook; left out, the stored one stays. */
  url?: string
  language: DiscordLanguage
  templates: DiscordTemplates
}

/** A template rendered with example values. */
export interface DiscordPreview {
  content: string
  length: number
  mentionEveryone: boolean
  mentionRoles: string[]
}

/**
 * `GET /games/{id}/chronicle`: the series, highlights, statistics and awards of
 * a game, as codes and numbers (the client words them). While the game runs
 * it only holds what the viewer may know (public facts and their own battles);
 * once `finished`, combats and orders are revealed to every member.
 */
export interface Chronicle {
  finished: boolean
  players: PlayerId[]
  turns: ChronicleTurn[]
  highlights: ChronicleHighlight[]
  stats: ChronicleStats[]
  /** Empty until the game is finished. */
  awards: ChronicleAward[]
}

export interface ChronicleTurn {
  /** Index of the turn report. */
  index: number
  header: ReportHeader & { calendarTurn: number }
  players: ChroniclePoint[]
  /** Head alliances of the turn, as the engine recorded them in the report. */
  alliances: ChronicleAlliance[]
}

export interface ChroniclePoint {
  player: PlayerId
  /**
   * The house's own share of influence: its titles plus the influence marriage
   * and hostage bonuses (`titles + alliance + hostages`), never the partner's.
   * The two houses of a head alliance each have `score + ally` = the pair's
   * combined score (what the victory counts), so the pair curve is the sum of
   * their two `score` values.
   */
  score: number
  titles: number
  /** Bonus of the influence marriages. */
  alliance: number
  /** Bonus of the nobles held hostage. */
  hostages: number
  /** What the head-alliance partner brings to the victory total (0 outside an alliance). */
  ally: number
  territories: number
  /** Active marriages. */
  marriages: number
  troops: number
  resources: number
  nobles: number
}

export interface ChronicleAlliance {
  players: [PlayerId, PlayerId]
  marriages: number
}

export type ChronicleHighlightKind =
  | 'marriage'
  | 'marriage_dissolved'
  | 'election'
  | 'fief_conquered'
  | 'calamity'
  | 'execution'
  | 'battle'
  | 'death'
  | 'elimination'
  | 'fief_founded'
  | 'hostage_captured'
  | 'annexation'
  | 'claim'
  | 'bastard'
  | 'dignity'
  | 'troop_loss'
  | 'prosperity'
  | 'tax'

/**
 * A dated fact of the game. `data` by kind (codes and numbers, never text):
 * - the kinds from `fief_founded` on carry `house`, the house the fact is
 *   about; `names` lists the display names of `nobles`, in order, when the
 *   report gives them;
 * - `marriage`, `marriage_dissolved`: `names`;
 * - `election`: `election` (`bishop`, `pope`, `king`), `result`, `cast`, `region`;
 * - `battle`: `visibility`, `outcome`; an exact one adds `contenders` and `winner`;
 * - `execution`: `reason` (`trial` or `justice`); `death`: `cause` (death cause);
 * - `fief_conquered`: `title`, `reason`, `conqueror`, `previousOwner`;
 * - `calamity`: `cardKind` (`plague`, `bad_weather`, `famine`); `players` holds
 *   the houses concerned (armies, nobles or fief territories hit), as far as the
 *   viewer's reports tell (a running game only knows the territories the effects
 *   name);
 * - `fief_founded`, `annexation`: `house`, `title`, `names`; `territory` is the
 *   capital founded or the territory annexed;
 * - `hostage_captured`: `house` (the captor), `victim`, `status`
 *   (`hostage` or `dungeon`); `players` holds both houses;
 * - `claim`: `house`; `nobles` is the heir then the noble claimed on;
 * - `bastard`, `dignity`: `house`, `dignity`, `revealed` (a hidden dignity
 *   told at its reveal), `reason`;
 * - `prosperity`: a new village the winter conservation loss makes appear;
 *   `territory` is the village, `reason` the engine's prosperity reason
 *   (`prosperity_fief`, `prosperity_controlled` or `prosperity_free`), `source`
 *   the territory whose loss drew it, `house` the house that held the village
 *   (absent when none did);
 * - `tax`: `house` (the house that levied it), `tax` (`seigneurial`, `tithe`
 *   or `royal`), `fief` (title of the taxed fief, absent for a tithe);
 *   `territory` is the fief capital, or the seed of the tithed bishopric;
 * - `troop_loss`: `house` (the house that lost the troops), `cause`
 *   (`sacrifice`, `slaughter` or `plague`), `troops`, `cards` (slaughter);
 *   a plague loss is the sum of a house's armies hit in one region, and
 *   `territory` is the seed of that region.
 */
export interface ChronicleHighlight {
  /** Index of the turn report. */
  turn: number
  header: ReportHeader & { calendarTurn: number }
  kind: ChronicleHighlightKind
  players: PlayerId[]
  territory?: string
  /** Noble codes. */
  nobles?: string[]
  data?: Record<string, unknown>
}

export interface ChroniclePeak {
  value: number
  turn: number
}

export interface ChronicleStats {
  player: PlayerId
  fiefsGained: number
  fiefsLost: number
  marriages: number
  electionsWon: number
  peakScore: ChroniclePeak
  peakTerritories: ChroniclePeak
  /** Null when the viewer cannot know them. */
  battlesFought: number | null
  battlesWon: number | null
}

export type ChronicleAwardKind =
  | 'sword_of_honor'
  | 'rising_star'
  | 'last_breath'
  | 'gallant'
  | 'masked_lady'
  | 'field_of_mars'
  | 'land_of_plenty'
  | 'wandering_banner'
  | 'unbreached_rampart'
  | 'cursed_fief'
  | 'phoenix'
  | 'wheel_of_fortune'
  | 'kingmaker'

export interface ChronicleLaureate {
  player?: PlayerId
  /** Noble code. */
  noble?: string
  nobleName?: string
  /** Sex of a noble laureate (a D'Eon is a lady), to word the award in the right gender. */
  sex?: 'male' | 'female'
  territory?: string
}

/** One dated feat behind an award (`data.events`, `data.feat`). */
export interface ChronicleEvent {
  /** Index of the turn report. */
  turn: number
  header: ReportHeader & { calendarTurn: number }
  /**
   * `combat` of a territory, `victory` won under a noble, `title` obtained;
   * `handover` (a territory changes hands, or a fief changes lord),
   * `calamity` (hit the fief's region), `occupation` (a turn the fief is
   * occupied), `election` (decided by the kingmaker).
   */
  kind:
    'combat' | 'victory' | 'title' | 'handover' | 'calamity' | 'occupation' | 'election'
  /** Where the combat took place, or the seat of the title. */
  territory?: string
  /** All the houses of the combat, the attackers among them, the winner's house. */
  houses?: PlayerId[]
  attackers?: PlayerId[]
  winner?: PlayerId
  /** Codes of the nobles that led the winning army, or won the title. */
  nobles?: string[]
  /** `attack_wins`, `defense_holds` or `standoff`. */
  outcome?: 'attack_wins' | 'defense_holds' | 'standoff'
  /** Fief title (e.g. `barony`) or, for an election, `king`, `pope` or `bishop`. */
  title?: string
  /** How a title was obtained. */
  source?: 'conquest' | 'election' | 'assignment' | 'foundation'
  /**
   * `handover`: the house that lost the land (absent when it was free) and the
   * one that took it (absent when abandoned); `occupation`: the lord and the occupant.
   */
  from?: PlayerId
  to?: PlayerId
  /** `handover`: `army`, `conquest`, `claim`, `crown`, `fief_transferred` or `abandoned`. */
  reason?: string
  /** `calamity`: the card; `territory` is then the seed of the region hit. */
  calamity?: 'plague' | 'bad_weather' | 'famine'
  /**
   * `election`: `office` (`king`, `pope`, `bishop`), `territory` the seat,
   * `candidateName` the candidate elected (`nobles` the code, `winner` their
   * house) and `voices` those the laureate house gave them.
   */
  office?: string
  candidateName?: string
  voices?: number
}

/** One marriage of the gallant (`data.marriages`). */
export interface ChronicleUnion {
  turn: number
  header: ReportHeader & { calendarTurn: number }
  /** Code and display name of the other spouse, and their house. */
  spouse: string
  spouseName?: string
  house?: PlayerId
  /** `dissolved`, `death` (a spouse died) or `ongoing` (in force at the end). */
  end: 'dissolved' | 'death' | 'ongoing'
  endTurn?: number
  endHeader?: ReportHeader & { calendarTurn: number }
}

export interface ChronicleAward {
  kind: ChronicleAwardKind
  category: 'personage' | 'territory' | 'house'
  laureate: ChronicleLaureate
  /** Up to two, personage awards only. */
  runnersUp?: Array<{ laureate: ChronicleLaureate; value: number; turn: number }>
  value: number
  /** Index of the turn report. */
  turn: number
  /**
   * By kind: `sword_of_honor`, `field_of_mars`, `unbreached_rampart`: `events`
   * (ChronicleEvent[], every feat, in order); `wandering_banner`: `events`
   * (every `handover`; the laureate's `player` is the holder at the end, absent when
   * free); `cursed_fief`: `events` (its `calamity`, `handover` and `occupation`
   * entries, in order, as many as the three counts); `kingmaker`: `events` (the
   * `election` entries); `rising_star`: `placedTurn`, `feat`
   * (ChronicleEvent, the first combat won or title obtained); `last_breath`: `cause`
   * (death cause), `territory` (where), `by` (the house whose card killed);
   * `gallant`: `marriages` (ChronicleUnion[]); `masked_lady`: `dignities`, `until`
   * (turn index the secret ended at), `end` (`revealed`, `death` or `end_of_game`);
   * `land_of_plenty`: `title`; `cursed_fief`: `calamities`, `handovers`,
   * `turnsOccupied`; `phoenix`, `wheel_of_fortune`: `from`, `to`.
   */
  data?: Record<string, unknown>
}

/** One typed chain of a combat simulation: the chain runs for the house of its noble. */
export interface CombatChainInput {
  player?: PlayerId
  /** Key of the chain in the answer (its first territory); a noble code is accepted. */
  noble: string
  /** Order lines of the army standing on the first territory, whatever noble commands it. */
  text: string
}

/** One assumption about the army (or the empty cell) at `territory`. */
export interface ArmyHypothesisInput {
  territory: string
  /** Needed only to create an army on an empty cell without adding a noble. */
  owner?: PlayerId
  /** Signed noble delta: +1 a noble stands there, -1 the army's noble leaves. */
  nobles: number
  /** Signed troop delta. */
  troops?: number
  attackModifier?: number
  supportModifier?: number
}

/** Body of POST /api/games/{id}/combat/simulate. */
export interface CombatSimulationRequest {
  chains: CombatChainInput[]
  /**
   * Card orders (`P ...`, `D C ...`) on their lines of the typed text, every
   * other line blank; the server supplies the card and the house.
   */
  special: string
  hypotheses: ArmyHypothesisInput[]
  /** Run the season without the calamities announced for it. */
  ignoreCalamities?: boolean
  /** Parse and validate only: the answer holds no report and no state. */
  preview?: boolean
}

/** One typed chain that ran in a simulation, with the house of its noble. */
export interface SimulatedChain extends ChainPreview {
  player: PlayerId
}

/**
 * Answer of POST /api/games/{id}/combat/simulate. `report` and `state` are
 * null (with HTTP 422 and `error` set) when nothing could be resolved. A
 * `preview` answer has no report; its `state` is the starting state with the
 * hypotheses, unresolved.
 */
export interface CombatSimulation {
  error?: string
  message?: string
  errors: OrdersPreviewError[]
  warnings: OrdersPreviewWarning[]
  /** The typed chains that ran, of every house, to draw their intents. */
  chains: SimulatedChain[]
  report: TurnReport | null
  state: StateData | null
}
