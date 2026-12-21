import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { IconX } from '@tabler/icons-react'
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
import { useLanguage } from '@/i18n/LanguageContext'
import {
  addHypotheticalCards,
  emptyHypothesisRow,
  HYPOTHETICAL_CARD_KINDS,
  hypothesesRequest,
  combatReportEmpty,
  knownOrdersText,
  MAX_HYPOTHETICAL_COUNT,
  parseChainsText,
  placeSimulationNotes,
  simulationIntentions,
  simulationZone,
  specialRequest,
  type HypothesisRow,
  type HypotheticalCardKind,
  type KnownOrders,
  type ParsedChain,
} from '@/lib/combat-simulation'
import type { DraftError } from '@/lib/draft-errors'
import type { MapFrame } from '@/lib/map-frame'
import { buildOrdersBody } from '@/lib/orders-body'
import { playerDisplayName } from '@/lib/player-label'
import { useGameIntentions } from '@/lib/use-game-intentions'
import { useIntentionLayers } from '@/lib/use-intention-layers'
import { useIsDesktop } from '@/lib/use-media-query'
import { useOrdersPreview, type OrdersPreviewRequest } from '@/lib/use-orders-preview'
import { cn } from '@/lib/utils'
import {
  useCombatSimulation,
  type CombatSimulationCall,
} from '@/lib/use-combat-simulation'
import type { CardHypothesisInput, MapData, PlayerId, Region, StateData } from '@/types'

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
  /** Dry run of the typed orders, which draws their intents on the map. */
  previewRequest?: OrdersPreviewRequest | null
  regions?: Region[]
}

/** Margin of the map around the territory and its neighbours: a tight frame. */
const SIMULATOR_FRAME_PADDING = 0.015

type SimulatorTab = 'orders' | 'hypotheses' | 'report'

const NO_REGIONS: Region[] = []

