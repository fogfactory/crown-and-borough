import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react'
import { IconMinus, IconPlus, IconX } from '@tabler/icons-react'
import { Dialog } from 'radix-ui'

import { MapLinksProvider } from '@/components/MapLinks'
import { MapViewer } from '@/components/MapViewer'
import { OrderEditor } from '@/components/OrderEditor'
import { OrderFormProvider } from '@/components/OrderDialog'
import {
  PreviewErrors,
  PreviewWarnings,
  useCodeSuggesters,
} from '@/components/OrdersPanel'
import { ReportPanel } from '@/components/ReportPanel'
import { Button } from '@/components/ui/button'
import {
  ATTACK_CARDS,
  attackCardSuggester,
  typedAttacks,
  type CodeSuggester,
} from '@/lib/order-suggestions'
import { useLanguage } from '@/i18n/LanguageContext'
import {
  attackCardPlays,
  emptyHypothesisRow,
  HYPOTHESIS_LIMITS,
  hypothesesRequest,
  hypothesisActive,
  isCardLine,
  combatReportEmpty,
  knownOrdersText,
  parseChainsText,
  placeSimulationNotes,
  simulationIntentions,
  simulationZone,
  toggleAttackCard,
  type HypothesisRow,
  type KnownOrders,
  type ParsedChain,
} from '@/lib/combat-simulation'
import type { DraftError } from '@/lib/draft-errors'
import type { MapFrame } from '@/lib/map-frame'
import { playerDisplayName } from '@/lib/player-label'
import { PLAYER_RED } from '@/lib/map-palette'
import { useIntentionLayers } from '@/lib/use-intention-layers'
import { cn } from '@/lib/utils'
import {
  useCombatPreview,
  useCombatSimulation,
  type CombatSimulationCall,
} from '@/lib/use-combat-simulation'
import type { CombatSimulationRequest, MapData, Region, StateData } from '@/types'

interface CombatSimulatorDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  map: MapData
  /** The state the simulation starts from, as the viewer sees it. */
  state: StateData
  territoryId: string
  /** The orders the viewer already holds, loaded into the text. */
  known: KnownOrders
  /** Absent while the viewer cannot simulate. */
  request: CombatSimulationCall | null
  regions?: Region[]
}

/** Margin of the map around the territory and its neighbours: a tight frame. */
const SIMULATOR_FRAME_PADDING = 0.015

type SimulatorTab = 'orders' | 'hypotheses' | 'report'

const NO_REGIONS: Region[] = []

/** The signed fields of a hypothesis card, with their label and range. */
const STEPPERS = [
  ['nobles', 'simulator.noble', HYPOTHESIS_LIMITS.nobles],
  ['troops', 'simulator.troops', HYPOTHESIS_LIMITS.troops],
  ['attack', 'simulator.attack', HYPOTHESIS_LIMITS.modifier],
  ['support', 'simulator.support', HYPOTHESIS_LIMITS.modifier],
] as const

const signed = (value: number) => (value > 0 ? `+${value}` : String(value))

/** The card orders of the box complete with the special suggester, the chains with the other. */
function boxSuggester(
  chain: CodeSuggester | undefined,
  special: CodeSuggester | undefined,
): CodeSuggester | undefined {
  if (!chain || !special) return chain
  return (word, textBefore) => {
    const line = textBefore.slice(textBefore.lastIndexOf('\n') + 1)
    return (isCardLine(line) ? special : chain)(word, textBefore)
  }
}

const FIELD =
  'h-8 w-full rounded-md border border-line-strong bg-paper-50 px-2 text-xs text-ink-900 focus:border-brass-700 focus:outline-none'

/**
 * The combat simulator (specs/simulateur.md): a modal framed on a territory and
 * its neighbours, with the orders the viewer knows in an editable text, the
 * hypotheses on the armies of the zone, and the map and report of the
 * resolved season. Nothing is stored.
 */
