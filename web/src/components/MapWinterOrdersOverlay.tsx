import {
  InfrastructureMarker,
  WinterBadge,
  WinterMarkerTriangle,
  WinterTransferArrow,
  winterMarkerTitle,
  winterReasonText,
} from '@/components/MapMarkers'
import { ControlShield } from '@/components/MapHeraldry'
import { AmountBadge } from '@/components/MapSupplyMarks'
import { useMemo } from 'react'
import { useLanguage } from '@/i18n/LanguageContext'
import { territoryCenters } from '@/lib/map-svg-geometry'
import { smoothPath } from '@/lib/supply-layers'
import { winterSpending, type WinterIntention } from '@/lib/winter-overlay'
import { NEUTRAL_PLAYER_ID, type Point, type Territory } from '@/types'
import {
  DEFAULT_PLAYER_COLOR,
  DRAFT_INTENTION_OPACITY,
  MAP_INK,
  MAP_PARCHMENT,
  WINTER_ERROR_COLOR,
  WINTER_WARNING_COLOR,
} from '@/lib/map-palette'

const NO_STOCKS = new Map<string, number>()

/** Drafts (sketched or unsaved) are drawn lighter than sealed orders. */
function isTroopLine(intention: WinterIntention): boolean {
  return intention.kind === 'recruit_troop' || intention.kind === 'demobilize_troop'
}

/** `+X` or `−X`: the net troops a territory's winter lines add or remove. */
function troopVariationLabel(delta: number): string {
  if (delta === 0) return '±0'
  return delta > 0 ? `+${delta}` : `−${-delta}`
}

function draftProps(intention: WinterIntention) {
  const draft = intention.source === 'draft'
  return {
    opacity: draft ? DRAFT_INTENTION_OPACITY : 1,
    'data-intent-draft': draft || undefined,
  }
}

/** A small parchment tag, centred on (x, y): the spending icons and the stock left. */
function SpendingTag({
  x,
  y,
  text,
  color,
  scale,
  dataAttr,
  title,
}: {
  x: number
  y: number
  text: string
  color: string
  scale: number
  dataAttr: Record<string, string | number>
  title: string
}) {
  return (
    <g {...dataAttr}>
      <title>{title}</title>
      <AmountBadge
        x={x}
        y={y}
        text={text}
        color={color}
        scale={scale}
        width={text.length * 6 + 8}
        fillOpacity="0.95"
      />
    </g>
  )
}

/**
 * Winter order drafts on the map: ghost builds, recruit/noble badges,
 * transfer arrows, and warning/error triangles (unplaced errors stack in
 * the top-left corner).
 */