/** Rows of the hypotheses editor: the army of each cell of the zone, and the cell itself. */
function initialRows(state: StateData, zone: string[], focus: string): HypothesisRow[] {
  return zone
    .filter(
      (id) =>
        id === focus || state.territories.find((item) => item.id === id)?.army != null,
    )
    .map((id) => emptyHypothesisRow(id))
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
  previewRequest = null,
  regions = NO_REGIONS,
}: CombatSimulatorDialogProps) {
  const { t } = useLanguage()
  const desktop = useIsDesktop()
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
  const [rows, setRows] = useState(() => initialRows(state, zone, territoryId))
  // Cards assumed in the hands, and the typed card orders of each house.
  const [cards, setCards] = useState<CardHypothesisInput[]>([])
  const [specials, setSpecials] = useState<Record<PlayerId, string>>({})
  // The card entry being typed, by house.
  const [cardPicks, setCardPicks] = useState<
    Record<PlayerId, { kind: HypotheticalCardKind; count: string }>
  >({})
  // What the answer's lines refer to: the chains of the text it was sent.
  const [ran, setRan] = useState<{
    chains: ParsedChain[]
    text: string
    specials: Record<PlayerId, string>
  } | null>(null)
  const [stray, setStray] = useState<DraftError[]>([])
  const [tab, setTab] = useState<SimulatorTab>('orders')
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const simulation = useCombatSimulation(request)
  const errorsId = useId()
  const editor = useRef<HTMLTextAreaElement>(null)
  // The order field waiting for a territory (see OrderFormProvider).
  const picker = useRef<((territory: string) => void) | null>(null)

  const territory = map.territories.find((item) => item.id === territoryId)
  const shownState = simulation.simulation?.state ?? state
  const report = simulation.simulation?.report ?? null
  const houses = useMemo(() => state.players.map((player) => player.id), [state.players])
  const hasHypotheses = useMemo(
    () =>
      hypothesesRequest(rows).length > 0 ||
      cards.length > 0 ||
      specialRequest(specials, houses).length > 0,
    [rows, cards, specials, houses],
  )
  // The report sits next to the orders on a desktop, in its own tab on a phone.
  const shownTab: SimulatorTab = desktop && tab === 'report' ? 'orders' : tab

  // A phone reads the report as soon as the simulation answers.
  const answered = simulation.simulation
  useEffect(() => {
    if (answered) setTab('report')
  }, [answered])

  const suggesters = useCodeSuggesters(state, known.player, map.territories, regions)

  // Intents of the typed orders, drawn from the usual orders preview.
  const typedChains = useMemo(
    () => parseChainsText(state, text, known.player).chains,
    [state, text, known.player],
  )
  const ordersBody = useMemo(() => {
    const chainDrafts: Record<string, string> = {}
    for (const chain of typedChains) {
      if (chain.player === known.player) chainDrafts[chain.noble] = chain.text
    }
    return buildOrdersBody(state, known.player, {
      chainDrafts,
      winterDraft: '',
      specialDraft: '',
    })
  }, [state, known.player, typedChains])
  const { preview } = useOrdersPreview(ordersBody, previewRequest)
  const { intentions, intentionsColor } = useGameIntentions({
    state,
    map,
    playerID: known.player,
    preview,
    winterText: '',
    spectator: false,
  })
  const layers = useIntentionLayers().forPhase(state.phase)
  // Once a simulation answered, the intents of every house typed come from its
  // chains, drawn over the resolved state; before, the live preview of the
  // viewer's own chains.
  const answeredChains = simulation.simulation?.chains
  const shownIntentions = useMemo(
    () =>
      answeredChains ? simulationIntentions(map, state, answeredChains) : intentions,
    [answeredChains, intentions, map, state],
  )

  const notes = useMemo(() => {
    const placed = placeSimulationNotes(
      ran?.chains ?? [],
      { errors: simulation.errors, warnings: simulation.warnings },
      known.player,
    )
    // Lines name the text that was sent: once it changes they would lie.
    const stale = ran !== null && ran.text !== text
    const lineless = (list: DraftError[]) =>
      stale ? list.map((item) => ({ ...item, line: undefined })) : list
    // The notes of a house's card orders hold while its text is unchanged.
    const special = (house: PlayerId) => {
      const found = placed.special[house]
      const changed =
        ran !== null && (ran.specials[house] ?? '') !== (specials[house] ?? '')
      return {
        errors: found
          ? changed
            ? found.errors.map((e) => ({ ...e, line: undefined }))
            : found.errors
          : [],
        warnings: found
          ? changed
            ? found.warnings.map((e) => ({ ...e, line: undefined }))
            : found.warnings
          : [],
      }
    }
    return {
      errors: [...(stale ? [] : stray), ...lineless(placed.errors)],
      warnings: lineless(placed.warnings),
      special,
    }
  }, [ran, simulation.errors, simulation.warnings, stray, text, specials, known.player])

  const run = () => {
    const parsed = parseChainsText(state, text, known.player)
    setRan({ chains: parsed.chains, text, specials })
    setStray(
      parsed.strays.map(({ line, reason }) => ({
        line,
        message: t(reason === 'noNoble' ? 'simulator.noNoble' : 'simulator.strayLine'),
      })),
    )
    simulation.run({
      chains: parsed.chains.map((chain) => ({
        player: chain.player,
        noble: chain.noble,
        text: chain.text,
      })),
      special: specialRequest(specials, houses),
      hypotheses: hypothesesRequest(rows),
      ...(cards.length > 0 ? { cards } : {}),
    })
  }

  // The hypotheses stay: they are what the viewer suspects, not an order.
  const restart = () => {
    simulation.reset()
    setText(knownOrdersText(known, territoryId))
    setRan(null)
    setStray([])
    setTab('orders')
    setFrameKey((current) => current + 1)
  }

  const patchRow = (territory: string, patch: Partial<HypothesisRow>) =>
    setRows((current) =>
      current.map((row) => (row.territory === territory ? { ...row, ...patch } : row)),
    )

  const pickOf = (house: PlayerId) =>
    cardPicks[house] ?? { kind: HYPOTHETICAL_CARD_KINDS[0], count: '1' }
  const addCards = (house: PlayerId) => {
    const pick = pickOf(house)
    const count = Number.parseInt(pick.count, 10)
    if (!Number.isFinite(count) || count < 1) return
    setCards((current) =>
      addHypotheticalCards(current, { player: house, kind: pick.kind, count }),
    )
  }

  const territoryName = (id: string) =>
    map.territories.find((item) => item.id === id)?.name ?? id
  const selectedName = selectedId ? territoryName(selectedId) : null

  /** Writes the selected territory in the order field, at its cursor. */
  const fillWithSelection = () => {
    if (!selectedId) return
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
    { id: 'hypotheses', label: t('simulator.hypotheses'), dot: hasHypotheses },
    ...(desktop ? [] : [{ id: 'report' as const, label: t('simulator.reportTitle') }]),
  ]

  const cardsPanel = (
    <section
      aria-label={t('simulator.cards')}
      data-simulator-cards
      className="space-y-2 rounded-lg border border-line bg-paper-100 p-2"
    >
      <h3 className="text-xs font-semibold text-ink-900">{t('simulator.cards')}</h3>
      <p className="text-xs text-ink-500">{t('simulator.cardsHelp')}</p>
      {state.players.map((player) => {
        const house = player.id
        const pick = pickOf(house)
        const name = playerDisplayName(house, [state.players], house)
        const mine = cards.filter((card) => card.player === house)
        const notesOfHouse = notes.special(house)
        const specialErrorsId = `${errorsId}-special-${house}`
        return (
          <fieldset
            key={house}
            data-cards-house={house}
            className="space-y-1.5 rounded-md border border-line bg-paper-50 p-2"
          >
            <legend className="px-1 text-xs font-semibold text-ink-900">{name}</legend>
            <div className="flex flex-wrap items-end gap-2">
              <label className="space-y-0.5 text-xs text-ink-500">
                {t('simulator.cardKind')}
                <select
                  className={FIELD}
                  value={pick.kind}
                  onChange={(event) =>
                    setCardPicks((current) => ({
                      ...current,
                      [house]: {
                        ...pickOf(house),
                        kind: event.target.value as HypotheticalCardKind,
                      },
                    }))
                  }
                >
                  {HYPOTHETICAL_CARD_KINDS.map((kind) => (
                    <option key={kind} value={kind}>
                      {t(`card.${kind}`)}
                    </option>
                  ))}
                </select>
              </label>
              <label className="space-y-0.5 text-xs text-ink-500">
                {t('simulator.cardCount')}
                <input
                  className={cn(FIELD, 'w-16')}
                  type="number"
                  min={1}
                  max={MAX_HYPOTHETICAL_COUNT}
                  value={pick.count}
                  onChange={(event) =>
                    setCardPicks((current) => ({
                      ...current,
                      [house]: { ...pickOf(house), count: event.target.value },
                    }))
                  }
                />
              </label>
              <Button
                type="button"
                variant="outline"
                data-add-cards={house}
                onClick={() => addCards(house)}
              >
                {t('simulator.addCards')}
              </Button>
            </div>
            {mine.length > 0 && (
              <ul className="flex flex-wrap gap-1.5">
                {mine.map((card) => (
                  <li
                    key={card.kind}
                    data-assumed-card={`${house}:${card.kind}`}
                    className="flex items-center gap-1 rounded-full border border-line-strong bg-paper-100 px-2 py-0.5 text-xs text-ink-900"
                  >
                    {card.count} × {t(`card.${card.kind}`)}
                    <button
                      type="button"
                      aria-label={t('simulator.removeCards', {
                        card: t(`card.${card.kind}`),
                        house: name,
                      })}
                      className="rounded p-0.5 hover:bg-paper-200"
                      onClick={() =>
                        setCards((current) => current.filter((item) => item !== card))
                      }
                    >
                      <IconX aria-hidden="true" className="size-3" />
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <label className="block space-y-0.5 text-xs text-ink-500">
              {t('simulator.specialOrders')}
              <textarea
                data-special-orders={house}
                className="min-h-14 w-full rounded-md border border-line-strong bg-paper-50 px-2 py-1 font-mono text-xs text-ink-900 focus:border-brass-700 focus:outline-none"
                value={specials[house] ?? ''}
                placeholder="P BO BLA FGR"
                aria-label={t('simulator.specialAria', { house: name })}
                aria-invalid={notesOfHouse.errors.length > 0}
                aria-describedby={specialErrorsId}
                spellCheck={false}
                onChange={(event) =>
                  setSpecials((current) => ({ ...current, [house]: event.target.value }))
                }
              />
            </label>
            <PreviewErrors
              id={specialErrorsId}
              errors={notesOfHouse.errors}
              label={t('simulator.specialErrorsAria', { house: name })}
            />
            <PreviewWarnings
              warnings={notesOfHouse.warnings}
              label={t('simulator.specialWarningsAria', { house: name })}
            />
          </fieldset>
        )
      })}
      <p className="text-[11px] text-ink-500">{t('simulator.specialHint')}</p>
    </section>
  )

  const hypothesesPanel = (
    <section aria-label={t('simulator.hypotheses')} className="space-y-2">
      <p className="text-xs text-ink-500">{t('simulator.hypothesesHelp')}</p>
      {cardsPanel}
      {rows.map((row) => {
        const cell = state.territories.find((item) => item.id === row.territory)
        const army = cell?.army ?? null
        return (
          <fieldset
            key={row.territory}
            data-hypothesis={row.territory}
            className="space-y-1.5 rounded-lg border border-line bg-paper-100 p-2"
          >
            <legend className="px-1 text-xs font-semibold text-ink-900">
              {territoryName(row.territory)} ({row.territory}){' · '}
              {army
                ? t('simulator.armyOf', {
                    owner: playerDisplayName(army.owner, [state.players], army.owner),
                    size: army.size,
                  })
                : t('simulator.noArmy')}
            </legend>
            <div className="grid grid-cols-2 gap-2">
              <label className="space-y-0.5 text-xs text-ink-500">
                {t('simulator.addNobles')}
                <input
                  className={FIELD}
                  value={row.addNobles}
                  placeholder="ABC, DEF"
                  onChange={(event) =>
                    patchRow(row.territory, { addNobles: event.target.value })
                  }
                />
              </label>
              <label className="space-y-0.5 text-xs text-ink-500">
                {t('simulator.removeNobles')}
                <input
                  className={FIELD}
                  value={row.removeNobles}
                  placeholder="ABC"
                  onChange={(event) =>
                    patchRow(row.territory, {
                      removeNobles: event.target.value,
                    })
                  }
                />
              </label>
              {(
                [
                  ['troops', 'simulator.troops'],
                  ['attack', 'simulator.attack'],
                  ['support', 'simulator.support'],
                ] as const
              ).map(([field, label]) => (
                <label key={field} className="space-y-0.5 text-xs text-ink-500">
                  {t(label)}
                  <input
                    className={FIELD}
                    type="number"
                    step={1}
                    min={-99}
                    max={99}
                    value={row[field]}
                    placeholder="0"
                    onChange={(event) =>
                      patchRow(row.territory, { [field]: event.target.value })
                    }
                  />
                </label>
              ))}
              {!army && (
                <label className="space-y-0.5 text-xs text-ink-500">
                  {t('simulator.owner')}
                  <select
                    className={FIELD}
                    value={row.owner}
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
            </div>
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
        suggest={suggesters.chain}
      />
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
      hidden={shownTab !== id}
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
                    if (!picker.current) return false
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
                      className="rounded-md border border-line-strong bg-paper-100 px-2 py-1 font-medium text-ink-900 hover:bg-paper-200"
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

              <div className="flex min-h-0 flex-[1_1_50%] flex-col lg:basis-1/2 xl:flex-row">
                <div className="flex min-h-0 flex-1 flex-col">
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
                        aria-selected={shownTab === item.id}
                        className={cn(
                          'relative -mb-px rounded-t-md border border-b-0 px-3 py-1.5 text-xs font-semibold',
                          shownTab === item.id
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
                  {!desktop && pane('report', reportPanel)}
                </div>
                {desktop && (
                  <div
                    data-simulator-report-pane
                    className="min-h-0 flex-1 overflow-y-auto border-t border-line/60 p-3 xl:border-t-0 xl:border-l"
                  >
                    {reportPanel}
                  </div>
                )}
              </div>
            </div>
          </OrderFormProvider>
          <footer className="flex flex-wrap items-center gap-2 border-t border-line/60 bg-paper-100 px-4 py-2">
            <Button
              type="button"
              data-simulate-run
              disabled={simulation.loading || !request}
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