export function CombatSimulatorDialog({
  open,
  onOpenChange,
  map,
  state,
  territoryId,
  known,
  request,
  regions = NO_REGIONS,
}: CombatSimulatorDialogProps) {
  const { t } = useLanguage()
  const zone = useMemo(() => simulationZone(map, territoryId), [map, territoryId])
  // A new key frames the zone again: the first opening and each restart.
  const [frameKey, setFrameKey] = useState(0)
  const frame = useMemo<MapFrame>(
    () => ({
      territories: zone,
      key: `${territoryId}:${frameKey}`,
      padding: SIMULATOR_FRAME_PADDING,
    }),
    [zone, territoryId, frameKey],
  )
  const [text, setText] = useState(() => knownOrdersText(known, territoryId))
  // The territories under hypothesis, in the order they were added.
  const [rows, setRows] = useState<HypothesisRow[]>([])
  const [addCode, setAddCode] = useState('')
  const [ignoreCalamities, setIgnoreCalamities] = useState(false)
  // What the answer's lines refer to: the chains of the text it was sent.
  const [ran, setRan] = useState<{
    chains: ParsedChain[]
    text: string
    /** Key of the request that was sent: the answer holds while it is the draft's. */
    key: string
  } | null>(null)
  const [tab, setTab] = useState<SimulatorTab>('orders')
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const simulation = useCombatSimulation(request)
  const errorsId = useId()
  const editor = useRef<HTMLTextAreaElement>(null)
  // The order field waiting for a territory (see OrderFormProvider).
  const picker = useRef<((territory: string) => void) | null>(null)

  // A resolved answer means the turn was played: nothing can be edited until Restart.
  // An unresolved or failed run leaves `simulation` null: nothing was played.
  const locked = simulation.simulation !== null
  const territory = map.territories.find((item) => item.id === territoryId)
  const report = simulation.simulation?.report ?? null
  const hasHypotheses = useMemo(() => rows.some(hypothesisActive), [rows])

  // The report has its own tab: read it as soon as the simulation answers.
  const answered = simulation.simulation
  useEffect(() => {
    if (answered) setTab('report')
  }, [answered])

  // The draft as the server reads it. While the typing pauses, its `preview`
  // answers the chains of every house (to draw their intents) and the errors
  // and warnings of every line; the Simulate button asks for the resolution.
  const parsed = useMemo(
    () => parseChainsText(state, text, known.player),
    [state, text, known.player],
  )

  const attacks = useMemo(
    () => typedAttacks(parsed.chains.map((chain) => chain.text)),
    [parsed.chains],
  )
  const cardsPlayed = useMemo(() => attackCardPlays(parsed.special), [parsed.special])

  const territoryName = useCallback(
    (id: string) => map.territories.find((item) => item.id === id)?.name ?? id,
    [map.territories],
  )
  const suggesters = useCodeSuggesters(state, known.player, map.territories, regions)
  // The attack cards (`P BO `, `P EM `, `P SO `) offer the attacks typed.
  const boxSuggest = useMemo(
    () =>
      boxSuggester(
        suggesters.chain,
        suggesters.special &&
          attackCardSuggester(suggesters.special, attacks, territoryName),
      ),
    [suggesters.chain, suggesters.special, attacks, territoryName],
  )

  const body = useMemo<CombatSimulationRequest>(
    () => ({
      chains: parsed.chains.map((chain) => ({
        player: chain.player,
        noble: chain.noble,
        text: chain.text,
      })),
      special: parsed.special,
      hypotheses: hypothesesRequest(rows),
      ...(ignoreCalamities && { ignoreCalamities: true }),
    }),
    [parsed, rows, ignoreCalamities],
  )
  const bodyKey = useMemo(() => JSON.stringify(body), [body])
  const live = useCombatPreview(
    request,
    body.chains.length > 0 ||
      body.special !== '' ||
      body.hypotheses.length > 0 ||
      ignoreCalamities
      ? body
      : null,
    { chains: parsed.chains, text },
    undefined,
    locked,
    bodyKey,
  )
  const intentionsColor =
    state.players.find((player) => player.id === known.player)?.color ?? PLAYER_RED
  const layers = useIntentionLayers().forPhase(state.phase)
  // The answer of the Simulate button holds while nothing was edited since;
  // after an edit the live preview takes over again.
  const answerHolds = ran !== null && ran.key === bodyKey
  const answeredChains = answerHolds ? simulation.simulation?.chains : undefined
  const arrowChains = answeredChains ?? live?.chains
  // The map shows, in priority, the resolved state while the Simulate answer
  // holds, else the state the live preview runs on (hypotheses applied), else
  // the real one. The chains start from the latter: that is where the armies
  // stand before the season resolves.
  const startState = live?.state ?? state
  const shownState = (answerHolds && simulation.simulation?.state) || startState
  const shownIntentions = useMemo(
    () =>
      arrowChains
        ? simulationIntentions(map, startState, arrowChains, parsed.special)
        : [],
    [arrowChains, map, startState, parsed.special],
  )

  const strays = useMemo<DraftError[]>(
    () => parsed.strays.map(({ line }) => ({ line, message: t('simulator.strayLine') })),
    [parsed.strays, t],
  )
  const notes = useMemo(() => {
    // The lines come from the Simulate answer while it holds, else from the
    // live preview; both name the text that was sent.
    const source =
      answerHolds && ran
        ? { ...ran, errors: simulation.errors, warnings: simulation.warnings }
        : live
          ? { ...live.context, errors: live.errors, warnings: live.warnings }
          : null
    const placed = placeSimulationNotes(source?.chains ?? [], {
      errors: source?.errors ?? [],
      warnings: source?.warnings ?? [],
    })
    // Lines name the text that was sent: once it changes they would lie.
    const stale = source !== null && source.text !== text
    const lineless = (list: DraftError[]) =>
      stale ? list.map((item) => ({ ...item, line: undefined })) : list
    return {
      errors: [...strays, ...lineless(placed.errors)],
      warnings: lineless(placed.warnings),
    }
  }, [answerHolds, ran, live, simulation.errors, simulation.warnings, strays, text])

  const run = () => {
    setRan({ chains: parsed.chains, text, key: bodyKey })
    simulation.run(body)
  }

  // The hypotheses stay: they are what the viewer suspects, not an order. The
  // text goes back to what the Simulate button was given, to be edited again;
  // the orders known at the opening come back only when nothing was simulated.
  const restart = () => {
    simulation.reset()
    setText(ran?.text ?? knownOrdersText(known, territoryId))
    setRan(null)
    setTab('orders')
    setFrameKey((current) => current + 1)
  }

  const patchRow = (territory: string, patch: Partial<HypothesisRow>) =>
    setRows((current) =>
      current.map((row) => (row.territory === territory ? { ...row, ...patch } : row)),
    )

  /** Moves a delta by one from the row as it stands, not as a click last saw it. */
  const stepRow = (territory: string, field: (typeof STEPPERS)[number][0], by: 1 | -1) =>
    setRows((current) =>
      current.map((row) =>
        row.territory === territory ? { ...row, [field]: row[field] + by } : row,
      ),
    )

  // Zone cells first, then the others: the territories one may suspect something of.
  const territoryChoices = useMemo(() => {
    const inZone = new Set(zone)
    return [
      ...zone.flatMap((id) => map.territories.filter((item) => item.id === id)),
      ...map.territories.filter((item) => !inZone.has(item.id)),
    ]
  }, [map.territories, zone])

  const addTerritory = () => {
    const code = addCode.trim().toUpperCase()
    const found = map.territories.find((item) => item.id.toUpperCase() === code)
    if (!found || rows.some((row) => row.territory === found.id)) return
    setRows((current) => [...current, emptyHypothesisRow(found.id)])
    setAddCode('')
  }

  const selectedName = selectedId ? territoryName(selectedId) : null

  /** Writes the selected territory in the order field, at its cursor. */
  const fillWithSelection = () => {
    if (!selectedId || locked) return
    setTab('orders')
    if (picker.current) {
      picker.current(selectedId)
      return
    }
    // No field has been used yet: the code goes at the end of the text.
    setText((current) =>
      current === '' || /\s$/.test(current)
        ? `${current}${selectedId}`
        : `${current} ${selectedId}`,
    )
    editor.current?.focus()
  }

  const tabs: Array<{ id: SimulatorTab; label: string; dot?: boolean }> = [
    { id: 'orders', label: t('simulator.ordersLabel') },
    { id: 'hypotheses', label: t('simulator.hypotheses'), dot: hasHypotheses || ignoreCalamities },
    { id: 'report', label: t('simulator.reportTitle') },
  ]

  const hypothesesPanel = (
    <section aria-label={t('simulator.hypotheses')} className="space-y-2">
      <p className="text-xs text-ink-500">{t('simulator.hypothesesHelp')}</p>
      <label className="flex items-center gap-2 text-sm text-ink-700">
        <input
          type="checkbox"
          data-ignore-calamities
          checked={ignoreCalamities}
          disabled={locked}
          onChange={(event) => setIgnoreCalamities(event.target.checked)}
        />
        {t('simulator.ignoreCalamities')}
      </label>
      <form
        className="flex items-end gap-2"
        onSubmit={(event) => {
          event.preventDefault()
          addTerritory()
        }}
      >
        <label className="space-y-0.5 text-xs text-ink-500">
          {t('simulator.territoryField')}
          <input
            data-add-territory-code
            className={cn(FIELD, 'w-28 font-mono uppercase')}
            list={`${errorsId}-territories`}
            value={addCode}
            maxLength={3}
            placeholder="ABC"
            autoComplete="off"
            spellCheck={false}
            disabled={locked}
            onChange={(event) => setAddCode(event.target.value)}
          />
        </label>
        <datalist id={`${errorsId}-territories`}>
          {territoryChoices.map((item) => (
            <option key={item.id} value={item.id}>
              {item.id} — {item.name}
            </option>
          ))}
        </datalist>
        <Button type="submit" variant="outline" data-add-territory disabled={locked}>
          {t('simulator.addTerritory')}
        </Button>
      </form>
      {rows.map((row) => {
        const cell = state.territories.find((item) => item.id === row.territory)
        const army = cell?.army ?? null
        return (
          <fieldset
            key={row.territory}
            data-hypothesis={row.territory}
            className="space-y-1.5 rounded-lg border border-line bg-paper-100 p-2"
          >
            <legend className="sr-only">
              {territoryName(row.territory)} ({row.territory})
            </legend>
            <div className="flex items-start gap-2">
              <p className="min-w-0 flex-1 text-xs font-semibold text-ink-900">
                {territoryName(row.territory)} ({row.territory}){' · '}
                {army
                  ? t('simulator.armyOf', {
                      owner: playerDisplayName(army.owner, [state.players], army.owner),
                      size: army.size,
                    })
                  : t('simulator.noArmy')}
              </p>
              <button
                type="button"
                aria-label={t('simulator.removeTerritory', {
                  territory: territoryName(row.territory),
                })}
                disabled={locked}
                className="rounded p-0.5 text-ink-700 hover:bg-paper-200 disabled:opacity-40"
                onClick={() =>
                  setRows((current) => current.filter((item) => item !== row))
                }
              >
                <IconX aria-hidden="true" className="size-4" />
              </button>
            </div>
            {STEPPERS.map(([field, label, limit]) => {
              const name = t(label)
              const value = row[field]
              // One cannot take away more nobles or troops than there are.
              const floor =
                field === 'nobles'
                  ? -state.nobles.filter(
                      (noble) =>
                        noble.location === row.territory && noble.status !== 'dungeon',
                    ).length
                  : field === 'troops'
                    ? -(army?.size ?? 0)
                    : -limit
              return (
                <div
                  key={field}
                  role="group"
                  aria-label={name}
                  data-stepper={field}
                  className="flex items-center gap-2 text-xs text-ink-900"
                >
                  <span className="min-w-0 flex-1">{name}</span>
                  <button
                    type="button"
                    aria-label={t('simulator.decrease', { field: name })}
                    disabled={locked || value <= floor}
                    className="rounded border border-line-strong bg-paper-50 p-1 hover:bg-paper-200 disabled:opacity-40"
                    onClick={() => stepRow(row.territory, field, -1)}
                  >
                    <IconMinus aria-hidden="true" className="size-3.5" />
                  </button>
                  <span
                    data-stepper-value
                    aria-live="polite"
                    className="w-8 text-center font-mono"
                  >
                    {signed(value)}
                  </span>
                  <button
                    type="button"
                    aria-label={t('simulator.increase', { field: name })}
                    disabled={locked || value >= limit}
                    className="rounded border border-line-strong bg-paper-50 p-1 hover:bg-paper-200 disabled:opacity-40"
                    onClick={() => stepRow(row.territory, field, 1)}
                  >
                    <IconPlus aria-hidden="true" className="size-3.5" />
                  </button>
                </div>
              )
            })}
            {!army && row.troops > 0 && (
              <label className="block space-y-0.5 text-xs text-ink-500">
                {t('simulator.owner')}
                <select
                  className={FIELD}
                  value={row.owner}
                  disabled={locked}
                  onChange={(event) =>
                    patchRow(row.territory, { owner: event.target.value })
                  }
                >
                  <option value="">{t('simulator.noOwner')}</option>
                  {state.players.map((player) => (
                    <option key={player.id} value={player.id}>
                      {playerDisplayName(player.id, [state.players], player.id)}
                    </option>
                  ))}
                </select>
              </label>
            )}
          </fieldset>
        )
      })}
    </section>
  )

  const ordersPanel = (
    <div className="space-y-1.5">
      <p className="text-xs text-ink-500">{t('simulator.help')}</p>
      <OrderEditor
        ref={editor}
        value={text}
        onChange={setText}
        errorLines={notes.errors.flatMap((e) => (e.line ? [e.line] : []))}
        errorsId={errorsId}
        invalid={notes.errors.length > 0}
        placeholder={t('simulator.ordersPlaceholder')}
        aria-label={t('simulator.ordersAria')}
        className="min-h-40"
        lineNumbers
        suggest={boxSuggest}
        disabled={locked}
      />
      {attacks.length > 0 && (
        <ul aria-label={t('simulator.attacksAria')} className="space-y-1">
          {attacks.map(({ origin, target }) => (
            <li
              key={`${origin}-${target}`}
              data-simulator-attack={`${origin} ${target}`}
              className="flex items-center gap-2 text-xs text-ink-900"
            >
              <span className="min-w-0 flex-1 truncate">
                {territoryName(origin)} ({origin}) → {territoryName(target)} ({target})
              </span>
              {Object.entries(ATTACK_CARDS).map(([card, { label }]) => {
                const played = cardsPlayed.some(
                  (play) =>
                    play.card === card && play.origin === origin && play.target === target,
                )
                return (
                  <button
                    key={card}
                    type="button"
                    data-attack-card={card}
                    aria-pressed={played}
                    aria-label={t(label, {
                      origin: territoryName(origin),
                      target: territoryName(target),
                    })}
                    disabled={locked}
                    className={cn(
                      'rounded border px-1.5 py-0.5 font-mono text-[11px] font-semibold disabled:opacity-40',
                      played
                        ? 'border-brass-700 bg-brass-300/40 text-ink-900'
                        : 'border-line-strong bg-paper-50 text-ink-700 hover:bg-paper-200',
                    )}
                    onClick={() =>
                      setText((current) => toggleAttackCard(current, card, origin, target))
                    }
                  >
                    {card}
                  </button>
                )
              })}
            </li>
          ))}
        </ul>
      )}
      <PreviewErrors
        id={errorsId}
        errors={notes.errors}
        label={t('simulator.errorsAria')}
      />
      <PreviewWarnings warnings={notes.warnings} label={t('simulator.warningsAria')} />
      {simulation.unresolved && (
        <p role="alert" className="text-xs text-vermilion-700">
          {t('simulator.unresolved')}
        </p>
      )}
      {simulation.failure && (
        <p role="alert" className="text-xs text-vermilion-700">
          {t('simulator.failed', { message: simulation.failure })}
        </p>
      )}
    </div>
  )

  const reportPanel = (
    <section aria-label={t('simulator.reportTitle')} className="space-y-2">
      <h3 className="font-display text-sm font-semibold text-ink-900">
        {t('simulator.reportTitle')}
      </h3>
      {report && combatReportEmpty(report) ? (
        <p data-simulator-no-combat className="text-xs italic text-ink-500">
          {t('simulator.noCombat')}
        </p>
      ) : report ? (
        <div data-simulator-report>
          {/* Report links must not drive the page's map behind the modal. */}
          <MapLinksProvider value={null}>
            <ReportPanel
              report={report}
              map={map}
              players={shownState.players}
              viewerId={known.player}
            />
          </MapLinksProvider>
        </div>
      ) : (
        <p className="text-xs italic text-ink-500">{t('simulator.noReport')}</p>
      )}
    </section>
  )

  // Hidden, not unmounted: the order field keeps its text, cursor and map target.
  const pane = (id: SimulatorTab, content: React.ReactNode, extra?: string) => (
    <div
      role="tabpanel"
      data-simulator-pane={id}
      hidden={tab !== id}
      className={cn('min-h-0 flex-1 overflow-y-auto p-3', extra)}
    >
      {content}
    </div>
  )

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-ink-900/50" />
        <Dialog.Content
          aria-describedby={undefined}
          data-combat-simulator
          className="fixed inset-2 z-50 flex flex-col overflow-hidden rounded-xl border border-line bg-paper-50 shadow-xl sm:inset-6"
        >
          <header className="flex items-center gap-4 border-b border-line/60 px-4 py-3">
            <Dialog.Title className="font-display text-lg font-semibold text-ink-900">
              {t('simulator.title', { territory: territory?.name ?? territoryId })}
            </Dialog.Title>
            <Dialog.Close asChild>
              <button
                type="button"
                aria-label={t('simulator.close')}
                className="ml-auto rounded-lg p-1.5 text-ink-700 hover:bg-paper-100"
              >
                <IconX aria-hidden="true" className="size-5" />
              </button>
            </Dialog.Close>
          </header>
          <OrderFormProvider
            onPickerChange={(next) => {
              picker.current = next
            }}
          >
            {/* The map takes the top half (phone) or the left half (desktop) at least. */}
            <div className="flex min-h-0 flex-1 flex-col lg:flex-row">
              <div
                data-simulator-map
                className="relative min-h-0 flex-[1_1_50%] overflow-hidden border-b border-line lg:basis-1/2 lg:border-r lg:border-b-0"
              >
                <MapViewer
                  map={map}
                  state={shownState}
                  frame={frame}
                  recenterOnFrame
                  selectedId={selectedId}
                  onSelect={setSelectedId}
                  onPick={(id) => {
                    if (locked || !picker.current) return false
                    picker.current(id)
                    return true
                  }}
                  intentions={shownIntentions}
                  intentionsColor={intentionsColor}
                  {...layers}
                  // The arrows are what the simulator shows: a layer hidden on
                  // the game map must not hide them here.
                  showIntentions
                />
                {selectedId && (
                  <div
                    data-map-overlay
                    data-simulator-selection
                    className="absolute inset-x-2 bottom-2 z-10 flex items-center gap-2 rounded-lg border border-line bg-paper-50/95 px-3 py-1.5 text-xs shadow-md"
                  >
                    <span className="min-w-0 flex-1 truncate font-semibold text-ink-900">
                      {selectedName} ({selectedId})
                    </span>
                    <button
                      type="button"
                      data-use-for-order
                      disabled={locked}
                      className="rounded-md border border-line-strong bg-paper-100 px-2 py-1 font-medium text-ink-900 hover:bg-paper-200 disabled:opacity-40"
                      onClick={fillWithSelection}
                    >
                      {t('map.useForOrder')}
                    </button>
                    <button
                      type="button"
                      aria-label={t('map.closeCard')}
                      className="rounded p-0.5 text-ink-700 hover:bg-paper-100"
                      onClick={() => setSelectedId(null)}
                    >
                      <IconX aria-hidden="true" className="size-4" />
                    </button>
                  </div>
                )}
              </div>

              <div className="flex min-h-0 flex-[1_1_50%] flex-col lg:basis-1/2">
                <div
                  role="tablist"
                  aria-label={t('simulator.tabsAria')}
                  className="flex gap-1 border-b border-line/60 px-3 pt-2"
                >
                  {tabs.map((item) => (
                    <button
                      key={item.id}
                      type="button"
                      role="tab"
                      data-simulator-tab={item.id}
                      aria-selected={tab === item.id}
                      className={cn(
                        'relative -mb-px rounded-t-md border border-b-0 px-3 py-1.5 text-xs font-semibold',
                        tab === item.id
                          ? 'border-line bg-paper-50 text-ink-900'
                          : 'border-transparent text-ink-500 hover:text-ink-900',
                      )}
                      onClick={() => setTab(item.id)}
                    >
                      {item.label}
                      {item.dot && (
                        <span
                          data-hypotheses-badge
                          className="ml-1.5 inline-block size-2 rounded-full bg-vermilion-700 align-middle"
                        >
                          <span className="sr-only">
                            {t('simulator.hypothesesActive')}
                          </span>
                        </span>
                      )}
                    </button>
                  ))}
                </div>
                {pane('orders', ordersPanel)}
                {pane('hypotheses', hypothesesPanel)}
                {pane('report', reportPanel)}
              </div>
            </div>
          </OrderFormProvider>
          <footer className="flex flex-wrap items-center gap-2 border-t border-line/60 bg-paper-100 px-4 py-2">
            <Button
              type="button"
              data-simulate-run
              disabled={simulation.loading || locked || !request}
              onClick={run}
            >
              {simulation.loading ? t('simulator.running') : t('simulator.run')}
            </Button>
            <Button type="button" variant="outline" onClick={restart}>
              {t('simulator.restart')}
            </Button>
            <p className="min-w-0 flex-1 basis-48 text-[11px] italic text-ink-500">
              {t('simulator.disclaimer')}
            </p>
          </footer>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
