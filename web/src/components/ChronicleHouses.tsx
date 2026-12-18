import {
  IconArrowsMaximize,
  IconArrowsMinimize,
  IconChevronLeft,
  IconChevronRight,
  IconZoomIn,
  IconZoomOut,
  IconZoomReset,
} from '@tabler/icons-react'
import { useEffect, useRef, useState } from 'react'

import { ShieldIcon } from '@/components/ArmsIcons'
import {
  calamityKind,
  highlightDignity,
  highlightText,
  type ChronicleNames,
} from '@/components/ChronicleHighlights'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import {
  chartLabels,
  CHRONICLE_METRICS,
  chronicleWhen,
  headerOfTurn,
  placeCrests,
  placeLabels,
  splitByBands,
  clampRange,
  fullRange,
  isFullRange,
  panRange,
  turnAtX,
  visibleChronicle,
  zoomRange,
  type TurnRange,
  type LabelOverflow,
  type LabelSlot,
  METRIC_LABEL_CATEGORIES,
  metricBands,
  metricValue,
  niceMax,
  type Point,
  truncateLabel,
  type ChartLabel,
  type ChronicleLabelCategory,
  type ChronicleLabelPrefs,
  type ChronicleMetric,
} from '@/lib/chronicle'
import { playerArms } from '@/lib/heraldry'
import { useElementSize } from '@/lib/use-element-size'
import type { Chronicle, ChronicleStats, Player } from '@/types'

/** Size before the chart is laid out (and in tests), and the bounds of the one it takes. */
const DEFAULT_WIDTH = 720
const DEFAULT_HEIGHT = 360
const MIN_WIDTH = 300
const MIN_HEIGHT = 240
const MAX_HEIGHT = 400
/** Room the label of a turn needs on the x axis. */
const AXIS_LABEL_SPACE = 36
/** The right margin holds the crests at the end of the curves. */
const PLOT = { left: 44, right: 46, top: 44, bottom: 34 }
/** Cartouches: height of one, gap between two of a stack, width of a shield, of a character. */
const CART_H = 16
const CART_GAP = 3
const SHIELD_W = 9
/** Most shields in a cartouche; the others fold into a "+N" of this width. */
const MAX_SHIELDS = 2
const EXTRA_W = 14
const CHAR_W = 5.5
/** Crests at the end of the curves: size of one and gap between two of a column. */
const CREST_W = 12
const CREST_H = 16
const CREST_GAP = 2
/** Most cartouches drawn on one turn; the others fold into a "+N". */
const LABELS_PER_TURN = 3
/** Dash patterns: the own curve of an allied house in its alliance, the sum of the allies. */
const ALLIED_DASH = '0.1 4.2'
const SUM_DASH = '8 8'

/** What the chart asks of the zoom: a factor around a turn, a pan, or a window (visible positions). */
export type ChartViewAction =
  { zoom: number; focus?: number } | { pan: number } | { range: [number, number] }

function itemPosition(item: LabelSlot | LabelOverflow): number {
  return 'label' in item ? item.label.position : item.position
}

/**
 * A line sample in the colours of two allied houses: the same path drawn twice,
 * dashes alternating from one colour to the other.
 */
function AlternatingLine({
  points,
  colors,
  width,
  ...rest
}: {
  points: string
  colors: [string, string]
  width: number
} & React.SVGProps<SVGGElement>) {
  return (
    <g {...rest}>
      <polyline
        points={points}
        fill="none"
        stroke={colors[0]}
        strokeWidth={width}
        strokeDasharray={SUM_DASH}
        strokeLinejoin="round"
      />
      <polyline
        points={points}
        fill="none"
        stroke={colors[1]}
        strokeWidth={width}
        strokeDasharray={SUM_DASH}
        strokeDashoffset={8}
        strokeLinejoin="round"
      />
    </g>
  )
}

/** The labels with one entry per highlight (a wedding sits on two houses). */
function eventsOfAll(labels: ChartLabel[]): ChartLabel[] {
  return labels.filter(
    (label, index) =>
      labels.findIndex((other) => other.highlight === label.highlight) === index,
  )
}

/** The forms of address that open a noble's display name (English ones included). */
const COURTESY_TITLES = new Set([
  'Sieur',
  'Dame',
  'Baron',
  'Baronne',
  'Comte',
  'Comtesse',
  'Marquis',
  'Marquise',
  'Duc',
  'Duchesse',
])

/** The given name of a display name ("Sieur Rainaud de Blémont" is "Rainaud"). */
function firstName(name: string): string {
  const words = name.split(' ')
  const given = COURTESY_TITLES.has(words[0]) && words.length > 1 ? words[1] : words[0]
  return given ?? name
}

/** The short text of a chart label; the full sentence is its tooltip. */
function labelText(
  t: ReturnType<typeof useLanguage>['t'],
  label: ChartLabel,
  names: ChronicleNames,
): string {
  const { highlight, category } = label
  const reported = highlight.data?.names
  const nobleNames = (highlight.nobles ?? []).map((code, index) => {
    const name = Array.isArray(reported) ? reported[index] : undefined
    return typeof name === 'string' && name !== '' ? name : names.noble(code)
  })
  const troops = highlight.data?.troops
  const text = t(
    category === 'marriage' && highlight.kind === 'marriage_dissolved'
      ? 'chronicle.label.marriage_dissolved'
      : category === 'calamity'
        ? (`chronicle.label.calamity.${calamityKind(highlight)}` as const)
        : (`chronicle.label.${category}` as MessageKey),
    {
      noble: nobleNames[0] ?? '?',
      nobles: nobleNames.map(firstName).join(' & '),
      territory: names.territory(highlight.territory),
      dignity: highlightDignity(t, highlight),
      troops: typeof troops === 'number' ? troops : 0,
    },
  )
  return truncateLabel(text, 18)
}