export function WinterOrdersOverlay({
  territories,
  winterIntentions,
  annotationScale,
  stocks,
  lightedLines,
}: {
  territories: Territory[]
  winterIntentions: WinterIntention[]
  annotationScale: number
  /** Stock of each territory before the orders: the spending layer shows what is left. */
  stocks?: Map<string, number>
  /** Sheet lines hovered in the winter details: their payment lines and `-X (Y)` icons are emphasized. */
  lightedLines?: number[]
}) {
  const { t } = useLanguage()
  const isLit = (line: number) => lightedLines?.includes(line) ?? false
  const spending = useMemo(
    () => winterSpending(winterIntentions, stocks ?? NO_STOCKS),
    [winterIntentions, stocks],
  )
  const centers = useMemo(() => territoryCenters(territories), [territories])
  // Every territory of the overlay is one of `territories`, so it has a centre.
  const centerOf = (territory: Territory) => centers.get(territory.id) as Point

  return (
    <g
      aria-label={t('map.winterOverlay')}
      data-winter-orders-overlay="true"
      pointerEvents="none"
    >
      {territories.map((territory) => {
        const [centerX, centerY] = centerOf(territory)
        const localIntentions = winterIntentions.filter(
          (intention) => intention.territory === territory.id,
        )
        const builds = localIntentions.filter(
          (intention) => intention.valid && intention.kind === 'build',
        )
        const troopLines = localIntentions.filter(
          (intention) => intention.valid && isTroopLine(intention),
        )
        // One badge for all the troop lines of a territory: the net variation.
        const troopDelta = troopLines.reduce(
          (sum, intention) =>
            intention.warning ? sum : sum + (intention.kind === 'recruit_troop' ? 1 : -1),
          0,
        )
        const troopBadge: WinterIntention[] =
          troopLines.length > 0
            ? [
                {
                  ...troopLines[0],
                  kind: 'recruit_troop',
                  amount: troopDelta,
                  warning: troopLines.some((intention) => intention.warning) || undefined,
                  label: troopLines.map((intention) => intention.label).join(' · '),
                },
              ]
            : []
        const badges = [
          ...localIntentions.filter(
            (intention) =>
              intention.valid &&
              intention.kind !== 'build' &&
              intention.kind !== 'transfer' &&
              !isTroopLine(intention),
          ),
          ...troopBadge,
        ]
        const errors = localIntentions.filter((intention) => !intention.valid)
        const spent = spending.get(territory.id)

        return (
          <g key={`winter-${territory.id}`}>
            {builds.map((intention, index) => {
              const buildX = centerX + (-10 + index * 40) * annotationScale
              const buildY = centerY - 38 * annotationScale
              return (
                <g key={`build-${intention.line}`} {...draftProps(intention)}>
                  <InfrastructureMarker
                    infrastructure={{
                      type: intention.infrastructure ?? 'mill',
                      level: intention.level ?? 1,
                    }}
                    x={buildX}
                    y={buildY}
                    isCapital={false}
                    scale={annotationScale}
                    ownerColor={intention.color ?? DEFAULT_PLAYER_COLOR}
                    variant="winterGhost"
                  />
                  {intention.warning && (
                    <WinterMarkerTriangle
                      x={buildX + 26 * annotationScale}
                      y={buildY + 11 * annotationScale}
                      line={intention.line}
                      title={winterMarkerTitle(t, intention)}
                      scale={annotationScale}
                      color={WINTER_WARNING_COLOR}
                      dataTag="warning"
                    />
                  )}
                </g>
              )
            })}
            {badges.map((intention, index) => {
              const label =
                intention.kind === 'recruit_troop'
                  ? troopVariationLabel(intention.amount ?? 0)
                  : intention.kind === 'recruit_noble'
                    ? 'N'
                    : intention.kind === 'transfer_noble'
                      ? 'H'
                      : intention.kind === 'hostage'
                        ? 'O'
                        : intention.kind === 'dungeon'
                          ? 'P'
                          : intention.kind === 'fief_found'
                            ? 'F'
                            : intention.kind === 'fief_assign'
                              ? 'A'
                              : intention.kind === 'fief_annex'
                                ? 'X'
                                : intention.kind === 'fief_rank'
                                  ? 'R'
                                  : intention.kind === 'fief_renounce'
                                    ? 'D'
                                    : intention.kind === 'royal'
                                      ? 'W'
                                      : 'E'
              const detail =
                intention.kind === 'recruit_noble'
                  ? 'R'
                  : intention.kind === 'capital'
                    ? 'C'
                    : intention.noble
              const badgeY = centerY + (-18 + index * 20) * annotationScale
              return (
                <g key={`${intention.kind}-${intention.line}`} {...draftProps(intention)}>
                  <WinterBadge
                    x={centerX + 14 * annotationScale}
                    y={badgeY}
                    label={label}
                    detail={detail}
                    title={intention.label}
                    color={intention.color ?? DEFAULT_PLAYER_COLOR}
                    scale={annotationScale}
                  />
                  {intention.warning && (
                    <WinterMarkerTriangle
                      x={centerX - 8 * annotationScale}
                      y={badgeY}
                      line={intention.line}
                      title={winterMarkerTitle(t, intention)}
                      scale={annotationScale}
                      color={WINTER_WARNING_COLOR}
                      dataTag="warning"
                    />
                  )}
                </g>
              )
            })}
            {spent && (
              <g data-winter-spending={territory.id}>
                {spent.debits.map((debit, index) => (
                  <SpendingTag
                    key={`debit-${debit.line}-${index}`}
                    x={centerX + 30 * annotationScale}
                    y={centerY + (14 + index * 15) * annotationScale}
                    text={`-${debit.amount} (${debit.line})`}
                    color={isLit(debit.line) ? MAP_INK : WINTER_ERROR_COLOR}
                    scale={
                      isLit(debit.line) ? annotationScale * 1.3 : annotationScale
                    }
                    dataAttr={
                      isLit(debit.line)
                        ? {
                            'data-winter-debit': debit.line,
                            'data-winter-debit-lit': debit.line,
                          }
                        : { 'data-winter-debit': debit.line }
                    }
                    title={t('map.winterDebit', {
                      amount: debit.amount,
                      line: debit.line,
                    })}
                  />
                ))}
                <SpendingTag
                  x={centerX - 26 * annotationScale}
                  y={centerY + 14 * annotationScale}
                  text={String(spent.remaining)}
                  color={MAP_INK}
                  scale={annotationScale}
                  dataAttr={{ 'data-winter-remaining': spent.remaining }}
                  title={t('map.winterRemaining', { stock: spent.remaining })}
                />
              </g>
            )}
            {errors.map((intention, index) => {
              const reason = winterReasonText(t, intention)
              return (
                <WinterMarkerTriangle
                  key={`error-${intention.line}-${index}`}
                  x={centerX - 22 * annotationScale}
                  y={centerY - (42 + index * 18) * annotationScale}
                  line={intention.line}
                  title={t('error.line', {
                    line: intention.line,
                    message: reason,
                  })}
                  scale={annotationScale}
                  color={WINTER_ERROR_COLOR}
                  dataTag="error"
                />
              )
            })}
          </g>
        )
      })}
      {lightedLines !== undefined &&
        winterIntentions
          .filter(
            (intention) =>
              isLit(intention.line) &&
              intention.valid &&
              intention.territory &&
              (intention.debits?.length ?? 0) > 0,
          )
          .flatMap((intention) => {
            const target = centers.get(intention.territory as string)
            if (!target) return []
            return (intention.debits ?? []).flatMap((debit) => {
              const source = centers.get(debit.territory)
              if (!source || debit.territory === intention.territory) return []
              // A gentle bow, so that payment lines do not lie on the grid links.
              const bow: Point = [
                (source[0] + target[0]) / 2 + (source[1] - target[1]) * 0.15,
                (source[1] + target[1]) / 2 + (target[0] - source[0]) * 0.15,
              ]
              return [
                <g
                  key={`payment-${intention.line}-${debit.territory}`}
                  data-winter-payment-line={`${debit.territory}>${intention.territory}`}
                >
                  <path
                    d={smoothPath([source, bow, target])}
                    fill="none"
                    stroke={MAP_INK}
                    strokeWidth={2 * annotationScale}
                    strokeDasharray={`0.1 ${5 * annotationScale}`}
                    strokeLinecap="round"
                  />
                  <circle
                    cx={source[0]}
                    cy={source[1]}
                    r={3.5 * annotationScale}
                    fill={MAP_PARCHMENT}
                    stroke={MAP_INK}
                    strokeWidth="1.5"
                    vectorEffect="non-scaling-stroke"
                  />
                </g>,
              ]
            })
          })}
      {winterIntentions
        .filter(
          (intention) =>
            intention.valid &&
            intention.kind === 'transfer' &&
            intention.sourceTerritory &&
            intention.targetTerritory,
        )
        .map((intention) => {
          const source = territories.find(
            (territory) => territory.id === intention.sourceTerritory,
          )
          const target = territories.find(
            (territory) => territory.id === intention.targetTerritory,
          )
          if (!source || !target) return null
          const [midX, midY] = [
            (centerOf(source)[0] + centerOf(target)[0]) / 2,
            (centerOf(source)[1] + centerOf(target)[1]) / 2,
          ]
          return (
            <g
              key={`transfer-${intention.line}-${intention.sourceTerritory}-${intention.targetTerritory}`}
              {...draftProps(intention)}
            >
              <WinterTransferArrow
                from={centerOf(source)}
                to={centerOf(target)}
                amount={intention.amount}
                title={intention.label}
                color={intention.color ?? DEFAULT_PLAYER_COLOR}
                scale={annotationScale}
              />
              {intention.warning && (
                <WinterMarkerTriangle
                  x={midX + 18 * annotationScale}
                  y={midY - 5 * annotationScale}
                  line={intention.line}
                  title={winterMarkerTitle(t, intention)}
                  scale={annotationScale}
                  color={WINTER_WARNING_COLOR}
                  dataTag="warning"
                />
              )}
            </g>
          )
        })}
      {winterIntentions
        .filter(
          (intention) =>
            intention.kind === 'fief_found' && (intention.territories?.length ?? 0) > 1,
        )
        .flatMap((intention) => {
          const capital = territories.find(
            (territory) => territory.id === intention.territory,
          )
          if (!capital) return []
          const capitalCenter = centerOf(capital)
          const color = intention.color ?? DEFAULT_PLAYER_COLOR
          const members = (intention.territories ?? []).slice(1)
          return members.flatMap((memberId) => {
            const member = territories.find((territory) => territory.id === memberId)
            if (!member) return []
            const [x2, y2] = centerOf(member)
            return [
              <line
                key={`fief-group-line-${intention.line}-${memberId}`}
                data-fief-group-line={memberId}
                x1={capitalCenter[0]}
                y1={capitalCenter[1]}
                x2={x2}
                y2={y2}
                stroke={color}
                strokeWidth={annotationScale * 2}
                strokeDasharray={`${annotationScale * 4} ${annotationScale * 3}`}
                strokeOpacity={intention.valid ? 0.9 : 0.4}
              />,
              // A faded shield on each non-capital member, marked with the
              // capital's trigram like a founded fief, so the drafted group
              // reads at a glance before it changes control (#196).
              <g
                key={`fief-group-badge-${intention.line}-${memberId}`}
                data-fief-group-member={memberId}
                transform={`translate(${x2} ${y2 + 2 * annotationScale}) scale(${annotationScale})`}
                opacity={0.6}
                pointerEvents="none"
              >
                <title>{t('map.fiefGroupMember', { capital: capital.name })}</title>
                <ControlShield
                  owner={intention.player ?? NEUTRAL_PLAYER_ID}
                  attachedTo={capital.id}
                />
              </g>,
            ]
          })
        })}
      {winterIntentions
        .filter((intention) => !intention.valid && !intention.territory)
        .map((intention, index) => {
          const reason = winterReasonText(t, intention)
          return (
            <WinterMarkerTriangle
              key={`unplaced-error-${intention.line}-${index}`}
              x={(18 + (index % 8) * 20) * annotationScale}
              y={(22 + Math.floor(index / 8) * 18) * annotationScale}
              line={intention.line}
              title={t('error.line', {
                line: intention.line,
                message: reason,
              })}
              scale={annotationScale}
              color={WINTER_ERROR_COLOR}
              dataTag="error"
            />
          )
        })}
    </g>
  )
}
