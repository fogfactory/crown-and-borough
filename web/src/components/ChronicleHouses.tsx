import { useState } from 'react'

import { ShieldIcon } from '@/components/ArmsIcons'
import type { ChronicleNames } from '@/components/ChronicleHighlights'
import { useLanguage } from '@/i18n/LanguageContext'
import {
  allianceBands,
  CHRONICLE_METRICS,
  chronicleWhen,
  headerOfTurn,
  metricValue,
  niceMax,
  type ChronicleMetric,
} from '@/lib/chronicle'
import { playerArms } from '@/lib/heraldry'
import type { Chronicle, ChronicleStats, Player } from '@/types'

const MARKERS = ['circle', 'square', 'triangle', 'diamond'] as const
type MarkerShape = (typeof MARKERS)[number]

function Marker({
  shape,
  x,
  y,
  r,
  color,
}: {
  shape: MarkerShape
  x: number
  y: number
  r: number
  color: string
}) {
  const common = { fill: color, stroke: 'var(--color-paper-50)', strokeWidth: 1 }
  switch (shape) {
    case 'square':
      return <rect x={x - r} y={y - r} width={2 * r} height={2 * r} {...common} />
    case 'triangle':
      return (
        <polygon
          points={`${x},${y - r * 1.2} ${x + r * 1.15},${y + r * 0.9} ${x - r * 1.15},${y + r * 0.9}`}
          {...common}
        />
      )
    case 'diamond':
      return (
        <polygon
          points={`${x},${y - r * 1.3} ${x + r * 1.3},${y} ${x},${y + r * 1.3} ${x - r * 1.3},${y}`}
          {...common}
        />
      )
    default:
      return <circle cx={x} cy={y} r={r} {...common} />
  }
}

const WIDTH = 720
const HEIGHT = 340
const PLOT = { left: 44, right: 16, top: 44, bottom: 34 }

/**
 * Multi-series chart of one metric: a line and a marker shape per house (the
 * shape duplicates the colour), vertical bands over the turns where two houses
 * are allied with a dashed line summing their metric, and a tooltip per turn.
 * The bands come from `turns[].alliances`: the head alliances the reports
 * record.
 * Coordinates are computed, never measured, and a table holds the same values
 * for assistive technologies.
 */