/**
 * Multi-series chart of one metric: a line per house (the colour alone tells
 * the houses apart; the table below holds the values), vertical bands over the
 * turns where two houses are allied (their own curves dotted there) with a
 * dashed curve summing their metric, whose dashes alternate the colours of the
 * two houses, and a tooltip per turn. The crest of every house sits at the end
 * of its curve, in a margin right of the plot, stacked apart where curves end
 * close to each other. The bands come from `turns[].alliances`: the head
 * alliances the reports record.
 * `labels` mark the dated events of the metric on the plot itself: a bar per
 * turn and, anchored to it, a stack of cartouches (the shield of the house and
 * a short text) placed where they hide the least of the curves; at most three
 * per turn, the rest folding into a "+N" that opens the whole list in the
 * tooltip.
 * Coordinates are computed, never measured, and a table holds the same values
 * for assistive technologies.
 */
function HousesChart({
  chronicle,
  players,
  names,
  metric,
  labels,
  eventLabels,
  onView,
  toolbar,
  fill = false,
}: {
  chronicle: Chronicle
  players: Player[]
  names: ChronicleNames
  metric: ChronicleMetric
  /** Asked to move the window of turns: a brush, Ctrl and wheel (zoom) or Shift and wheel (pan). */
  onView?: (action: ChartViewAction) => void
  /** The labels to draw (already filtered by the reader's choices). */
  labels: ChartLabel[]
  /** The events the reader keeps, drawn or not, for the list read by screen readers. */
  eventLabels: ChartLabel[]
  /** Drawn right under the chart, between its x axis and its legend. */
  toolbar?: React.ReactNode
  /** The chart takes all the room of its parent (full screen) instead of a width-driven height. */
  fill?: boolean
}) {
  const { t } = useLanguage()
  const [hover, setHover] = useState<number | null>(null)
  // The brush being dragged, in viewBox abscissas.
  const [brush, setBrush] = useState<[number, number] | null>(null)
  const svgRef = useRef<SVGSVGElement>(null)
  const boxRef = useRef<HTMLDivElement>(null)
  // The chart is drawn at its real size in pixels, so fonts, strokes, crests and
  // cartouches keep their size whatever the room: a bigger area shows more room.
  const measured = useElementSize(boxRef)
  const WIDTH = Math.max(Math.round(measured.width) || DEFAULT_WIDTH, MIN_WIDTH)
  const HEIGHT = fill
    ? Math.max(Math.round(measured.height) || DEFAULT_HEIGHT, MIN_HEIGHT)
    : Math.min(Math.max(Math.round(WIDTH / 2), MIN_HEIGHT), MAX_HEIGHT)
  const { turns } = chronicle
  const houses = chronicle.players
    .map((id) => players.find((player) => player.id === id))
    .filter((player): player is Player => player !== undefined)
  const bands = metricBands(turns, metric)
  const metricLabel = t(`chronicle.chart.metric.${metric}`)
  const colorOf = (id: string) =>
    players.find((player) => player.id === id)?.color ?? 'var(--color-ink-700)'

  const valueOf = (index: number, id: string) => metricValue(turns[index], id, metric)
  const sumOf = (index: number, ids: readonly string[]) =>
    ids.reduce((total, id) => total + (valueOf(index, id) ?? 0), 0)

  let highest = 0
  turns.forEach((_, index) => {
    houses.forEach((house) => {
      highest = Math.max(highest, valueOf(index, house.id) ?? 0)
    })
    bands.forEach((band) => {
      if (index >= band.from && index <= band.to) {
        highest = Math.max(highest, sumOf(index, band.players))
      }
    })
  })
  const top = niceMax(highest)
  const plotWidth = WIDTH - PLOT.left - PLOT.right
  const plotHeight = HEIGHT - PLOT.top - PLOT.bottom
  const step = turns.length > 1 ? plotWidth / (turns.length - 1) : plotWidth
  const x = (index: number) =>
    turns.length > 1 ? PLOT.left + index * step : PLOT.left + plotWidth / 2
  const y = (value: number) => PLOT.top + plotHeight * (1 - value / top)
  const ticks = [0, 1, 2, 3, 4].map((tick) => (top * tick) / 4)
  const labelEvery = Math.max(1, Math.ceil(AXIS_LABEL_SPACE / step))

  // The curves, as turn indexes and as points, for the runs, the crests and the
  // placement of the cartouches.
  const series = houses.map((house) => {
    const indexes = turns
      .map((_, index) => index)
      .filter((index) => valueOf(index, house.id) !== null)
    const own = bands.filter((band) => band.players.includes(house.id))
    return {
      house,
      indexes,
      runs: splitByBands(
        indexes.map((index) => ({ index, value: valueOf(index, house.id) ?? 0 })),
        own,
      ).map((run) => ({
        allied: run.allied,
        points: run.points.map((point): Point => [x(point.index), y(point.value)]),
      })),
      last: indexes.length > 0 ? indexes[indexes.length - 1] : null,
    }
  })
  const sums = bands.map((band, bandIndex) => {
    const points = turns
      .map((_, index) => index)
      .filter((index) => index >= band.from && index <= band.to)
      .map((index): Point => [x(index), y(sumOf(index, band.players))])
    return { band, bandIndex, points }
  })
  const curves: Point[][] = [
    ...series.map(({ indexes, house }) =>
      indexes.map((index): Point => [x(index), y(valueOf(index, house.id) ?? 0)]),
    ),
    ...sums.map(({ points }) => points),
  ]
  const asPoints = (points: readonly Point[]) =>
    points.map((point) => point.join(',')).join(' ')

  // The crests at the end of the curves, stacked apart where they would overlap.
  const lastTurn = turns.length - 1
  const crests = placeCrests(
    [
      ...series.flatMap(({ house, last }) =>
        last === null
          ? []
          : [{ key: `house:${house.id}`, y: y(valueOf(last, house.id) ?? 0) }],
      ),
      ...sums.flatMap(({ band, bandIndex }) =>
        band.to === lastTurn
          ? band.players.map((id) => ({
              key: `ally:${bandIndex}:${id}`,
              y: y(sumOf(lastTurn, band.players)),
            }))
          : [],
      ),
    ],
    CREST_H + CREST_GAP,
    { min: 2, max: HEIGHT - 2 },
  )
  const crestX = WIDTH - PLOT.right + 20
  const endX = x(lastTurn)

  const texts = new Map(labels.map((label) => [label, labelText(t, label, names)]))
  const shieldsOf = (label: ChartLabel) => {
    const known = label.players.flatMap((id) => {
      const house = players.find((player) => player.id === id)
      return house ? [house] : []
    })
    return { shown: known.slice(0, MAX_SHIELDS), extra: known.length - MAX_SHIELDS }
  }
  const shieldsWidth = (label: ChartLabel) => {
    const { shown, extra } = shieldsOf(label)
    return shown.length * (SHIELD_W + 2) + (extra > 0 ? EXTRA_W : 0)
  }
  const cartWidth = (label: ChartLabel) =>
    10 + shieldsWidth(label) + (texts.get(label)?.length ?? 0) * CHAR_W
  const layout = placeLabels(
    labels,
    cartWidth,
    x,
    { x: PLOT.left, y: PLOT.top, w: plotWidth, h: plotHeight },
    curves,
    { perTurn: LABELS_PER_TURN, height: CART_H, gap: CART_GAP },
  )
  const barPositions = [
    ...new Set([...layout.slots, ...layout.overflow].map((item) => itemPosition(item))),
  ]
  // The events of the hovered turn, each once (a wedding sits on two houses).
  const eventsOfTurn = (position: number) =>
    labels
      .filter((label) => label.position === position)
      .filter(
        (label, index, all) =>
          all.findIndex((other) => other.highlight === label.highlight) === index,
      )

  /** A pointer position in viewBox units, or null when the chart has no size (not laid out). */
  const toView = (clientX: number, clientY: number): [number, number] | null => {
    const box = svgRef.current?.getBoundingClientRect()
    if (!box || box.width === 0 || box.height === 0) return null
    return [
      ((clientX - box.left) / box.width) * WIDTH,
      ((clientY - box.top) / box.height) * HEIGHT,
    ]
  }
  const turnCount = turns.length
  useEffect(() => {
    const svg = svgRef.current
    if (!svg || !onView) return
    const onWheel = (event: WheelEvent) => {
      if (!event.ctrlKey && !event.metaKey && !event.shiftKey) return
      event.preventDefault()
      if (event.shiftKey && !event.ctrlKey && !event.metaKey) {
        onView({ pan: event.deltaY > 0 || event.deltaX > 0 ? 1 : -1 })
        return
      }
      const box = svg.getBoundingClientRect()
      const at = box.width > 0 ? ((event.clientX - box.left) / box.width) * WIDTH : null
      onView({
        zoom: event.deltaY > 0 ? 1.25 : 0.8,
        focus: at === null ? undefined : turnAtX(at, PLOT.left, step, turnCount),
      })
    }
    svg.addEventListener('wheel', onWheel, { passive: false })
    return () => svg.removeEventListener('wheel', onWheel)
  }, [onView, step, turnCount, WIDTH])
  const brushed = brush
    ? {
        from: turnAtX(Math.min(...brush), PLOT.left, step, turnCount),
        to: turnAtX(Math.max(...brush), PLOT.left, step, turnCount),
      }
    : null

  if (turns.length === 0) {
    return (
      <p className="font-display italic text-ink-500">{t('chronicle.chart.empty')}</p>
    )
  }

  const hovered = hover === null ? null : turns[hover]
  const houseNames = (ids: readonly string[]) =>
    ids.map((id) => names.house(id)).join(', ')
  /** The sentence of an event; a calamity also names the houses it hit. */
  const eventSentence = (label: ChartLabel) => {
    const sentence = highlightText(t, label.highlight, names)
    return label.category === 'calamity' && label.players.length > 0
      ? `${sentence} ${t('chronicle.labels.hit', { houses: houseNames(label.players) })}`
      : sentence
  }
  const crestOf = (key: string) => crests.find((crest) => crest.key === key)

  const crestIcon = (key: string, id: string, iconId: string, alliance: boolean) => {
    const house = players.find((player) => player.id === id)
    const placement = crestOf(key)
    if (!house || !placement) return null
    const color = house.color
    return (
      <g
        key={key}
        {...(alliance ? { 'data-end-crest-alliance': id } : { 'data-end-crest': id })}
      >
        <polyline
          points={`${endX + 1},${placement.y} ${endX + 8},${placement.y} ${crestX - 2},${placement.center}`}
          fill="none"
          stroke={color}
          strokeWidth="1"
          strokeDasharray={alliance ? '3 2' : undefined}
        />
        <svg
          x={crestX}
          y={placement.center - CREST_H / 2}
          width={CREST_W}
          height={CREST_H}
        >
          <title>{names.house(id)}</title>
          <ShieldIcon id={iconId} arms={playerArms(house)} className="size-full" />
        </svg>
      </g>
    )
  }

  return (
    <div className={fill ? 'flex min-h-0 flex-1 flex-col' : undefined}>
      <div
        ref={boxRef}
        className={fill ? 'relative min-h-0 flex-1 overflow-hidden' : 'relative'}
      >
        <svg
          ref={svgRef}
          viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
          width={WIDTH}
          height={HEIGHT}
          role="img"
          aria-label={t('chronicle.chart.label', { metric: metricLabel })}
          data-chronicle-chart={metric}
          className={`select-none ${fill ? 'absolute left-0 top-0' : 'block'}`}
          onMouseLeave={() => {
            setHover(null)
            setBrush(null)
          }}
          onMouseDown={(event) => {
            if (!onView || event.button !== 0) return
            if ((event.target as Element).closest('[data-chart-label],[data-chart-more]'))
              return
            const at = toView(event.clientX, event.clientY)
            if (
              at &&
              at[0] >= PLOT.left &&
              at[0] <= WIDTH - PLOT.right &&
              at[1] >= PLOT.top &&
              at[1] <= PLOT.top + plotHeight
            ) {
              setBrush([at[0], at[0]])
            }
          }}
          onMouseMove={(event) => {
            if (!brush) return
            const at = toView(event.clientX, event.clientY)
            if (at) setBrush([brush[0], at[0]])
          }}
          onMouseUp={() => {
            if (brush && brushed && brushed.to > brushed.from) {
              onView?.({ range: [brushed.from, brushed.to] })
            }
            setBrush(null)
          }}
        >
          {ticks.map((tick) => (
            <g key={tick}>
              <line
                x1={PLOT.left}
                x2={WIDTH - PLOT.right}
                y1={y(tick)}
                y2={y(tick)}
                stroke="var(--color-line-soft)"
                strokeWidth="1"
              />
              <text
                x={PLOT.left - 6}
                y={y(tick) + 3}
                textAnchor="end"
                fontSize="10"
                fill="var(--color-ink-500)"
              >
                {Number.isInteger(tick) ? tick : tick.toFixed(1)}
              </text>
            </g>
          ))}
          {turns.map((turn, index) =>
            index % labelEvery === 0 ? (
              <text
                key={turn.index}
                x={x(index)}
                y={HEIGHT - PLOT.bottom + 16}
                textAnchor="middle"
                fontSize="10"
                fill="var(--color-ink-500)"
              >
                {turn.header.calendarTurn}
              </text>
            ) : null,
          )}
          {bands.map((band, bandIndex) => {
            const left = Math.max(PLOT.left, x(band.from) - step / 2)
            const right = Math.min(WIDTH - PLOT.right, x(band.to) + step / 2)
            const row = bandIndex % 2
            const shieldY = 4 + row * 20
            const middle = (left + right) / 2
            return (
              <g
                key={`${band.players.join('+')}-${band.from}`}
                data-alliance-band={band.players.join('+')}
              >
                <title>
                  {t('chronicle.chart.alliance', { houses: houseNames(band.players) })}
                </title>
                <rect
                  x={left}
                  y={PLOT.top}
                  width={Math.max(right - left, 1)}
                  height={plotHeight}
                  fill="var(--color-brass-300)"
                  fillOpacity="0.28"
                />
                {band.players.map((id, side) => {
                  const house = players.find((player) => player.id === id)
                  return house ? (
                    <svg
                      key={id}
                      x={middle + (side === 0 ? -13 : 1)}
                      y={shieldY}
                      width="12"
                      height="16"
                    >
                      <ShieldIcon
                        id={`chronicle-band-${bandIndex}-${id}`}
                        arms={playerArms(house)}
                        className="size-full"
                      />
                    </svg>
                  ) : null
                })}
              </g>
            )
          })}
          {barPositions.map((position) => (
            <line
              key={`bar-${position}`}
              data-chart-bar={position}
              x1={x(position)}
              x2={x(position)}
              y1={PLOT.top}
              y2={PLOT.top + plotHeight}
              stroke="var(--color-brass-700)"
              strokeOpacity={hover === position ? 0.85 : 0.4}
              strokeWidth={hover === position ? 1.6 : 1}
            />
          ))}
          {sums.map(({ band, points }, sumIndex) => (
            <AlternatingLine
              key={`sum-${sumIndex}`}
              data-alliance-sum={band.players.join('+')}
              points={asPoints(points)}
              colors={[
                colorOf(band.players[0]),
                colorOf(band.players[1] ?? band.players[0]),
              ]}
              width={2.2}
            />
          ))}
          {series.map(({ house, runs }) => (
            <g key={house.id} data-series={house.id}>
              {runs.map((run, runIndex) => (
                <polyline
                  key={runIndex}
                  data-allied={run.allied ? 'true' : undefined}
                  points={asPoints(run.points)}
                  fill="none"
                  stroke={house.color}
                  strokeWidth={run.allied ? 2.4 : 2}
                  strokeLinejoin="round"
                  strokeLinecap={run.allied ? 'round' : 'butt'}
                  strokeDasharray={run.allied ? ALLIED_DASH : undefined}
                />
              ))}
            </g>
          ))}
          {series.flatMap(({ house, last }) =>
            last === null
              ? []
              : [
                  crestIcon(
                    `house:${house.id}`,
                    house.id,
                    `chronicle-end-${metric}-${house.id}`,
                    false,
                  ),
                ],
          )}
          {sums.flatMap(({ band, bandIndex }) =>
            band.to === lastTurn
              ? band.players.map((id) =>
                  crestIcon(
                    `ally:${bandIndex}:${id}`,
                    id,
                    `chronicle-end-${metric}-ally-${bandIndex}-${id}`,
                    true,
                  ),
                )
              : [],
          )}
          {hover !== null && (
            <line
              x1={x(hover)}
              x2={x(hover)}
              y1={PLOT.top}
              y2={PLOT.top + plotHeight}
              stroke="var(--color-ink-700)"
              strokeWidth="1"
              strokeDasharray="2 3"
            />
          )}
          {brush && brushed && (
            <rect
              data-chart-brush={`${brushed.from}-${brushed.to}`}
              x={Math.min(...brush)}
              y={PLOT.top}
              width={Math.abs(brush[1] - brush[0])}
              height={plotHeight}
              fill="var(--color-brass-700)"
              fillOpacity="0.15"
              stroke="var(--color-brass-700)"
              strokeDasharray="3 2"
              pointerEvents="none"
            />
          )}
          {turns.map((turn, index) => (
            <rect
              key={turn.index}
              data-chronicle-column={index}
              x={x(index) - (turns.length > 1 ? step / 2 : plotWidth / 2)}
              y={PLOT.top}
              width={turns.length > 1 ? step : plotWidth}
              height={plotHeight}
              fill="transparent"
              tabIndex={0}
              aria-label={`${t('chronicle.chart.turn', { turn: turn.header.calendarTurn })}: ${houses
                .map(
                  (house) =>
                    `${names.house(house.id)} ${valueOf(index, house.id) ?? '—'}`,
                )
                .join(', ')}`}
              onMouseEnter={() => setHover(index)}
              onFocus={() => setHover(index)}
              onBlur={() => setHover(null)}
            />
          ))}
          {barPositions.map((position) => (
            <line
              key={`bar-hit-${position}`}
              x1={x(position)}
              x2={x(position)}
              y1={PLOT.top}
              y2={PLOT.top + plotHeight}
              stroke="transparent"
              strokeWidth="9"
              onMouseEnter={() => setHover(position)}
            />
          ))}
          {[
            ...layout.slots.filter((slot) => slot.label.position !== hover),
            ...layout.overflow.filter((more) => more.position !== hover),
            ...layout.slots.filter((slot) => slot.label.position === hover),
            ...layout.overflow.filter((more) => more.position === hover),
          ].map((item, itemIndex) => {
            const position = itemPosition(item)
            const raised = position === hover
            const itemTop = item.top
            const width = item.end - item.start
            const notch = 2.5
            const bar = x(position)
            const points = [
              [item.start, itemTop],
              [item.end, itemTop],
              [item.end - notch, itemTop + CART_H / 2],
              [item.end, itemTop + CART_H],
              [item.start, itemTop + CART_H],
              [item.start + notch, itemTop + CART_H / 2],
            ]
              .map((point) => point.join(','))
              .join(' ')
            const isMore = 'labels' in item
            const label = isMore ? null : item.label
            const detail = label ? eventSentence(label) : ''
            const count = isMore ? item.labels.length : 0
            const moreName = t(
              count === 1 ? 'chronicle.labels.moreFor_one' : 'chronicle.labels.moreFor',
              { count },
            )
            const { shown: shields, extra } = label
              ? shieldsOf(label)
              : { shown: [], extra: 0 }
            return (
              <g
                key={`cart-${position}-${itemIndex}`}
                {...(label
                  ? {
                      'data-chart-label': label.category,
                      'data-chart-label-houses': label.players.join(' '),
                      role: 'img',
                      'aria-label': `${chronicleWhen(t, label.highlight.header)}: ${detail}`,
                    }
                  : {
                      'data-chart-more': position,
                      role: 'button',
                      'aria-label': moreName,
                    })}
                tabIndex={0}
                className={isMore ? 'cursor-pointer' : undefined}
                onMouseEnter={() => setHover(position)}
                onFocus={() => setHover(position)}
                onClick={isMore ? () => setHover(position) : undefined}
                onKeyDown={
                  isMore
                    ? (event) => {
                        if (event.key === 'Enter' || event.key === ' ') setHover(position)
                      }
                    : undefined
                }
              >
                <title>{label ? detail : moreName}</title>
                <line
                  x1={bar}
                  x2={item.side === 'right' ? item.start : item.end}
                  y1={itemTop + CART_H / 2}
                  y2={itemTop + CART_H / 2}
                  stroke="var(--color-brass-700)"
                  strokeWidth="1"
                />
                <polygon
                  points={points}
                  fill="var(--color-paper-100)"
                  stroke="var(--color-brass-700)"
                  strokeWidth={raised ? 1.6 : 1}
                />
                <polygon
                  points={points}
                  fill="var(--color-brass-300)"
                  fillOpacity="0.4"
                />
                <rect
                  x={item.start + 4}
                  y={itemTop + 2}
                  width={Math.max(width - 8, 1)}
                  height={CART_H - 4}
                  fill="none"
                  stroke="var(--color-brass-700)"
                  strokeOpacity="0.5"
                  strokeWidth="0.5"
                  strokeDasharray="1 1"
                />
                {shields.map((house, shieldIndex) => (
                  <svg
                    key={house.id}
                    x={item.start + 6 + shieldIndex * (SHIELD_W + 2)}
                    y={itemTop + 2}
                    width={SHIELD_W}
                    height={CART_H - 4}
                  >
                    <ShieldIcon
                      id={`chronicle-cart-${metric}-${position}-${itemIndex}-${house.id}`}
                      arms={playerArms(house)}
                      className="size-full"
                    />
                  </svg>
                ))}
                {extra > 0 && (
                  <text
                    data-chart-label-extra={extra}
                    x={item.start + 6 + shields.length * (SHIELD_W + 2)}
                    y={itemTop + CART_H / 2 + 3}
                    fontSize="8"
                    fontWeight={600}
                    fill="var(--color-ink-700)"
                  >
                    {t('chronicle.labels.more', { count: extra })}
                  </text>
                )}
                <text
                  x={
                    isMore
                      ? (item.start + item.end) / 2
                      : item.start + 7 + (label ? shieldsWidth(label) : 0)
                  }
                  y={itemTop + CART_H / 2 + 3}
                  textAnchor={isMore ? 'middle' : 'start'}
                  fontSize="9"
                  fontWeight={isMore ? 600 : 400}
                  fill="var(--color-ink-900)"
                >
                  {isMore ? t('chronicle.labels.more', { count }) : texts.get(item.label)}
                </text>
              </g>
            )
          })}
        </svg>
        {hovered !== null && hover !== null && (
          <div
            role="status"
            data-chronicle-tooltip
            style={{
              left: x(hover),
              top: PLOT.top,
            }}
            className="pointer-events-none absolute z-10 -translate-x-1/2 rounded-md border border-line bg-paper-50 px-2.5 py-1.5 text-xs shadow-md"
          >
            <p className="font-semibold text-ink-900">
              {t('chronicle.chart.turn', { turn: hovered.header.calendarTurn })}
              {' · '}
              {chronicleWhen(t, hovered.header)}
            </p>
            <ul className="mt-1 space-y-0.5">
              {houses.map((house) => (
                <li key={house.id} className="flex items-center gap-1.5">
                  <svg viewBox="-12 -6 24 12" className="h-3 w-6" aria-hidden="true">
                    <line
                      x1="-10"
                      x2="10"
                      y1="0"
                      y2="0"
                      stroke={house.color}
                      strokeWidth="2.5"
                    />
                  </svg>
                  <span className="flex-1">{names.house(house.id)}</span>
                  <span className="font-semibold">{valueOf(hover, house.id) ?? '—'}</span>
                </li>
              ))}
            </ul>
            {eventsOfTurn(hover).length > 0 && (
              <div
                data-chronicle-tooltip-events
                className="mt-1.5 border-t border-line pt-1"
              >
                <p className="font-semibold text-ink-700">
                  {t('chronicle.labels.tooltip')}
                </p>
                <ul className="mt-0.5 max-w-64 space-y-0.5">
                  {eventsOfTurn(hover).map((label, eventIndex) => {
                    return (
                      <li key={eventIndex} className="flex items-start gap-1.5">
                        <span className="flex shrink-0 gap-0.5" aria-hidden="true">
                          {label.players.flatMap((id, shieldIndex) => {
                            const house = houses.find((candidate) => candidate.id === id)
                            return house
                              ? [
                                  <ShieldIcon
                                    key={id}
                                    id={`chronicle-tip-${eventIndex}-${shieldIndex}`}
                                    arms={playerArms(house)}
                                    className="mt-0.5 h-3.5 w-3 shrink-0"
                                  />,
                                ]
                              : []
                          })}
                        </span>
                        <span>{eventSentence(label)}</span>
                      </li>
                    )
                  })}
                </ul>
              </div>
            )}
          </div>
        )}
      </div>
      {toolbar}
      <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-ink-700">
        {houses.map((house) => (
          <li
            key={house.id}
            data-chart-legend={house.id}
            className="flex items-center gap-1.5"
          >
            <svg viewBox="-12 -6 24 12" className="h-3 w-6" aria-hidden="true">
              <line x1="-10" x2="10" y1="0" y2="0" stroke={house.color} strokeWidth="3" />
            </svg>
            <svg viewBox="0 0 12 16" className="h-4 w-3" aria-hidden="true">
              <ShieldIcon
                id={`chronicle-legend-${metric}-${house.id}`}
                arms={playerArms(house)}
                className="size-full"
              />
            </svg>
            {names.house(house.id)}
          </li>
        ))}
        {bands.length > 0 && (
          <li data-chart-legend-allied className="flex items-center gap-1.5">
            <svg viewBox="-12 -6 24 12" className="h-3 w-6" aria-hidden="true">
              <line
                x1="-10"
                x2="10"
                y1="0"
                y2="0"
                stroke="var(--color-ink-700)"
                strokeWidth="2.4"
                strokeLinecap="round"
                strokeDasharray={ALLIED_DASH}
              />
            </svg>
            {t('chronicle.chart.alliedCurve')}
          </li>
        )}
        {bands.map((band) => (
          <li
            key={band.players.join('+') + band.from}
            className="flex items-center gap-1.5"
          >
            <svg viewBox="-12 -6 24 12" className="h-3 w-6" aria-hidden="true">
              <line
                x1="-12"
                x2="12"
                y1="0"
                y2="0"
                stroke={colorOf(band.players[0])}
                strokeWidth="2.2"
                strokeDasharray="4 4"
              />
              <line
                x1="-12"
                x2="12"
                y1="0"
                y2="0"
                stroke={colorOf(band.players[1] ?? band.players[0])}
                strokeWidth="2.2"
                strokeDasharray="4 4"
                strokeDashoffset="4"
              />
            </svg>
            {t('chronicle.chart.allied', { houses: houseNames(band.players) })}
          </li>
        ))}
      </ul>
      {eventLabels.length > 0 && (
        <ul
          className="sr-only"
          data-chronicle-events={metric}
          aria-label={`${t('chronicle.labels.list')} — ${metricLabel}`}
        >
          {eventsOfAll(eventLabels).map((label, index) => (
            <li key={index}>
              {chronicleWhen(t, label.highlight.header)}: {eventSentence(label)}
            </li>
          ))}
        </ul>
      )}
      <table className="sr-only">
        <caption>
          {t('chronicle.chart.table')} — {metricLabel}
        </caption>
        <thead>
          <tr>
            <th scope="col">{t('chronicle.chart.turn', { turn: '' })}</th>
            {houses.map((house) => (
              <th key={house.id} scope="col">
                {names.house(house.id)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {turns.map((turn, index) => (
            <tr key={turn.index}>
              <th scope="row">{turn.header.calendarTurn}</th>
              {houses.map((house) => (
                <td key={house.id}>{valueOf(index, house.id) ?? '—'}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function StatRow({ label, value }: { label: string; value: string | number | null }) {
  return (
    <div className="contents">
      <dt className="text-ink-500">{label}</dt>
      <dd className="text-right font-medium">{value ?? '—'}</dd>
    </div>
  )
}

function HouseCard({
  player,
  stats,
  chronicle,
  names,
}: {
  player: Player
  stats: ChronicleStats
  chronicle: Chronicle
  names: ChronicleNames
}) {
  const { t } = useLanguage()
  const peak = (value: number, turn: number) => {
    const header = headerOfTurn(chronicle, turn)
    return header
      ? t('chronicle.stats.peakAt', { value, when: chronicleWhen(t, header) })
      : value
  }
  return (
    <li
      data-chronicle-house-card={player.id}
      className="rounded-md border border-line bg-paper-50 p-3"
    >
      <div className="flex items-center gap-2">
        <ShieldIcon id={`chronicle-house-${player.id}`} arms={playerArms(player)} />
        <h4 className="min-w-0 flex-1 truncate font-display text-base font-semibold text-ink-900">
          {names.house(player.id)}
        </h4>
      </div>
      <dl className="mt-2 grid grid-cols-[1fr_auto] gap-x-3 gap-y-1 text-xs">
        <StatRow label={t('chronicle.stats.fiefsGained')} value={stats.fiefsGained} />
        <StatRow label={t('chronicle.stats.fiefsLost')} value={stats.fiefsLost} />
        <StatRow label={t('chronicle.stats.marriages')} value={stats.marriages} />
        <StatRow label={t('chronicle.stats.electionsWon')} value={stats.electionsWon} />
        <StatRow
          label={t('chronicle.stats.peakScore')}
          value={peak(stats.peakScore.value, stats.peakScore.turn)}
        />
        <StatRow
          label={t('chronicle.stats.peakTerritories')}
          value={peak(stats.peakTerritories.value, stats.peakTerritories.turn)}
        />
        <StatRow label={t('chronicle.stats.battlesFought')} value={stats.battlesFought} />
        <StatRow label={t('chronicle.stats.battlesWon')} value={stats.battlesWon} />
      </dl>
    </li>
  )
}

/** A compact icon button of the zoom bar: the label is its accessible name and its tooltip. */
function ToolButton({
  label,
  icon: Icon,
  className = '',
  ...rest
}: {
  label: string
  icon: typeof IconZoomIn
} & Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, 'aria-label' | 'title'>) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      className={`inline-flex size-7 items-center justify-center rounded-md border border-line text-ink-700 hover:bg-paper-100 disabled:opacity-40 disabled:hover:bg-transparent aria-pressed:border-brass-700 aria-pressed:bg-brass-300/50 ${className}`}
      {...rest}
    >
      <Icon aria-hidden="true" className="size-4" />
    </button>
  )
}

/** "Courbes" tab: the chart of the metrics of the houses, with its zoom bar and full-screen mode. */
export function ChronicleCurves({
  chronicle,
  players,
  names,
  labelPrefs,
  onLabelPrefs,
}: {
  chronicle: Chronicle
  players: Player[]
  names: ChronicleNames
  labelPrefs: ChronicleLabelPrefs
  onLabelPrefs: (prefs: ChronicleLabelPrefs) => void
}) {
  const { t } = useLanguage()
  const [metric, setMetric] = useState<ChronicleMetric>('score')
  // The window of turns the chart shows (null: the whole game) and the full-screen mode.
  const [range, setRange] = useState<TurnRange | null>(null)
  const [full, setFull] = useState(false)
  const sectionRef = useRef<HTMLElement>(null)
  const count = chronicle.turns.length
  const current = range ? clampRange(range, count) : fullRange(count)
  const zoomed = !isFullRange(current, count)
  const view = zoomed ? visibleChronicle(chronicle, current) : chronicle
  const apply = (next: TurnRange) =>
    setRange(isFullRange(clampRange(next, count), count) ? null : clampRange(next, count))
  const onView = (action: ChartViewAction) => {
    if ('range' in action) {
      apply({ from: current.from + action.range[0], to: current.from + action.range[1] })
    } else if ('pan' in action) {
      apply(panRange(current, count, action.pan))
    } else {
      apply(
        zoomRange(
          current,
          count,
          action.zoom,
          action.focus === undefined ? undefined : current.from + action.focus,
        ),
      )
    }
  }
  const header = (position: number) =>
    chronicle.turns[position]?.header.calendarTurn ?? '?'

  useEffect(() => {
    if (!full) return
    // Esc leaves the full-screen mode, not the dialog: seen first, in the capture phase.
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape') return
      event.stopPropagation()
      event.preventDefault()
      setFull(false)
      if (document.fullscreenElement) void document.exitFullscreen?.()
    }
    const onChange = () => {
      if (!document.fullscreenElement) setFull(false)
    }
    window.addEventListener('keydown', onKey, true)
    document.addEventListener('fullscreenchange', onChange)
    return () => {
      window.removeEventListener('keydown', onKey, true)
      document.removeEventListener('fullscreenchange', onChange)
    }
  }, [full])
  const toggleFull = () => {
    if (full) {
      setFull(false)
      if (document.fullscreenElement) void document.exitFullscreen?.()
      return
    }
    setFull(true)
    // The Fullscreen API when the browser has it; the section is also an overlay
    // over the dialog, so the mode works without it.
    void sectionRef.current?.requestFullscreen?.().catch(() => undefined)
  }
  const onKeyDown = (event: React.KeyboardEvent) => {
    if ((event.target as HTMLElement).closest('input,textarea,select')) return
    if (event.key === '+' || event.key === '=') onView({ zoom: 0.8 })
    else if (event.key === '-' || event.key === '_') onView({ zoom: 1.25 })
    else if (event.key === 'ArrowLeft' && zoomed) onView({ pan: -1 })
    else if (event.key === 'ArrowRight' && zoomed) onView({ pan: 1 })
    else if (event.key === '0') setRange(null)
    else return
    event.preventDefault()
  }
  const metricLabels = chartLabels(view, metric)
  const categories = METRIC_LABEL_CATEGORIES[metric].filter((category) =>
    metricLabels.some((label) => label.category === category),
  )
  const hidden = new Set(labelPrefs.hidden)
  const toggle = (category: ChronicleLabelCategory) =>
    onLabelPrefs({
      ...labelPrefs,
      hidden: hidden.has(category)
        ? labelPrefs.hidden.filter((candidate) => candidate !== category)
        : [...labelPrefs.hidden, category],
    })
  const chosen = metricLabels.filter((label) => !hidden.has(label.category))
  const toolbar = (
    <div
      role="group"
      aria-label={t('chronicle.zoom.group')}
      data-chronicle-zoom
      className="mt-1 flex items-center gap-1 text-xs"
    >
      <ToolButton
        label={t('chronicle.zoom.in')}
        icon={IconZoomIn}
        onClick={() => onView({ zoom: 0.8 })}
        disabled={count < 4}
      />
      <ToolButton
        label={t('chronicle.zoom.out')}
        icon={IconZoomOut}
        onClick={() => onView({ zoom: 1.25 })}
        disabled={!zoomed}
      />
      <ToolButton
        label={t('chronicle.zoom.earlier')}
        icon={IconChevronLeft}
        onClick={() => onView({ pan: -1 })}
        disabled={!zoomed || current.from === 0}
      />
      <ToolButton
        label={t('chronicle.zoom.later')}
        icon={IconChevronRight}
        onClick={() => onView({ pan: 1 })}
        disabled={!zoomed || current.to === count - 1}
      />
      <ToolButton
        label={t('chronicle.zoom.reset')}
        icon={IconZoomReset}
        onClick={() => setRange(null)}
        disabled={!zoomed}
      />
      <span className="ml-1 text-2xs text-ink-500" data-chronicle-zoom-range>
        {t('chronicle.zoom.range', {
          from: header(current.from),
          to: header(current.to),
        })}
      </span>
      <ToolButton
        label={t(full ? 'chronicle.fullscreen.exit' : 'chronicle.fullscreen.enter')}
        icon={full ? IconArrowsMinimize : IconArrowsMaximize}
        aria-pressed={full}
        data-chronicle-fullscreen
        className="ml-auto"
        onClick={toggleFull}
      />
    </div>
  )
  return (
    <div className={full ? undefined : 'mx-auto max-w-5xl'}>
      <section
        ref={sectionRef}
        aria-label={t('chronicle.chart.title')}
        data-chronicle-chart-section={full ? 'full' : undefined}
        className={full ? 'fixed inset-0 z-50 flex flex-col bg-paper-50 p-4' : undefined}
      >
        <h3 className="mb-2 border-b border-brass-700/40 pb-1 font-display text-base font-semibold text-ink-900">
          {t('chronicle.chart.title')}
        </h3>
        <p className="sr-only" aria-live="polite" data-chronicle-zoom-status>
          {t('chronicle.zoom.status', {
            from: header(current.from),
            to: header(current.to),
            count,
          })}
        </p>
        <div
          role="group"
          aria-label={t('chronicle.chart.metrics')}
          className="mb-3 flex flex-wrap gap-1.5"
        >
          {CHRONICLE_METRICS.map((candidate) => (
            <button
              key={candidate}
              type="button"
              aria-pressed={metric === candidate}
              onClick={() => setMetric(candidate)}
              className={`rounded-full border px-2.5 py-0.5 text-xs ${
                metric === candidate
                  ? 'border-brass-700 bg-brass-300/50 font-semibold text-ink-900'
                  : 'border-line text-ink-700 hover:bg-paper-100'
              }`}
            >
              {t(`chronicle.chart.metric.${candidate}`)}
            </button>
          ))}
        </div>
        {categories.length > 0 && (
          <div
            role="group"
            aria-label={t('chronicle.labels.group')}
            data-chronicle-label-filters
            className="mb-3 flex flex-wrap items-center gap-1.5"
          >
            {categories.map((category) => (
              <button
                key={category}
                type="button"
                aria-pressed={!hidden.has(category)}
                disabled={labelPrefs.hideAll}
                onClick={() => toggle(category)}
                className={`rounded-full border px-2.5 py-0.5 text-xs disabled:opacity-50 ${
                  hidden.has(category)
                    ? 'border-line text-ink-500 line-through hover:bg-paper-100'
                    : 'border-brass-700 bg-brass-300/30 text-ink-900'
                }`}
              >
                {t(`chronicle.labels.category.${category}`)}
              </button>
            ))}
            <button
              type="button"
              role="switch"
              aria-checked={labelPrefs.hideAll}
              onClick={() =>
                onLabelPrefs({ ...labelPrefs, hideAll: !labelPrefs.hideAll })
              }
              className={`ml-auto rounded-full border px-2.5 py-0.5 text-xs ${
                labelPrefs.hideAll
                  ? 'border-brass-700 bg-brass-300/50 font-semibold text-ink-900'
                  : 'border-line text-ink-700 hover:bg-paper-100'
              }`}
            >
              {t('chronicle.labels.hide')}
            </button>
          </div>
        )}
        <div
          role="group"
          aria-label={t('chronicle.zoom.hint')}
          onKeyDown={onKeyDown}
          className={full ? 'flex min-h-0 flex-1 flex-col' : undefined}
        >
          <HousesChart
            chronicle={view}
            players={players}
            names={names}
            metric={metric}
            labels={labelPrefs.hideAll ? [] : chosen}
            eventLabels={chosen}
            onView={onView}
            toolbar={toolbar}
            fill={full}
          />
        </div>
      </section>
    </div>
  )
}

/** "Maisons" tab: the statistics of every house. */
export function ChronicleHouses({
  chronicle,
  players,
  names,
}: {
  chronicle: Chronicle
  players: Player[]
  names: ChronicleNames
}) {
  const { t } = useLanguage()
  return (
    <div className="mx-auto max-w-4xl">
      <section aria-label={t('chronicle.stats.title')}>
        <h3 className="mb-2 border-b border-brass-700/40 pb-1 font-display text-base font-semibold text-ink-900">
          {t('chronicle.stats.title')}
        </h3>
        <ul className="grid gap-3 sm:grid-cols-2">
          {chronicle.stats.flatMap((stats) => {
            const player = players.find((candidate) => candidate.id === stats.player)
            return player
              ? [
                  <HouseCard
                    key={stats.player}
                    player={player}
                    stats={stats}
                    chronicle={chronicle}
                    names={names}
                  />,
                ]
              : []
          })}
        </ul>
      </section>
    </div>
  )
}