function HousesChart({
  chronicle,
  players,
  names,
  metric,
}: {
  chronicle: Chronicle
  players: Player[]
  names: ChronicleNames
  metric: ChronicleMetric
}) {
  const { t } = useLanguage()
  const [hover, setHover] = useState<number | null>(null)
  const { turns } = chronicle
  const houses = chronicle.players
    .map((id) => players.find((player) => player.id === id))
    .filter((player): player is Player => player !== undefined)
  const bands = allianceBands(turns)
  const metricLabel = t(`chronicle.chart.metric.${metric}`)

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
  const labelEvery = Math.max(1, Math.ceil(turns.length / 12))
  const showMarkers = turns.length <= 24

  if (turns.length === 0) {
    return (
      <p className="font-display italic text-ink-500">{t('chronicle.chart.empty')}</p>
    )
  }

  const hovered = hover === null ? null : turns[hover]
  const houseNames = (ids: readonly string[]) =>
    ids.map((id) => names.house(id)).join(', ')

  return (
    <div className="relative">
      <svg
        viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
        role="img"
        aria-label={t('chronicle.chart.label', { metric: metricLabel })}
        data-chronicle-chart={metric}
        className="h-auto w-full"
        onMouseLeave={() => setHover(null)}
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
        {bands.map((band, bandIndex) => {
          const points = turns
            .map((_, index) => index)
            .filter((index) => index >= band.from && index <= band.to)
            .map((index) => `${x(index)},${y(sumOf(index, band.players))}`)
            .join(' ')
          return (
            <polyline
              key={`sum-${bandIndex}`}
              data-alliance-sum={band.players.join('+')}
              points={points}
              fill="none"
              stroke="var(--color-ink-700)"
              strokeWidth="1.6"
              strokeDasharray="5 4"
            />
          )
        })}
        {houses.map((house, houseIndex) => {
          const shape = MARKERS[houseIndex % MARKERS.length]
          const points = turns.flatMap((_, index) => {
            const value = valueOf(index, house.id)
            return value === null ? [] : [{ index, value }]
          })
          return (
            <g key={house.id} data-series={house.id} data-marker={shape}>
              <polyline
                points={points
                  .map(({ index, value }) => `${x(index)},${y(value)}`)
                  .join(' ')}
                fill="none"
                stroke={house.color}
                strokeWidth="2"
                strokeLinejoin="round"
              />
              {points
                .filter(({ index }) => showMarkers || index % labelEvery === 0)
                .map(({ index, value }) => (
                  <Marker
                    key={index}
                    shape={shape}
                    x={x(index)}
                    y={y(value)}
                    r={3.5}
                    color={house.color}
                  />
                ))}
            </g>
          )
        })}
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
                (house) => `${names.house(house.id)} ${valueOf(index, house.id) ?? '—'}`,
              )
              .join(', ')}`}
            onMouseEnter={() => setHover(index)}
            onFocus={() => setHover(index)}
            onBlur={() => setHover(null)}
          />
        ))}
      </svg>
      {hovered !== null && hover !== null && (
        <div
          role="status"
          data-chronicle-tooltip
          style={{ left: `${(x(hover) / WIDTH) * 100}%` }}
          className="pointer-events-none absolute top-8 z-10 -translate-x-1/2 rounded-md border border-line bg-paper-50 px-2.5 py-1.5 text-xs shadow-md"
        >
          <p className="font-semibold text-ink-900">
            {t('chronicle.chart.turn', { turn: hovered.header.calendarTurn })}
            {' · '}
            {chronicleWhen(t, hovered.header)}
          </p>
          <ul className="mt-1 space-y-0.5">
            {houses.map((house, houseIndex) => (
              <li key={house.id} className="flex items-center gap-1.5">
                <svg viewBox="-6 -6 12 12" className="size-3" aria-hidden="true">
                  <Marker
                    shape={MARKERS[houseIndex % MARKERS.length]}
                    x={0}
                    y={0}
                    r={4}
                    color={house.color}
                  />
                </svg>
                <span className="flex-1">{names.house(house.id)}</span>
                <span className="font-semibold">{valueOf(hover, house.id) ?? '—'}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
      <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-ink-700">
        {houses.map((house, houseIndex) => (
          <li key={house.id} className="flex items-center gap-1.5">
            <svg viewBox="-12 -6 24 12" className="h-3 w-6" aria-hidden="true">
              <line x1="-10" x2="10" y1="0" y2="0" stroke={house.color} strokeWidth="2" />
              <Marker
                shape={MARKERS[houseIndex % MARKERS.length]}
                x={0}
                y={0}
                r={3.5}
                color={house.color}
              />
            </svg>
            {names.house(house.id)}
          </li>
        ))}
        {bands.map((band) => (
          <li
            key={band.players.join('+') + band.from}
            className="flex items-center gap-1.5"
          >
            <svg viewBox="-12 -6 24 12" className="h-3 w-6" aria-hidden="true">
              <line
                x1="-10"
                x2="10"
                y1="0"
                y2="0"
                stroke="var(--color-ink-700)"
                strokeWidth="1.6"
                strokeDasharray="4 3"
              />
            </svg>
            {t('chronicle.chart.allied', { houses: houseNames(band.players) })}
          </li>
        ))}
      </ul>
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

/** "Maisons" tab: the statistics of every house and the chart of their metrics. */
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
  const [metric, setMetric] = useState<ChronicleMetric>('score')
  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <section aria-label={t('chronicle.chart.title')}>
        <h3 className="mb-2 border-b border-brass-700/40 pb-1 font-display text-base font-semibold text-ink-900">
          {t('chronicle.chart.title')}
        </h3>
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
        <HousesChart
          chronicle={chronicle}
          players={players}
          names={names}
          metric={metric}
        />
      </section>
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
